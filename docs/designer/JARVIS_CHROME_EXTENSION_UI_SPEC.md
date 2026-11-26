# My-Memory | Jarvis — Especificação de Telas e Design da Extensão Chrome

> **Guia Completo para Implementação de Interface com shadcn/ui**  
> **Versão:** 2.0 — 25 de novembro de 2026  
> **Objetivo:** Documento autocontido para direcionar uma IA externa na criação das telas da extensão do Google Chrome (Side Panel & Full Tab Assistant).

---

## 1. Visão Geral do Projeto

O **My-Memory** evolui sua interface web (anteriormente apenas a SPA da `viewer/`) para uma **Extensão Completa do Google Chrome**, operando primordialmente no **Chrome Side Panel** (painel lateral acoplado ao navegador) com expansão para **Aba Dedicada** (modo imersivo).

No centro desta extensão está o **Jarvis**, um assistente de inteligência artificial proativo para desenvolvedores e pesquisadores. O Jarvis acompanha a navegação web, compreende o conteúdo da aba ativa através de **Smart Capture** (captura semântica inteligente), aceita ditado por voz com transcrição neural local e se conecta bilateralmente ao cofre de notas e grafo de conhecimento do **Cérebro** (Obsidian / PostgreSQL) via servidor MCP local.

---

## 2. Princípios de Arquitetura e Regras de Negócio Inegociáveis

A IA externa encarregada de desenhar e programar as telas **DEVE** respeitar rigorosamente as seguintes premissas:

1. **Captura NÃO É Memória:**  
   Quando o usuário captura uma página ou post, esse material é inserido **apenas como contexto temporário de conversa** no chat do Jarvis. **NENHUMA** nota é criada automaticamente no Obsidian/Cérebro. Salvar uma síntese no Cérebro exige uma ação voluntária e confirmação explícita do usuário em um card de proposta.
2. **Entrada de Voz com Revisão Prévia (Push-to-Talk):**  
   - Clique no microfone inicia a gravação; novo clique encerra.  
   - O áudio é transcrito localmente via motor ASR e inserido diretamente na caixa de texto (`Textarea`) do compositor.  
   - O usuário confere e pode editar o texto. Encerrar a gravação **NUNCA** envia a mensagem e **NUNCA** cria uma nota. O envio só ocorre quando o usuário clica em **Enviar**.
3. **Saída Exclusivamente Textual:**  
   O Jarvis responde exclusivamente por texto formatado em Markdown com tipografia limpa, código com syntax highlight e listas estruturadas. **Não há síntese de voz (TTS)** invasiva.
4. **Smart Capture Semântica com Consentimento:**  
   - Três modos de captura: **Seleção**, **Contexto Hierárquico** e **Página Inteira**.  
   - Não se trata de tirar um screenshot; a extensão extrai o DOM limpo, links, metadados e mídias.  
   - Comentários e respostas recolhidos na página (ex.: "Ver mais 15 respostas") só são expandidos no DOM se o usuário autorizar explicitamente através de confirmação na interface.
5. **Biblioteca de Componentes Oficial:**  
   Utilizar exclusivamente componentes do **shadcn/ui** sobre **Tailwind CSS**, com ícones da biblioteca **Lucide React**.

---

## 3. Design System & Identidade Visual

### 3.1. Dimensões do Viewport
- **Formato Principal (Side Panel):** Largura estreita de **360px a 420px**, altura **100vh**. A interface deve ser ultra-otimizada para leitura vertical, sem elementos que quebrem para os lados ou causem rolagem horizontal.
- **Formato Imersivo (Full Tab):** Ao clicar em "Expandir", a interface se abre em tela cheia para tarefas densas de navegação no Grafo 3D e Editor de Notas.

### 3.2. Paleta Oficial de Cores (Dark Grafite com Acentos Lilás/Lavanda)

