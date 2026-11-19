# ADR-068: Descontinuação de HTML no Go e Centralização da Visualização de Grafo na SPA React

- **Data**: 2026-11-18
- **Status**: Accepted — Implementado
- **Decisores**: Felipe Miiller, Antigravity
- **Tags**: `graphview`, `react`, `canvas`, `spa`, `mcp`, `deprecates-adr-020`, `deprecates-adr-058`
- **Adenda**: [ADR-004](004-modelagem-de-grafo-com-recursive-ctes.md) (grafo) · [ADR-006](006-integracao-com-agentes-de-ia-via-mcp.md) (MCP) · [ADR-059](059-spa-react-vite-em-viewer-servida-pelo-mcp.md) (SPA estática) · [ADR-060](060-stack-do-frontend-da-viewer-e-fallback-spa.md) (stack do frontend)
- **Substitui**: [ADR-020](020-visualizador-interativo-de-grafo-em-html-svg.md) · [ADR-058](058-renderizador-vis-network-vendorizado-sem-build-step.md)

---

## Contexto e Problema

O My-Memory implementava a visualização gráfica por dois caminhos históricos gerados pelo Go:
1. **ADR-020**: Template HTML/SVG inline de 38 kB em `internal/graphview/template.go` que gerava arquivos `graph.html` standalone.
2. **ADR-058**: Motor `vis-network` (10.1.2) vendorizado em `internal/graphview/assets/vis-network.min.js` (652 kB) embutido no executável Go via `go:embed`.

Com a introdução da SPA React/Vite em `viewer/` (ADR-059 e ADR-060), servida de forma unificada e estática pelo transporte HTTP do servidor MCP (`http://127.0.0.1:8080/`), manter visualizadores paralelos em HTML gerados em tempo de execução pelo Go resultou em:
- **Duplicação de visualização**: Duas experiências distintas (o HTML legado e a SPA moderna).
- **Inchaço desnecessário no binário**: Mais de 700 kB de assets JavaScript/HTML compilados dentro do executável Go apenas para exportação HTML.
- **Acoplamento de UI no backend**: O Go cuidando de estilos CSS, tags HTML e manipulação de DOM.

A diretriz arquitetural é clara: **o backend Go é o cérebro de dados e análise; toda e qualquer renderização visual interativa pertence à SPA React**.

---

## Drivers da Decisão

- **DR-1 — Separação estrita de responsabilidades**: Go processa o grafo, calcula métricas topológicas (PageRank, comunidades, centralidade, BFS) e entrega payloads estruturados; React cuida exclusivamente de DOM, Canvas, estilos, animação e eventos.
- **DR-2 — Remoção completa de templates HTML do Go**: Eliminar `template.go`, `vis_template.go` e o asset vendorizado `vis-network.min.js` (652 kB) do repositório e do binário compilado.
- **DR-3 — Grafo interativo nativo na SPA React**: Renderizar o grafo interativo com física de forças diretamente na rota `/graph` da SPA React via Canvas 2D sem dependências pesadas no `package.json`, preservando rigorosamente o orçamento de bundle (teto de 160 kB gzip).
- **DR-4 — Alinhamento de comandos da CLI e ferramentas MCP**:
  - `mem graph view` abre a rota `/graph` na SPA servida pelo MCP (`http://127.0.0.1:8080/graph`).
  - `mem graph export` exporta o grafo em formato estruturado JSON (`graph.json`).
  - `memory_visualize_graph` devolve os dados estruturados (`nodes`, `edges`, métricas) e a URL da rota SPA, sem gerar arquivos HTML no disco.

---

## Opções Consideradas

- **Opção A — Centralização total no React com Canvas 2D nativo e remoção de HTML em Go** (escolhida):
  - Remove completamente templates HTML e vis-network do Go.
  - Componente React `<GraphCanvas />` com Canvas 2D e física de forças em TypeScript puro (~300 linhas, ~2 kB gzip).
  - Mantém o bundle da viewer em ~147 kB gzip (bem abaixo dos 160 kB).
  - CLI `mem graph export` foca em JSON (`graph.json`).
- **Opção B — Instalar Cytoscape ou Vis-Network via npm em `viewer/`**:
  - Rejeitada: bibliotecas externas adicionam entre 40 kB e 120 kB gzip, estourando o limite orçamentário estrito de 160 kB gzip estabelecido no CI (`.github/workflows/ci.yml`).
- **Opção C — Manter exportador HTML no Go como fallback**:
  - Rejeitada: perpetua a duplicidade de código, preserva o inchaço de 700 kB no binário e contraria a instrução expressa de unificação no frontend React.

---

## Resultado da Decisão

Adotou-se a **Opção A**.

### 1. Limpeza do Backend Go (`internal/graphview`)
- Foram removidos:
  - `template.go` e `template_test.go` (template HTML/SVG manual).
  - `vis_template.go` e `vis_template_test.go` (gerador vis-network).
  - `assets.go`, `assets_test.go` e o diretório `assets/` contendo `vis-network.min.js` (652 kB).
- `internal/graphview` mantém os modelos de dados (`model.go`), a inferência semântica e construção de grafo com PageRank e detecção de comunidades (`builder.go`).
- Adicionada a função `ExportJSON(gv *GraphView, outputPath string) error` para exportação canônica do subgrafo em formato JSON node-link.

### 2. Redirecionamento da CLI (`cmd/mem/graph.go`)
- `mem graph view`: Constrói o grafo em memória e abre diretamente a rota `/graph` da SPA React no navegador padrão (`http://127.0.0.1:8080/graph`).
- `mem graph export`: Exporta o subgrafo ou grafo global em JSON (`graph.json` ou `-out <arquivo.json>`).
- Flag `--engine` descontinuada.

### 3. Adaptação do Handler MCP (`internal/mcp/visualizer_handlers.go`)
- A tool `memory_visualize_graph` não escreve mais artefatos `.html` no disco.
- Retorna no `structuredContent` os nós (`nodes`), arestas (`edges`) e estatísticas topológicas diretamente para os agentes e a viewer.
- O campo `url` aponta para a rota da SPA (`/graph` no `baseURL` servido).

### 4. Implementação do Grafo Interativo na SPA (`viewer/`)
- Criado o componente `viewer/src/components/graph-canvas.tsx`:
  - Renderizador Canvas 2D com simulação de física de forças (repulsão Coulombiana, atração elástica Hookeana, gravidade central e amortecimento de velocidade).
  - Suporte completo a Pan, Zoom (roda do mouse), Drag & Drop de nós, hover tooltip com metadados (PageRank, tipo, comunidade) e clique para inspeção.
  - Zero dependências npm adicionais, adicionando ~2 kB ao bundle final.
- Integrado na rota `viewer/src/routes/graph.tsx`, permitindo exploração interativa imediata no painel.

---

## Consequências

### Positivas
- Redução de mais de 700 kB de código e assets embarcados no binário compilado do Go.
- Uma única fonte da verdade para visualização interativa: a SPA React em `viewer/`.
- Zero dependências adicionadas ao `package.json`, preservando com folga o teto de 160 kB gzip.
- Arquitetura limpa: Go focado em cálculo vetorial, relacional e análise de grafos; React focado em experiência de usuário rica.

### Negativas / Mitigações
- Usuários que dependiam de um arquivo HTML estático gerado em disco para abrir sem servidor agora abrem a visualização interativa via `mem mcp` na porta local ou exportam `graph.json` para processamento externo.

