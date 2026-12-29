# Graph Report - wg-out-change  (2026-12-29)

## Corpus Check
- 84 files · ~82,560 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 2 file(s) not represented in the graph (top: (none) 2)

## Summary
- 938 nodes · 3913 edges · 32 communities (22 shown, 10 thin omitted)
- Extraction: 79% EXTRACTED · 21% INFERRED · 0% AMBIGUOUS · INFERRED: 838 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `646757f7`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- Agent Guide & Conventions
- State, Data & Control Channel
- Run Session & Rotation
- Config Profile & Routes
- Status, Recovery & Testing
- FR-011 Rekonsiliasi sesi basi
- CLI Errors & Exit Codes
- Help & Read-Only Access
- Compatibility & CI Matrix
- Operator Role & Packaging
- Fake
- daemon_test.go
- newFixture
- testing.T
- cli/config.go
- Route
- config/config_test.go
- steps
- wg-out-change
- Error
- time.Time
- Error
- context.Context
- NetshRunner
- .BlockHost
- state/control.go
- Daemon
- RunSession
- wgshift
- Error
- shellExecuteInfo
- Error

## God Nodes (most connected - your core abstractions)
1. `newFixture()` - 55 edges
2. `Daemon` - 49 edges
3. `testConfig()` - 46 edges
4. `testRoute()` - 43 edges
5. `invokeWithOpts()` - 39 edges
6. `ConfigPath()` - 34 edges
7. `fixture` - 30 edges
8. `saveConfig()` - 30 edges
9. `Load()` - 29 edges
10. `baseConfig()` - 28 edges

## Surprising Connections (you probably didn't know these)
- `Migrasi dari Skema Lama` --references--> `RunSession`  [INFERRED]
  README.md → internal/state/session.go
- `Path data (Linux /var/lib, Windows ProgramData, flag --data-dir)` --semantically_similar_to--> `Direktori data (/var/lib, %ProgramData%, --data-dir)`  [INFERRED] [semantically similar]
  AGENTS.md → docs/product/PRD.md
- `Aturan Output CLI (gaya terminal, warna token, status berlabel)` --conceptually_related_to--> `Aturan mode warna (TTY, NO_COLOR, TERM bukan dumb)`  [INFERRED]
  AGENTS.md → docs/product/DESIGN.md
- `Aturan Output CLI (gaya terminal, warna token, status berlabel)` --conceptually_related_to--> `Prompt konfirmasi reset [y/N]`  [INFERRED]
  AGENTS.md → docs/product/DESIGN.md
- `T-000 Agent setup (Graphify, karpathy-guidelines)` --references--> `Graphify (graf pengetahuan repo)`  [EXTRACTED]
  docs/product/TASKS.md → AGENTS.md

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Alur reset pool dan rekonsiliasi sesi basi** — docs_product_prd_fr_003, docs_product_prd_fr_010, docs_product_prd_fr_011, docs_product_prd_e_03, docs_product_prd_e_04 [EXTRACTED 1.00]
- **Alur setup config, run, dan rotasi sesi** — docs_product_prd_fr_001, docs_product_prd_fr_002, docs_product_prd_fr_004, docs_product_prd_fr_007, docs_product_prd_fr_008 [EXTRACTED 1.00]
- **Sistem gaya output terminal, blok error, dan QA visual** — docs_product_design_style_terminal, docs_product_design_color_rules, docs_product_design_error_block, agents_cli_output_rules, docs_product_design_cli_visual_qa [INFERRED 0.85]

## Communities (32 total, 10 thin omitted)

### Community 0 - "Agent Guide & Conventions"
Cohesion: 0.12
Nodes (25): AGENTS.md — wg-out-change, Agent Tooling, Aturan Output CLI (gaya terminal, warna token, status berlabel), Perintah build, vet, gofmt, test, integration, cross-compile, Graphify (graf pengetahuan repo), karpathy-guidelines (think before coding, simplicity, surgical, goal-driven), Jangan (Prohibitions), Struktur Proyek (cmd, internal/cli, config, pool, state, runner, daemon) (+17 more)

