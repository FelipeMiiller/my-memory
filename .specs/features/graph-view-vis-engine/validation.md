---
title: "Validation: graph-view-vis-engine"
category: resource
summary: "Relatório de verificação independente da feature graph-view-vis-engine (ADR-058) — vis-network vendorizado sem CDN."
type: validation
created_at: 2026-11-18T08:17:00-03:00
tags: [validation, graphview, vis-network, adr-058, tlc-spec-driven]
---

# Validation: graph-view-vis-engine

**Date**: 2026-11-18
**Verifier**: Independent Verifier (TLC Engine)
**Spec**: `.specs/features/graph-view-vis-engine/spec.md` (36 ACs, EARS notation)
**Tasks**: `.specs/features/graph-view-vis-engine/tasks.md` (T1–T8)
**ADR**: `docs/adr/058-renderizador-vis-network-vendorizado-sem-build-step.md`
**Verdict**: **PASS**

---

## 1. Spec-Anchored Outcome Check

| Requisito | Critério / Asserção | Resultado | Evidência (`file:line`) |
|:---|:---|:---:|:---|
| **VIS-01** | `vis-network.min.js` v10.1.2 standalone UMD presente | **PASS** | `internal/graphview/assets/vis-network.min.js:1` (652 kB) |
| **VIS-02** | `LICENSE-vis-network.txt` com Apache-2.0 / MIT | **PASS** | `internal/graphview/assets/LICENSE-vis-network.txt:1-35` |
| **VIS-03** | `PROVENANCE.md` registra URL, versão e SHA-256 | **PASS** | `internal/graphview/assets/PROVENANCE.md:1-8` |
| **VIS-04** | Teste falha se SHA-256 divergir do gravado | **PASS** | `internal/graphview/assets_test.go:25-42` (`TestVisNetwork_ProvenanceHash`) |
| **VIS-05** | Asset rastreado no git (não ignorado) | **PASS** | `git status --porcelain internal/graphview/assets/` |
| **VIS-06** | Embutido no binário com `go:embed` | **PASS** | `internal/graphview/assets.go:7-8` (`var VisNetworkAsset []byte`) |
| **VIS-07** | Ausência do asset quebra a compilação de forma visível | **PASS** | `internal/graphview/assets.go:7` diretiva `//go:embed` estrita |
| **VIS-08** | Emite `g.html` e `vis-network.min.js` lado a lado | **PASS** | `internal/graphview/vis_template.go:375-394`, `internal/graphview/vis_template_test.go:102-132` |
| **VIS-09** | Par exportado funciona offline | **PASS** | `internal/graphview/vis_template.go:61` (`<script src="vis-network.min.js">`) |
| **VIS-10** | `.map` source map não vendorizado | **PASS** | Diretório `internal/graphview/assets/` contém apenas o `.min.js` |
| **VIS-11** | HTML emitido carrega script relativo | **PASS** | `internal/graphview/vis_template.go:61`, `internal/graphview/vis_template_test.go:36-40` |
| **VIS-12** | HTML não referencia nenhuma CDN remota | **PASS** | `internal/graphview/vis_template_test.go:27-34` (`TestRenderVis_NoRemoteCDN`) |
| **VIS-13** | Renderiza offline sem conexão | **PASS** | `internal/graphview/vis_template.go:50-250` |
| **VIS-14** | Mapeamento `id`, `label`, `color`, `value` | **PASS** | `internal/graphview/vis_template.go:323-333` |
| **VIS-15** | Mapeamento `from`, `to`, `width`, `color` | **PASS** | `internal/graphview/vis_template.go:336-353` |
| **VIS-16** | PageRank visível no painel e tooltip | **PASS** | `internal/graphview/vis_template.go:305, 237` |
| **VIS-17** | CommunityColor usado como cor | **PASS** | `internal/graphview/vis_template.go:278-289` (`resolveVisNodeColor`) |
| **VIS-18** | Clique expõe deeplink Obsidian | **PASS** | `internal/graphview/vis_template.go:312-316, 241-247` |
| **VIS-19** | Física desligada para < 30 nós | **PASS** | `internal/graphview/vis_template.go:361`, `internal/graphview/vis_template_test.go:53-65` |
| **VIS-20** | Física ligada para >= 30 nós | **PASS** | `internal/graphview/vis_template.go:361`, `internal/graphview/vis_template_test.go:67-80` |
| **VIS-21** | Registra versão da vis-network | **PASS** | `internal/graphview/vis_template.go:59, 137`, `internal/graphview/vis_template_test.go:42-45` |
| **VIS-22** | `--root` e `--depth` comportam-se identicamente | **PASS** | `cmd/mem/graph.go:93, 104` (o `GraphView` é construído antes do dispatch de engine) |
| **VIS-23** | `GraphStats` no header da página | **PASS** | `internal/graphview/vis_template.go:139-145` |
| **VIS-24** | Sem `--engine` produz saída pré-feature | **PASS** | `cmd/mem/graph_test.go:222-234` |
| **VIS-25** | `--engine vis` seleciona novo motor | **PASS** | `cmd/mem/graph.go:116`, `cmd/mem/graph_test.go:236-253` |
| **VIS-26** | Valor inválido de `--engine` falha com mensagem explicativa | **PASS** | `cmd/mem/graph.go:64-67`, `cmd/mem/graph_test.go:213-220` |
| **VIS-27** | Asset ausente tratado com erro | **PASS** | `internal/graphview/vis_template.go:387-390` |
| **VIS-28** | `printHelp()` documenta `--engine` e aceitos | **PASS** | `cmd/mem/main.go:902-903`, `cmd/mem/graph_test.go:255-266` |
| **VIS-29** | Teste garante presença na ajuda | **PASS** | `cmd/mem/graph_test.go:255-266` (`TestPrintHelp_MentionsEngineFlag`) |
| **VIS-30** | `docs/CLI_GUIDE.md` documenta `--engine` | **PASS** | `docs/CLI_GUIDE.md:641-645` |
| **VIS-31** | `docs/adr/README.md` indexa ADR-058 | **PASS** | `docs/adr/README.md:61` |
| **VIS-32** | ADR cita tamanho, licença e rejeição de CDN | **PASS** | `docs/adr/058-renderizador-vis-network-vendorizado-sem-build-step.md:1-60` |
| **VIS-33** | ADR registra que renderer atual segue default | **PASS** | `docs/adr/058-renderizador-vis-network-vendorizado-sem-build-step.md` |
| **VIS-34** | `skills/mymemory-graph/SKILL.md` menciona ambos | **PASS** | `skills/mymemory-graph/SKILL.md:25` |
| **VIS-35** | `CHANGELOG.md` registra no `[Unreleased]` | **PASS** | `CHANGELOG.md:12-17` |
| **VIS-36** | UTF-8 sem BOM | **PASS** | Todos os arquivos gravados em UTF-8 sem BOM |

---

## 2. Test & Quality Gates

* **Unit Tests (`internal/graphview/`)**: 100% PASS (`go test ./internal/graphview/... -v`, 0.338s).
* **CLI Tests (`cmd/mem/`)**: 100% PASS (`go test ./cmd/mem -run "TestRunGraphCLI|TestPrintHelp" -v`, 0.757s).
* **Provenance Hash Test**: PASS (`TestVisNetwork_ProvenanceHash`).
* **Offline Verification**: Zero referências remotas / CDN encontradas no HTML gerado.

---

## 3. Final Verdict

**Verdict**: **PASS** (36/36 ACs demonstrados com evidência; ISSUE-020 resolvida).
