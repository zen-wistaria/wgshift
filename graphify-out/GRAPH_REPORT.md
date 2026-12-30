# Graph Report - wgshift  (2026-12-30)

## Corpus Check
- cluster-only mode — file stats not available

## Summary
- 1110 nodes · 4925 edges · 40 communities (29 shown, 11 thin omitted)
- Extraction: 80% EXTRACTED · 20% INFERRED · 0% AMBIGUOUS · INFERRED: 967 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `5e39e000`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- Agent Guide & Conventions
- State, Data & Control Channel
- Run Session & Rotation
- Config Profile & Routes
- Status, Recovery & Testing
- E-03 PoolState
- CLI Errors & Exit Codes
- Help & Read-Only Access
- Compatibility & CI Matrix
- Operator Role & Packaging
- Fake
- daemon_test.go
- testing.T
- invokeWithOpts
- cli/config.go
- steps
- config/config_test.go
- steps
- Urutan Pemakaian
- Error
- render.go
- Error
- tunnelPath
- FR-006 Penegakan hak administrator/root
- runner/hosts_test.go
- pool.Pool
- Daemon
- time.Time
- wgshift
- io.Writer
- Error
- writeCLIError
- state/control.go
- tty_windows.go
- context.Context
- runner.go
- runConfigUse
- state/validate.go
- statusCommand

## God Nodes (most connected - your core abstractions)
1. `newFixture()` - 61 edges
2. `Daemon` - 52 edges
3. `testConfig()` - 49 edges
4. `ErrorCode()` - 49 edges
5. `invokeWithOpts()` - 48 edges
6. `testRoute()` - 45 edges
7. `ConfigPath()` - 45 edges
8. `saveConfig()` - 37 edges
9. `Load()` - 37 edges
10. `runCLI()` - 36 edges

## Surprising Connections (you probably didn't know these)
- `Migrasi dari Skema Lama` --references--> `RunSession`  [INFERRED]
  README.md → internal/state/session.go
- `TestTunnelLifecycle_FR018()` --tests--> `FR-018 Impor dan siklus hidup WireGuard per profil`  [EXTRACTED]
  internal/daemon/wireguard_test.go → docs/product/PRD.md
- `TestTunnelPreflight_FR018()` --tests--> `FR-018 Impor dan siklus hidup WireGuard per profil`  [EXTRACTED]
  internal/daemon/wireguard_test.go → docs/product/PRD.md
- `TestImport_FR018()` --tests--> `FR-018 Impor dan siklus hidup WireGuard per profil`  [EXTRACTED]
  internal/cli/wireguard_test.go → docs/product/PRD.md
- `readWireGuard()` --implements--> `FR-018 Impor dan siklus hidup WireGuard per profil`  [EXTRACTED]
  internal/config/wireguard.go → docs/product/PRD.md

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Alur reset pool dan rekonsiliasi sesi basi** — docs_product_prd_fr_003, docs_product_prd_fr_010, docs_product_prd_fr_011, docs_product_prd_e_03, docs_product_prd_e_04 [EXTRACTED 1.00]
- **Alur setup config, run, dan rotasi sesi** — docs_product_prd_fr_001, docs_product_prd_fr_002, docs_product_prd_fr_004, docs_product_prd_fr_007, docs_product_prd_fr_008 [EXTRACTED 1.00]
- **Sistem gaya output terminal, blok error, dan QA visual** — docs_product_design_style_terminal, docs_product_design_color_rules, docs_product_design_error_block, agents_cli_output_rules, docs_product_design_cli_visual_qa [INFERRED 0.85]

## Communities (40 total, 11 thin omitted)

### Community 0 - "Agent Guide & Conventions"
Cohesion: 0.11
Nodes (26): AGENTS.md — wg-out-change, Agent Tooling, Aturan Output CLI (gaya terminal, warna token, status berlabel), Perintah build, vet, gofmt, test, integration, cross-compile, Graphify (graf pengetahuan repo), karpathy-guidelines (think before coding, simplicity, surgical, goal-driven), Jangan (Prohibitions), Struktur Proyek (cmd, internal/cli, config, pool, state, runner, daemon) (+18 more)

### Community 1 - "State, Data & Control Channel"
Cohesion: 0.18
Nodes (14): Path data (Linux /var/lib, Windows ProgramData, flag --data-dir), API-07 rotate, Direktori data (/var/lib, %ProgramData%, --data-dir), E-04 RunSession, E-05 ControlMessage, FR-005 Penghentian bersih dan pelepasan sumber daya, FR-008 Rotasi manual lewat perintah rotate, M-1 Waktu rotasi manual <= 3 detik p95 (+6 more)

### Community 2 - "Run Session & Rotation"
Cohesion: 0.15
Nodes (17): Baris event run (time= level= event=), API-06 run, E-01 Config, Event log run (§15), FR-003 Alokasi alamat IPv6 dan penandaan terpakai, FR-004 Sesi start dan penerapan route dan alamat, FR-007 Rotasi otomatis berbasis interval, FR-018 Impor dan siklus hidup WireGuard per profil (+9 more)