### Community 1 - "State, Data & Control Channel"
Cohesion: 0.12
Nodes (23): Konvensi Implementasi (error berkode, exec tanpa shell, tulis atomik, owned_routes), Path data (Linux /var/lib, Windows ProgramData, flag --data-dir), API-07 rotate, API-09 reset, Penulisan atomik temp + fsync + rename, config_fingerprint (SHA-256 ruang alamat), Direktori data (/var/lib, %ProgramData%, --data-dir), E-03 PoolState (+15 more)

### Community 2 - "Run Session & Rotation"
Cohesion: 0.13
Nodes (23): Baris event run (time= level= event=), API-06 run, E-01 Config, Event log run (§15), FR-003 Alokasi alamat IPv6 dan penandaan terpakai, FR-004 Sesi run: penerapan route dan alamat, FR-006 Penegakan hak administrator/root, FR-007 Rotasi otomatis berbasis interval (+15 more)

### Community 3 - "Config Profile & Routes"
Cohesion: 0.18
Nodes (13): API-01 config set, API-02 config show, API-03 config route add, API-04 config route remove, API-05 config route list, E-02 RouteConfig, FR-001 Profil konfigurasi persisten, FR-002 Pengelolaan route persisten (+5 more)

### Community 4 - "Status, Recovery & Testing"
Cohesion: 0.48
Nodes (7): T-007 Sesi run end-to-end, T-101 Timer rotasi otomatis, T-102 Kanal kontrol rotate, T-103 Perintah status, T-104 Perintah reset, T-105 Rekonsiliasi sesi basi, T-106 Pilot 7 hari dan dokumentasi

### Community 5 - "FR-011 Rekonsiliasi sesi basi"
Cohesion: 0.29
Nodes (7): API-08 status, FR-009 Status sesi dan pool, FR-011 Rekonsiliasi sesi basi, NFR-003 Pemulihan sesi basi, R-5 Proses mati mendadak meninggalkan state tidak sinkron, Rekonsiliasi sesi basi, S-04 Status

### Community 10 - "Fake"
Cohesion: 0.10
Nodes (6): tokenStub, alreadyAbsent(), TestFakeRunner_BlockHost_FR012(), New(), New(), Fake

### Community 11 - "daemon_test.go"
Cohesion: 0.12
Nodes (9): main(), openCodeStats, openCodeTokens, tokenResult, Run(), TestDispatchVersionAndHelp(), openCodeTokenUsage(), parseOpenCodeTokenUsage() (+1 more)

### Community 12 - "newFixture"
Cohesion: 0.10
Nodes (74): controlClaimPath(), TestControl_FR008_MalformedOversizedRejected(), TestControl_FR008_PoolExhaustedResponse(), TestControl_FR008_RotateInProgressRejected(), TestControl_FR008_RotateRepeated(), TestControl_FR008_ShuttingDownAndCleanup(), waitTestGone(), waitTestResponse() (+66 more)

### Community 13 - "testing.T"
Cohesion: 0.06
Nodes (106): TestReset_CleansStaleOwnedHosts_FR012(), TestReset_StaleHostCleanupFailure_FR012(), acquireLock(), assertTreeUnchanged(), baseConfig(), invokeWithOpts(), newTestSession(), poolFor() (+98 more)

### Community 14 - "cli/config.go"
Cohesion: 0.05
Nodes (91): commandContext, EventField, Level, runOptions, Style, SummaryRow, TableColumn, Token (+83 more)

### Community 15 - "Route"
Cohesion: 0.17
Nodes (12): interfaceLUID(), netshRouteArgs(), routeExists(), TestNetshRouteArgs_T006(), routeArgs(), TestGatewayInjectionPayloads_NFR005(), TestRouteArgs_T005(), validateRoute() (+4 more)

### Community 16 - "config/config_test.go"
Cohesion: 0.07
Nodes (76): cliRun, Config, RouteConfig, SetInput, Error, TestBlockHost_AddListRemove_FR012(), TestBlockHost_ErrorsAndPermissions_FR012(), baseSetArgs() (+68 more)

### Community 17 - "steps"
Cohesion: 0.09
Nodes (29): runs-on, steps, runs-on, steps, strategy, jobs, build, integration (+21 more)

### Community 18 - "wg-out-change"
Cohesion: 0.13
Nodes (14): Block hosts IPv4, Build, Format Output dan Kode Keluar, Linux, Menjalankan sesi dan rotasi, Migrasi dari Skema Lama, Pengujian, Prasyarat (+6 more)