| Token Semântico | Cor HEX | Variável Tailwind Sugerida | Uso na Interface |
| :--- | :--- | :--- | :--- |
| **Background** | `#0B0D14` | `bg-[#0B0D14]` | Fundo principal da extensão e do chat |
| **Surface** | `#111827` | `bg-[#111827]` | Cabeçalho fixo, barra superior e barras de navegação |
| **Card / Container** | `#1F2937` | `bg-[#1F2937]` | Bolhas de resposta do Jarvis, cards de prévia e diálogos |
| **Primary** | `#A855F7` | `bg-[#A855F7]` / `text-[#A855F7]` | Botões de ação principal, botões de envio e badges ativos |
| **Secondary** | `#C084FC` | `text-[#C084FC]` / `bg-[#C084FC]` | Ícones de destaque, botões secundários e realces |
| **Accent Light** | `#EDE9FE` | `bg-[#EDE9FE]/10` | Bordas ativas com glow sutil e seleções |
| **Text Main** | `#F9FAFB` | `text-[#F9FAFB]` | Títulos, mensagens e inputs principais |
| **Text Muted** | `#94A3B8` | `text-[#94A3B8]` | Timestamps, textos auxiliares, contadores e placeholders |
| **Border** | `#374151` | `border-[#374151]` | Linhas divisórias sutis e contornos de cards |
| **Success** | `#22C55E` | `bg-[#22C55E]` / `text-[#22C55E]` | Badge de conexão MCP ativa e status de sucesso |
| **Warning** | `#F59E0B` | `bg-[#F59E0B]` / `text-[#F59E0B]` | Alertas de autorização para expansão de comentários |
| **Destructive / Mic** | `#EF4444` | `bg-[#EF4444]` / `text-[#EF4444]` | Indicador de gravação de áudio pulsante e ações de descarte |

### 3.3. Tipografia e Formas
- **Família Tipográfica:** `Inter`, `Roboto`, `system-ui`, `sans-serif`.
- **Tamanhos:**
  - Títulos do cabeçalho: `15px` a `17px`, peso `600` (semibold).
  - Texto de mensagens do chat: `13px` a `14px`, entrelinha confortável (`leading-relaxed`).
  - Metadados, tags e legendas: `11px` a `12px`.
- **Bordas Arredondadas (Radius):** Cards com `rounded-xl` (12px), botões e inputs com `rounded-lg` (8px), badges com `rounded-full`.

---

## 4. Relação dos Componentes shadcn/ui Utilizados

A implementação deve fazer uso extensivo dos seguintes blocos oficiais do shadcn/ui:
- `Button` (variantes: default, secondary, outline, ghost, destructive)
- `Card`, `CardHeader`, `CardTitle`, `CardDescription`, `CardContent`, `CardFooter`
- `Badge` (para status do MCP, tags semânticas e modos de captura)
- `ScrollArea` (rolagem suave no histórico do chat e nas prévias de conteúdo)
- `Textarea` (compositor de texto auto-expansível com atalho Enter / Shift+Enter)
- `Tabs`, `TabsList`, `TabsTrigger`, `TabsContent` (para separar Resumo, Texto, HTML, Links e Mídias)
- `Dialog` e `AlertDialog` (para confirmação de expansão de DOM e descarte de transcrição)
- `Switch` (para alternar permissões e consentimento de expansão de comentários)
- `Tooltip`, `TooltipContent`, `TooltipProvider`, `TooltipTrigger` (para explicar ícones da barra compacta)
- `Separator` (linhas divisórias refinadas)
- `DropdownMenu` (para ações rápidas de sessão e alternância de modos)

---

## 5. Especificação Detalhada das 7 Telas a Desenvolver

### 🖥 Tela A — Chat Principal & Hub de Assistência Jarvis
**Objetivo:** É a tela padrão exibida ao abrir o painel lateral do Chrome. Proporciona interação conversacional direta e acolhedora.

**Elementos Obrigatórios:**
1. **Cabeçalho Superior Fixo (`h-14 bg-[#111827] border-b border-[#374151]`):**
   - Lado esquerdo: Logo minimalista em lavanda com o texto **"My-Memory | Jarvis"**.
   - Centro/Direita: `Badge` com bolinha verde pulsante (`bg-[#22C55E]`) exibindo **"MCP Online"**.
   - Lado direito: Botões de ação em ícones Lucide:
     - Ícone `Maximize2` (Abrir modo imersivo em nova aba).
     - Ícone `Settings` (Acessar Tela G).
