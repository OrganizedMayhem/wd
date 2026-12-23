# Graph Report - wd  (2026-12-23)

## Corpus Check
- cluster-only mode — file stats not available

## Summary
- 131 nodes · 366 edges · 14 communities (7 shown, 7 thin omitted)
- Extraction: 89% EXTRACTED · 11% INFERRED · 0% AMBIGUOUS · INFERRED: 42 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `8e705120`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- CLI Integration Tests
- Warp Point Store & Fuzz Tests
- CI, Release & Product Concepts
- Show, Ls, Path & Point Lookup
- Open Command & Platform Openers
- Root & Add Commands
- Pages Graph Publishing
- Program Entry
- Go Module
- Store Tests & Addcd
- Windows Directory Opener

## God Nodes (most connected - your core abstractions)
1. `Store` - 19 edges
2. `runWD()` - 14 edges
3. `tempDir()` - 14 edges
4. `runShellWrapperSuite()` - 13 edges
5. `completeWarpPoint()` - 12 edges
6. `writeWarpConfig()` - 10 edges
7. `newStore()` - 8 edges
8. `getWarpPoint()` - 7 edges
9. `addPoint()` - 7 edges
10. `CI build job` - 6 edges

## Surprising Connections (you probably didn't know these)
- `Cross-platform build matrix (linux/darwin/windows x amd64/arm64)` --conceptually_related_to--> `wd (warp directory)`  [INFERRED]
  .github/workflows/ci.yml → README.md
- `TestWDHelperProcess()` --calls--> `Execute()`  [EXTRACTED]
  main_test.go → cmd/root.go
- `main()` --calls--> `Execute()`  [EXTRACTED]
  main.go → cmd/root.go
- `CI build job` --semantically_similar_to--> `Release build job`  [INFERRED] [semantically similar]
  .github/workflows/ci.yml → .github/workflows/release.yml
- `CI checksums job` --semantically_similar_to--> `Release publish job (checksums + GitHub release)`  [INFERRED] [semantically similar]
  .github/workflows/ci.yml → .github/workflows/release.yml

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **CI pipeline: test -> build -> checksums** — _github_workflows_ci_test, _github_workflows_ci_build, _github_workflows_ci_checksums [EXTRACTED 1.00]
- **Release pipeline: validate-tag -> build -> release** — _github_workflows_release_validate_tag, _github_workflows_release_build, _github_workflows_release_release_job [EXTRACTED 1.00]
- **wd shell integration (wrapper, completion, fzf picker)** — readme_shell_wrapper, readme_tab_completion, readme_fzf_picker [INFERRED 0.85]

## Communities (14 total, 7 thin omitted)

### Community 0 - "CLI Integration Tests"
Cohesion: 0.24
Nodes (25): completions(), helperEnv(), lastLine(), runShellWrapperSuite(), runWD(), runWDFailure(), tempDir(), TestAddcdStoresAbsolutePath() (+17 more)

### Community 1 - "Warp Point Store & Fuzz Tests"
Cohesion: 0.22
Nodes (8): Store, FuzzStoreLoad(), FuzzStorePutRoundTrip(), TestStoreLoadsLongLines(), TestStoreRejectsLineBreaks(), TestStorePutReplacesExistingPoint(), TestStoreRemoveAndCleanWriteConsistentConfig(), WarpPoint

### Community 2 - "CI, Release & Product Concepts"
Cohesion: 0.18
Nodes (17): CI build job, CI checksums job, CI Workflow, Cross-platform build matrix (linux/darwin/windows x amd64/arm64), CI security job (Trivy scan), CI test job (vet + race tests, OS matrix), Trivy filesystem scan, Release build job (+9 more)

### Community 4 - "Show, Ls, Path & Point Lookup"
Cohesion: 0.21
Nodes (4): completeWarpPoint(), getWarpPoint(), sameDir(), newStore()

### Community 5 - "Open Command & Platform Openers"
Cohesion: 0.43
Nodes (3): openDir(), openDir(), runOpener()

### Community 8 - "Pages Graph Publishing"
Cohesion: 0.67
Nodes (3): Pages deploy job (stage graphify-out site), graphify-out outputs (graph.html, graph.json, GRAPH_REPORT.md), Pages Workflow

### Community 9 - "Program Entry"
Cohesion: 0.67
Nodes (3): Execute(), main(), TestWDHelperProcess()

## Knowledge Gaps
- **5 isolated node(s):** `github.com/OrganizedMayhem/wd`, `Trivy filesystem scan`, `mfaerevaag/wd zsh plugin`, `Pages Workflow`, `graphify-out outputs (graph.html, graph.json, GRAPH_REPORT.md)`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 24 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **7 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Store` connect `Warp Point Store & Fuzz Tests` to `CLI Integration Tests`, `Rm & Version Commands`, `Show, Ls, Path & Point Lookup`, `Shell Init & Cobra Wiring`, `Root & Add Commands`, `Store Tests & Addcd`, `Clean & List Commands`?**
  _High betweenness centrality (0.063) - this node is a cross-community bridge._
- **What connects `github.com/OrganizedMayhem/wd`, `Trivy filesystem scan`, `mfaerevaag/wd zsh plugin` to the rest of the system?**
  _5 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Why does `completeWarpPoint()` connect `Show, Ls, Path & Point Lookup` to `Warp Point Store & Fuzz Tests`, `Rm & Version Commands`, `Open Command & Platform Openers`, `Shell Init & Cobra Wiring`, `Root & Add Commands`?**
  _High betweenness centrality (0.034) - this node is a cross-community bridge._