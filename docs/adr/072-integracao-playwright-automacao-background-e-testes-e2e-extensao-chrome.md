# ADR-072: Integração do Playwright — Automação em Background (Sidecar/MCP) e Testes E2E da Extensão Chrome

* Status: accepted
* Decisores: Felipe Miiller, Tech Leads Club, Equipe My-Memory
* Data: 2026-11-25
* Requisito / Origem: ADR-071 (Cortex Browser Agent), ADR-042 (Workers Sidecar Isolados), ADR-046 (Padrão Deferred Until)

---

## Contexto e Declaração do Problema

Com a consolidação do **Cortex** (*My-Memory | Cortex*) como uma extensão do Google Chrome em Manifest V3 comunicando-se com o daemon local em Go (`mem.exe mcp` — ADR-071), surgiram duas necessidades operacionais que ultrapassam o alcance isolado de um Content Script no navegador:

1. **Automação Pesada e Paralela em Background**: Um Content Script (`chrome.scripting`) opera apenas sobre abas abertas e visíveis no navegador do usuário. Tarefas multi-etapas complexas (como abrir 10 links de documentação ou vagas em paralelo, aguardar requisições assíncronas com `networkidle`, capturar screenshots de página inteira ou rodar fluxos agendados) causariam perda de foco visual e interrupção da navegação do usuário se executadas nas abas ativas.
2. **Garantia de Qualidade Ponta a Ponta (E2E) da Extensão**: Testes unitários com Vitest validam funções e stores em `jsdom`, mas não testam o carregamento real do `manifest.json`, o Service Worker (`background.js`), a abertura do Chrome Side Panel (`380px`), a injeção do `content-script.js` em páginas reais nem a comunicação CORS/HTTP da extensão com o servidor Go.

É necessário definir arquiteturalmente como o **Playwright** se integra ao My-Memory sem violar a sandbox do Chrome Manifest V3 nem introduzir dependências obrigatórias pesadas no binário principal em Go.

---

## Direcionadores de Decisão (Decision Drivers)

* **Impossibilidade de Execução Nativa no Browser**: O Playwright depende de controle externo via Chrome DevTools Protocol (CDP) e processos de sistema operacional (Node.js ou Go); ele não pode ser empacotado dentro do Service Worker da extensão.
* **Separação entre Sessão Autenticada e Navegação Anônima/Paralela**: Ações que dependem do login pessoal do usuário (ex.: responder ou interagir dentro de sua sessão no LinkedIn) devem permanecer no Content Script da aba ativa, evitando extração ou duplicação de cookies HTTP-Only.
* **Frugalidade e Binário Único (ADR-002 / ADR-046)**: O binário principal `mem.exe` não deve exigir o download obrigatório de navegadores Chromium (~300 MB) para funcionar em ambientes CLI/MCP simples.
* **Confiabilidade da Interface**: Toda mudança nas 9 telas do Side Panel e nas rotas do Editor FrankMD/Grafo precisa de validação automatizada em um Chromium real com a extensão carregada.

---

## Opções Consideradas

### Opção A: Substituir o Content Script totalmente pelo Playwright via CDP
* *Descrição*: Exigir que o usuário inicie o Chrome com `--remote-debugging-port=9222` e delegar toda leitura de página e clique ao Playwright no backend.
* *Vantagens*: API unificada de automação.
* *Desvantagens*: Quebra a experiência plug-and-play da extensão Chrome; exige flags inseguras de depuração remota no navegador pessoal do usuário; expõe todas as sessões autenticadas a controle externo irrestrito.

### Opção B: Ignorar o Playwright e depender apenas de `chrome.scripting` + Vitest
* *Descrição*: Manter apenas scripts injetados na aba ativa e testes unitários em `jsdom`.
* *Vantagens*: Zero dependências extras.
* *Desvantagens*: Não resolve navegação em background/paralela sem piscar abas do usuário; deixa regressões de Manifest V3, Side Panel e CORS sem cobertura automatizada.

### Opção C: Arquitetura Dual — Playwright como Sidecar/MCP Opt-In no Backend + Suíte E2E da Extensão em `viewer/e2e/` (Escolhida)
* *Descrição*: Adotar o Playwright em dois papéis estritamente separados e complementares:
  1. **Motor de Automação em Background (Backend/Sidecar MCP)** para tarefas multi-abas paralelas e headless sob demanda;
  2. **Suíte de Testes E2E (`viewer/e2e/`)** para validar a extensão empacotada (`viewer/dist/`) no Chromium real.

---

## Decisão Tomada

Adotamos a **Opção C**, estruturada nos seguintes dois pilares:

