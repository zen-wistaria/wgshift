# Graph Report - wgshift  (2026-12-30)

## Corpus Check
- 123 files · ~105,193 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 4 file(s) not represented in the graph (top: (none) 3, .syso 1)

## Summary
- 1164 nodes · 5678 edges · 50 communities (37 shown, 13 thin omitted)
- Extraction: 81% EXTRACTED · 19% INFERRED · 0% AMBIGUOUS · INFERRED: 1065 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `c1ad579c`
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
- RunSession
- FR-019 Pemetaan DNS per profil
- steps
- testing.T
- steps
- Urutan Pemakaian
- Error
- cli/config.go
- Error
- net/netip.Addr
- NewRunSession
- unblockHost
- NetshRunner
- Daemon
- fixture
- wgshift
- Server
- Error
- pool.Pool
- ControlMessage
- Config
- OwnedRoute
- Route
- Error
- openCodeTokenUsage
- shellExecuteInfo
- Error
- invokeWithOpts
- event.go
- TestIntegrationDNSWindows_FR019
- Route
- time.Time
- Set
- tty_windows.go
- os/exec.Cmd

## God Nodes (most connected - your core abstractions)
1. `newFixture()` - 62 edges
2. `Daemon` - 52 edges
3. `testConfig()` - 49 edges
4. `invokeWithOpts()` - 48 edges
5. `ConfigPath()` - 46 edges
6. `testRoute()` - 45 edges
7. `Config` - 41 edges
8. `Load()` - 41 edges
9. `runCLI()` - 37 edges
10. `saveConfig()` - 37 edges

## Surprising Connections (you probably didn't know these)
- `Migrasi dari Skema Lama` --references--> `RunSession`  [INFERRED]
  README.md → internal/state/session.go
- `runConfigMap()` --implements--> `API-18 config map add/remove/list`  [EXTRACTED]
  internal/cli/map.go → docs/product/PRD.md
- `runConfigMap()` --implements--> `FR-019 Pemetaan DNS per profil`  [EXTRACTED]
  internal/cli/map.go → docs/product/PRD.md
- `TestMap_FR019()` --tests--> `FR-019 Pemetaan DNS per profil`  [EXTRACTED]
  internal/cli/map_test.go → docs/product/PRD.md
- `readWireGuard()` --implements--> `FR-018 Impor dan siklus hidup WireGuard per profil`  [EXTRACTED]
  internal/config/wireguard.go → docs/product/PRD.md

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Alur reset pool dan rekonsiliasi sesi basi** — docs_product_prd_fr_003, docs_product_prd_fr_010, docs_product_prd_fr_011, docs_product_prd_e_03, docs_product_prd_e_04 [EXTRACTED 1.00]
- **Alur setup config, run, dan rotasi sesi** — docs_product_prd_fr_001, docs_product_prd_fr_002, docs_product_prd_fr_004, docs_product_prd_fr_007, docs_product_prd_fr_008 [EXTRACTED 1.00]
- **Sistem gaya output terminal, blok error, dan QA visual** — docs_product_design_style_terminal, docs_product_design_color_rules, docs_product_design_error_block, agents_cli_output_rules, docs_product_design_cli_visual_qa [INFERRED 0.85]

## Communities (50 total, 13 thin omitted)

### Community 0 - "Agent Guide & Conventions"
Cohesion: 0.12
Nodes (25): AGENTS.md — wg-out-change, Agent Tooling, Aturan Output CLI (gaya terminal, warna token, status berlabel), Perintah build, vet, gofmt, test, integration, cross-compile, Graphify (graf pengetahuan repo), karpathy-guidelines (think before coding, simplicity, surgical, goal-driven), Jangan (Prohibitions), Struktur Proyek (cmd, internal/cli, config, pool, state, runner, daemon) (+17 more)

### Community 1 - "State, Data & Control Channel"
Cohesion: 0.12
Nodes (23): Konvensi Implementasi (error berkode, exec tanpa shell, tulis atomik, owned_routes), Path data (Linux /var/lib, Windows ProgramData, flag --data-dir), API-07 rotate, API-09 reset, Penulisan atomik temp + fsync + rename, config_fingerprint (SHA-256 ruang alamat), Direktori data (/var/lib, %ProgramData%, --data-dir), E-03 PoolState (+15 more)

### Community 2 - "Run Session & Rotation"
Cohesion: 0.13
Nodes (23): Baris event run (time= level= event=), API-06 run, E-01 Config, Event log run (§15), FR-003 Alokasi alamat IPv6 dan penandaan terpakai, FR-004 Sesi start dan penerapan route dan alamat, FR-006 Penegakan hak administrator/root, FR-007 Rotasi otomatis berbasis interval (+15 more)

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
Cohesion: 0.12
Nodes (11): TestFakeRunner_ConcurrentCalls_T005(), TestFakeRunner_ConfiguredErrors_T005(), TestFakeRunner_ErrFuncPerCall_T005(), TestFakeRunner_InterfacesAndLoopbackOverride_T005(), TestFakeRunner_RecordsAndErrors_T005(), New(), New(), Call (+3 more)

