# My-Memory — Conversão Completa da Viewer em Plugin do Google Chrome

> **Especificação Master de Engenharia e Design de Interface**  
> **Tema:** shadcn/ui (Oficial) · Dark Grafite `#0B0D14` · Lavanda/Lilás `#A855F7`  
> **Arquitetura:** Chrome Extension Manifest V3 (Side Panel API & Full Tab)

---

## 🎯 1. A Visão: Todo o Viewer se Torna o Plugin do Chrome

![Referência Visual Consolidada — 5 Ajustes Críticos](assets/telas-refinadas-consolidadas.jpg)

A aplicação **Viewer** (`viewer/`), anteriormente acessada apenas pelo servidor MCP local via navegador em `http://localhost:8080/`, agora é **totalmente convertida e empacotada como uma Extensão do Google Chrome**.

Ela deixa de ser apenas uma ferramenta de consulta passiva para se tornar um **Assistente Completo e Onipresente** acoplado ao fluxo de navegação do desenvolvedor.

### Dois Modos de Operação Nativos:
1. **Modo Side Panel (Painel Lateral do Chrome — 380px):**
   - Fica fixo ao lado de qualquer aba que você estiver navegando (LinkedIn, X/Twitter, documentações técnicas, GitHub, blogs).
   - Ideal para **Chat com Jarvis**, **Smart Capture de conteúdos**, **Ditado de voz**, **Consulta rápida a notas** e **Busca instantânea**.
2. **Modo Full Tab (Aba Expandida — 100vw):**
   - Com 1 clique no botão `Maximize2` do cabeçalho, a mesma extensão se expande em uma aba própria (`chrome-extension://.../index.html`).
   - Ideal para **Exploração visual densa do Grafo de Conhecimento**, **Edição de Notas em tela cheia com Live Split-Screen** e **Análise profunda de Código e Drift**.

---

## 🗺 2. Estrutura de Navegação Unificada (Os 6 Módulos do Plugin)

A barra de navegação (Sidebar retrátil ou Dock horizontal inferior/superior) conecta toda a suíte de recursos que já existem na `viewer/` com o novo assistente Jarvis:

```
┌────────────────────────────────────────────────────────────────────────┐
│             EXTENSÃO CHROME: MY-MEMORY VIEWER ASSISTANT                │
├───────────────┬────────────────────────────────────────────────────────┤
│ 💬 Jarvis     │ Chat conversacional, ditado de voz e Smart Capture     │
├───────────────┼────────────────────────────────────────────────────────┤
│ 🕸️ Grafo      │ Visualizador do Grafo de Conhecimento do Cérebro       │
│               │ (Canvas 2D interativo, PageRank, hubs e backlinks)     │
├───────────────┼────────────────────────────────────────────────────────┤
│ 📝 Notas      │ Editor de Markdown FrankMD (criação, edição, preview,  │
│               │ wikilinks [[...]], frontmatter YAML e busca de notas)  │
├───────────────┼────────────────────────────────────────────────────────┤
│ 📊 Overview   │ Dashboard de métricas, Health Score e status do cofre  │
├───────────────┼────────────────────────────────────────────────────────┤
│ 💻 Código     │ Code Graph com AST, símbolos, chamadas e dependências  │
├───────────────┼────────────────────────────────────────────────────────┤
│ ⚖️ Drift      │ Auditoria de desvio código-memória e documentação viva │
├───────────────┼────────────────────────────────────────────────────────┤
│ ⚙️ Ajustes    │ Configurações do MCP, GitHub (Obsidian Git) e PIN      │
└───────────────┴────────────────────────────────────────────────────────┘
```

---

## 🎨 3. Design System & Identidade Visual (shadcn/ui Oficial)

A IA externa que criar as telas deve seguir com precisão militar os tokens:

