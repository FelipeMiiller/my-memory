# Feature: mcp-markdown-immutability-and-cerebro

- **Spec ID**: `mcp-markdown-immutability-and-cerebro`
- **Created**: 2026-11-25
- **Owner**: Felipe Miiller
- **Source**: ADR-069, ADR-073, Regras 10 e 11 de `AGENTS.md`, inspiração em `denolehs/obsidian-git` (e referência de interface Web Editor em `docs/REFERENCES.md`)
- **Related**: ADR-069 · ADR-005 · ADR-016 · ADR-040 · ADR-059 · ADR-060 · ADR-068 · `docs/REFERENCES.md`

---

## Problem Statement

Durante o uso do My-Memory como *Repository Brain* integrado a agentes de IA via Model Context Protocol (MCP) e na interface web (`viewer/`), identificamos três problemas fundamentais de governança, portabilidade e experiência de autoria:

1. **Risco de Corrupção por Mutação Direta de Arquivos pelo MCP (Regra 10)**:
   Permitir que agentes de IA e o servidor MCP sobrescrevam diretamente arquivos `.md` versionados no repositório de código elimina a rastreabilidade e a soberania humana sobre a base de código. Se o MCP puder alterar `.md` sem aprovação humana prévia, especificações técnicas, ADRs e documentações podem ser descaracterizadas silenciosamente.
   
2. **Fragilidade de Caminhos Locais Absolutos (Regra 11)**:
   Registrar caminhos absolutos do sistema operacional (como `D:\repository\my-memory\...` ou `C:\Users\Felipe\...`) nas notas, banco de dados e metadados quebra completamente a portabilidade. Quando o repositório ou o banco é migrado para outra máquina, para um servidor Linux ou para um ambiente de CI/CD, os caminhos tornam-se inválidos, quebrando links do grafo e consultas. O MCP deve receber apenas o caminho base da raiz do Cérebro (`cerebro_path`), e todo o restante deve ser resolvido relativamente.

3. **Desacoplamento do Cérebro (Obsidian Vault) e Autoria Markdown Filesystem-First**:
   O Cérebro Central de conhecimento requer autonomia em relação ao código da aplicação, com sincronização em nuvem via repositório privado no GitHub (estilo Obsidian Git). Simultaneamente, a visualização no frontend oferece um ambiente de escrita ergonômico *filesystem-first* (Editor Markdown), com visualização lado a lado (*split view*), atalhos de Markdown, controle de frontmatter e um diálogo de configurações protegido por autenticação (PIN/senha mestre) para proteger credenciais de API e GitHub PAT.

---

## Goals

- [ ] **G-01 (Imutabilidade pelo MCP)**: O servidor MCP e ferramentas de escrita nunca modificam diretamente arquivos `.md` do código-fonte do repositório; em vez disso, criam notas de proposta no PostgreSQL (Cérebro) referenciando os arquivos relativos.
- [ ] **G-02 (Caminhos Relativos)**: Todos os caminhos de arquivos (`path`) no banco de dados, wikilinks, metadados e consultas são estritamente relativos à raiz do repositório ou do vault.
- [ ] **G-03 (Configuração Dinâmica do MCP)**: O MCP é configurado exclusivamente com a raiz do Cérebro (`cerebro_path`), completando os caminhos relativos em tempo de execução via `filepath.Join(cerebroPath, relPath)`.
- [ ] **G-04 (Nomenclatura Unificada)**: O termo "Cofre Central" é substituído formalmente por "Cérebro" (*Brain* / *Obsidian Vault*) no Go, na CLI, no MCP e na interface React.
- [ ] **G-05 (Editor Markdown na Viewer)**: A rota `/notes` da viewer oferece editor Markdown com alternância entre Leitura, Split View (Live Preview sincronizado com `@tanstack/markdown` e wikilinks) e Editor puro, com atalhos de formatação e suporte à criação de novas notas.
- [ ] **G-06 (Autenticação para Configurações)**: O diálogo de configurações sensíveis (GitHub PAT, repositório remoto, permissões MCP) na viewer é protegido por autenticação mestre via PIN.
- [ ] **G-07 (Integração Obsidian Git)**: Modelagem e configurações preparadas para sincronização com repositório privado no GitHub via Fine-Grained PAT (`Contents: Read and write`).

