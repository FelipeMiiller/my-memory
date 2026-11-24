# ADR-069: Imutabilidade de Markdown pelo MCP, Resolução de Caminhos Relativos e Cérebro no GitHub

- **Data**: 2026-11-24
- **Status**: Aceito
- **Decisores**: Equipe My-Memory
- **Tags**: architecture, mcp, brain, github, obsidian, frankmd, portability, security

## Contexto e Declaração do Problema

Durante a evolução do My-Memory como *Repository Brain* integrado a agentes de IA via Model Context Protocol (MCP), identificamos três desafios arquiteturais críticos:

1. **Risco de Mutação Direta de Arquivos pelo MCP:** Permitir que ferramentas de IA sobrescrevam diretamente arquivos `.md` versionados no repositório de código elimina a rastreabilidade humana e pode corromper a documentação viva ou specs sem revisão prévia.
2. **Fragilidade de Caminhos Absolutos entre Ambientes:** Caminhos locais absolutos do sistema operacional (ex.: `D:\repository\...` ou `C:\Users\Felipe\...`) são efêmeros e variam entre computadores, sistemas operacionais (Windows vs. Linux/macOS) e ambientes de CI/CD, quebrando links no grafo e integridade dos índices.
3. **Desacoplamento do Conhecimento Global ("Cérebro"):** O repositório central de conhecimento (anteriormente denominado "Cofre Central") necessita de um ciclo de vida independente do código da aplicação, com sincronização em nuvem segura, portabilidade e compatibilidade com ferramentas consolidadas como o Obsidian Git e a filosofia *filesystem-first* do FrankMD (Akita on Rails).

## Forças e Princípios Norteadores

- **Filesystem como Fonte Canônica da Verdade (Inspiração FrankMD):** Zero *database lock-in*. O arquivo `.md` físico no disco é o dono do conteúdo. O banco de dados relacional e vetorial (PostgreSQL + pgvector) atua estritamente como camada de aceleração de busca semântica, TurboQuant e grafo de conexões.
- **Portabilidade Total:** O repositório e o cérebro devem funcionar de forma idêntica em qualquer máquina sem alterações no banco ou nas notas.
- **Revisão Humana de Alterações Propostas por IA:** O MCP não deve alterar código ou documentação silenciosamente; deve formular propostas rastreáveis.
- **Sincronização Nativa via Git (Inspiração Obsidian Git):** Versionamento histórico atômico, compatibilidade com múltiplos dispositivos e controle via repositório privado no GitHub.

## Opções Consideradas

- **Opção A (Status Quo anterior):** O MCP grava diretamente nos `.md` do repositório local; caminhos podiam carregar raízes absolutas locais; sincronização manual.
- **Opção B (Lock-in em Banco de Dados):** Centralizar todas as notas e propostas apenas dentro de tabelas do PostgreSQL sem arquivos `.md` físicos correspondentes.
- **Opção C (Híbrido Desacoplado: Propostas no Cérebro, Caminhos Relativos e Cérebro no GitHub) ✅**:
  1. O MCP é imutável em relação aos arquivos `.md` do repositório de código — cria notas de proposta no PostgreSQL (Cérebro) referenciando os arquivos relativos.
  2. Todos os caminhos armazenados são estritamente relativos à raiz do repositório ou do cérebro.
  3. A configuração do MCP recebe apenas o caminho base da raiz do cérebro (`cerebro_path`), completando o restante em tempo de execução.
  4. O Cérebro é versionado em repositório GitHub privado dedicado, com sincronização inspirada no Obsidian Git.
  5. O frontend oferece editor completo com *live preview* split-screen e painel de configurações protegido por autenticação (PIN/senha mestre).

## Decisão Tomada

Adotamos a **Opção C**.

### Detalhamento das Decisões:

1. **Imutabilidade dos `.md` do Repositório pelo MCP:**
   - O servidor MCP **não sobrescreve diretamente** arquivos `.md` que residam no código-fonte ou documentação versionada do projeto.
   - Em vez disso, o MCP cria uma **Nota de Proposta / Revisão** armazenada no PostgreSQL (escopo do Cérebro, `repo_central`), registrando:
     - Os caminhos relativos dos arquivos `.md` que necessitam de alteração (ex.: `docs/adr/001-sqlite.md`).
     - A justificativa, o contexto da mudança e a proposta de conteúdo ou diff.
   - No frontend, essa proposta é exibida como uma nota com referências clicáveis para aprovação e aplicação pelo desenvolvedor humano.

