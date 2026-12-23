# Graph Report - wd  (2026-12-23)

## Corpus Check
- Corpus is ~9,152 words - fits in a single context window. You may not need a graph.

## Summary
- 131 nodes · 342 edges · 11 communities (7 shown, 4 thin omitted)
- Extraction: 92% EXTRACTED · 8% INFERRED · 0% AMBIGUOUS · INFERRED: 28 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Community Hubs (Navigation)
- CLI Integration Tests
- Warp Point Store & Fuzz Tests
- CI, Release & Product Concepts
- Clean, List & Show Commands
- Platform Directory Opener
- Root Command & Shell Init
- Completion & Open Command
- Pages Graph Publishing
- Program Entry
- Go Module

## God Nodes (most connected - your core abstractions)
1. `Store` - 19 edges
2. `runWD()` - 14 edges
3. `tempDir()` - 14 edges
4. `runShellWrapperSuite()` - 13 edges
5. `completeWarpPoint()` - 11 edges
6. `writeWarpConfig()` - 10 edges
7. `CI build job` - 6 edges
8. `Release build job` - 6 edges
9. `wd (warp directory)` - 6 edges
10. `newStore()` - 6 edges

## Surprising Connections (you probably didn't know these)
- `Cross-platform build matrix (linux/darwin/windows x amd64/arm64)` --conceptually_related_to--> `wd (warp directory)`  [INFERRED]
  .github/workflows/ci.yml → README.md
- `CI build job` --semantically_similar_to--> `Release build job`  [INFERRED] [semantically similar]
  .github/workflows/ci.yml → .github/workflows/release.yml
- `CI checksums job` --semantically_similar_to--> `Release publish job (checksums + GitHub release)`  [INFERRED] [semantically similar]
  .github/workflows/ci.yml → .github/workflows/release.yml
- `TestWDHelperProcess()` --calls--> `Execute()`  [EXTRACTED]
  main_test.go → cmd/root.go
- `main()` --calls--> `Execute()`  [EXTRACTED]
  main.go → cmd/root.go

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **CI pipeline: test -> build -> checksums** — _github_workflows_ci_test, _github_workflows_ci_build, _github_workflows_ci_checksums [EXTRACTED 1.00]
- **Release pipeline: validate-tag -> build -> release** — _github_workflows_release_validate_tag, _github_workflows_release_build, _github_workflows_release_release_job [EXTRACTED 1.00]
- **wd shell integration (wrapper, completion, fzf picker)** — readme_shell_wrapper, readme_tab_completion, readme_fzf_picker [INFERRED 0.85]

## Communities (11 total, 4 thin omitted)

### Community 0 - "CLI Integration Tests"
Cohesion: 0.24
Nodes (25): completions(), helperEnv(), lastLine(), runShellWrapperSuite(), runWD(), runWDFailure(), tempDir(), TestAddcdStoresAbsolutePath() (+17 more)

### Community 1 - "Warp Point Store & Fuzz Tests"
Cohesion: 0.17
Nodes (10): Store, FuzzStoreLoad(), FuzzStorePutRoundTrip(), TestStoreLoadsLongLines(), TestStoreRejectsLineBreaks(), TestStoreLoadRejectsMalformedConfig(), TestStorePutReplacesExistingPoint(), TestStoreRemoveAndCleanWriteConsistentConfig() (+2 more)

### Community 2 - "CI, Release & Product Concepts"
Cohesion: 0.18
Nodes (17): CI build job, CI checksums job, CI Workflow, Cross-platform build matrix (linux/darwin/windows x amd64/arm64), CI security job (Trivy scan), CI test job (vet + race tests, OS matrix), Trivy filesystem scan, Release build job (+9 more)

### Community 4 - "Clean, List & Show Commands"
Cohesion: 0.23
Nodes (3): getWarpPoint(), sameDir(), newStore()

### Community 5 - "Platform Directory Opener"
Cohesion: 0.28
Nodes (4): openDir(), openDir(), runOpener(), openDir()

### Community 8 - "Pages Graph Publishing"
Cohesion: 0.67
Nodes (3): Pages deploy job (stage graphify-out site), graphify-out outputs (graph.html, graph.json, GRAPH_REPORT.md), Pages Workflow

### Community 9 - "Program Entry"
Cohesion: 0.67
Nodes (3): Execute(), main(), TestWDHelperProcess()

## Knowledge Gaps
- **5 isolated node(s):** `Pages Workflow`, `graphify-out outputs (graph.html, graph.json, GRAPH_REPORT.md)`, `Trivy filesystem scan`, `mfaerevaag/wd zsh plugin`, `github.com/OrganizedMayhem/wd`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 24 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **4 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Store` connect `Warp Point Store & Fuzz Tests` to `CLI Integration Tests`, `Add, Ls, Path, Rm & Version Commands`, `Clean, List & Show Commands`, `Root Command & Shell Init`?**
  _High betweenness centrality (0.098) - this node is a cross-community bridge._
- **What connects `Pages Workflow`, `graphify-out outputs (graph.html, graph.json, GRAPH_REPORT.md)`, `Trivy filesystem scan` to the rest of the system?**
  _5 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Why does `completeWarpPoint()` connect `Completion & Open Command` to `Add, Ls, Path, Rm & Version Commands`, `Clean, List & Show Commands`, `Platform Directory Opener`, `Root Command & Shell Init`?**
  _High betweenness centrality (0.032) - this node is a cross-community bridge._