2. **Área de Conversa Central (`ScrollArea` com preenchimento responsivo):**
   - **Estado Inicial / Vazio (quando não há histórico na aba atual):**
     - Saudação amigável: *"Olá! Sou o Jarvis. Estou sincronizado com sua página ativa e seu Cérebro de conhecimento."*
     - Cards de Sugestões Rápidas de Ação (clicáveis com hover lavanda):
       - ⚡ *"Resumir esta publicação"*
       - 💬 *"Analisar o debate nos comentários"*
       - 🧠 *"O que meu Cérebro já sabe sobre este assunto?"*
   - **Histórico de Mensagens:**
     - **Mensagem do Usuário:** Alinhada à direita, fundo lilás sutil (`bg-[#A855F7]/15 border border-[#A855F7]/30 text-white rounded-2xl rounded-tr-sm p-3 max-w-[85%]`).
     - **Mensagem do Jarvis:** Alinhada à esquerda, fundo card escuro (`bg-[#1F2937] border border-[#374151] rounded-2xl rounded-tl-sm p-3.5 max-w-[95%]`). Renderiza Markdown com parágrafos bem espaçados, listas com bullets lavanda, blocos de código com botão de cópia e timestamp sutil (`14:22`).
3. **Rodapé de Composição Fixo (`bg-[#111827] border-t border-[#374151] p-3`):**
   - Caixa `Textarea` escura auto-ajustável (`placeholder="Converse com Jarvis ou dite um comando..."`).
   - Barra de Ferramentas Integrada abaixo do texto:
     - Botão `Button` variante ghost com ícone `Crosshair` ou `Scan` (Dispara o Smart Capture — Tela D).
     - Botão `Button` circular com ícone `Mic` (Dispara a gravação de voz — Tela B).
     - Botão `Button` com cor primária `#A855F7` e ícone `Send` (Envia o texto para o Jarvis).

---

### 🎙 Tela B — Gravação de Áudio Ativa (Push-to-Talk)
**Objetivo:** Exibida no momento em que o usuário clica no microfone para ditar um pensamento ou comando.

**Elementos Obrigatórios:**
1. **Área do Rodapé Substituída por Barra Dinâmica de Gravação:**
   - O compositor se recolhe ou é sobreposto por um container elegante de gravação (`bg-[#1F2937] border-2 border-[#EF4444]/60 rounded-xl p-4 shadow-lg shadow-[#EF4444]/10`).
2. **Indicador de Status & Cronômetro:**
   - Ponto vermelho pulsante (`animate-ping bg-[#EF4444] w-3 h-3 rounded-full`).
   - Texto em destaque: **"Gravando sua voz..."** com cronômetro em tempo real (`00:14`).
3. **Visualizador de Ondas Sonoras (Waveform):**
   - Animação gráfica simulando barras verticais de espectro sonoro que oscilam em tempo real nas cores lilás e branco.
4. **Controles Centrais de Operação:**
   - Botão Central de Destaque: Botão circular vermelho com ícone `Square` (Encerrar gravação).
   - Botão Lateral Secundário: Ícone `X` em cinza claro com tooltip "Cancelar e descartar".
5. **Badge de Privacidade:**
   - Legenda discreta no rodapé: `🔒 Transcrição Neural 100% Local (WebGPU — Zero envio de áudio para a nuvem)`.

---

### ✍️ Tela C — Transcrição para Revisão no Compositor
**Objetivo:** Exibida assim que a gravação é encerrada e o motor ASR transcreve o áudio para texto.

**Elementos Obrigatórios:**
1. **Compositor Preenchido com o Texto Gerado:**
   - O texto resultante da fala é inserido na `Textarea`. O usuário pode clicar, alterar palavras, corrigir termos técnicos e pontuação.
2. **Barra de Ações de Revisão Logo Acima do Compositor:**
   - `Badge` em lavanda: *"Transcrição Concluída (34 palavras)"*.
   - Ações rápidas em botões compactos:
     - Botão `RotateCcw` ("Gravar novamente"): descarta e reinicia o microfone.
     - Botão `Trash2` ("Descartar"): limpa o campo com confirmação.