### Community 3 - "Config Profile & Routes"
Cohesion: 0.20
Nodes (12): API-01 config set, API-02 config show, API-03 config route add, API-04 config route remove, API-05 config route list, E-02 RouteConfig, FR-001 Profil konfigurasi persisten, FR-002 Pengelolaan route persisten (+4 more)

### Community 4 - "Status, Recovery & Testing"
Cohesion: 0.33
Nodes (9): API-09 reset, FR-010 Reset pool terpakai, T-007 Sesi run end-to-end, T-101 Timer rotasi otomatis, T-102 Kanal kontrol rotate, T-103 Perintah status, T-104 Perintah reset, T-105 Rekonsiliasi sesi basi (+1 more)

### Community 5 - "E-03 PoolState"
Cohesion: 0.16
Nodes (14): Konvensi Implementasi (error berkode, exec tanpa shell, tulis atomik, owned_routes), API-08 status, Penulisan atomik temp + fsync + rename, config_fingerprint (SHA-256 ruang alamat), E-03 PoolState, FR-009 Status sesi dan pool, FR-011 Rekonsiliasi sesi basi, NFR-002 Keandalan (tulis atomik, crash-injection 100 iterasi) (+6 more)

### Community 10 - "Fake"
Cohesion: 0.10
Nodes (8): tokenStub, TestFakeRunner_BlockHost_FR012(), New(), New(), Call, Fake, Op, Runner

### Community 11 - "daemon_test.go"
Cohesion: 0.11
Nodes (19): shellExecuteInfo, ProfileSelection, openCodeStats, openCodeTokens, tokenResult, configureDetached(), configureDetached(), TestIsTTYFile_RegularAndNullNotTTY_FR014() (+11 more)

### Community 12 - "testing.T"
Cohesion: 0.05
Nodes (130): main(), Run(), TestAbout_ShowsVersionAuthorLicense(), TestDispatchVersionAndHelp(), TestHelp_ConfigSetOptionsDetailed(), TestHelp_RouteBlockOptionsDetailed(), TestSubcommandHelp(), TestRunEntry_ElevatesAdminCommand_FR014() (+122 more)

### Community 13 - "invokeWithOpts"
Cohesion: 0.08
Nodes (82): TestReset_CleansStaleOwnedHosts_FR012(), TestReset_StaleHostCleanupFailure_FR012(), acquireLock(), assertTreeUnchanged(), baseConfig(), invokeWithOpts(), newTestSession(), poolFor() (+74 more)

### Community 14 - "cli/config.go"
Cohesion: 0.29
Nodes (23): commandContext, parseFlags(), parseIntervalSeconds(), parseTokenThresholdMillions(), renderCommandError(), requireProfile(), routeSummaryRows(), runBlockAdd() (+15 more)

### Community 15 - "steps"
Cohesion: 0.10
Nodes (20): runs-on, steps, AUTHOR, GH_TOKEN, jobs, build, name, on (+12 more)

### Community 16 - "config/config_test.go"
Cohesion: 0.10
Nodes (68): cliRun, TestBlockHost_AddCommaList_FR012(), TestBlockHost_AddListRemove_FR012(), TestBlockHost_ErrorsAndPermissions_FR012(), baseSetArgs(), mustConfig(), runCLI(), snapshotFile() (+60 more)

### Community 17 - "steps"
Cohesion: 0.09
Nodes (29): runs-on, steps, runs-on, steps, strategy, jobs, build, integration (+21 more)

### Community 18 - "Urutan Pemakaian"
Cohesion: 0.12
Nodes (16): Block hosts IPv4, Build, Impor WireGuard, Linux, Lisensi, Menjalankan sesi background, stop, dan rotasi, Migrasi dari Skema Lama, Pengujian (+8 more)

### Community 20 - "render.go"
Cohesion: 0.12
Nodes (26): EventField, Level, Style, TableColumn, Token, formatEventValue(), ParseResetAnswer(), testColorStyle() (+18 more)

### Community 22 - "tunnelPath"
Cohesion: 0.19
Nodes (12): TestIntegrationTunnel_FR018(), TestTunnelWait_FR018(), tunnelPath(), waitTunnel(), preflightTunnel(), runWireGuard(), startTunnel(), stopTunnel() (+4 more)

### Community 23 - "FR-006 Penegakan hak administrator/root"
Cohesion: 0.29
Nodes (8): FR-006 Penegakan hak administrator/root, NFR-004 Keamanan hak akses (admin-only, 0700/0600), NFR-005 Keamanan input (validasi, tanpa shell), R-3 Perbedaan sintaks/nama interface netsh, R-7 Akun non-admin memodifikasi config/state, T-004 Paket pool dan sesi, T-005 Runner interface dan adapter Linux, T-006 Adapter Windows dan spike Q-1/Q-2

### Community 24 - "runner/hosts_test.go"
Cohesion: 0.22
Nodes (12): blockHost(), hostBlockLine(), readHostsForBlock(), resolveHostsTarget(), TestHostsBlock_AppendAndRemovePreservesUserContent_FR012(), TestHostsBlock_FollowsSymlink_FR012(), TestHostsBlock_InvalidHostAndContext_FR012(), TestHostsBlock_MissingFileAndNoTrailingNewline_FR012() (+4 more)

