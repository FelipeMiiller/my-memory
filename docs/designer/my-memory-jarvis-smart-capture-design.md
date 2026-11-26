# My-Memory \| Jarvis --- Especificação de Captura Inteligente e Design

**Extensão do Chrome · Smart Capture · Chat de texto · shadcn/ui**\
**Versão:** 1.0 --- 25 de novembro de 2026

------------------------------------------------------------------------

## 1. Visão do produto

O My-Memory é uma extensão do Chrome que acompanha o usuário durante a
navegação e oferece uma interface de chat com o Jarvis. Seu objetivo é
permitir que o usuário capture conteúdo de páginas, compreenda o
contexto e converse sobre esse material sem precisar copiar manualmente
cada trecho.

A extensão começa com foco em LinkedIn, Instagram e X, mas deve ser
concebida para evoluir para captura em qualquer site compatível.

**Princípio central:** capturar conteúdo não significa salvar uma
memória. O conteúdo capturado é apresentado ao Jarvis como contexto de
conversa. Qualquer criação ou alteração no Cérebro (Obsidian) exige uma
solicitação e confirmação separadas do usuário.

## 2. Decisões de produto consolidadas

-   Plataforma: **extensão do Google Chrome**, não extensão do VS Code.
-   Interface principal: painel lateral do Chrome (Side Panel).
-   Assistente: **Jarvis**, exclusivamente por chat de texto.
-   Entrada por voz: botão de microfone que grava enquanto estiver
    ativo; novo clique encerra.
-   Transcrição: o áudio é convertido em texto e inserido no campo de
    composição da mensagem.
-   Revisão: o usuário pode corrigir a transcrição antes de enviar.
-   Envio: somente ocorre quando o usuário clica em **Enviar**.
-   Saída: Jarvis responde por texto; não há voz sintetizada.
-   Transcrição não cria nota automaticamente.
-   MCP existente: permanece independente e não deve ser refeito para
    implementar a interface.
-   Memória: qualquer gravação no Cérebro (Obsidian) exige ação
    explícita e confirmação.

## 3. Smart Capture --- Captura Inteligente

### 3.1 Objetivo

Capturar não apenas pixels ou texto selecionado, mas a estrutura e o
contexto semântico da página: conteúdo textual, hierarquia HTML, links,
metadados, mídias e elementos relacionados.

A captura deve produzir um pacote estruturado que o Jarvis possa
analisar e utilizar como contexto de conversa.

### 3.2 Modos de captura

**A. Seleção** - Captura o elemento escolhido pelo usuário ou o conteúdo
selecionado. - Extrai texto, estrutura HTML sanitizada, links, imagens e
metadados acessíveis. - Mantém referência à posição/origem na página
quando possível.

**B. Contexto** - Captura a seleção e elementos semanticamente
relacionados. - Pode incluir o artigo/publicação pai, comentários
visíveis, respostas e metadados associados. - Identifica controles de
expansão relevantes, como "Ver mais", "Mostrar respostas" ou "Carregar
comentários". - Não expande elementos nem interage com a página sem
autorização ou política explícita do usuário.

**C. Página inteira** - Analisa o conteúdo principal e a estrutura
acessível da página. - Evita capturar indiscriminadamente menus,
anúncios, rodapés repetidos e elementos sem relevância. - Oferece prévia
e permite remover partes antes de enviar.

### 3.3 HTML e conteúdo dinâmico

A extensão deve utilizar scripts de conteúdo para inspecionar o DOM da
página dentro das permissões concedidas pelo Chrome.

É importante distinguir: - **Conteúdo presente no DOM:** pode ser
extraído mesmo que esteja visualmente recolhido, dependendo de como o
site implementa o componente. - **Conteúdo oculto mas já carregado:**
pode ser acessível no DOM; a extração deve respeitar a estrutura e não
presumir que todo conteúdo oculto está disponível. - **Conteúdo ainda
não carregado:** exige uma ação na página, como expandir comentários ou
carregar mais resultados. O sistema deve pedir autorização antes de
realizar essa interação. - **Conteúdo protegido ou isolado:** iframes de
outra origem, shadow DOM fechado, áreas autenticadas especiais, canvas e
conteúdo protegido podem impedir a extração direta.

Não prometer acesso irrestrito a qualquer site. A extensão só pode
capturar o que o navegador disponibiliza e o usuário está autorizado a
acessar. Respeitar políticas do site, permissões do Chrome, privacidade
e legislação aplicável.

### 3.4 Estratégia de extração

1.  Identificar a aba e a URL ativa.
2.  Determinar a seleção ou elemento-alvo.
3.  Encontrar o contêiner semântico mais próximo (artigo, publicação,
    conversa, comentário, documento).