3. **Botão de Confirmação Final:**
   - Botão destacado em cor primária `#A855F7`: **"Enviar ao Jarvis"** com ícone `Send`.
   - **Nota de Segurança Visual:** Pequeno aviso em cinza: *"Sua mensagem só será processada após clicar em Enviar."*

---

### 🎯 Tela D — Modal / Seletor de Smart Capture
**Objetivo:** Disparado ao clicar no ícone de captura na barra do compositor. Permite ao usuário escolher o escopo semântico da captura na aba web ativa.

**Elementos Obrigatórios:**
1. **Cabeçalho do Modal:**
   - Título: **"Smart Capture Semântica"** com ícone de mira.
   - Identificação da aba ativa: Favicon da página + Título da publicação + Domínio (ex.: `linkedin.com/feed/update/...`).
2. **Seletor Segmentado de Modo de Captura (3 Opções em Cards Selecionáveis):**
   - **Opção 1 — Seleção:** *"Captura o trecho que você destacou com o mouse na página, preservando estrutura e links."*
   - **Opção 2 — Contexto (Recomendado):** *"Captura o post completo, incluindo autor, dados, métricas e comentários visíveis relacionados."*
   - **Opção 3 — Página Inteira:** *"Extrai o artigo principal e o corpo do documento, limpando menus de navegação e anúncios."*
3. **Resumo dos Elementos Detectados no DOM:**
   - Lista de badges informativos:
     - `📝 1 Artigo Principal`
     - `🔗 8 Links Internos`
     - `🖼 2 Imagens/Mídias`
     - `💬 4 Comentários Visíveis`
4. **Card de Consentimento para Conteúdo Recolhido (Aviso Inteligente):**
   - Card com borda amarela/lavanda (`bg-[#F59E0B]/10 border border-[#F59E0B]/30 p-3 rounded-lg`):
     - Ícone `AlertCircle` em amarelo.
     - Texto: *"Identificamos 14 respostas e comentários recolhidos nesta discussão. Deseja que a extensão os expanda automaticamente antes de extrair?"*
     - Componente `Switch` interativo: `[ ] Autorizar expansão na página`.
5. **Botões de Ação:**
   - Botão "Cancelar".
   - Botão Primário: **"Extrair e Pré-visualizar"** (leva à Tela E).

---

### 📋 Tela E — Revisão da Captura Semântica (Pré-visualização)
**Objetivo:** Apresenta ao usuário exatamente o que foi extraído da página web antes de despachar o material ao Jarvis.

**Elementos Obrigatórios:**
1. **Metadados de Origem:**
   - Card superior com título da matéria/post, autor, URL e data/hora da extração.
2. **Navegação em Abas (`Tabs` do shadcn/ui):**
   - **Aba Resumo:** Visão sintética dos blocos de texto extraídos com contagem de palavras e caracteres.
   - **Aba Texto:** Leitura contínua e limpa de todo o texto normalizado.
   - **Aba HTML Sanitizado:** Visualização do código HTML estruturado com tags semânticas (`<article>`, `<p>`, `<blockquote>`), comprovando a remoção de scripts.
   - **Aba Links (8):** Lista de todos os links encontrados na publicação, permitindo desmarcar links indesejados via checkbox.
   - **Aba Mídias (2):** Miniaturas das imagens e infográficos capturados da página com seu respectivo texto alternativo (alt text).
3. **Controle de Podagem:**
   - Botão sutil em cada seção: `Excluir este bloco da captura`.
4. **Ações de Despacho no Rodapé:**
   - Lembrete explícito: *"🔒 O conteúdo abaixo será enviado unicamente como contexto transitório para o Jarvis. Nada será gravado no Cérebro."*
   - Botão Secundário: "Voltar e reconfigurar".
   - Botão Primário: **"Enviar como Contexto ao Jarvis"** (leva à Tela F).

---

