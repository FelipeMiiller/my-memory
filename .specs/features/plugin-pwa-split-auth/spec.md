# Feature: plugin-pwa-split-auth

- **Spec ID**: `plugin-pwa-split-auth`
- **Created**: 2026-12-04
- **Owner**: Felipe Miiller
- **Source**: ADR-074 (Aceito) §2, ADR-050 (Proposed), ADR-059
- **Related**: ADR-074 · ADR-050 · ADR-059 · ADR-021 · ADR-069 · ADR-075
- **Slice**: **2 de 4** — Autenticação do transporte HTTP
- **Pré-requisito**: Slice 1 (`plugin-pwa-split-offline`) — a PWA precisa do token antes de ser exposta fora de loopback.

---

## Problem Statement

O transporte HTTP do `mem.exe` é **completamente anônimo**. Medido contra o servidor em execução (ADR-074 §Contexto):

1. **`PUT /api/cortex/config` sem credencial é aceito e persistido.** A rota grava `llm_base_url` e `llm_model` no `cortex_config`. Com o `llm_base_url` redirecionado, o header `Authorization: Bearer <chave>` emitido pelo cliente (`internal/mcp/cortex_chat.go:709`) é enviado ao host escolhido pelo atacante — **exfiltração da chave do provedor de LLM**.
2. **`POST /mcp` responde a qualquer origem.** `withCORS` (`internal/mcp/http_server.go:377`) aplica `Access-Control-Allow-Origin: *` ao mux inteiro, e `POST /mcp` executa `memory_search` de verdade, devolvendo dados do vault. Uma página maliciosa aberta no navegador do dono lê o Cérebro.
3. **Não há limite de taxa.** O vetor é scritto no prompt e no endpoint de chat; um loop automatizado consome a cota do provedor de LLM.
4. **Não há fail-closed.** O `--host` padrão é `127.0.0.1`, mas `--http 0.0.0.0:38400` expõe o binário **com acesso total ao disco, ao Git e ao Postgres do dono** — sem token, sem allowlist, sem rate limit.

O inventário de controles da [[docs/adr/059-spa-react-vite-em-viewer-servida-pelo-mcp.md|ADR-059]] registra "Autenticação ❌ nenhuma", "Rate limit ❌" e "allowlist de `Origin` ❌". Esta spec fecha essas três linhas.

> [!warning]
> A ADR-050 permanece `Proposed`. Esta spec **não** a substitui: ela fecha o vetor de transporte do lado do servidor (token obrigatório, allowlist, rate limit), mas o *prompt injection* via `page_context` — que o sandbox `<web_content_sandbox>` mitiga — continua sendo o vetor aberto da ADR-050.

---

## Out of Scope

| Item | Motivo |
| :--- | :--- |
| **OAuth / login por usuário** | O dono é único (ADR-074: uso pessoal). Um token de operador é suficiente e auditável. |
| **Multi-tenant** (`repo_id` na sessão, escopo por tool) | A ADR-074 não decide multi-tenant. |
| **mTLS / certificados de cliente** | O binário é um servidor pessoal; TLS fica a cargo do reverse proxy. A Slice 2 exige HTTPS por fora, mas **não** implementa TLS. |
| **Rotação de token** | O token é um segredo de operador, trocado à mão no config. Rotação automática é-complexidade desproporcional ao uso. |
| **Prompts via `Origin` no modo loopback** | Sem token configurado, o modo loopback continua **aberto** — é a compatibilidade com o plugin local. O `Origin` só passa a ser filtrado quando há allowlist. |
| **Ataque por CSRF no `POST /mcp`** | O `Origin` allowlist cobre o caso do navegador. Clientes não-navegador autenticam por token. |
| **Slices 3 e 4** | Offline e sync têm specs próprias. |

---

## Assumptions & Open Questions

