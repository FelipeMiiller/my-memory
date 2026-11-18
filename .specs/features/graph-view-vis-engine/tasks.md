# Tasks: graph-view-vis-engine

**Spec**: `.specs/features/graph-view-vis-engine/spec.md`
**Design**: `.specs/features/graph-view-vis-engine/design.md`
**Status**: Complete

---

## Phase 1: Asset Vendorization & Embedding

- [x] **T1: Vendor asset, license and provenance** `internal/graphview/assets/`
  - Vendor `vis-network.min.js` (10.1.2 standalone UMD, 652 kB)
  - Vendor `LICENSE-vis-network.txt` (dual Apache-2.0 / MIT)
  - Write `PROVENANCE.md` with source URL, version, retrieval date and SHA-256
  - Requirements: VIS-01, VIS-02, VIS-03, VIS-05, VIS-10

- [x] **T2: Embedded asset accessor and hash verification test** `internal/graphview/assets.go`
  - Use `//go:embed assets/vis-network.min.js` in `internal/graphview/assets.go`
  - Create test `TestVisNetwork_ProvenanceHash` verifying file hash matches `PROVENANCE.md`
  - Requirements: VIS-04, VIS-06, VIS-07

---

## Phase 2: Vis Renderer Implementation

- [x] **T3: Implement `vis_template.go`** `internal/graphview/vis_template.go`
  - Map `GraphView` to vis dataset (nodes, edges, colors, radii, PageRank, communities)
  - Enforce physics rules: disabled for < 30 nodes, enabled for >= 30 nodes
  - Expose deep links via `internal/deeplink` on node click
  - Include version tag and `GraphStats`
  - Zero-node handling (informative message, no blank canvas)
  - `ExportVis(gv *GraphView, outputPath string)` writing both HTML and asset side-by-side
  - Requirements: VIS-08, VIS-09, VIS-11..VIS-23

- [x] **T4: Vis renderer unit tests** `internal/graphview/vis_template_test.go`
  - Test offline safety (no external CDN references)
  - Test node and edge property mappings
  - Test physics auto threshold (< 30 nodes vs >= 30 nodes)
  - Test export writes both HTML and `.js` asset side-by-side

---

## Phase 3: CLI Flag & Integration

- [x] **T5: Wire `--engine` flag in CLI** `cmd/mem/graph.go`
  - Add `--engine` flag accepting `"default"` and `"vis"` (default: `"default"`)
  - Fail with exit code != 0 on invalid engine value
  - Invoke `ExportVis` when engine is `"vis"`, `ExportHTML` when `"default"`
  - Update `printHelp()` in `cmd/mem/main.go`
  - Requirements: VIS-24..VIS-29

- [x] **T6: CLI integration tests** `cmd/mem/graph_test.go`
  - Test `--engine default` produces pre-feature output
  - Test `--engine vis` exports pair of files
  - Test invalid `--engine foo` returns error with expected message
  - Test `printHelp()` contains `--engine` and both options

---

## Phase 4: Documentation & Governance

- [x] **T7: Update documentation and ADR index**
  - Update `docs/CLI_GUIDE.md` documenting `--engine`
  - Update `skills/mymemory-graph/SKILL.md`
  - Update `docs/adr/README.md` updating ADR-058 status to Implementado
  - Update `CHANGELOG.md`
  - Update `.specs/ISSUES.md` marking ISSUE-020 as resolved
  - Requirements: VIS-30..VIS-36

- [x] **T8: Verification & Promotion** `.specs/features/graph-view-vis-engine/validation.md`
  - Execute independent verification report