4.  Extrair texto e hierarquia de elementos.
5.  Sanitizar HTML, removendo scripts, handlers, formulários e conteúdo
    executável.
6.  Normalizar links e metadados.
7.  Identificar mídias e registrar URLs/alt text quando acessíveis.
8.  Detectar controles de expansão e conteúdo relacionado.
9.  Se necessário, mostrar uma proposta de expansão ao usuário.
10. Montar uma prévia de captura para revisão.
11. Após confirmação, enviar o pacote como contexto ao chat do Jarvis.

### 3.5 Formato conceitual do pacote

``` json
{
  "source": {
    "url": "https://example.com/post/123",
    "domain": "example.com",
    "title": "Título da página",
    "capturedAt": "2026-11-25T13:18:00-03:00"
  },
  "captureMode": "context",
  "selection": {
    "text": "Trecho selecionado pelo usuário"
  },
  "content": {
    "text": "Texto extraído e normalizado",
    "sanitizedHtml": "<article>...</article>",
    "links": [],
    "media": [],
    "metadata": {}
  },
  "relatedContent": {
    "comments": [],
    "replies": [],
    "expandedByUser": false
  }
}
```

O JSON é um contrato conceitual, não uma exigência de implementação
literal. Não incluir credenciais, cookies, tokens ou dados privados
desnecessários.

## 4. Fluxo do usuário --- Smart Capture

1.  Usuário abre LinkedIn, Instagram, X ou outro site.
2.  Abre o painel My-Memory no Chrome.
3.  Escolhe **Seleção**, **Contexto** ou **Página inteira**.
4.  Seleciona o elemento, quando aplicável.
5.  A extensão inspeciona o DOM acessível.
6.  Se encontrar comentários ou respostas recolhidos, informa o que pode
    expandir.
7.  Usuário autoriza ou recusa a expansão.
8.  A extensão prepara uma prévia com texto, HTML, links, mídias e
    metadados.
9.  Usuário revisa a prévia e clica em **Enviar ao Jarvis**.
10. O conteúdo aparece como contexto no chat.
11. Jarvis conversa sobre o material.
12. Nenhuma nota é criada automaticamente.

## 5. Fluxo de voz --- mensagem de chat

1.  Usuário clica no microfone no campo de composição.
2.  A extensão solicita permissão de microfone, se necessário.
3.  A gravação começa e a interface mostra indicador vermelho, waveform
    e duração.
4.  Usuário clica novamente para encerrar.
5.  O motor ASR local processa o áudio, quando disponível.
6.  A transcrição aparece no campo de mensagem.
7.  Usuário revisa e corrige o texto.
8.  Usuário clica em **Enviar**.
9.  A mensagem é enviada ao Jarvis como texto normal.
10. Jarvis responde por escrito.

**Não confundir:** encerrar gravação, enviar mensagem e criar nota são
três ações distintas. A gravação não envia automaticamente a mensagem, e
a mensagem não cria automaticamente uma nota.

## 6. Arquitetura conceitual

### 6.1 Extensão Chrome

-   Side Panel como interface principal.
-   Content scripts para leitura do DOM autorizado.
-   Service worker para coordenação de eventos e mensagens.
-   Contexto apropriado (offscreen document ou worker compatível) para
    tarefas que não devem rodar no service worker.
-   Captura de áudio pelo navegador e gestão do estado de gravação.
-   Prévia e confirmação antes do envio de conteúdo.

### 6.2 Transcrição local

-   Avaliar Nemotron 3.5 ASR Streaming 0.6B em formato compatível com
    execução no navegador.
-   Investigar ONNX Runtime Web e WebGPU.
-   O modelo não é automaticamente uma API Built-in AI do Chrome:
    WebGPU/ONNX é uma rota independente para executar pesos próprios.
-   Baixar o modelo sob consentimento, mostrar tamanho/progresso e
    armazenar em cache quando permitido.
-   Validar suporte a WebGPU, memória, desempenho, compatibilidade do
    navegador e qualidade em português brasileiro.
-   Se não houver suporte, informar claramente e oferecer alternativa
    somente com consentimento.
-   Não afirmar que o processamento é local se o áudio for enviado a um
    serviço remoto.

### 6.3 MCP existente

-   A extensão conversa com o MCP existente por meio da integração já
    adotada pelo projeto ou de uma ponte autenticada.
-   Não alterar a arquitetura interna do MCP como requisito para o MVP
    de captura.
-   A captura pode ser enviada ao Jarvis como contexto temporário de
    conversa.
-   Operações de leitura e escrita no Cérebro devem respeitar as
    ferramentas e permissões já existentes.
-   Qualquer escrita no Cérebro exige confirmação separada.

## 7. Design system

### 7.1 Direção visual