---

## Out of Scope

| Item | Motivo |
| :--- | :--- |
| Deletar ADRs e specs anteriores | Usuário determinou explicitamente postergar a deleção ("depois a deleção para depois"). |
| Cliente Git nativo reescrito em Go | A sincronização Git remota aproveita a infraestrutura do Git local e convenção Obsidian Git / Git CLI. |
| Alterar banco de dados principal | SQLite e PostgreSQL (pgvector) continuam como engines vigentes conforme ADR-001 e ADR-040. |
| Editor WYSIWYG complexo (Rich Text) | A filosofia Markdown filesystem-first e Obsidian é baseada em texto puro (`.md`), não conteúdo HTML opaco. |

---

## Assumptions & Open Questions

| Premissa | Escolha Adotada | Racional | Confirmada? |
| :--- | :--- | :--- | :--- |
| Como o MCP propõe mudanças | Nota de proposta no PostgreSQL (Cérebro) com metadados de referência | Garante zero mutação direta de `.md` sem revisão humana prévia. | Sim (Regra 10) |
| Formato de caminhos | `docs/adr/001-sqlite.md` (relativo ao repo) | Portabilidade universal entre Windows, Linux e CI/CD. | Sim (Regra 11) |
| Proteção de credenciais no frontend | PIN local persistido em store segura | Impede que visualizadores não-autorizados alterem credenciais do GitHub. | Sim |
| Limite de bundle size da viewer | $\le 163.840$ bytes (160 kB gzip -9) | Mantém o quality gate de frontend sem bibliotecas infladas. | Sim (Quality Gate 8) |

Open questions: none.

---

## User Stories

### P1: Imutabilidade de Markdown pelo MCP e Criação de Propostas ⭐ MVP

**User Story**: Como engenheiro de software e proprietário do repositório, quero que o MCP nunca sobrescreva diretamente os arquivos `.md` do código-fonte, mas sim registre propostas de alteração no PostgreSQL (Cérebro), para que eu possa revisar e aprovar mudanças com total rastreabilidade.

**Acceptance Criteria**:
1. **WHEN** an AI agent or client invokes a write operation targeting existing repository Markdown files via MCP, **THE SYSTEM SHALL NOT** overwrite the physical `.md` source file on the disk directly.
2. **WHEN** a change to repository `.md` files is proposed via MCP, **THE SYSTEM SHALL** create a proposal note in the PostgreSQL database (scope `repo_central` / Cérebro).
3. **WHERE** a proposal note is generated, **THE SYSTEM SHALL** include references to the targeted repository file paths in repository-relative format (e.g., `target_files: ["docs/adr/001-sqlite.md"]`).
4. **WHERE** a proposal note is rendered in the viewer frontend, **THE SYSTEM SHALL** display an explicit visual banner indicating that the note is a change proposal requiring human review.

---

### P2: Portabilidade Universal e Resolução de Caminhos Relativos ⭐ MVP

**User Story**: Como desenvolvedor trabalhando em múltiplos computadores (Windows, Linux, macOS) e pipelines de CI, quero que todos os caminhos no banco de dados e metadados sejam relativos à raiz do repositório, para que o grafo de conhecimento e links nunca quebrem ao mudar de ambiente.

**Acceptance Criteria**:
1. **WHERE** any file path is indexed, linked, or returned by MCP tools or CLI, **THE SYSTEM SHALL** persist and expose paths strictly relative to the repository root (e.g., `docs/adr/069-imutabilidade.md`).
2. The system SHALL NOT store or persist absolute operating system drive paths (such as `D:\...` or `C:\...`) in SQLite or PostgreSQL tables.
3. **WHEN** the MCP server is initialized, **THE SYSTEM SHALL** accept only the root directory of the Cérebro (`cerebro_path`), and resolve relative file locations dynamically using runtime path joining (`filepath.Join(cerebroPath, relPath)`).

---

### P3: Editor de Notas Markdown com Split View no Frontend

**User Story**: Como usuário da viewer do My-Memory, quero um ambiente de edição Markdown completo na rota `/notes`, com visualização lado a lado (split view), atalhos de Markdown e visualização ao vivo com wikilinks, para que eu possa consultar, redigir e atualizar notas com máxima ergonomia.