```mermaid
flowchart LR
    subgraph Pilar1["Pilar 1: Automação Background (Runtime)"]
        SP["Extensão Chrome<br/>(Side Panel Cortex)"] -->|Aba ativa / Sessão do usuário| CS["Content Script<br/>(chrome.scripting)"]
        SP -->|Tarefas paralelas / Headless| MCP["Backend Go<br/>(mem.exe mcp)"]
        MCP -->|Opt-in / Sidecar ADR-042| PW["Playwright MCP /<br/>playwright-go"]
        PW -.->|Chromium Headless| Web["Múltiplas URLs<br/>(Scraping, Screenshots, Workflows)"]
    end

    subgraph Pilar2["Pilar 2: Testes E2E (CI / Dev)"]
        Runner["Playwright Test Runner<br/>(viewer/e2e/)"] -->|launchPersistentContext<br/>--load-extension=viewer/dist| Chrome["Chromium Real<br/>(MV3 + Side Panel)"]
        Chrome <-->|HTTP / CORS| TestSrv["mem.exe mcp (Test Server)"]
    end
```

### Pilar 1 — Playwright no Backend como Motor de Automação em Background
* **Matriz de Roteamento de Ações**:
  * **Aba Atual / Sessão Autenticada** → Executada localmente pelo `content-script.js` da extensão (Smart Capture, cliques assistidos, preenchimento de formulários na página visível).
  * **Navegação Paralela / Headless / Agendada** → Delegada pelo Cortex ao backend (`POST /api/cortex/chat` / tool MCP), que aciona um worker Playwright isolado (seguindo o modelo de sidecar da **ADR-042** ou conexão a um servidor Playwright MCP externo).
* **Política Opt-In (Padrão Deferred Until — ADR-046)**: O motor Playwright em runtime no backend é opcional e ativado sob demanda quando configurado pelo usuário (`playwright.enabled: true` ou servidor Playwright MCP conectado). Sem ele, o My-Memory e a extensão operam normalmente com `chrome.scripting`.
* **Segurança**: Instâncias headless do Playwright rodam em contexto efêmero isolado (`incognito`/sem perfil pessoal), nunca recebendo cookies ou senhas da sessão principal do Chrome do usuário.

### Pilar 2 — Playwright como Suíte de Testes E2E da Extensão Chrome (`viewer/e2e/`)
* **Execução Real da Extensão MV3**: Os testes E2E utilizam `chromium.launchPersistentContext` carregando a pasta compilada `viewer/dist` via `--disable-extensions-except` e `--load-extension`.
* **Cobertura Obrigatória de Fluxos**:
  1. Carregamento do Side Panel e validação do Shell Unificado (`CortexTopBar`, ausência de sidebar duplicada, tema dark `#0B0D14`).
  2. Verificação real de status `MCP Online` via `GET /health` e chamadas CORS `chrome-extension://*` para `/mcp` e `/api/cortex/*`.
  3. Fluxos de Chat + Tool Calling, Voz (revisão 2B), Smart Capture (3 modos + prévia em 5 abas), Proposta Editável ADR-069, Editor FrankMD (`[[Wikilink]]`, frontmatter YAML) e Grafo Triptych.
* **Isolamento de Build**: As dependências de teste do Playwright ficam restritas a `devDependencies` em `viewer/package.json` (ou pacote dedicado de E2E), garantindo **zero impacto** no orçamento de **160 kB gzip** do bundle de produção (`viewer/dist/assets/index-*.js`).

---

## Consequências

### Positivas
* **Zero Fricção na Navegação do Usuário**: Pesquisas pesadas em múltiplos links acontecem em background via Playwright, enquanto a aba principal continua livre.
* **Soberania e Segurança Preservadas**: Credenciais e cookies pessoais do usuário jamais saem do Chrome nem são repassados a automações headless.
* **Confiabilidade Real de Release**: Erros específicos de Manifest V3 (CSP, CORS `chrome-extension://`, permissões de `scripting`, layout em `380px`) passam a ser detectados automaticamente antes do empacotamento.
* **Orçamento de Bundle Intacto**: O código de teste E2E nunca entra no bundle da extensão.

### Negativas / Custos
* **Custo de CI para E2E**: Testes de extensão exigem modo *headed* (ou `--headless=new` no Chromium recente) com Xvfb no Linux CI, aumentando o tempo da pipeline de E2E em ~30–60s.
* **Manutenção de Sidecar no Runtime**: Caso o usuário habilite o Pilar 1 localmente, precisará ter o Playwright/Chromium instalado no ambiente ou conectado via MCP externo.

---

## Relação com Decisões Anteriores

* **Complementa**: ADR-071 (Cortex Browser Agent — define como a percepção/ação se divide entre Content Script e Playwright Background).
* **Reutiliza**: ADR-042 (Núcleo com Workers Sidecar Isolados) e ADR-046 (Padrão *Deferred Until* para recursos opcionais no binário Go).
* **Protege**: ADR-059 / ADR-060 (mantém o orçamento de 160 kB gzip intacto).