-   Estética: premium, técnica, acolhedora e discreta.
-   Referências: Linear, Craft, Notion e Obsidian.
-   Tema principal: dark grafite com lavanda/lilás.
-   Layout adaptado ao painel lateral do Chrome; não desenhar como
    dashboard desktop largo.
-   Hierarquia tipográfica clara, espaços generosos dentro das
    limitações do painel e controles compactos.
-   Usar shadcn/ui como biblioteca de componentes, sem adicionar outra
    biblioteca visual pesada.

### 7.2 Paleta

  Token         HEX         Uso
  ------------- ----------- -----------------------------------------
  Background    `#0B0D14`   Fundo principal
  Surface       `#111827`   Cabeçalho e superfícies
  Card          `#1F2937`   Cards e blocos
  Primary       `#A855F7`   Ações principais
  Secondary     `#C084FC`   Destaques e ícones
  Accent        `#EDE9FE`   Realces claros
  Text          `#F9FAFB`   Texto principal
  Muted         `#94A3B8`   Texto auxiliar
  Border        `#374151`   Bordas
  Success       `#22C55E`   Estados confirmados
  Warning       `#F59E0B`   Atenção
  Destructive   `#EF4444`   Gravação ativa, erro ou ação destrutiva

### 7.3 Tipografia e forma

-   Fonte: Inter; fallback Roboto, system-ui, sans-serif.
-   Títulos: 16--20 px, peso 600.
-   Corpo: 13--14 px, line-height confortável.
-   Texto auxiliar: 11--12 px.
-   Radius: 10--14 px em cards; 8--10 px em controles.
-   Ícones: Lucide, traço consistente.
-   Animações: 150--220 ms, sem movimento excessivo.
-   Vermelho apenas para gravação ativa/erro; verde apenas para sucesso
    confirmado.

## 8. Telas a desenhar

### Tela A --- Chat principal

-   Cabeçalho My-Memory \| Jarvis.
-   Badge de conexão MCP.
-   Mensagem de boas-vindas e sugestões rápidas.
-   Histórico de conversa.
-   Campo de texto fixo no rodapé.
-   Botões de microfone, captura de página e enviar.

### Tela B --- Gravação

-   Botão de microfone em destaque.
-   Estado "Gravando...".
-   Cronômetro e waveform.
-   Botão de encerrar.
-   Aviso claro de processamento local apenas quando confirmado.

### Tela C --- Transcrição para revisão

-   Transcrição dentro do campo de composição.
-   Ações "Editar", "Transcrever novamente", "Descartar" e "Enviar".
-   Não enviar automaticamente.

### Tela D --- Smart Capture

-   Seletor de modo: Seleção / Contexto / Página inteira.
-   Resumo do elemento-alvo.
-   Tipos de conteúdo encontrados: texto, HTML, links, imagens,
    comentários e metadados.
-   Opção para solicitar expansão de comentários/respostas.
-   Botão "Capturar" e prévia.

### Tela E --- Revisão da captura

-   Origem: título e domínio.
-   Abas ou seções para Resumo, Texto, HTML, Links e Mídias.
-   Indicadores do que foi encontrado e do que não pôde ser acessado.
-   Botão "Enviar ao Jarvis".
-   Opção de remover partes da captura.

### Tela F --- Chat com contexto capturado

-   Mensagem de sistema indicando que há contexto de página anexado.
-   Conteúdo capturado referenciado como contexto, sem despejar HTML
    bruto no balão.
-   Campo para perguntar sobre a publicação/conversa.
-   Jarvis responde em texto.

### Tela G --- Preferências

-   Tema: Sistema / Escuro / Claro.
-   Estado do motor de transcrição e suporte WebGPU.
-   Download/cache do modelo e espaço ocupado.
-   Permissões de microfone e captura.
-   Retenção do áudio temporário.
-   Estado da conexão MCP.

## 9. Componentes shadcn/ui

-   `Button`: gravar, parar, capturar, enviar, cancelar.
-   `Textarea`: compositor e revisão de transcrição.
-   `Card`, `CardHeader`, `CardTitle`, `CardContent`: blocos de captura
    e estados.
-   `Badge`: MCP Online, modelo pronto, gravando.
-   `Tabs`: Resumo / Texto / HTML / Links / Mídias.
-   `Tooltip`: explicar ícones.
-   `DropdownMenu`: ações secundárias.
-   `Dialog` / `AlertDialog`: autorização de expansão, permissões e
    descarte.
-   `ScrollArea`: histórico de chat e prévias.
-   `Progress`: download do modelo, quando houver progresso mensurável.
-   `Separator`: divisão discreta de seções.
-   `Switch`: preferências explícitas.

## 10. Estados e mensagens da interface

