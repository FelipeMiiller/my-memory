---
title: "Regra: Imutabilidade de Markdown pelo MCP e Caminhos Relativos ao Repositório"
category: memory
summary: "O servidor MCP não sobrescreve arquivos .md do repositório; cria notas de proposta no PostgreSQL (Cérebro). Caminhos de arquivos devem ser estritamente relativos à raiz do repositório para garantir portabilidade entre computadores."
tags: [rules, mcp, immutability, portability, relative-paths, postgres, brain]
---

# Regra: Imutabilidade de Markdown pelo MCP e Caminhos Relativos

## 1. Imutabilidade dos Arquivos Markdown do Repositório

O servidor MCP e os Agentes de IA atuando no repositório **NÃO DEVEM** modificar ou sobrescrever diretamente os arquivos `.md` que residem no código-fonte ou documentação versionada do repositório.

### Como as alterações devem ser tratadas:
- O MCP deve criar uma **Nota de Proposta / Revisão** armazenada no **PostgreSQL (no repositório `repo_central` / Cérebro)**.
- Essa nota deve conter:
  1. A lista explícita dos arquivos `.md` do repositório referenciados (usando caminhos relativos ao repositório).
  2. O motivo da alteração e o contexto epistêmico.
  3. O conteúdo proposto ou *diff* sugerido.
- A nota fica visível no frontend como uma nota do Cérebro com referências ativas para os arquivos que precisam de revisão pelo desenvolvedor humano.

---

## 2. Caminhos Estritamente Relativos ao Repositório

**Nunca utilize caminhos absolutos do sistema operacional local** (como `D:\repository\my-memory\...` ou `C:\Users\Felipe\...` ou `/home/user/...`).

### Motivo:
- Caminhos absolutos são locais e voláteis: mudam de um computador para outro, entre Windows, Linux e macOS, e quebram no CI/CD.
- Usar caminhos relativos à raiz do repositório garante portabilidade total da base de conhecimento e integridade dos nós do grafo.

### Padrão Obrigatório:
- ✅ **Correto:** `docs/adr/001-sqlite.md`, `internal/mcp/server.go`, `viewer/src/routes/notes.tsx`
- ❌ **Proibido:** `D:/repository/my-memory/docs/adr/001-sqlite.md`, `C:\Users\Felipe\docs\nota.md`