### Community 20 - "time.Time"
Cohesion: 0.07
Nodes (16): EmitFunc, fakeClock, fakeTimer, Field, fixture, Level, Options, recordedEvent (+8 more)

### Community 22 - "context.Context"
Cohesion: 0.13
Nodes (15): ctxSpyRunner, routeExists(), runIP(), TestIPRunner_DeleteAbsentMapsNotExist_T005(), netshAddrArgs(), TestNetshAddrArgs_T006(), addrArgs(), addressExists() (+7 more)

### Community 23 - "NetshRunner"
Cohesion: 0.22
Nodes (11): runNetsh(), TestNetshRunner_DeleteAbsentMapsNotExist_T006(), TestNetshRunner_ErrorWrapping_T006(), TestNetshRunner_ExecArgs_T006(), TestNetshRunner_RejectsUnsafeInputBeforeExec_T006(), commandError(), loopbackInterface(), requireInterface() (+3 more)

### Community 24 - ".BlockHost"
Cohesion: 0.22
Nodes (12): blockHost(), hostBlockLine(), readHostsForBlock(), resolveHostsTarget(), TestHostsBlock_AppendAndRemovePreservesUserContent_FR012(), TestHostsBlock_FollowsSymlink_FR012(), TestHostsBlock_InvalidHostAndContext_FR012(), TestHostsBlock_MissingFileAndNoTrailingNewline_FR012() (+4 more)

### Community 25 - "state/control.go"
Cohesion: 0.09
Nodes (25): readRotateResponse(), rotateErrorResponse(), rotateOKResponse(), validTimestamp(), writeControlResponseRetry(), errf(), writeFileAtomic(), writeJSONAtomic() (+17 more)

### Community 26 - "Daemon"
Cohesion: 0.20
Nodes (3): controlResult, Daemon, legacySubnetAddress()

### Community 27 - "RunSession"
Cohesion: 0.13
Nodes (13): validInterfaceName(), cloneRunSession(), ownedRouteFromConfig(), runnerRouteFromOwned(), DeleteRunSession(), SaveRunSession(), TestSession_Delete(), validRotationReason() (+5 more)

## Knowledge Gaps
- **45 isolated node(s):** `wgshift`, `Perintah build, vet, gofmt, test, integration, cross-compile`, `Jangan (Prohibitions)`, `Struktur Proyek (cmd, internal/cli, config, pool, state, runner, daemon)`, `Pinned Stack (Go 1.27.5, netip, JSON, os/exec, flock, x/sys)` (+40 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 115 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **10 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Daemon` connect `Daemon` to `Fake`, `daemon_test.go`, `newFixture`, `Route`, `config/config_test.go`, `time.Time`, `context.Context`, `state/control.go`, `RunSession`?**
  _High betweenness centrality (0.047) - this node is a cross-community bridge._
- **Are the 27 inferred relationships involving `newFixture()` (e.g. with `TestControl_FR008_MalformedOversizedRejected()` and `TestControl_FR008_PoolExhaustedResponse()`) actually correct?**
  _`newFixture()` has 27 INFERRED edges - model-reasoned connections that need verification._
- **What connects `wgshift`, `Perintah build, vet, gofmt, test, integration, cross-compile`, `Jangan (Prohibitions)` to the rest of the system?**
  _45 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `Agent Guide & Conventions` be split into smaller, more focused modules?**
  _Cohesion score 0.12 - nodes in this community are weakly interconnected._
- **Why does `RunSession` connect `RunSession` to `daemon_test.go`, `testing.T`, `wg-out-change`, `time.Time`, `Daemon`?**
  _High betweenness centrality (0.039) - this node is a cross-community bridge._
- **Are the 19 inferred relationships involving `testConfig()` (e.g. with `TestControl_FR008_MalformedOversizedRejected()` and `TestControl_FR008_PoolExhaustedResponse()`) actually correct?**
  _`testConfig()` has 19 INFERRED edges - model-reasoned connections that need verification._
- **Should `State, Data & Control Channel` be split into smaller, more focused modules?**
  _Cohesion score 0.11857707509881422 - nodes in this community are weakly interconnected._