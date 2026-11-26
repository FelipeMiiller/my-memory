# My-Memory | Jarvis — Telas e Módulos do Assistente Completo (Guia para IA)

> **Documento de especificação para criação das interfaces da Extensão do Google Chrome.**  
> Este guia detalha **todas as telas** do assistente completo **Jarvis** (conversão da Viewer do My-Memory em extensão do Chrome), unificando **Chat com IA, Smart Capture, Editor de Markdown (FrankMD) e Visualizador de Grafo do Cérebro**, utilizando **shadcn/ui** e **Tailwind CSS**.

---

## 🧭 Visão Geral da Arquitetura: O Assistente Completo

A extensão do Chrome não é apenas um chat isolado: ela é a **Viewer do My-Memory convertida em um assistente onipresente no navegador**. 

A interface opera com uma **Barra de Navegação Principal (Tabs ou Dock)** permitindo alternar instantaneamente entre os 4 pilares do Cérebro:

```
┌───────────────────────────────────────────────────────────────────────────────┐
│                        BARRA DE NAVEGAÇÃO PRINCIPAL                           │
├───────────────┬─────────────────┬──────────────────┬──────────────┬───────────┤
│  💬 Jarvis    │  📝 Notas &     │  🕸️ Grafo do     │  🔍 Busca    │  ⚙️ Config│
│  (Chat & Voz) │  Editor MD      │  Cérebro         │  Híbrida     │           │
└───────────────┴─────────────────┴──────────────────┴──────────────┴───────────┘
```

Além disso, há um botão no cabeçalho para **"Expandir para Aba Cheia"** (`Maximize2`), permitindo ao usuário abrir o Grafo ou o Editor de Markdown em 100vw numa aba dedicada do Chrome para máxima produtividade.

---

## 🎨 Identidade Visual Obrigatória (shadcn/ui + Dark Grafite/Lilás)

- **Fundo geral:** `#0B0D14` (`bg-[#0B0D14]`)
- **Superfícies / Cabeçalho / Dock:** `#111827` (`bg-[#111827]`)
- **Cards / Containers / Balões:** `#1F2937` (`bg-[#1F2937]`)
- **Primária / Destaques / Ações:** `#A855F7` (`bg-[#A855F7]` ou `text-[#A855F7]`)
- **Secundária / Ícones Ativos:** `#C084FC`
- **Texto principal:** `#F9FAFB`
- **Texto secundário / Muted:** `#94A3B8`
- **Bordas sutis:** `#374151`
- **Gravação ativa / Erro:** `#EF4444` (com `animate-ping`)
- **Status Conectado / Sucesso:** `#22C55E`
- **Largura do Painel:** Adaptável entre `360px` e `420px` no Side Panel, ou responsivo até `100%` no modo tela cheia.

---

## 📱 Mapeamento Completo das Telas e Módulos

---

### MÓDULO 1: O ASSISTENTE JARVIS (Chat, Voz & Smart Capture)

#### Tela 1: Chat Principal do Jarvis (Home)
- **Cabeçalho:**
  - Logo "My-Memory | Jarvis" + Badge `🟢 MCP Online`.
  - Botão de expandir para aba cheia (`Maximize2`) e botão de Configurações (`Settings`).
- **Navegação Rápida:** Abas superiores no topo do painel (`Tabs`: `Jarvis`, `Notas`, `Grafo`).
- **Histórico da Conversa:**
  - Respostas do Jarvis com renderização Markdown rica, blocos de código com destaque e botão de cópia.
  - Balões do usuário alinhados à direita com fundo lilás suave.
- **Rodapé / Compositor Fixo:**
  - `Textarea` escura auto-expansível.
  - Botão `Crosshair` para acionar a **Smart Capture** (Tela 3).
  - Botão `Mic` para iniciar o ditado de voz push-to-talk (Tela 2).
  - Botão `Send` em lilás `#A855F7`.

#### Tela 2: Gravação de Voz Ativa & Transcrição para Revisão
- **Estado 2A — Gravando:**
  - Rodapé dinâmico vermelho pulsante (`animate-ping`).
  - Timer em tempo real (`00:14`) e visualizador animado de ondas sonoras (waveform lilás/branco).
  - Botão circular de encerrar (`Square`) e botão de cancelar (`X`).
  - Aviso: `🔒 Transcrição Neural Local (WebGPU)`.