2. **Caminhos Estritamente Relativos e Raiz Configurável:**
   - Todo e qualquer caminho de arquivo registrado no banco, metadados, wikilinks e tags **deve ser estritamente relativo** (ex.: `docs/adr/059-spa.md`, `internal/mcp/server.go`).
   - A configuração do MCP define unicamente o diretório raiz do Cérebro (`cerebro_path`). O MCP resolve o caminho físico absoluto em tempo de execução via `filepath.Join(cerebroPath, relativePath)`. Ao mudar de máquina, altera-se apenas uma linha de configuração.

3. **Renomeação de "Cofre Central" para "Cérebro" (*Brain*):**
   - A nomenclatura oficial da memória global persistente passa de "Cofre Central" para **"Cérebro"** (ou *Cérebro Central* / *Obsidian Vault*).

4. **Sincronização com GitHub Privado (Padrão Obsidian Git):**
   - O Cérebro é mantido como um repositório Git local conectado a um repositório remoto privado no GitHub.
   - Sincronização via commits periódicos/atômicos e push remoto através de Fine-Grained Personal Access Token (PAT) com escopo `Contents: Read and write`.

5. **Editor Web Completo no Frontend (Filosofia FrankMD):**
   - A viewer React oferece na rota `/notes` um ambiente completo de autoria: modo split com preview em tempo real, atalhos de Markdown, controle de frontmatter e criação de novas notas atômicas gravadas no disco e reindexadas cirurgicamente no PostgreSQL.

6. **Camada de Autenticação para Configurações:**
   - O gerenciamento de credenciais sensíveis (GitHub PAT, URL do repositório, PIN de segurança, parâmetros do MCP) na viewer é protegido por autenticação mestre via PIN/chave de acesso.

## Consequências

### Consequências Positivas
- **Integridade da Base de Código:** Agentes de IA geram propostas fundamentadas sem risco de corrupção ou perda de histórico acidental nos arquivos do repositório.
- **Portabilidade Total:** O repositório e o banco de dados podem ser migrados entre diferentes computadores (Windows, Linux, macOS) e CI sem quebra de caminhos.
- **Sincronização e Backup Confiáveis:** O histórico do Cérebro fica seguro no GitHub privado com compatibilidade nativa com o Obsidian no desktop e mobile.
- **Experiência de Uso Aprimorada:** O desenvolvedor ganha um editor web moderno, rápido e sem dependência exclusiva de editores externos.

### Consequências Negativas e Mitigações
- **Etapa Manual de Aplicação:** Alterações propostas pelo MCP dependem de revisão humana para consolidação no arquivo final (mitigação: interface clara no frontend destacando os arquivos e o diff proposto).
- **Gerenciamento de Credencial GitHub:** Exige a criação de um PAT no GitHub (mitigação: armazenamento seguro isolado com proteção por PIN na interface).

## Links e Referências

- **[[AGENTS.md]]**: Regras 10 e 11 de conduta para Agentes de IA.
- **[[.agents/rules/repo-relative-paths-and-mcp-immutability.md]]**: Regra canônica de imutabilidade e caminhos relativos.
- **Inspirações Externas:**
  - [FrankMD (akitaonrails/FrankMD)](https://github.com/akitaonrails/FrankMD): Arquitetura *filesystem-first*, zero *database lock-in* e edição Markdown ao vivo.
  - [Obsidian Git](https://github.com/denolehs/obsidian-git): Sincronização automática de notas Markdown via Git.
- **ADRs Relacionados:**
  - [ADR-005: Markdown com [[Wikilinks]] como Entrada e Grafo Humano](docs/adr/005-markdown-com-wikilinks.md)
  - [ADR-016: Configuração Declarativa e Auto-Scoping de Vault](docs/adr/016-configuracao-declarativa.md)
  - [ADR-040: Configuração Global Única e Precedência de Storage](docs/adr/040-config-global-unica.md)
  - [ADR-059: SPA React/Vite em viewer Servida pelo MCP](docs/adr/059-spa-react-vite-em-viewer-servida-pelo-mcp.md)
  - [ADR-068: Descontinuação de HTML no Go e Centralização no React](docs/adr/068-descontinuacao-de-html-no-go-e-centralizacao-no-react.md)