### Community 11 - "daemon_test.go"
Cohesion: 0.14
Nodes (4): ProfileSelection, openCodeStats, openCodeTokens, tokenResult

### Community 12 - "newFixture"
Cohesion: 0.07
Nodes (90): FR-012 Block hosts IPv4 selama sesi aktif, FR-018 Impor dan siklus hidup WireGuard per profil, T-119 Impor .conf per profil dan kontrol tunnel Windows/Linux, T-120 Proxy DNS lokal, block A persis dan config map IPv4/IPv6, controlClaimPath(), TestControl_FR015_StopRequest(), TestControl_FR008_MalformedOversizedRejected(), TestControl_FR008_PoolExhaustedResponse() (+82 more)

### Community 13 - "RunSession"
Cohesion: 0.18
Nodes (9): cloneRunSession(), SaveRunSession(), validRotationReason(), validSessionState(), validActiveAddress(), validUnicastIPv6(), RotationReason, RunSession (+1 more)

### Community 14 - "FR-019 Pemetaan DNS per profil"
Cohesion: 0.36
Nodes (8): HostMap, API-18 config map add/remove/list, FR-019 Pemetaan DNS per profil, AddHostMap(), parseMap(), RemoveHostMap(), validateMaps(), validHost()

### Community 15 - "steps"
Cohesion: 0.10
Nodes (20): runs-on, steps, AUTHOR, GH_TOKEN, jobs, build, name, on (+12 more)

### Community 16 - "testing.T"
Cohesion: 0.06
Nodes (106): cliRun, TestBlockHost_AddCommaList_FR012(), TestBlockHost_AddListRemove_FR012(), TestBlockHost_ErrorsAndPermissions_FR012(), resolveProfile(), TestAbout_ShowsVersionAuthorLicense(), TestDispatchVersionAndHelp(), TestHelp_ConfigSetOptionsDetailed() (+98 more)

### Community 17 - "steps"
Cohesion: 0.09
Nodes (29): runs-on, steps, runs-on, steps, strategy, jobs, build, integration (+21 more)

### Community 18 - "Urutan Pemakaian"
Cohesion: 0.12
Nodes (16): Build, Filter IPv4 dan pemetaan DNS per profil, Impor WireGuard, Linux, Lisensi, Menjalankan sesi background, stop, dan rotasi, Migrasi dari Skema Lama, Pengujian (+8 more)

### Community 20 - "cli/config.go"
Cohesion: 0.06
Nodes (107): commandContext, EventField, Level, runOptions, Style, SummaryRow, TableColumn, Token (+99 more)

### Community 22 - "net/netip.Addr"
Cohesion: 0.20
Nodes (7): rules, applyDNS(), checkDNSManager(), systemDNS(), usesResolved(), systemDNS(), validGateway()

### Community 23 - "NewRunSession"
Cohesion: 0.23
Nodes (15): ErrorCode(), TestSession_LegacyMissingOwnedHosts_FR012(), TestSession_OwnedHosts_RoundTrip_FR012(), TestSession_OwnedHostsLimitAndValidate_FR012(), LoadRunSession(), NewRunSession(), testSession(), TestSession_Delete() (+7 more)

### Community 24 - "unblockHost"
Cohesion: 0.18
Nodes (9): hostBlockLine(), resolveHostsTarget(), TestHostsBlock_FollowsSymlink_FR012(), TestHostsBlock_InvalidHostAndContext_FR012(), TestLegacyHostsCleanup_FR012(), unblockHost(), validHost(), writeHostsFile() (+1 more)

### Community 25 - "NetshRunner"
Cohesion: 0.22
Nodes (11): runNetsh(), TestNetshRunner_DeleteAbsentMapsNotExist_T006(), TestNetshRunner_ErrorWrapping_T006(), TestNetshRunner_ExecArgs_T006(), TestNetshRunner_RejectsUnsafeInputBeforeExec_T006(), commandError(), loopbackInterface(), requireInterface() (+3 more)

### Community 26 - "Daemon"
Cohesion: 0.21
Nodes (5): Daemon, persistedError(), alreadyAbsent(), runnerRouteFromOwned(), DeleteRunSession()

### Community 27 - "fixture"
Cohesion: 0.14
Nodes (3): fixture, recordedEvent, tokenStub

### Community 30 - "Server"
Cohesion: 0.17
Nodes (8): Server, listen(), Start(), start(), TestRules_FR012_FR019(), TestUpstreamFailure_FR012(), wireGuardDNS(), tunnelManager

### Community 32 - "pool.Pool"
Cohesion: 0.17
Nodes (9): legacySubnetAddress(), errf(), netshAddrArgs(), TestNetshAddrArgs_T006(), addrArgs(), TestAddrArgs_T005(), TestValidInterfaceName_NFR005(), validateAddress() (+1 more)

### Community 33 - "ControlMessage"
Cohesion: 0.15
Nodes (28): controlResult, readControlResponse(), rotateOKResponse(), serveRotate(), writeControlResponseRetry(), writeFileAtomic(), MatchControlID(), NewControlID() (+20 more)