| Premissa / Questão | Escolha Adoptada | Racional | Confirmada? |
| :--- | :--- | :--- | :--- |
| Qual o formato do token? | string opaca, comparação em **tempo constante** | Um bearer token não precisa de estrutura. O que importa é não vazar por timing. | Sim |
| Onde o token vive? | `mcp.auth_token` no config global (`~/.memory/config.yaml`) e/ou flag `--api-key`, env `MEM_AUTH_TOKEN` | Precedência **flag > env > config**, a mesma do ADR-040 para storage. | Sim |
| O que acontece sem token em bind não-loopback? | **Erro de inicialização (fail-closed)** | Um servidor anônimo com acesso total ao disco do dono é pior que não subir. | Sim |
| E em bind loopback sem token? | Funciona **sem** token (compatibilidade com o plugin local) | O loopback não é alcançável de fora da máquina; o plugin local depende disso. | Sim |
| Como o cliente envia o token? | Header `Authorization: Bearer <token>` | Padrão de facto, já aceito pelo preflight CORS (`Access-Control-Allow-Headers` inclui `Authorization`). | Sim |
| Onde o plugin guarda o token? | `chrome.storage.local` | Não é `localStorage`: a extensão tem API própria e o `chrome.storage` não é compartilhado com a web. | Sim |
| Onde a PWA guarda o token? | `localStorage` | A PWA não tem acesso a `chrome.storage`. Em outra máquina, o token é digitado no primeiro acesso. | Sim |
| A allowlist de `Origin` é obrigatória? | Não — só é aplicada quando configurada. Sem ela e sem token, o modo loopback segue aberto (compatibilidade) | Uma allowlist obrigatória quebraria o plugin local e o CLI. | Sim |
| O `Access-Control-Allow-Origin: *` some? | Só quando há token **ou** allowlist configurada | O `*` com `Authorization` é inútil (o navegador não envia o header sem preflight aprovado) e é o que torna o vetor explorável hoje. | Sim |
| O rate limit é por token ou por IP? | **Por token**, com teto por IP como segunda barreira | Por token mede o consumidor real; por IP mede a origem. Os dois limitam Together o mesmo recurso. | Sim |
| O `GET /health` fica aberto? | **Sim** — é público por definição (readiness) e não devolve dados do vault | Expor readiness não expõe conhecimento. Todo o resto fica protegido. | Sim |

Open questions: none.

---

## User Stories

### US-01: Token obrigatório fora do loopback

Como dono do único servidor que expõe meu Cérebro,
Quero que o binário se recuse a subir exposto sem token,
Para que um bind em `0.0.0.0` nunca seja um vault aberto.

**Acceptance Criteria**:

1. WHEN `mem mcp` é iniciado com bind não-loopback e nenhum token resolvido THEN o processo SHALL sair com código de erro diferente de zero e mensagem que nomeie a variável de configuração ausente.
2. WHEN o token é resolvido THEN o servidor SHALL aceitá-lo em todas as rotas mutáveis e de leitura (`/mcp`, `/api/cortex/*`), exceto `GET /health`.
3. WHEN uma requisição traz `Authorization: Bearer <token>` correto THEN ela SHALL ser atendida normalmente.
4. WHEN uma requisição traz `Authorization` ausente ou incorreto THEN ela SHALL responder `401` com corpo JSON `{"error": "..."}`.
5. WHEN o token é comparado THEN a comparação SHALL ser feita em **tempo constante** em relação ao comprimento e ao conteúdo do valor recebido.

### US-02: Precedência de configuração do token

Como operador,
Quero que a origem do token seja previsível e registrada,
Para que eu saiba qual segredo está valendo.

**Acceptance Criteria**:

1. WHEN o token é resolvido THEN a precedência SHALL ser: flag `--api-key` > env `MEM_AUTH_TOKEN` > `mcp.auth_token` do config.
2. WHEN o servidor sobe THEN ele SHALL registrar em log a **origem** do token em uso (flag, env ou config), **sem** registrar o valor.
3. WHEN nenhum token é configurado e o bind é loopback THEN o servidor SHALL subir normalmente e registrar que o transporte está **sem autenticação**.
4. WHEN o config define `mcp.auth_token` THEN o valor SHALL ser lido do config global (`~/.memory/config.yaml`) e do local, respeitando a precedência do ADR-040.