- **Estado 2B — Transcrição no Compositor:**
  - O áudio convertido em texto é inserido na `Textarea`.
  - Barra de ações: `Re-gravar`, `Descartar` e `Enviar ao Jarvis`.
  - *Regra:* Encerrar a gravação NÃO envia a mensagem e NÃO cria notas; o usuário revisa primeiro.

#### Tela 3: Seletor Smart Capture (Captura Semântica da Aba Web)
- Gaveta (*Sheet*) ou Modal suspenso sobre a página ativa:
- Favicon e título da aba web atual (LinkedIn, X, documentações, artigos).
- Seletor em 3 cards clicáveis:
  1. **Seleção:** Captura apenas o trecho destacado na tela.
  2. **Contexto (Padrão):** Captura o post completo com autor, dados e comentários visíveis.
  3. **Página Inteira:** Extrai o artigo limpo, descartando menus e anúncios.
- Card de consentimento para expansão: *"Identificamos 12 comentários recolhidos. Deseja expandir automaticamente no DOM?"* com `Switch` interativo.
- Botão "Capturar e Pré-visualizar" (leva à Tela 4).

#### Tela 4: Prévia da Captura Semântica
- Abas com `Tabs`:
  - `Resumo` (autor, palavras, data).
  - `Texto` (leitura contínua).
  - `HTML Sanitizado` (código sem scripts).
  - `Links` (lista com checkboxes para desmarcar indesejados).
  - `Mídias` (miniaturas de imagens encontradas).
- Botão "Enviar como Contexto ao Jarvis" (lembrete: *não cria nota automática*).

#### Tela 5: Chat com Contexto & Card de Proposta de Memória no Cérebro (ADR-069)
- Visualização do chat quando há uma página web anexada como contexto.
- Quando o usuário pede para salvar sínteses no Cérebro, o Jarvis exibe um **Card de Proposta**:
  - Caminho relativo proposto: `notes/artigos/2026-11-25-artigo-estudo.md`.
  - Frontmatter com tags e resumo L0.
  - Botão com ícone `Save`: **"Aprovar e Salvar no Cérebro"** (só grava no cofre com confirmação deliberada).

---

### MÓDULO 2: NOTAS & EDITOR DE MARKDOWN DO CÉREBRO (Filosofia FrankMD)

#### Tela 6: Gerenciador de Notas do Cérebro (Lista & Busca de Notas)
**O que é:** Painel onde o desenvolvedor consulta todas as notas salvas no seu Cérebro (Obsidian / PostgreSQL).
- **Barra de Ferramentas Superior:**
  - Campo de busca com filtro em tempo real (`Buscar notas por título, #tag ou conteúdo...`).
  - Botão Primário `#A855F7`: **"+ Nova Nota"** (abre o Editor — Tela 7).
  - Filtro por tags populares (ex.: `#architecture`, `#go`, `#ai`, `#react`).
- **Lista de Notas (`ScrollArea`):**
  - Cards de notas compactos com:
    - Título da nota com ícone de documento.
    - Caminho relativo (ex.: `notes/adr/001-sqlite.md`).
    - Resumo L0 (1-2 linhas de síntese).
    - Chips de tags (`#database`, `#storage`).
    - Data da última modificação (`Há 2 horas`).
    - Indicador de links: `🔗 4 wikilinks`.
  - Ao clicar numa nota, abre o editor na Tela 7.

#### Tela 7: Editor de Markdown com Live Preview (FrankMD Style)
**O que é:** O ambiente de escrita e edição de notas do Cérebro, adaptado tanto para o painel lateral quanto para modo expandido.
- **Cabeçalho do Editor:**
  - Botão de voltar para a lista de notas (`ArrowLeft`).
  - Campo editável para o título da nota e caminho relativo (`notes/minha-nova-nota.md`).
  - Botão de salvar no disco e no PostgreSQL: `Salvar Alterações` (com atalho `Ctrl+S`).
  - Alternador de visualização:
    - No Side Panel (380px): Alternância por abas `[Editor]` | `[Pré-visualização]` | `[Dividido]`.
    - No modo expandido (Aba cheia): Modo split-screen lado a lado em tempo real.