### 💬 Tela F — Chat com Contexto Capturado & Proposta de Memória
**Objetivo:** Demonstra a conversa ativa com o Jarvis após o envio do contexto de página, destacando a capacidade de propor notas para o Cérebro.

**Elementos Obrigatórios:**
1. **Pill/Card de Contexto Anexado no Topo da Conversa:**
   - Card compacto colapsável: `📎 Contexto Ativo: Artigo de Martin Fowler no LinkedIn (4.2k palavras, 14 comentários) [Ver detalhes]`.
2. **Resposta Rápida e Analítica do Jarvis:**
   - O Jarvis sintetiza o núcleo do artigo capturado, aponta pontos de concordância e divergência nos comentários e responde perguntas do usuário.
3. **Card Especial de "Proposta de Memória no Cérebro" (ADR-069):**
   - Quando o usuário pede *"Jarvis, resuma isso e guarde no meu Cérebro"*, o Jarvis exibe um **Card Estruturado de Proposta**:
     - Título proposto: `notes/artigos/2026-11-25-arquitetura-martin-fowler.md` (caminho estritamente relativo).
     - Frontmatter YAML com taxonomia: `category: resource`, `tags: [software-architecture, patterns]`, `summary: "Síntese dos princípios de microsserviços discutidos por Fowler"`.
     - Prévia da nota em Markdown Obsidian.
     - **Botão de Ação Crítica com Ícone `Save`:** **"Aprovar e Salvar no Cérebro"** (com confirmação em modal antes de gravar).

---

### ⚙️ Tela G — Preferências & Hub de Conexões da Extensão
**Objetivo:** Configuração técnica e operacional da extensão e do assistente Jarvis.

**Elementos Obrigatórios:**
1. **Tema e Aparência:**
   - Seletor de Tema: `Escuro Canônico (#0B0D14)` / `Claro` / `Seguir Sistema`.
2. **Motor de Transcrição Neural Local (ASR / STT):**
   - `Switch`: Ativar transcrição de voz local via WebGPU.
   - Status da GPU: `🟢 WebGPU Acelerada Ativa (NVIDIA RTX / Apple Silicon)`.
   - Modelo carregado: `Nemotron 3.5 ASR Streaming 0.6B (620 MB em cache local)`.
   - Botões: `Testar Microfone` e `Liberar Espaço do Modelo`.
3. **Conexão com o Servidor MCP Local:**
   - Campo com a URL do servidor MCP: `http://localhost:8080/sse`.
   - Status de Conectividade: Badge verde `🟢 Conectado (26 ferramentas ativas - Latência: 8ms)`.
   - Botão `Reconectar`.
4. **Permissões do Navegador:**
   - Indicador de permissões: Leitura de abas ativas (`Concedida`), Acesso ao microfone (`Concedido`), Armazenamento local (`Ativo`).
5. **Modo Imersivo:**
   - Botão com ícone `ExternalLink`: **"Abrir Visualizador de Grafo e Editor de Notas em Nova Aba"** (carrega a viewer completa em tela cheia).

---

## 6. Prompt Mestre Copiável para a Outra IA

> **Instruções para o Usuário:** Copie o bloco delimitado abaixo e envie para a outra ferramenta de IA (Claude, ChatGPT, Cursor, Windsurf, etc.). Ele contém todas as diretrizes necessárias para a geração dos componentes React/TSX.

