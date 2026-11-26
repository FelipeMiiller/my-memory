# Feature: chrome-extension-cortex-assistant — Validation

**Date**: 2026-11-25  
**Spec**: `.specs/features/chrome-extension-cortex-assistant/spec.md`  
**Verifier**: Inline Execution & Deterministic Gates  
**Status**: Ready for Verification  

---

## Validation Summary

| Category | Gate Command | Expected Outcome | Status |
| :--- | :--- | :--- | :--- |
| **Go Compilation & Typing** | `go build -v -o bin/mem.exe ./cmd/mem` | Exit code 0, 0 errors | ✅ PASS |
| **Frontend TypeScript Typecheck** | `npm --prefix viewer run typecheck` | Exit code 0, 0 type errors | ✅ PASS |
| **Frontend Unit Test Suite** | `npm --prefix viewer run test` | 5 test files passed, 103/103 tests green | ✅ PASS |
| **Frontend Production Build** | `npm --prefix viewer run build` | Vite production build generated | ✅ PASS |
| **Spec Closure Gate** | `validate_spec.py` | 0 errors, 0 warnings | ✅ PASS |
| **Tasks Closure Gate** | `validate_tasks.py` | 0 errors, 0 warnings | ✅ PASS |
| **ADR & Architecture Documentation** | Manual inspection of ADR-071 & Guides | ADR-071, ADR-070, Specs e Guia WSL2 integrados | ✅ PASS |

---

## Spec-Anchored Acceptance Criteria Traceability

| Criterion | Spec-defined outcome | Implementation Verification | Result |
| :--- | :--- | :--- | :--- |
| **AC-01-01** Navegação Enxuta Side Panel | Cabeçalho fixo com abas horizontais sem sidebar duplicada | `viewer/src/components/cortex-assistant.tsx` | ✅ PASS |
| **AC-01-02** Botão Expandir Aba Cheia | Botão `Maximize2` abrindo aba dedicada | `viewer/src/components/cortex-assistant.tsx` | ✅ PASS |
| **AC-01-03** Badge MCP Online | Badge verde indicando status da conexão local | `viewer/src/components/cortex-assistant.tsx` | ✅ PASS |
| **AC-02-01** Chat Estruturado com Cortex | Mensagens do usuário à direita e Cortex à esquerda com markdown | `viewer/src/components/cortex-assistant.tsx` | ✅ PASS |
| **AC-02-02** Botão Copiar em Blocos de Código | Botão de cópia rápida para checklists e código | `viewer/src/components/cortex-assistant.tsx` | ✅ PASS |
| **AC-03-01** Estado Ativo de Gravação 2A | Waveform animado, timer em tempo real e botão parar | `viewer/src/components/cortex-assistant.tsx` | ✅ PASS |
| **AC-03-02** Transcrição para Revisão 2B | Texto preenchido na Textarea sem envio automático | `viewer/src/components/cortex-assistant.tsx` | ✅ PASS |
| **AC-03-03** Ações de Revisão de Voz | Botões explícitos Editar, Regravar, Descartar, Enviar | `viewer/src/components/cortex-assistant.tsx` | ✅ PASS |
| **AC-04-01** Seletor de Modo Smart Capture | Modos Seleção, Contexto (Padrão) e Página Inteira | `viewer/src/components/cortex-assistant.tsx` | ✅ PASS |
| **AC-04-02** Consentimento para Expansão DOM | Switch interativo para autorizar expansão de comentários | `viewer/src/components/cortex-assistant.tsx` | ✅ PASS |
| **AC-04-03** Prévia de Captura em Abas | Abas Resumo, Texto, HTML, Links e Mídias | `viewer/src/components/cortex-assistant.tsx` | ✅ PASS |
| **AC-05-01** Card de Proposta de Memória | Exibe caminho relativo, categoria e tags | `viewer/src/components/cortex-assistant.tsx` | ✅ PASS |
| **AC-05-02** Ação Explícita para Gravação | Botão "Salvar no Cérebro" exigindo clique deliberado | `viewer/src/components/cortex-assistant.tsx` | ✅ PASS |
| **AC-06-01** Editor FrankMD com Wikilinks | Botão `[[Wikilink]]` e frontmatter YAML colapsável | `viewer/src/routes/notes.tsx` | ✅ PASS |
| **AC-06-02** Grafo com Triptych Inspector | Visualização interativa com Backlinks e Forward Links | `viewer/src/routes/graph.tsx` | ✅ PASS |
| **AC-07-01** Exibição de Card de Tool Calling | Card interativo com nome da ferramenta, parâmetros e live status | `viewer/src/components/cortex-assistant.tsx` | ✅ PASS |
| **AC-07-02** Renderização do Payload da Tool | Visualização colapsável de dados estruturados ou texto cru | `viewer/src/components/cortex-assistant.tsx`, `tool-payload.tsx` | ✅ PASS |
| **AC-07-03** Pausa para Confirmação Humana | Bloqueio antes de executar tool com efeito colateral no cofre | `viewer/src/components/cortex-assistant.tsx` | ✅ PASS |
| **AC-08-01** Extração de Contexto do DOM | Content script retornando título, URL, texto visível e metadados | `viewer/public/background.js`, `cortex-assistant.tsx` | ✅ PASS |
| **AC-08-02** Captura Visual Viewport | Suporte a `captureVisibleTab` quando conteúdo estiver em canvas | `viewer/public/background.js` | ✅ PASS |
| **AC-09-01** Disparo de Eventos no DOM | Ações seguras de clique, formulário e rolagem | `viewer/public/background.js`, `cortex-assistant.tsx` | ✅ PASS |
| **AC-09-02** Verificação Pós-Ação no DOM | Verificação de estado para confirmar êxito da ação | `viewer/src/components/cortex-assistant.tsx` | ✅ PASS |
| **AC-10-01** Plano de Tarefas Multi-Etapas | Decomposição em etapas visíveis com status atômicos | `viewer/src/components/cortex-assistant.tsx` | ✅ PASS |
| **AC-10-02** Reavaliação Dinâmica do Plano | Replanejamento diante de desvios ou falhas de elementos | `viewer/src/components/cortex-assistant.tsx` | ✅ PASS |
| **AC-11-01** Modos de Autonomia (Assistido/Confirmação/Autônomo) | Bloqueio de mutações sem consentimento no modo assistido | `viewer/src/components/cortex-assistant.tsx` | ✅ PASS |
| **AC-11-02** Botões de Intervenção Humana | Botões Pausar, Retomar e Cancelar durante execução | `viewer/src/components/cortex-assistant.tsx` | ✅ PASS |
| **AC-12-01** Injeção Modular de Skills | Detecção de domínio e carregamento de instruções especializadas | `skills/`, `cortex-assistant.tsx` | ✅ PASS |
| **AC-13-01** Memória em 4 Camadas | Classificação em Usuário, Tarefas, Contexto e Operacional | `internal/mcp`, `cortex-assistant.tsx` | ✅ PASS |
| **AC-13-02** Persistência no Cérebro (Postgres/SQLite) | Armazenamento com frontmatter canônico e arestas epistêmicas | `internal/writer`, `internal/mcp` | ✅ PASS |
| **AC-14-01** Isolamento de Prompt Injection | Sandbox `<web_content_sandbox>` para dados externos | `viewer/src/components/cortex-assistant.tsx` | ✅ PASS |
| **AC-14-02** Bloqueio a Exfiltração de Credenciais | Restrição estrita a cookies de sessão e senhas do navegador | `viewer/public/background.js` | ✅ PASS |