- **Barra de Formatação Rápida (Toolbar):**
  - Botões para negrito (`B`), itálico (`I`), títulos (`H1`, `H2`), listas (`-`), código (`</>`), callout (`> [!NOTE]`) e botão especial de **Wikilink** (`[[...]]`).
- **Seção de Frontmatter YAML:**
  - Bloco colapsável para gerenciar metadados:
    ```yaml
    ---
    title: "Minha Nota"
    category: memory
    tags: [arquitetura, mcp]
    summary: "Resumo em uma linha para indexação L0 rápida."
    ---
    ```
- **Área de Edição / Visualização:**
  - Suporte completo a **Wikilinks** (`[[ADR-001]]` ou `[[Notas/Artigo|alias]]`) que viram links navegáveis.
  - Renderização ao vivo de callouts do Obsidian (`[!NOTE]`, `[!WARNING]`, `[!TIP]`).
  - Destaque sintático para blocos de código.

---

### MÓDULO 3: O GRAFO DE CONHECIMENTO DO CÉREBRO (Obsidian Knowledge Graph)

#### Tela 8: Visualizador do Grafo de Conhecimento (Graph View)
**O que é:** O mapa visual das conexões da mente do usuário (nós de notas, conceitos, conexões por wikilinks e tags).
- **Controles Superiores do Grafo:**
  - Campo de busca de nós no grafo (`Buscar nó...`).
  - Filtros: `Todas as Notas`, `Apenas ADRs`, `Apenas Recursos`, `Agrupamento por Tags`.
  - Botão de centralizar/resetar câmera (`Crosshair`).
  - Botão de tela cheia (`Maximize2` — essencial para navegar no grafo em monitor amplo).
- **Canvas Interativo do Grafo:**
  - Renderização gráfica 2D/Canvas:
    - **Nós (Círculos):** Tamanho proporcional à centralidade/PageRank (nós maiores = "Hubs" / conceitos centrais do Cérebro).
    - **Cores dos Nós:** Lilás para notas normais, verde para recursos externos, azul para specs/ADRs, amarelo para tags.
    - **Arestas (Linhas):** Conexões reais geradas por wikilinks `[[...]]`. Linhas tracejadas para referências indiretas.
  - Interação fluida: Zoom com scroll do mouse, clique e arraste para movimentar o grafo.
- **Painel Inspetor Lateral (Triptych Node Inspector):**
  - Ao clicar em um nó do grafo, abre uma gaveta compacta mostrando:
    - Título do nó e tags associadas.
    - **Backlinks (Quem aponta para este nó):** Lista de notas conectadas.
    - **Forward Links (Para quem este nó aponta):** Wikilinks contidos nele.
    - Botão primário: **"Abrir Nota no Editor"** (leva diretamente para a Tela 7).

---

### MÓDULO 4: CONFIGURAÇÕES E ESTADO DO SISTEMA

#### Tela 9: Preferências, Conexão MCP & Cérebro no GitHub
- **Aparência:** Modo Escuro (`#0B0D14`), Claro ou Seguir Sistema.
- **Status do Cérebro (Obsidian Vault):**
  - Raiz do cofre: `/meu-cerebro` (caminhos estritamente relativos).
  - Status do Git: `Sincronizado com repositório privado no GitHub` (padrão Obsidian Git, ADR-069).
  - Botão: `Sincronizar Agora (Pull / Push)`.
- **Motor de Transcrição de Voz (ASR):**
  - Status WebGPU: `🟢 Aceleração Ativa`.
  - Modelo em Cache: `Nemotron 3.5 ASR (620 MB)`.
- **Servidor MCP Local:**
  - URL `http://localhost:8080/sse` com status `🟢 Conectado (26 ferramentas ativas)`.

---

## 📋 Prompt Copiável para Passar à Outra IA

> **Copie e cole o texto abaixo para a IA que irá implementar os componentes React/TSX:**