**Acceptance Criteria**:
1. **WHEN** navigating to `/notes`, **THE SYSTEM SHALL** provide a view mode toggle between "Leitura" (read-only rendered view), "Split" (side-by-side editor and live preview), and "Editor" (full-width source editor).
2. **WHILE** the user types in the Markdown textarea in "Split" mode, **THE SYSTEM SHALL** render the live preview simultaneously with preprocessed clickable `[[wikilinks]]`.
3. **WHERE** the user clicks formatting toolbar buttons (Bold, Italic, H1, H2, Bullet List, Task List, Blockquote, Wikilink, Callout, Code Block), **THE SYSTEM SHALL** insert the corresponding Markdown syntax at the cursor position without page reload.
4. **WHEN** the user presses `Ctrl+S` or `Cmd+S`, or clicks the "Salvar" button, **THE SYSTEM SHALL** invoke `memory_write_note` and refresh the TanStack Query cache automatically.
5. **WHEN** the user clicks "Nova Nota", **THE SYSTEM SHALL** open a modal allowing creation of a new Markdown document with repository-relative path, title, category taxonomy (resource, memory, skill), and initial tags.

---

### P4: Diálogo de Configurações Protegido por PIN

**User Story**: Como mantenedor do Cérebro, quero que o acesso às configurações sensíveis (GitHub PAT, repositório remoto, sincronização e permissões) na interface web seja protegido por autenticação mestre por PIN, para que usuários sem autorização não possam visualizar ou modificar meus tokens e segredos.

**Acceptance Criteria**:
1. **WHEN** the user opens the "Configurações" dialog, **THE SYSTEM SHALL** require entering an administrative PIN before revealing sensitive settings.
2. **IF** the entered PIN does not match the configured master PIN, **THEN THE SYSTEM SHALL** display an error message and keep configuration fields hidden.
3. **WHEN** authenticated with the correct PIN, **THE SYSTEM SHALL** display the settings form allowing configuration of GitHub repository URL, Fine-Grained Personal Access Token (PAT), target branch, auto-sync toggle, and PIN change.
4. **WHEN** the user clicks "Bloquear e Sair", **THE SYSTEM SHALL** clear the authentication session immediately.

---

### P5: Nomenclatura Cérebro e Integração Obsidian Git

**User Story**: Como usuário do ecossistema Obsidian, quero que o repositório central seja formalmente nomeado como "Cérebro" e preparado para sincronização via repositório privado no GitHub, para manter paridade com o Obsidian Git e centralizar meu conhecimento global.

**Acceptance Criteria**:
1. The system SHALL display the label "Cérebro (Obsidian)" and "Cérebro Central" across the Go backend, CLI, MCP tools, and React frontend in place of "Cofre Central".
2. **WHERE** repository scopes are listed in the viewer sidebar or graph routes, **THE SYSTEM SHALL** categorize the global vault under "Cérebro (Obsidian)" (scope `central`) and code under "Repositório Local" (scope `repo`).

---

## Requirement Traceability

| Requirement ID | Acceptance Criteria | Component / Path | Status |
| :--- | :--- | :--- | :--- |
| REQ-01 | P1 AC1, P1 AC2, P1 AC3, P1 AC4 | `internal/mcp/writer_handlers.go`, `AGENTS.md`, `viewer/src/routes/notes.tsx` | implementing |
| REQ-02 | P2 AC1, P2 AC2, P2 AC3 | `cmd/mem/main.go`, `internal/mcp/writer_handlers.go` | implementing |
| REQ-03 | P3 AC1, P3 AC2, P3 AC3, P3 AC4, P3 AC5 | `viewer/src/routes/notes.tsx`, `viewer/src/lib/wikilinks.ts` | implementing |
| REQ-04 | P4 AC1, P4 AC2, P4 AC3, P4 AC4 | `viewer/src/store/auth-store.ts`, `viewer/src/components/settings-dialog.tsx` | implementing |
| REQ-05 | P5 AC1, P5 AC2 | `cmd/mem/main.go`, `viewer/src/components/app-sidebar.tsx`, `viewer/src/routes/graph.tsx` | implementing |
