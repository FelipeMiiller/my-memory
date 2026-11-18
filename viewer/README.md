# 🧠 My-Memory — Dashboard / Viewer SPA

> **Single-Page Application (SPA) moderna, frugal e ultrarrápida para visualização de métricas cognitivas, navegação de notas Obsidian, exploração do grafo de conhecimento e code graph do My-Memory.**

[![React Version](https://img.shields.io/badge/React-19-61DAFB?style=flat&logo=react)](https://react.dev/)
[![TypeScript](https://img.shields.io/badge/TypeScript-6.0-3178C6?style=flat&logo=typescript)](https://www.typescriptlang.org/)
[![Vite](https://img.shields.io/badge/Vite-8.0-646CFF?style=flat&logo=vite)](https://vitejs.dev/)
[![Tailwind CSS](https://img.shields.io/badge/TailwindCSS-v4-06B6D4?style=flat&logo=tailwindcss)](https://tailwindcss.com/)
[![TanStack](https://img.shields.io/badge/TanStack-Router_%26_Query-FF4154?style=flat)](https://tanstack.com/)
[![Bundle Budget](https://img.shields.io/badge/Bundle_Gzip-<160kB-success?style=flat)](../docs/adr/060-stack-do-frontend-da-viewer-e-fallback-spa.md)

---

## 🏛️ Papel Arquitetural

O viewer do **My-Memory** é uma SPA estática projetada com foco em performance, leveza e consumo direto do ecossistema local do projeto:

* **Zero Backend Node.js em Produção ([ADR-059](../docs/adr/059-spa-react-vite-em-viewer-servida-pelo-mcp.md))**: O frontend é compilado para arquivos estáticos (`dist/`) e **servido diretamente pelo próprio servidor HTTP do MCP** em Go (`internal/mcp/http_server.go`) sob `.mymemory/www/app/`.
* **Stack Frugal ([ADR-060](../docs/adr/060-stack-do-frontend-da-viewer-e-fallback-spa.md))**: Construído com o ecossistema TanStack (Router + Query), Tailwind CSS v4, Zustand e validação estrita com Zod (`zod/mini`).
* **Fallback SPA ([ADR-060](../docs/adr/060-stack-do-frontend-da-viewer-e-fallback-spa.md) / [ADR-067](../docs/adr/067-mcp-web-viewer-fallback-structured-content-e-protocolo.md))**: O servidor Go implementa fallback transparente com status HTTP 200 servindo `index.html` para requisições com `Accept: text/html`, permitindo recarregamentos diretos e deep-linking completo em qualquer rota.
* **Escopo Declarativo ([ADR-054](../docs/adr/054-escopo-de-paridade-com-o-obsidian.md))**: O viewer é focado em leitura, exploração analítica, métricas e auditoria. Não é um editor WYSIWYG completo — a paridade do My-Memory com o Obsidian reside no formato do vault e na topologia de grafos, não em replicar o cliente desktop.

---

## ⚡ Stack Tecnológica

| Componente | Tecnologia | Papel |
| :--- | :--- | :--- |
| **Framework** | React 19 (`react@^19.3.0`, `react-dom@^19.3.0`) | Renderização declarativa e reativa da interface. |
| **Linguagem** | TypeScript 6 (`typescript@~6.0.2`) | Tipagem estrita ponta a ponta sem `any`. |
| **Build & Bundler** | Vite 8 (`vite@^8.3.4`) | Compilação ultrarrápida (<600ms) e HMR instantâneo. |
| **Roteador** | `@tanstack/react-router` | Roteamento type-safe com geração determinística de `routeTree.gen.ts`. |
| **Data Fetching** | `@tanstack/react-query` | Cache reativo, invalidação e comunicação com as tools MCP via JSON-RPC. |
| **Estilização** | Tailwind CSS v4 + `@base-ui/react` | CSS moderno baseado no `@tailwindcss/vite`, componentes desacoplados no padrão `shadcn` e fonte Geist. |
| **Contratos & Validação** | `zod` (`zod/mini`) | Validação em runtime de todos os payloads recebidos das ferramentas MCP. |
| **Estado Global** | `zustand` | Gerenciamento de estado da UI e filtros locais sem acoplamento. |
| **Markdown & Wikilinks** | `@tanstack/markdown` + Parser Próprio | Renderização de notas com suporte espelhado à sintaxe Obsidian (`[[wikilinks]]`, tags, aliases, âncoras e embeds). |
| **Testes** | `vitest` | Suíte de testes unitários rápidos e determinísticos. |

---

## 🗺️ Rotas da Aplicação (`src/routes/`)

| Rota | Componente | Finalidade |
| :--- | :--- | :--- |
| **`/`** | [`src/routes/index.tsx`](src/routes/index.tsx) | **Dashboard / Overview**: Status de saúde do MCP, métricas cognitivas do `mem doctor` (Health Score, contadores de nós/arestas/chunks e diagnóstico de links rompidos ou órfãos). |
| **`/notes`** | [`src/routes/notes.tsx`](src/routes/notes.tsx) | **Explorador de Notas**: Navegador e leitor de notas Markdown com parsing e resolução interativa de `[[wikilinks]]`, tags, propriedades de frontmatter YAML e outline estrutural. |
| **`/graph`** | [`src/routes/graph.tsx`](src/routes/graph.tsx) | **Grafo de Conhecimento**: Análise topológica do vault humano, tabelas de nós centrais por grau e PageRank, modularidade $Q$, detecção de comunidades e visualizador gráfico. |
| **`/code`** | [`src/routes/code.tsx`](src/routes/code.tsx) | **Code Graph ([ADR-061](../docs/adr/061-dois-conceitos-de-memoria-vault-central-e-code-graph.md))**: Superfície de exploração da AST de código, listando símbolos, assinaturas, call-sites e relações estruturais (`calls`, `imports`, `inherits`). |
| **`/drift`** | [`src/routes/drift.tsx`](src/routes/drift.tsx) | **Drift & Impacto**: Detecção de desvios semânticos/estruturais entre código e documentação, cálculo de blast radius e busca de caminhos (pathfinding). |

### 🕸️ Visualização do Grafo no Frontend (`/graph`)

A rota [`/graph`](src/routes/graph.tsx) centraliza toda a exploração do grafo de conhecimento:
* **Métricas Estruturais & Hubs**: Identificação de God Nodes e líderes por grau e **PageRank Ponderado** ([ADR-014](../docs/adr/014-centralidade-de-grafo-e-pagerank-ponderado.md)).
* **Comunidades & Modularidade**: Agrupamento temático via **Label Propagation Algorithm (LPA)** com cálculo de modularidade $Q$ ([ADR-022](../docs/adr/022-deteccao-de-comunidades-e-clusters-tematicos.md)) e análise de conexões latentes.
* **Visualizador Interativo Integrado ([ADR-068](../docs/adr/068-descontinuacao-de-html-no-go-e-centralizacao-no-react.md))**: Renderização nativa na rota `/graph` através do componente `<GraphCanvas />` com Canvas 2D e simulação de física de forças (repulsão, atração, gravidade, amortecimento), zoom, pan, arraste de nós, tooltips informativas com PageRank/grau e filtro de busca em tempo real, sem dependências externas adicionais e preservando o teto de 160 kB gzip.

---

## 🚀 Como Executar

### 1. Modo Desenvolvimento (Vite Dev Server)

Ideal para desenvolver e alterar componentes ou telas:

```bash
cd viewer

# 1. Instalar dependências
npm install

# 2. Iniciar o servidor de desenvolvimento
npm run dev
```

* O dev server subirá em **`http://localhost:5173/`**.
* As chamadas para `/mcp` e `/health` são automaticamente encaminhadas via proxy configurado em [`vite.config.ts`](vite.config.ts) para `VITE_MCP_BASE_URL` (padrão: `http://localhost:8080`).

### 2. Modo Integrado / Produção (Servido pelo Go)

Para rodar a interface servida pelo executável oficial do My-Memory:

```bash
# Na raiz do repositório:
# 1. Compilar a viewer e publicar na raiz servida (.mymemory/www/app/)
make viewer

# 2. Iniciar o servidor MCP com suporte HTTP na porta desejada
mem mcp --port 8080
```

Abra o navegador em:
👉 **`http://localhost:8080/`**

---

## 🛠️ Scripts Disponíveis

No diretório `viewer/`:

* **`npm run dev`**: Inicia o Vite em modo desenvolvimento com HMR.
* **`npm run build`**: Executa a checagem de tipos (`tsc -b`) e compila a SPA para produção na pasta `dist/`.
* **`npm run typecheck`**: Valida a tipagem estrita com `tsc --noEmit`.
* **`npm run test`**: Executa a suíte de testes unitários no Vitest.
* **`npm run test:watch`**: Executa os testes no modo observador interativo.
* **`npm run lint`**: Roda o ESLint com as regras de hooks e refresh.
* **`npm run format`**: Formata arquivos TypeScript e TSX com Prettier.
* **`npm run preview`**: Inicia um servidor local para inspecionar o build de `dist/`.

---

## 📏 Governança e Quality Gates

O frontend é submetido a gates rigorosos de CI e qualidade em cada pull request:

1. **Orçamento de Tamanho do Bundle (Budget de 160 kB gzip)**:
   * A spec e o CI impõem um teto estrito de **163.840 bytes (160 kB)** sob compressão `gzip -9` sobre todos os arquivos `.js` de `dist/assets/`.
   * A compilação atual gera apenas **~146 kB gzip**, garantindo carregamento instantâneo.
2. **Importação Frugal de Dependências**:
   * O Zod deve ser importado exclusivamente como `import * as z from "zod/mini"`. É estritamente proibido importar o barrel `zod` em runtime para evitar inchaço de +87 kB no bundle.
3. **Isolamento de Fontes e Assets**:
   * Nenhuma fonte ou biblioteca externa deve ser carregada via CDN em tempo de execução. Todos os assets e tipografias (Geist) são servidos localmente.
4. **CI Integrado**:
   * O workflow do GitHub Actions ([`../.github/workflows/ci.yml`](../.github/workflows/ci.yml)) executa o job `frontend` com as etapas: `npm ci` → `typecheck` → `test` → `lint` → `build` → `check bundle size budget`.