```markdown
Você é um Engenheiro Frontend Especialista em React, Tailwind CSS e no ecossistema de componentes shadcn/ui (https://ui.shadcn.com/).

Sua missão é desenvolver o conjunto completo de telas para a extensão do Google Chrome chamada "My-Memory | Jarvis". A extensão opera primordialmente no Chrome Side Panel (largura 380px, altura 100vh) com suporte a expansão para aba cheia (Full Tab) no navegador.

A interface unifica 4 pilares:
1. Assistente Jarvis (Chat com IA, ditado de voz push-to-talk com ASR local e Smart Capture de abas web).
2. Editor de Markdown do Cérebro (Filosofia FrankMD com criação de notas, live preview, YAML frontmatter e wikilinks [[...]]).
3. Grafo de Conhecimento do Cérebro (Visualização interativa de nós, arestas, hubs e inspetor de conexões).
4. Configurações da Extensão e Conexão MCP.

### 🎨 Diretrizes Visuais Estritas (Paleta Dark Grafite com Lavanda/Lilás):
- Fundo geral: `#0B0D14`
- Cabeçalhos e Superfícies: `#111827`
- Cards e Contêineres: `#1F2937`
- Primária (Destaques e Botões Principais): `#A855F7`
- Secundária e Ícones Ativos: `#C084FC`
- Texto Principal: `#F9FAFB`
- Textos Auxiliares e Muted: `#94A3B8`
- Bordas: `#374151`
- Gravação Ativa de Áudio: `#EF4444` (com animate-ping)
- Status Conectado: `#22C55E`
- Tipografia: Inter / sans-serif. Ícones: Lucide React (`lucide-react`).

### 📦 Componentes shadcn/ui Obrigatórios:
Utilize: Button, Card, CardHeader, CardTitle, CardContent, CardFooter, Badge, ScrollArea, Textarea, Input, Tabs, TabsList, TabsTrigger, TabsContent, Dialog, Switch, Tooltip, Separator, DropdownMenu, Sheet.

### 📱 As Telas a Desenvolver em Código TSX Modular:

1. **Barra de Navegação Global (Cabeçalho/Tabs):**
   - Alternador no topo para: [💬 Jarvis] | [📝 Notas] | [🕸️ Grafo] | [⚙️ Config].
   - Badge "🟢 MCP Online" e botão para expandir para tela cheia (`Maximize2`).

2. **Módulo Jarvis (Chat & Captura):**
   - **Tela do Chat:** Histórico com markdown estruturado e compositor fixo com botões de microfone, captura e envio.
   - **Tela de Voz:** Waveform animado de áudio, timer de gravação e conferência da transcrição no compositor antes de enviar.
   - **Tela Smart Capture:** Seletor de modo (Seleção, Contexto, Página Inteira) e alerta com switch para autorizar expansão de comentários recolhidos.
   - **Tela Prévia da Captura:** Abas com Resumo, Texto, HTML sanitizado, Links e Mídias com botão "Enviar como Contexto ao Jarvis".
   - **Tela Proposta de Memória:** Card na conversa para aprovar o salvamento de uma síntese no Cérebro (Obsidian).

3. **Módulo de Notas & Editor de Markdown (FrankMD Style):**
   - **Tela Lista de Notas:** Busca rápida de notas, filtros por tags, metadados (resumo L0, data, backlinks) e botão "+ Nova Nota".
   - **Tela Editor de Markdown:** Editor com toolbar de formatação rápida, bloco para frontmatter YAML, suporte a wikilinks `[[...]]`, alternância entre modo edição e pré-visualização ao vivo, e botão de salvar.

4. **Módulo do Grafo de Conhecimento:**
   - **Tela Visualizador de Grafo:** Canvas interativo com nós e arestas conectados por wikilinks, destaque de hubs/centralidade, busca de nós e gaveta de detalhes do nó (backlinks, tags e atalho "Abrir no Editor").

5. **Módulo de Configurações:**
   - Ajustes de tema, estado do motor de voz local (WebGPU) e status da conexão MCP.

### 🧠 Regras Inegociáveis:
- Capturar uma página web NÃO cria nota automaticamente no cofre; é apenas contexto temporário de conversa para o Jarvis.
- Salvar nota no Cérebro exige aprovação explícita no card de proposta ou criação direta no Editor de Markdown.
- O Jarvis só responde por texto; sem síntese de voz.
- Caminhos de notas devem ser estritamente relativos (ex.: `notes/artigos/...`).

Crie uma interface interativa (com estado mockado em React useState) demonstrando a transição fluida entre esses módulos e telas.
```