### US-03: Allowlist de `Origin`

Como dono,
Quero que o navegador de uma página maliciosa não consiga falar com o meu servidor,
Para que o Cérebro não vaze por uma aba aberta.

**Acceptance Criteria**:

1. WHEN uma allowlist de `Origin` está configurada THEN o servidor SHALL responder `Access-Control-Allow-Origin` com o valor da allowlist quando o `Origin` casar, e **sem** o header quando não casar.
2. WHEN não há allowlist configurada e há token THEN o servidor SHALL responder `Access-Control-Allow-Origin: *`.
3. WHEN o preflight `OPTIONS` é respondido THEN `Access-Control-Allow-Headers` SHALL incluir `Authorization` e `X-Cortex-Client`, e `Access-Control-Allow-Methods` SHALL incluir `GET, POST, PUT, PATCH, DELETE, OPTIONS`.
4. WHEN uma requisição com `Origin` fora da allowlist é recebida THEN o servidor SHALL **não** executar a tool e responder erro de CORS.

### US-04: Rate limit

Como dono de uma cota de LLM paga,
Quero um teto de requisições,
Para que um loop automatizado não consuma minha cota.

**Acceptance Criteria**:

1. WHEN o rate limit está habilitado THEN o servidor SHALL aplicar um teto de requisições por minuto **por token** nas rotas de chat (`POST /api/cortex/chat`) e de escrita.
2. WHEN o teto é excedido THEN o servidor SHALL responder `429` com o header `Retry-After`.
3. WHEN o rate limit está desabilitado THEN nenhuma resposta SHALL conter `429`.
4. WHEN o rate limit é aplicado THEN a contagem SHALL ser por janela temporal, e janelas vencidas SHALL liberar a cota.

### US-05: Cliente — plugin e PWA enviam o token

Como usuário do plugin e da PWA,
Quero configurar o token uma vez e não recadastrá-lo a cada uso,
Para que o chat funcione sem atrito.

**Acceptance Criteria**:

1. WHEN o cliente fala com o MCP THEN ele SHALL enviar o header `Authorization: Bearer <token>` quando houver token configurado.
2. WHEN o token é alterado no armazenamento do cliente THEN a requisição seguinte SHALL usar o novo valor.
3. WHEN o cliente não tem token e o servidor responde `401` THEN a UI SHALL apresentar uma mensagem que oriente a configurar o token, e **não** um erro genérico.
4. WHEN o token do plugin é persistido THEN ele SHALL ficar em `chrome.storage.local`, e o da PWA em `localStorage`, e nenhum dos dois SHALL ir para o log do console.

---

## Requirement Traceability

| Requirement ID | Acceptance Criteria | Component / Path | Status |
| :--- | :--- | :--- | :--- |
| REQ-01 | AC-01-01, AC-01-02, AC-01-03, AC-01-04, AC-01-05 | `internal/mcp/http_server.go`, `internal/mcp/auth.go` | pending |
| REQ-02 | AC-02-01, AC-02-02, AC-02-03, AC-02-04 | `internal/config/config.go`, `cmd/mem/main.go` | pending |
| REQ-03 | AC-03-01, AC-03-02, AC-03-03, AC-03-04 | `internal/mcp/http_server.go` | pending |
| REQ-04 | AC-04-01, AC-04-02, AC-04-03, AC-04-04 | `internal/mcp/ratelimit.go` | pending |
| REQ-05 | AC-05-01, AC-05-02, AC-05-03, AC-05-04 | `viewer/src/lib/mcp-client.ts`, `viewer/src/lib/cortex-client.ts`, `viewer/src/components/settings-dialog.tsx` | pending |