| Token | HEX | Tailwind | Aplicação |
| :--- | :--- | :--- | :--- |
| **Fundo Geral** | `#0B0D14` | `bg-[#0B0D14]` | Fundo principal da extensão e canvas |
| **Superfície / Header** | `#111827` | `bg-[#111827]` | Barras de navegação, cabeçalho e docks |
| **Cards / Balões** | `#1F2937` | `bg-[#1F2937]` | Cards de notas, bolhas do Jarvis, diálogos |
| **Primária (Ações)** | `#A855F7` | `bg-[#A855F7]` | Botões de ação, tabs ativas, links destacados |
| **Secundária / Ícones** | `#C084FC` | `text-[#C084FC]` | Ícones ativos, realces de sintaxe e badges |
| **Texto Principal** | `#F9FAFB` | `text-[#F9FAFB]` | Títulos, parágrafos e conteúdo de notas |
| **Texto Secundário** | `#94A3B8` | `text-[#94A3B8]` | Metadados, datas, timestamps e placeholders |
| **Bordas** | `#374151` | `border-[#374151]` | Linhas divisórias sutis |
| **Gravação de Áudio** | `#EF4444` | `bg-[#EF4444]` | Indicador de microfone pulsante (`animate-ping`) |
| **Conexão MCP Online** | `#22C55E` | `bg-[#22C55E]` | Badge de conectividade saudável |

---

## 🖥 4. Especificação de Cada Módulo da Viewer no Plugin

### MÓDULO 1: 💬 ASSISTENTE JARVIS & SMART CAPTURE (O Novo Coração)
Este é o módulo que atua diretamente sobre o que você está navegando:
1. **Chat Conversacional:** Interface fluida de mensagens. O usuário conversa com o Jarvis com suporte completo a Markdown, blocos de código com cópia e correlação com o repositório via MCP.
2. **Ditado de Voz Push-to-Talk (ASR Local):**
   - Botão de microfone no compositor.
   - Painel dinâmico com waveform sonoro lilás, cronômetro (`00:15`) e botão de parar vermelho.
   - O áudio transcrito é preenchido na `Textarea` do compositor para conferência humana. Encerrar gravação **não** envia automaticamente e **não** cria notas.
3. **Smart Capture da Aba Web Ativa:**
   - Botão de mira (`Crosshair`) no compositor.
   - Abre modal/gaveta para escolher entre **Seleção**, **Contexto Hierárquico** ou **Página Inteira**.
   - Detecta elementos recolhidos ("Ver mais comentários") e exibe card com switch: *"Autorizar a extensão a expandir 14 comentários recolhidos antes de extrair?"*.
   - Prévia rica em abas (`Resumo`, `Texto Limpo`, `HTML Sanitizado`, `Links`, `Mídias`).
   - Botão **"Enviar como Contexto ao Jarvis"**.
4. **Proposta de Memória no Cérebro (ADR-069):**
   - Quando o usuário pede para salvar uma síntese, o Jarvis emite um card estruturado com caminho relativo (`notes/artigos/...`), tags e frontmatter.
   - Botão **"Aprovar e Salvar no Cérebro"** para gravação deliberada.

---

### MÓDULO 2: 📝 NOTAS & EDITOR DE MARKDOWN DO CÉREBRO (FrankMD Style — `/notes`)
O ambiente de autoria de conhecimento do My-Memory:
1. **Lista de Notas do Cérebro:**
   - Campo de pesquisa rápida com busca textual e filtro por tags (`#architecture`, `#database`, etc.).
   - Cards de notas listando título, resumo L0, data de modificação e contagem de wikilinks.
   - Botão de destaque: **"+ Nova Nota"**.
2. **Editor de Markdown Integrado:**
   - **No Side Panel:** Alternância rápida entre abas `[Editor]` e `[Visualização ao Vivo]`.
   - **No Modo Tela Cheia:** Modo split-screen lado a lado em tempo real.
   - Barra de atalhos rápidos: Negrito, itálico, títulos, listas, callouts (`> [!NOTE]`, `[!WARNING]`) e inserção facilitada de **Wikilinks** (`[[...]]`).
   - Bloco colapsável para **Frontmatter YAML** (`title`, `category`, `tags`, `summary`).
   - Botão com atalho `Ctrl+S`: **"Salvar no Cérebro"** (persiste no disco e indexa no PostgreSQL via MCP).