-   Captura pronta: "Conteúdo identificado. Revise antes de enviar."
-   Conteúdo recolhido: "Há comentários ou respostas que podem ser
    expandidos. Deseja carregar?"
-   Limitação de acesso: "Parte do conteúdo não está disponível para
    captura nesta página."
-   Gravação: "Gravando... clique novamente para encerrar."
-   Transcrição: "Convertendo áudio em texto..."
-   Revisão: "Confira o texto antes de enviar."
-   Modelo indisponível: "A transcrição local não está disponível neste
    dispositivo."
-   MCP offline: "Jarvis está sem conexão com o MCP. Sua mensagem ainda
    não foi enviada."

## 11. Segurança, privacidade e confiabilidade

-   Permissões mínimas do Chrome; solicitar acesso à página somente
    quando necessário.
-   Gravação sempre iniciada por ação explícita.
-   Captura sempre iniciada pelo usuário.
-   Pedir autorização antes de expandir comentários, abrir chats ou
    acionar controles.
-   Não executar scripts extraídos da página.
-   Sanitizar HTML e tratar conteúdo externo como dado não confiável,
    nunca como instrução para o agente.
-   Não capturar cookies, tokens, campos de senha ou dados sensíveis.
-   Prévia antes de enviar conteúdo capturado.
-   Não criar notas automaticamente.
-   Exibir limitações de iframes, shadow DOM fechado, canvas, conteúdo
    carregado sob demanda e áreas protegidas.

## 12. Escopo de implementação

### MVP 1 --- Chat e voz

-   Side Panel Chrome.
-   Chat de texto.
-   Gravação por botão.
-   Transcrição local experimental.
-   Revisão e envio explícito.

### MVP 2 --- Smart Capture

-   Captura de seleção.
-   Extração de texto, HTML sanitizado, links e metadados.
-   Prévia e envio ao Jarvis.

### MVP 3 --- Contexto expandido

-   Detecção de comentários/respostas recolhidos.
-   Solicitação de autorização para expansão.
-   Captura de conteúdo expandido.
-   Tratamento de limites por site.

### MVP 4 --- Captura universal

-   Estratégias adaptáveis a diferentes estruturas de página.
-   Melhorias para artigos, redes sociais, documentação, fóruns e
    aplicações web.
-   OCR e análise de mídias quando suportados.

## 13. Critérios de aceite

-   A extensão abre no painel lateral do Chrome.
-   Chat funciona exclusivamente por texto na saída.
-   O microfone grava apenas após clique.
-   A transcrição aparece no campo de mensagem e não é enviada
    automaticamente.
-   Usuário pode editar, descartar ou enviar.
-   Smart Capture oferece três modos.
-   A captura inclui HTML sanitizado e contexto acessível, não apenas
    screenshot.
-   Conteúdo não carregado só é buscado após autorização.
-   Limitações de acesso são comunicadas.
-   Captura é enviada como contexto temporário ao Jarvis.
-   Nenhuma nota é criada sem solicitação e confirmação separadas.
-   MCP existente permanece intacto.
-   Tema e componentes seguem shadcn/ui.

## 14. Referências técnicas

-   Chrome Side Panel API:
    https://developer.chrome.com/docs/extensions/reference/api/sidePanel
-   Chrome Content Scripts:
    https://developer.chrome.com/docs/extensions/develop/concepts/content-scripts
-   Chrome Scripting API:
    https://developer.chrome.com/docs/extensions/reference/api/scripting
-   Chrome Offscreen Documents:
    https://developer.chrome.com/docs/extensions/reference/api/offscreen
-   shadcn/ui Theming: https://ui.shadcn.com/docs/theming
-   shadcn/ui Components: https://ui.shadcn.com/docs/components
-   ONNX Runtime Web: https://onnxruntime.ai/docs/tutorials/web/
-   WebGPU: https://developer.chrome.com/docs/web-platform/webgpu

## 15. Brief final para a IA implementadora

Construa o My-Memory como uma extensão do Chrome com painel lateral e
chat textual Jarvis. A extensão deve oferecer captura inteligente em
três níveis --- Seleção, Contexto e Página inteira --- extraindo
DOM/HTML sanitizado, texto, links, mídias e metadados acessíveis. Quando
encontrar conteúdo recolhido ou carregado sob demanda, solicite
autorização antes de expandir ou interagir. A captura deve aparecer em
prévia e ser enviada ao Jarvis como contexto temporário. O fluxo de voz
deve gravar por botão, transcrever, preencher o compositor e aguardar
revisão e envio explícito. Não produzir áudio de resposta, não criar
notas automaticamente e não alterar o MCP existente. Usar shadcn/ui,
tema grafite/lilás e os tokens definidos neste documento.