### Community 34 - "Config"
Cohesion: 0.26
Nodes (11): Config, RouteConfig, AddBlockedHost(), AddBlockedHosts(), AddRoute(), AddRoutes(), RemoveBlockedHost(), RemoveRoute() (+3 more)

### Community 35 - "OwnedRoute"
Cohesion: 0.32
Nodes (4): validRouteDestination(), validRouteGateway(), ownedRouteFromConfig(), OwnedRoute

### Community 37 - "Route"
Cohesion: 0.14
Nodes (18): routeExists(), runIP(), TestIPRunner_DeleteAbsentMapsNotExist_T005(), addressExists(), interfaceExists(), mapDeleteError(), startTunnel(), tunnelReady() (+10 more)

### Community 39 - "openCodeTokenUsage"
Cohesion: 0.67
Nodes (3): openCodeTokenUsage(), parseOpenCodeTokenUsage(), TestParseOpenCodeTokenUsage_FR013()

### Community 42 - "invokeWithOpts"
Cohesion: 0.08
Nodes (87): TestReset_CleansStaleOwnedHosts_FR012(), TestReset_StaleHostCleanupFailure_FR012(), acquireLock(), assertTreeUnchanged(), baseConfig(), invokeWithOpts(), newTestSession(), poolFor() (+79 more)

### Community 43 - "event.go"
Cohesion: 0.39
Nodes (4): Field, Level, formatEventValue(), writeEvent()

### Community 45 - "TestIntegrationDNSWindows_FR019"
Cohesion: 0.50
Nodes (4): TestIntegrationDNSWindows_FR019(), applyDNS(), dnsRuleNames(), nrpt()

### Community 48 - "Route"
Cohesion: 0.14
Nodes (12): ctxSpyRunner, routeFromOwned(), interfaceLUID(), netshRouteArgs(), routeExists(), TestNetshRouteArgs_T006(), routeArgs(), TestGatewayInjectionPayloads_NFR005() (+4 more)

### Community 50 - "time.Time"
Cohesion: 0.18
Nodes (10): EmitFunc, fakeClock, fakeTimer, Options, serveHarness, fixedNow(), formatRotateTimeout(), durationMillis() (+2 more)

### Community 51 - "Set"
Cohesion: 0.12
Nodes (17): SetInput, missingSetFlags(), rejectIfPoolInUse(), Set(), wrapWriteError(), writeFileAtomic(), writeJSONAtomic(), validInterfaceName() (+9 more)

### Community 56 - "tty_windows.go"
Cohesion: 0.38
Nodes (4): enableVirtualTerminal(), isTTYFile(), enableVirtualTerminal(), isTTYFile()

### Community 59 - "os/exec.Cmd"
Cohesion: 0.40
Nodes (4): configureDetached(), configureDetached(), hideWindow(), hideWindow()

## Knowledge Gaps
- **44 isolated node(s):** `wgshift`, `Perintah build, vet, gofmt, test, integration, cross-compile`, `Jangan (Prohibitions)`, `Struktur Proyek (cmd, internal/cli, config, pool, state, runner, daemon)`, `Pinned Stack (Go 1.27.5, netip, JSON, os/exec, flock, x/sys)` (+39 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 136 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **13 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `FR-018 Impor dan siklus hidup WireGuard per profil` connect `newFixture` to `Agent Guide & Conventions`, `State, Data & Control Channel`, `Config`, `Run Session & Rotation`, `Config Profile & Routes`, `FR-011 Rekonsiliasi sesi basi`, `testing.T`, `Set`, `Server`?**
  _High betweenness centrality (0.139) - this node is a cross-community bridge._
- **Are the 33 inferred relationships involving `newFixture()` (e.g. with `TestControl_FR015_StopRequest()` and `TestControl_FR008_MalformedOversizedRejected()`) actually correct?**
  _`newFixture()` has 33 INFERRED edges - model-reasoned connections that need verification._
- **What connects `wgshift`, `Perintah build, vet, gofmt, test, integration, cross-compile`, `Jangan (Prohibitions)` to the rest of the system?**
  _44 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `Agent Guide & Conventions` be split into smaller, more focused modules?**
  _Cohesion score 0.12 - nodes in this community are weakly interconnected._
- **Why does `Daemon` connect `Daemon` to `pool.Pool`, `ControlMessage`, `Config`, `state.Lock`, `Route`, `Fake`, `invokeWithOpts`, `daemon_test.go`, `RunSession`, `newFixture`, `Route`, `time.Time`, `fixture`, `.Serve`?**
  _High betweenness centrality (0.046) - this node is a cross-community bridge._
- **Should `State, Data & Control Channel` be split into smaller, more focused modules?**
  _Cohesion score 0.11857707509881422 - nodes in this community are weakly interconnected._
- **Why does `wg-out-change DESIGN v0.1` connect `Agent Guide & Conventions` to `State, Data & Control Channel`, `Run Session & Rotation`, `Config Profile & Routes`, `FR-011 Rekonsiliasi sesi basi`, `newFixture`?**
  _High betweenness centrality (0.043) - this node is a cross-community bridge._