```markdown
Você é um Engenheiro Frontend Especialista em React, Tailwind CSS e no ecossistema de componentes shadcn/ui (https://ui.shadcn.com/).

Sua missão é desenvolver o conjunto completo de 7 telas para a extensão do Google Chrome chamada "My-Memory | Jarvis", que opera primordialmente no Chrome Side Panel (largura adaptável entre 360px e 420px, altura 100vh) com suporte a modo imersivo em tela cheia.

### 🎨 Diretrizes Visuais Estritas (Paleta Dark Grafite com Lavanda/Lilás):
- Fundo principal: `#0B0D14` (bg-[#0B0D14])
- Cabeçalhos e barras de superfície: `#111827` (bg-[#111827])
- Cards, bolhas de resposta e contêineres: `#1F2937` (bg-[#1F2937])
- Destaque primário (botões, badges ativos): `#A855F7` (bg-[#A855F7] / text-[#A855F7])
- Acentos secundários e ícones: `#C084FC`
- Texto principal: `#F9FAFB`
- Textos auxiliares e timestamps: `#94A3B8`
- Bordas sutis: `#374151`
- Indicador de gravação de voz / erro: `#EF4444` (com animate-ping)
- Status conectado / sucesso: `#22C55E`
- Tipografia: Inter / sans-serif, tamanhos entre 11px (legendas) e 16px (títulos).
- Biblioteca de Ícones: Lucide React (`lucide-react`).

### 📦 Componentes shadcn/ui Obrigatórios:
Utilize os componentes oficiais: Button, Card, CardHeader, CardTitle, CardContent, CardFooter, Badge, ScrollArea, Textarea, Tabs, TabsList, TabsTrigger, TabsContent, Dialog, Switch, Tooltip, Separator, DropdownMenu.
NÃO edite internamente a pasta ui/ nem crie classes fora do padrão Tailwind.

### 🧠 Regras de Negócio Fundamentais:
1. Capturar uma página web NÃO significa criar nota na memória. O material capturado é apenas contexto volátil de conversa para o Jarvis.
2. Gravar voz (push-to-talk) preenche a Textarea do compositor; o usuário DEVE revisar o texto antes de enviar. Encerrar gravação NÃO envia a mensagem e NÃO cria nota.
3. O Jarvis responde estritamente por texto Markdown estruturado; NÃO use áudio ou voz sintetizada.
4. Salvar uma síntese no Cérebro (Obsidian) exige um card de proposta explícito com botão "Aprovar e Salvar".

### 🖥 As 7 Telas que você deve construir em código TSX limpo e modular:
1. **Tela A — Chat Principal:** Cabeçalho com logo, badge "MCP Online" verde, histórico de mensagens (usuário à direita, Jarvis à esquerda com markdown), compositor fixo com botões de Smart Capture, Microfone e Enviar.
2. **Tela B — Gravação de Áudio Ativa:** Painel dinâmico com indicador pulsante vermelho, timer 00:14, visualizador animado de ondas sonoras (waveform), botão Stop vermelho e badge de privacidade (WebGPU Local).
3. **Tela C — Transcrição para Revisão:** Compositor com texto transcrito, botões para Editar, Regravar, Descartar e Enviar ao Jarvis.
4. **Tela D — Modal / Seletor de Smart Capture:** Seletor em 3 cards (Seleção, Contexto, Página Inteira), resumo dos elementos detectados (HTML, links, mídias) e alerta com switch para autorizar expansão de comentários recolhidos.
5. **Tela E — Revisão da Captura Semântica:** Abas para Resumo, Texto, HTML Sanitizado, Links (com checkboxes) e Mídias, com botão "Enviar como Contexto ao Jarvis".
6. **Tela F — Chat com Contexto Capturado:** Card de contexto anexado no topo, resposta inteligente do Jarvis e card de Proposta de Memória no Cérebro com botão "Aprovar e Salvar".
7. **Tela G — Preferências & Hub de Conexões:** Configurações de tema, status da GPU/ASR local, conexão MCP local e botão para abrir modo tela cheia.

Gere os componentes React funcionais, com estado mockado interativo (useState) demonstrando a transição fluida entre esses 7 estados/telas.
```

---

## 7. Rastreabilidade com as Decisões de Arquitetura (ADRs)

- **ADR-070:** Conversão da Viewer em Extensão Chrome e Assistente Completo Jarvis com Smart Capture.
- **ADR-069:** Imutabilidade de Markdown pelo MCP, Resolução de Caminhos Relativos e Cérebro no GitHub.
- **ADR-068:** Descontinuação de HTML no Go e Centralização da Visualização de Grafo na SPA React.
- **ADR-059 & ADR-060:** Arquitetura SPA React/Vite com TanStack Router e componentes shadcn/ui.
- **ADR-006 & ADR-021:** Protocolo MCP HTTP/SSE com streaming de contexto para agentes de IA.
