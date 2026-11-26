# ADR-070: Conversão da Viewer em Extensão Chrome e Assistente Completo Jarvis com Smart Capture

- **Data**: 2026-11-25
- **Status**: Aceito
- **Decisores**: Equipe My-Memory
- **Tags**: chrome-extension, side-panel, viewer, jarvis, smart-capture, speech-to-text, asr, mcp, shadcn-ui, complete-assistant

## Contexto e Declaração do Problema

O My-Memory possui atualmente uma SPA moderna em React/Vite (`viewer/`, estabelecida nas ADR-059 e ADR-060) que oferece visualização de grafo interativo, editor de notas Markdown (filosofia FrankMD, ADR-069), busca híbrida RRF e métricas do repositório/cérebro, servida pelo servidor MCP HTTP local.

Entretanto, durante o fluxo de navegação e trabalho diário na web (estudo de documentações, pesquisa técnica, análise de discussões no LinkedIn, X, GitHub ou Instagram):
1. **A viewer como aba estática local fica isolada do contexto de navegação:** O desenvolvedor precisa alternar constantemente entre o navegador web e o dashboard do My-Memory para consultar grafos ou criar notas.
2. **Falta um Assistente Onipresente e Proativo:** Os desenvolvedores necessitam de uma inteligência companheira (**Jarvis**) disponível diretamente na lateral de qualquer página web no Google Chrome, capaz de tirar dúvidas, inspecionar o DOM, compreender artigos longos e correlacionar o conteúdo web com o Grafo de Conhecimento do Cérebro (Obsidian).
3. **Necessidade de Captura Inteligente e Entrada Natural por Voz:** Copiar textos soltos manualmente gera fricção. Uma captura estruturada (Smart Capture) com extração semântica e suporte a ditado por voz local (ASR push-to-talk) é essencial para acelerar a síntese de ideias.

A decisão fundamental é: **em vez de criar uma ferramenta separada ou manter a viewer apenas como um dashboard isolado, a viewer do My-Memory evolui para uma Extensão Completa do Google Chrome (Chrome Side Panel & Full Tab Assistant)**, integrando a inteligência conversacional do Jarvis, captura semântica e toda a suíte de ferramentas do Cérebro.

## Forças e Princípios Norteadores

- **Evolução da Viewer para Extensão Chrome:** A base de código React/Vite/shadcn/ui da `viewer/` é aproveitada e empacotada como extensão Manifest V3, operando tanto no **Side Panel** (`chrome.sidePanel`) para assistência contextual contínua quanto em modo tela cheia para tarefas densas de visualização de grafo e edição de notas.
- **Assistente Completo Jarvis:** O Jarvis deixa de ser apenas um endpoint passivo e torna-se um assistente proativo integrado ao navegador:
  - Responde dúvidas sobre a página ativa e sobre o Cérebro.
  - Correlaciona discussões web com os ADRs, notas e códigos do repositório via MCP.
  - Saída exclusivamente em texto Markdown claro e estruturado (sem áudio sintetizado TTS invasivo).
- **Captura Não é Memória (Separação Rígida entre Contexto e Cérebro):**
  - Conteúdo capturado é injetado como **contexto temporário de conversa** no chat.
  - **Zero gravação automática no cofre:** Qualquer conversão de conteúdo web em nota de memória permanente no Obsidian exige comando deliberado e aprovação explícita do usuário (alinhado à ADR-069).
- **Ditado por Voz com Transcrição Local e Revisão no Compositor:**
  - Microfone push-to-talk (clique para gravar, clique para encerrar com waveform e timer).
  - Transcrição ASR local (WebGPU / ONNX Runtime Web).
  - O áudio vai para a caixa de edição de texto para conferência humana; encerrar a gravação **não** envia a mensagem e **não** cria notas.
- **Smart Capture Semântica com Consentimento:**
  - Três níveis de captura: **Seleção**, **Contexto Hierárquico** e **Página Inteira**.
  - Sanitização rígida de HTML (zero scripts executáveis).
  - Comentários e respostas recolhidos só são expandidos no DOM mediante autorização expressa do usuário.
- **Unificação com shadcn/ui e Paleta Grafite/Lilás:** Interface esbelta, técnica e amigável usando shadcn/ui com paleta `#0B0D14` (fundo) e `#A855F7` (lavanda/roxo).

## Opções Consideradas

- **Opção A (Manter Viewer Isolada e Criar Extensão Minimalista do Zero):** Desenvolver uma extensão independente apenas para enviar texto ao backend, mantendo o frontend do viewer desconectado. *Rejeitado: duplica código, exige manutenção de dois frontends e fragmenta a experiência do usuário.*
- **Opção B (Extensão Baseada em Webview Externa Iframe):** Carregar um iframe da viewer local dentro da extensão. *Rejeitado: bloqueado por políticas de segurança estritas do Manifest V3 do Chrome e sem acesso fluido às APIs de extensão (`chrome.tabs`, `chrome.scripting`).*
- **Opção C (Converter e Unificar a Viewer em Extensão Nativa Chrome com Side Panel e Assistente Completo Jarvis) ✅:**
  - A SPA React/Vite existente é configurada para build duplo (Web SPA servida pelo MCP e Extensão Manifest V3 para Chrome).
  - A interface ganha o módulo **Jarvis Assistant** como visão principal no Side Panel, com alternância fluida para Grafos, Notas e Busca.
  - A extensão integra Content Scripts para Smart Capture, Offscreen Document para processamento de áudio/WebGPU e comunicação contínua com o servidor MCP local via HTTP/SSE.

## Decisão Tomada

Adotamos a **Opção C**.

### Detalhamento da Arquitetura do Assistente Completo:

### 1. Modos de Exibição da Extensão
1. **Side Panel (Modo Companheiro):**
   - Largura adaptável entre 360px e 420px na lateral direita do Chrome.
   - Focado nas interações de alta frequência: Chat com Jarvis, Smart Capture de abas abertas, Ditado por voz com revisão e busca rápida de notas.
2. **Full Page / Expanded Tab (Modo Imersivo):**
   - Ao clicar no botão de expansão do cabeçalho, a mesma extensão abre em aba dedicada (`chrome-extension://.../index.html`) oferecendo a visualização tridimensional do Grafo de Conhecimento (ADR-068), o editor split-screen de notas (ADR-069) e o gerenciador de configurações.

### 2. O Núcleo do Assistente Jarvis
- **Comunicação MCP Unificada:** A extensão conecta-se ao servidor MCP local (`http://localhost:8080/sse`) herdando todas as 26 tools cognitivas do My-Memory (`memory_search`, `memory_get_node`, `memory_find_path`, etc.).
- **Contexto Híbrido Web + Cérebro:** Ao conversar com o Jarvis no Side Panel, o assistente possui acesso simultâneo ao payload capturado da aba web e ao acervo de memória indexado do desenvolvedor.
- **Imutabilidade e Aprovação de Notas:** Se o usuário solicitar salvar uma síntese, o Jarvis elabora a proposta com título relativo, tags e sumário L0; a nota só é persistida no PostgreSQL/disco após o usuário clicar em "Aprovar e Salvar".

### 3. Pipeline Smart Capture
- Content scripts analisam a árvore DOM da aba ativa.
- **Seleção:** Isola o nó ou fragmento selecionado.
- **Contexto:** Identifica o container pai semântico (post no LinkedIn, thread no X, artigo no Medium, issues do GitHub).
- **Página Inteira:** Extrai o artigo principal via Readability semântica sanitizada.
- **Consentimento de Expansão:** Detecta botões como "Ver mais", "Carregar 10 respostas" e pergunta na UI se o usuário autoriza o script a expandir antes de extrair.

### 4. Pipeline de Voz e Transcrição Local (ASR)
- **Offscreen Document:** Garante captura estável de microfone e execução isolada de modelos neurais de transcrição via WebGPU / ONNX Runtime Web.
- **Revisão no Compositor:** A transcrição é despejada na `Textarea` para revisão. Nenhuma mensagem é disparada sem o clique em "Enviar".

### 5. Arquitetura de Componentes shadcn/ui
A interface utiliza exclusivamente os componentes oficiais do shadcn/ui sobre Tailwind CSS:
- Fundo: `#0B0D14`
- Superfície/Header: `#111827`
- Cards: `#1F2937`
- Primária: `#A855F7`
- Secundária: `#C084FC`
- Texto Principal: `#F9FAFB`
- Muted: `#94A3B8`
- Sucesso: `#22C55E`
- Destrutivo/Gravação: `#EF4444`

## Consequências

### Consequências Positivas
- **Ecossistema Único:** O My-Memory consolida sua interface: a mesma base React atende a visualização de grafo, edição de notas e o assistente de navegação no Chrome.
- **Produtividade Máxima:** O desenvolvedor pesquisa, captura contextos ricos e dialoga com sua memória de longo prazo sem sair da aba em que está trabalhando.
- **Segurança e Privacidade:** Sem vazamento de dados; ASR local e MCP local garantem soberania total das informações capturadas.
- **Cérebro Limpo:** Conteúdos web temporários nunca poluem o Obsidian sem intenção deliberada.

### Consequências Negativas e Mitigações
- **Requisitos de Build da Extensão:** Exige configuração do Vite para gerar o `manifest.json` e empacotar background scripts e content scripts (mitigação: uso de plugins consolidados como `@crxjs/vite-plugin` mantendo o build estático compatível com `make viewer`).
- **Limitações de Viewport Estreita:** Algumas visualizações densas (grafo global com centenas de nós) são desconfortáveis em 360px (mitigação: botão instantâneo de expansão para aba cheia no topo do Side Panel).

## Links e Referências

- **Documentação de Design:**
  - [Design Original: My-Memory Jarvis Smart Capture](docs/designer/my-memory-jarvis-smart-capture-design.md)
  - [Especificação de Telas e Prompts para IA Externa](docs/designer/JARVIS_CHROME_EXTENSION_UI_SPEC.md)
  - [Guia da Interface da Viewer](docs/VIEWER_INTERFACE_GUIDE.md)
- **ADRs do Projeto:**
  - [ADR-006: Integração com Agentes de IA via MCP](docs/adr/006-integracao-com-agentes-de-ia-via-mcp.md)
  - [ADR-021: Servidor MCP com Transporte HTTP e SSE](docs/adr/021-servidor-mcp-com-transporte-http-sse.md)
  - [ADR-059: SPA React/Vite em viewer Servida pelo MCP](docs/adr/059-spa-react-vite-em-viewer-servida-pelo-mcp.md)
  - [ADR-060: Stack do Frontend da Viewer e Fallback SPA](docs/adr/060-stack-do-frontend-da-viewer-e-fallback-spa.md)
  - [ADR-068: Descontinuação de HTML no Go e Centralização na SPA React](docs/adr/068-descontinuacao-de-html-no-go-e-centralizacao-no-react.md)
  - [ADR-069: Imutabilidade de Arquivos pelo MCP, Caminhos Relativos e Cérebro no GitHub](docs/adr/069-imutabilidade-de-arquivos-pelo-mcp-caminhos-relativos-e-cerebro-no-github.md)
- **Recursos Externos:**
  - [Chrome Side Panel API](https://developer.chrome.com/docs/extensions/reference/api/sidePanel)
  - [shadcn/ui Documentation](https://ui.shadcn.com/)