---

### MÓDULO 3: 🕸️ GRAFO DE CONHECIMENTO DO CÉREBRO (`/graph`)
O mapa visual das conexões da sua mente e do repositório:
1. **Canvas Interativo de Grafo (2D Force-Directed):**
   - Renderização limpa e fluida em HTML5 Canvas.
   - **Nós:** Círculos dimensionados pelo grau de centralidade/PageRank (conceitos centrais e hubs aparecem maiores). Cores por categoria (notas, recursos, specs).
   - **Arestas:** Conexões reais geradas por wikilinks `[[...]]`.
   - Controles de zoom, pan, busca de nós e botão de centralizar.
2. **Triptych Node Inspector (Inspetor Lateral de Conexões):**
   - Ao clicar em qualquer nó do grafo, uma gaveta lateral exibe:
     - Título e metadados da nota.
     - **Backlinks:** Todas as notas que referenciam este documento.
     - **Forward Links:** Todos os documentos apontados por este nó.
     - Botão de ação: **"Abrir Nota no Editor"** (transiciona instantaneamente para o editor).

---

### MÓDULO 4: 📊 DASHBOARD OVERVIEW (`/`)
A central de controle do conhecimento:
- **Card de Saúde do Cérebro (Health Score):** Indicador radial de integridade (ex.: `98/100`).
- **Métricas Chave:** Total de documentos indexados, total de arestas/wikilinks, nós isolados e taxa de cobertura.
- **Seletor de Repositório / Cérebro:** Alternador entre o Cérebro Global (`repo_central`) e vaults locais de projetos.
- **Atividades Recentes:** Linha do tempo das últimas notas criadas ou atualizadas.

---

### MÓDULO 5: 💻 CODE GRAPH (`/code`)
Navegação na arquitetura de código-fonte:
- Visualização de arquivos de código (`.go`, `.ts`, `.py`).
- Símbolos extraídos por AST (funções, interfaces, structs).
- Arestas estruturais de chamada (`calls`), importações (`imports`) e herança (`inherits`).

---

### MÓDULO 6: ⚖️ DRIFT SEMÂNTICO (`/drift`)
Governança para garantir que a documentação não fique desatualizada:
- Comparador Git vs. Grafo de Memória.
- Alerta de arquivos de código alterados recentemente que não possuem notas correspondentes no Cérebro (*documentação órfã*).
- Sugestão de notas que precisam de atualização (*Staleness detection*).

---

### MÓDULO 7: ⚙️ CONFIGURAÇÕES & SINCRONIZAÇÃO
- **Aparência:** Dark Grafite, Claro ou Sistema.
- **Sincronização com GitHub (Padrão Obsidian Git):** Configuração de PAT e sincronização com o repositório privado do Cérebro.
- **Proteção por PIN:** Autenticação mestre para proteger tokens e parâmetros sensíveis.
- **Status do Servidor MCP:** Indicador em tempo real de portas, latência e ferramentas ativas.

---

## 📋 Prompt Copiável para a Outra IA Criar Todas as Telas

> **Instruções:** Copie o texto abaixo e forneça à IA encarregada do design e código frontend:

```markdown
Você é um Arquiteto de Frontend Sênior especialista em React, TypeScript, Tailwind CSS e nos componentes oficiais do shadcn/ui (https://ui.shadcn.com/).

Sua missão é desenvolver a interface COMPLETA da extensão do Google Chrome chamada "My-Memory | Jarvis", que é a conversão integral da aplicação Viewer do repositório em um assistente de navegador, operando no Chrome Side Panel (largura 380px) com capacidade de expansão para Aba Cheia (100vw).

### 🎨 Diretrizes Visuais Estritas (Paleta Dark Grafite com Lavanda/Lilás):
- Fundo Principal: `#0B0D14` (bg-[#0B0D14])
- Cabeçalhos e Superfícies: `#111827` (bg-[#111827])
- Cards e Balões: `#1F2937` (bg-[#1F2937])
- Destaque Primário: `#A855F7` (Lavanda/Lilás)
- Secundária e Ícones Ativos: `#C084FC`
- Texto Principal: `#F9FAFB`
- Textos Auxiliares e Muted: `#94A3B8`
- Bordas Sutis: `#374151`
- Microfone / Gravação Ativa: `#EF4444` (pulsante)
- Conexão MCP Saudável: `#22C55E`
- Tipografia: Inter / system-ui. Ícones: Lucide React (`lucide-react`).

### 📦 Componentes shadcn/ui Obrigatórios:
Utilize: Button, Card, CardHeader, CardTitle, CardContent, CardFooter, Badge, ScrollArea, Textarea, Input, Tabs, TabsList, TabsTrigger, TabsContent, Dialog, Switch, Tooltip, Separator, DropdownMenu, Sheet.

### 🧭 Estrutura da Interface a Implementar:
1. **Layout Shell da Extensão:**
   - Cabeçalho superior com logo "My-Memory | Jarvis", badge "🟢 MCP Online", botão de expandir para aba cheia (`Maximize2`) e menu de configurações.
   - Barra de Navegação (Tabs no topo ou Dock compacto) com 6 seções:
     - 💬 **Jarvis** (Chat, Voz & Smart Capture)
     - 📝 **Notas** (Editor de Markdown do Cérebro)
     - 🕸️ **Grafo** (Visualizador de Conhecimento)
     - 📊 **Overview** (Métricas de Saúde)
     - 💻 **Código** (Code Graph)
     - ⚖️ **Drift** (Desvio Código-Memória)

2. **Seção Jarvis (Copiloto de Navegação):**
   - Chat com histórico em markdown formatado e compositor fixo com botões de microfone, captura e envio.
   - Painel de voz ativo (waveform lilás, timer, botão vermelho de parar) e conferência do texto transcrito no compositor antes de enviar.
   - Smart Capture com 3 modos (Seleção, Contexto, Página Inteira) e switch para autorizar expansão de comentários recolhidos na página web.
   - Prévia da captura em abas (Resumo, Texto, HTML sanitizado, Links, Mídias) e envio como contexto transitório.
   - Card de proposta de nota na conversa com botão "Aprovar e Salvar no Cérebro".

3. **Seção Notas & Editor de Markdown (FrankMD Style):**
   - Lista de notas do Cérebro com barra de pesquisa rápida e tags.
   - Botão "+ Nova Nota".
   - Editor de Markdown com toolbar rápida, suporte a wikilinks `[[...]]`, frontmatter YAML e alternância entre modo edição e pré-visualização ao vivo.

4. **Seção Grafo de Conhecimento:**
   - Canvas 2D interativo com nós proporcionais à centralidade/PageRank, arestas de wikilinks e controles de zoom.
   - Gaveta lateral de inspeção ao clicar em um nó (backlinks, forward links e atalho "Abrir no Editor").

5. **Seção Overview, Código e Drift:**
   - Dashboard com Health Score e métricas do cofre.
   - Telas de árvore de código e análise de drift semântico.

### 🧠 Regras Inegociáveis:
- Capturar uma página web NÃO cria nota automaticamente no cofre; é apenas contexto temporário de conversa para o Jarvis.
- Salvar nota no Cérebro exige aprovação deliberada ou criação direta no editor.
- O Jarvis só responde por texto; sem voz sintetizada.
- A interface deve ser responsiva: fluida e compacta no Side Panel (380px) e expansiva no modo Full Tab.

Gere os componentes em React/TSX com código modular, moderno e estado interativo funcional (useState) permitindo navegar livremente entre todos os módulos da extensão.
```