### Community 26 - "Daemon"
Cohesion: 0.08
Nodes (18): Daemon, routeFromOwned(), validHost(), validTimestamp(), persistedError(), alreadyAbsent(), cloneRunSession(), ownedRouteFromConfig() (+10 more)

### Community 27 - "time.Time"
Cohesion: 0.05
Nodes (39): Config, RouteConfig, SetInput, EmitFunc, fakeClock, fakeTimer, Field, fixture (+31 more)

### Community 29 - "io.Writer"
Cohesion: 0.16
Nodes (20): runOptions, aboutCommand(), extractDataDir(), extractOption(), extractProfile(), isTTYReader(), isTTYWriter(), runWith() (+12 more)

### Community 32 - "writeCLIError"
Cohesion: 0.24
Nodes (21): configErrorHint(), errorCode(), permissionDenied(), writeCLIError(), cleanupStaleSession(), resetCommand(), handleRotateResponse(), rotateCommand() (+13 more)

### Community 33 - "state/control.go"
Cohesion: 0.13
Nodes (30): controlResult, Error, readControlResponse(), rotateErrorResponse(), rotateOKResponse(), serveRotate(), TestRotate_SuccessPipeAndTTY(), writeControlResponseRetry() (+22 more)

### Community 35 - "tty_windows.go"
Cohesion: 0.38
Nodes (4): enableVirtualTerminal(), isTTYFile(), enableVirtualTerminal(), isTTYFile()

### Community 37 - "context.Context"
Cohesion: 0.15
Nodes (18): routeExists(), runIP(), TestIPRunner_DeleteAbsentMapsNotExist_T005(), runNetsh(), TestNetshRunner_DeleteAbsentMapsNotExist_T006(), TestNetshRunner_ErrorWrapping_T006(), TestNetshRunner_ExecArgs_T006(), TestNetshRunner_RejectsUnsafeInputBeforeExec_T006() (+10 more)

### Community 38 - "runner.go"
Cohesion: 0.09
Nodes (24): ctxSpyRunner, legacySubnetAddress(), interfaceLUID(), netshAddrArgs(), netshRouteArgs(), routeExists(), TestNetshAddrArgs_T006(), TestNetshRouteArgs_T006() (+16 more)

### Community 39 - "runConfigUse"
Cohesion: 0.26
Nodes (13): resolveProfile(), runConfigUse(), ListProfiles(), LoadSelectedProfile(), ProfileDataDir(), ProfilePath(), SaveSelectedProfile(), TestListProfiles_FR017() (+5 more)

### Community 43 - "statusCommand"
Cohesion: 0.23
Nodes (11): SummaryRow, formatInterval(), formatTokenThreshold(), writeConfigSummary(), TestSummaryRows_T002_NFR008(), WriteSummary(), configRouteRows(), derefAddress() (+3 more)

## Knowledge Gaps
- **45 isolated node(s):** `wgshift`, `Perintah build, vet, gofmt, test, integration, cross-compile`, `Jangan (Prohibitions)`, `Struktur Proyek (cmd, internal/cli, config, pool, state, runner, daemon)`, `Pinned Stack (Go 1.27.5, netip, JSON, os/exec, flock, x/sys)` (+40 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 138 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **11 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `FR-018 Impor dan siklus hidup WireGuard per profil` connect `Run Session & Rotation` to `Agent Guide & Conventions`, `State, Data & Control Channel`, `Config Profile & Routes`, `E-03 PoolState`, `testing.T`, `config/config_test.go`, `tunnelPath`, `time.Time`?**
  _High betweenness centrality (0.118) - this node is a cross-community bridge._
- **Are the 32 inferred relationships involving `newFixture()` (e.g. with `TestControl_FR015_StopRequest()` and `TestControl_FR008_MalformedOversizedRejected()`) actually correct?**
  _`newFixture()` has 32 INFERRED edges - model-reasoned connections that need verification._
- **What connects `wgshift`, `Perintah build, vet, gofmt, test, integration, cross-compile`, `Jangan (Prohibitions)` to the rest of the system?**
  _45 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `Agent Guide & Conventions` be split into smaller, more focused modules?**
  _Cohesion score 0.11384615384615385 - nodes in this community are weakly interconnected._
- **Why does `Daemon` connect `Daemon` to `state/control.go`, `context.Context`, `runner.go`, `Fake`, `daemon_test.go`, `testing.T`, `invokeWithOpts`, `time.Time`?**
  _High betweenness centrality (0.058) - this node is a cross-community bridge._
- **Should `Fake` be split into smaller, more focused modules?**
  _Cohesion score 0.10080645161290322 - nodes in this community are weakly interconnected._
- **Why does `fixture` connect `time.Time` to `writeCLIError`, `Fake`, `daemon_test.go`, `testing.T`, `invokeWithOpts`?**
  _High betweenness centrality (0.035) - this node is a cross-community bridge._