# Guia Completo da Interface Web do My-Memory (Viewer Dashboard)

> **Documento de Especificação de Interface para IAs e Designers**  
> Este documento descreve minuciosamente toda a arquitetura, telas, componentes, fluxos de usuário, estado (Zustand/Query), chamadas MCP e restrições técnicas da interface web do **My-Memory** (`viewer/`). Use este documento como prompt e referência completa para projetar uma interface mais amigável, ergonômica e moderna sem quebrar nenhum contrato funcional.

---

## 🧭 1. Visão Geral da Aplicação

- **O que é**: Uma Single Page Application (SPA) moderna em **React 19 + Vite + Tailwind CSS v4** servida nativamente pelo próprio servidor MCP em Go (transporte HTTP na porta `8080`, arquivos estáticos em `.mymemory/www/app/`).
- **Design System**: Padrão visual **[shadcn/ui](https://ui.shadcn.com/)** (`base-nova`) construído com **Tailwind CSS v4**, `class-variance-authority` e **Lucide Icons**.
- **Regra de Componentes**: A pasta **`viewer/src/components/ui/`** mantém apenas os **6 primitivos efetivamente usados** (`button`, `badge`, `input`, `textarea`, `switch`, `scroll-area`) em wrappers nativos Tailwind/`cva` sem o runtime `@base-ui/react`, preservando o visual e evitando código morto no `mem drift`.
- **Orçamento de Performance**: A soma de **todos** os bundles JavaScript em `viewer/dist/assets/*.js` **não pode exceder 160 kB gzip -9** (`163.840` bytes, alinhado ao job `frontend` do CI). Evite importar bibliotecas pesadas de terceiros (o renderizador de markdown leve `@tanstack/markdown` e o canvas 2D nativo já suprem todas as necessidades).

---

## 🏗️ 2. Arquitetura de Layout e Casca Global (`__root.tsx` e `app-sidebar.tsx`)

A casca da aplicação é composta por três camadas permanentes:

### 2.1 Sidebar Lateral (`viewer/src/components/app-sidebar.tsx`)
Inspirada no padrão shadcn/ui (TeamSwitcher + Navigation):
1. **Cabeçalho**:
   - Ícone de faísca/cérebro (`Sparkles`), título `my-memory`, subtítulo `Repository Brain v1.4.0` e badge de status verde (*MCP Conectado*).
2. **Alternador de Repositórios (Repository Switcher)**:
   - Um dropdown interativo estilo *TeamSwitcher* do shadcn que permite alternar entre:
     - **Cérebro (Obsidian)** (escopo `central` / `repo_central`): Notas conceituais, ADRs, lições aprendidas, especificações e wikilinks.
     - **Repositório Local** (escopo `repo` / ex.: `repo_e4c8f3b1a2d5`): Código-fonte da aplicação e AST Graph.
   - Mostra o total de nós e documentos de cada escopo.
3. **Navegação Principal**:
   - Links com ícones e destaque da rota ativa:
     - 📊 **Overview** (`/`)
     - 🕸️ **Grafo** (`/graph`)
     - 📝 **Notas** (`/notes`)
     - 🧭 **Drift** (`/drift`)
     - 💻 **Código** (`/code`)
4. **Lista Rápida de Repositórios**:
   - Acesso com 1 clique para troca rápida de contexto sem abrir o dropdown.
5. **Rodapé da Sidebar**:
   - **Card de Status do MCP**: Mostra se está *Online*, quantidade de ferramentas disponíveis (26 tools) e a engine ativa (`Postgres (pgvector)` ou `SQLite`).
   - **Botão "Configurações"**: Abre o modal de configurações protegido por PIN, exibindo ícone de cadeado trancado (`Lock`) ou destrancado (`Unlock`).
   - **Seletor de Tema**: Três botões estilo shadcn para alternar entre Claro (`Sun`), Escuro (`Moon`) e Sistema (`Laptop`).

### 2.2 Barra Superior / Topbar (`viewer/src/routes/__root.tsx`)
- **Breadcrumbs de Navegação**: `my-memory` / `<repo_ativo>` / `<tela_atual>` (com botão hambúrguer para mobile).
- **Badge de Escopo Atual**:
  - Em modo Cérebro: `<Badge variant="secondary">` com ícone de livro azul e texto *"Cérebro (Obsidian)"*.
  - Em modo Repositório: `<Badge variant="secondary">` com ícone de pasta verde e texto *"Repositório (Código AST)"*.
- **Indicador de Modo**: *"Leitura apenas"* (indicando proteção dos arquivos do repositório).

---

## 📱 3. Descrição Detalhada das Telas (Rotas)

### 3.1 📊 Rota 1: Overview (`viewer/src/routes/index.tsx`)
- **Objetivo**: Painel de prontidão e saúde imediata do cérebro do repositório.
- **O que exibe**:
  1. **Card de Saúde do Servidor MCP** (via `GET /health`): Status (`healthy`), versão, uptime legível, ferramentas disponíveis e sessões ativas.
  2. **Card do Linter Doctor** (via tool `memory_doctor`):
     - **Health Score** com anel visual / badge de nota (0 a 100).
     - Contagem de **Dead Links** (links quebrados).
     - Contagem de **Notas Órfãs** (sem conexões de entrada ou saída).
     - Ações sugeridas de correção.

---

### 3.2 🕸️ Rota 2: Grafo Interativo (`viewer/src/routes/graph.tsx`)
- **Objetivo**: Visualização gráfica bidimensional e análise topológica de conexões.
- **O que exibe**:
  1. **Seletor de Escopo do Grafo**:
     - Botões para alternar entre `Cérebro (Obsidian)` (apenas notas humanas), `Repositório (Código / AST Graphify)` (apenas funções, tipos e imports) e `Unificado` (ambos cruzados).
  2. **Grid de Estatísticas Topológicas**:
     - Escopo ativo, ID do repositório, Total de Nós, Total de Arestas, Total de Hubs e Densidade de conexões.
  3. **Canvas 2D Interativo (`<GraphCanvas />`)**:
     - Renderizador próprio de alta performance em HTML5 Canvas nativo com física de forças, zoom com roda do mouse, pan arrastando o fundo, destaque de nó clicado e tooltip ao passar o mouse.
  4. **Tabelas de Hubs e Comunidades**:
     - **Nós de Maior Grau (Degree Hubs)**: Nós com mais conexões diretas (via `memory_get_hubs`).
     - **PageRank Centrality**: Conceitos com maior autoridade algorítmica (via `memory_get_hubs`).
     - **Clusters de Comunidade**: Agrupamentos conceituais via algoritmo LPA (via `memory_get_clusters`).
     - **Conexões Inesperadas (Insights)**: Pontes semânticas descobertas pelo cruzamento de embeddings com topologia (via `memory_get_insights`).

---

### 3.3 📝 Rota 3: Notas & Editor FrankMD-Style (`viewer/src/routes/notes.tsx`)
- **Objetivo**: Ambiente de leitura, criação e edição de notas Markdown, inspirado no **FrankMD** (Akita on Rails) e **Obsidian**, com soberania total do sistema de arquivos (*filesystem-first*).
- **Layout de 2 Colunas**:
  - **Coluna Esquerda (Navegador de Arquivos)**:
    - Painel de Filtros rápidos: filtro por extensão (`md`) e filtro por diretório relativo (`docs/adr`, `notes/`).
    - Botão **"Nova Nota"**: Abre modal para criação de notas com caminho relativo, título, taxonomia L0 (`memory`, `resource`, `skill`) e tags.
    - Lista de Documentos indexados: Exibe título, caminho relativo do repositório e ícone de documento.
  - **Coluna Direita (Área de Autoria e Edição)**:
    - **Banner de Proposta para o Repositório (Regra 10 & ADR-069)**: Exibido automaticamente em âmbar quando a nota no banco atua como proposta referenciando arquivos `.md` do repositório (ex.: `target_files: ["docs/..."]`).
    - **Header do Editor**:
      - Nome do arquivo selecionado e badge `Alterado` quando houver modificações não salvas.
      - **Alternador de 3 Modos de Visualização**:
        - 👁️ **Leitura**: Exibe apenas a nota renderizada com `@tanstack/markdown` e wikilinks clicáveis.
        - 📑 **Split View**: Lado a lado — editor de texto Markdown à esquerda e preview ao vivo à direita (estilo FrankMD).
        - 💻 **Editor Puro**: Editor de texto em largura total.
      - Botão **"Salvar"**: Invoca a tool `memory_write_note`, com feedback visual e suporte a atalho de teclado `Ctrl+S` / `Cmd+S`.
    - **Barra de Ferramentas de Formatação (Toolbar)**:
      - Acesso rápido para: Negrito (`**`), Itálico (`*`), Título H1 (`#`), Título H2 (`##`), Lista com marcadores (`-`), Tarefas pendentes (`- [ ]`), Citação (`>`), **Wikilink Obsidian** (`[[nota]]`), **Callout** (`> [!NOTE]`) e Bloco de Código.
    - **Painéis Inferiores**:
      - **Outline de Títulos**: Lista hierárquica de cabeçalhos ATX (`h1`, `h2`, `h3`) gerada via `memory_note_outline`.
      - **Metadados do Arquivo**: Caminho relativo, tamanho em bytes formatado e data da última modificação (mtime) via `memory_file_metadata`.

---

### 3.4 🧭 Rota 4: Desvio Semântico e Impacto (`viewer/src/routes/drift.tsx`)
- **Objetivo**: Auditoria de defasagem entre o código-fonte e a documentação.
- **O que exibe**:
  1. **Relatório de Drift** (via `memory_get_drift`): Score geral de desvio, notas defasadas em relação a commits recentes e arquivos de código sem cobertura de notas.
  2. **Análise de Impacto (Blast Radius)** (via `memory_get_impact`): Seletor de nó para calcular o raio de destruição e dependências afetadas caso uma nota ou código seja alterado.
  3. **Descoberta de Caminho (Path Finding)** (via `memory_find_path`): Busca do menor caminho relacional entre dois nós do grafo.

---

### 3.5 💻 Rota 5: Grafo de Código AST (`viewer/src/routes/code.tsx`)
- **Objetivo**: Exploração de símbolos de código-fonte (AST em Go e outras linguagens).
- **O que exibe**:
  1. **Busca de Símbolos** (via `memory_code_search`): Busca por funções, structs, interfaces e métodos.
  2. **Grafo de Vizinhança de Código** (via `memory_code_neighbors`): Rastreamento de chamadas (`calls`), imports (`imports`), herança (`inherits`) e pontos exatos de chamada (arquivo e linha).

---

## 🔒 4. Modal de Configurações Protegido por PIN (`settings-dialog.tsx`)

Acessado pelo botão de engrenagem na sidebar:
1. **Estado Bloqueado**:
   - Exige digitação de um PIN mestre (padrão inicial: `1234`).
   - Rejeita PIN incorreto com animação e mensagem de erro em vermelho.
2. **Estado Autenticado (Administrador)**:
   - **Sincronização com GitHub (Padrão Obsidian Git)**:
     - URL do Repositório Git Privado do Cérebro (ex.: `https://github.com/usuario/meu-cerebro.git`).
     - GitHub Personal Access Token (Fine-Grained PAT com permissão `Contents: Read and write`).
     - Branch padrão (ex.: `main`).
     - Checkbox "Auto-sync ao salvar notas".
   - **Permissões MCP**: Indicador verde de operação local-first com PostgreSQL.
   - **Alteração de PIN**: Opção para definir uma nova senha mestre de acesso.
   - **Ação de Bloqueio**: Botão "Bloquear e Sair" que destrói a sessão na hora.

---

## 💾 5. Gerenciamento de Estado (State Management)

A aplicação segue a separação estrita entre **estado do cliente** (Zustand) e **estado do servidor** (TanStack Query):

### 5.1 Zustand Stores (`viewer/src/store/`)
- **`useViewerStore`**:
  - `activeRepoId`: string (ID do repositório ativo, ex.: `repo_central` ou `repo_e4c8f3b1a2d5`).
  - `activeScope`: `"central" | "repo" | "all"`.
  - `sidebarOpen`: boolean.
  - `settingsOpen`: boolean (controla visibilidade do modal de configurações).
  - `selectedPath`: string (caminho da nota atualmente em foco na tela de notas).
  - `extFilter` / `folderFilter`: strings de filtro na listagem de arquivos.
  - `pathSource` / `pathTarget` / `impactNode`: strings para análises da rota de drift.
- **`useAuthStore`** (com persistência em `localStorage`):
  - `isAuthenticated`: boolean.
  - `settings`: `{ githubRepo, githubToken, githubBranch, autoSync }`.
  - Métodos: `login(pin)`, `logout()`, `setAdminPin(pin)`, `updateSettings(...)`.

### 5.2 TanStack Query Hooks (`viewer/src/lib/queries.ts`)
Consomem o endpoint `/mcp` via JSON-RPC 2.0:
- `useHealth()`
- `useDoctor()`
- `useVaultFiles(ext, folder)`
- `useNoteContent(path)`
- `useNoteOutline(path)`
- `useFileMetadata(path)`
- `useWriteNote()` (mutation de salvamento com invalidação de cache)
- `useVisualizeGraph()`
- `useDegreeHubs()` / `usePagerankHubs()` / `useClusters()` / `useInsights()`
- `useDrift()` / `useImpact(node)` / `usePath(source, target)`
- `useCodeSearch(query, limit)` / `useCodeNeighbors(symbol, depth, direction)`

---

## 📐 6. Regras Arquiteturais Obrigatórias para Qualquer Redesign

Ao projetar uma nova interface, certifique-se de que a nova proposta respeite estes 5 pilares:

1. **Uso Exclusivo de Caminhos Relativos (Regra 11)**:
   - Caminhos de notas exibidos, gravados ou vinculados devem ser relativos à raiz (`docs/adr/001-sqlite.md` ou `notes/assunto.md`). **Nunca** exponha caminhos locais absolutos do sistema operacional (`D:\...`, `C:\...`).
2. **Imutabilidade pelo MCP (Regra 10 & ADR-069)**:
   - O MCP não sobrescreve os fontes `.md` do repositório silenciosamente; notas geradas pelo agente que afetam o repositório atuam como propostas salvas no PostgreSQL e exibem o banner âmbar de revisão.
3. **Reutilizar `viewer/src/components/ui/` enxuto**:
   - Utilize apenas os primitivos existentes em `ui/` (`Button`, `Input`, `Textarea`, `Badge`, `Switch`, `ScrollArea`) ou os helpers de `ui-kit.tsx`. Não importe o kit completo do shadcn sem uso — novos componentes só entram se forem consumidos e mantiverem o bundle total $\le 160$ kB gzip -9.
4. **Nomenclatura Oficial**:
   - Utilize sempre **"Cérebro (Obsidian)"** para o cofre central e **"Repositório"** para o código-fonte.
5. **Orçamento de Peso**:
   - O bundle final compilado deve permanecer ágil e responsivo, respeitando a meta de performance de $\le 160$ kB gzip -9.
