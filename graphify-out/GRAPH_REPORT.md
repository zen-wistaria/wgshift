# Graph Report - wgshift  (2026-12-31)

## Corpus Check
- 169 files · ~127,343 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 5 file(s) not represented in the graph (top: (none) 3, .syso 1, .iss 1)

## Summary
- 1468 nodes · 7222 edges · 58 communities (44 shown, 14 thin omitted)
- Extraction: 84% EXTRACTED · 16% INFERRED · 0% AMBIGUOUS · INFERRED: 1191 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `294a5be9`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- Agent Guide & Conventions
- FR-008 Rotasi manual lewat perintah rotate
- Run Session & Rotation
- Config Profile & Routes
- T-007 Sesi run end-to-end
- invokeWithOpts
- CLI Errors & Exit Codes
- Help & Read-Only Access
- Compatibility & CI Matrix
- Operator Role & Packaging
- Fake
- daemon_test.go
- daemon_test.go
- pool.Pool
- fixture
- build.py
- config/config_test.go
- steps
- Urutan Pemakaian
- Error
- cli/config.go
- saveConfig
- device
- ControlRequestPath
- unblockHost
- context.Context
- Daemon
- runWith
- wgshift
- net/netip.Addr
- state.RunSession
- TestBackgroundSession_SuccessEventsAndCleanStop
- context.Context
- event.go
- NewRunSession
- testing.T
- startTunnel
- E-03 PoolState
- Error
- nfpm.yaml
- shellExecuteInfo
- render.go
- FR-018 Impor dan siklus hidup WireGuard per profil
- New
- Load
- smoke.ps1
- testclock_test.go
- rules
- runWith
- maintenance.sh
- tty_windows.go
- LoadSelectedProfile
- OwnedRoute
- sync.Mutex
- os/exec.Cmd
- Baris event run (time= level= event=)

## God Nodes (most connected - your core abstractions)
1. `newFixture()` - 69 edges
2. `Daemon` - 67 edges
3. `testConfig()` - 56 edges
4. `invokeWithOpts()` - 54 edges
5. `Config` - 49 edges
6. `ConfigPath()` - 49 edges
7. `testRoute()` - 46 edges
8. `Load()` - 46 edges
9. `commandContext` - 42 edges
10. `writeCLIError()` - 42 edges

## Surprising Connections (you probably didn't know these)
- `runConfigMap()` --implements--> `API-18 config map add/remove/list`  [EXTRACTED]
  internal/cli/map.go → docs/product/PRD.md
- `TestRules_FR012_FR019()` --tests--> `FR-019 Pemetaan DNS per profil`  [EXTRACTED]
  internal/dnsproxy/proxy_test.go → docs/product/PRD.md
- `runConfigMap()` --implements--> `FR-019 Pemetaan DNS per profil`  [EXTRACTED]
  internal/cli/map.go → docs/product/PRD.md
- `readWireGuard()` --implements--> `FR-018 Impor dan siklus hidup WireGuard per profil`  [EXTRACTED]
  internal/config/wireguard.go → docs/product/PRD.md
- `TestImport_FR018()` --tests--> `FR-018 Impor dan siklus hidup WireGuard per profil`  [EXTRACTED]
  internal/cli/wireguard_test.go → docs/product/PRD.md

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Alur reset pool dan rekonsiliasi sesi basi** — docs_product_prd_fr_003, docs_product_prd_fr_010, docs_product_prd_fr_011, docs_product_prd_e_03, docs_product_prd_e_04 [EXTRACTED 1.00]
- **Alur setup config, run, dan rotasi sesi** — docs_product_prd_fr_001, docs_product_prd_fr_002, docs_product_prd_fr_004, docs_product_prd_fr_007, docs_product_prd_fr_008 [EXTRACTED 1.00]
- **Sistem gaya output terminal, blok error, dan QA visual** — docs_product_design_style_terminal, docs_product_design_color_rules, docs_product_design_error_block, agents_cli_output_rules, docs_product_design_cli_visual_qa [INFERRED 0.85]

## Communities (58 total, 14 thin omitted)

### Community 0 - "Agent Guide & Conventions"
Cohesion: 0.13
Nodes (23): AGENTS.md — wg-out-change, Agent Tooling, Aturan Output CLI (gaya terminal, warna token, status berlabel), Perintah build, vet, gofmt, test, integration, cross-compile, Graphify (graf pengetahuan repo), karpathy-guidelines (think before coding, simplicity, surgical, goal-driven), Jangan (Prohibitions), Struktur Proyek (cmd, internal/cli, config, pool, state, runner, daemon) (+15 more)

### Community 1 - "FR-008 Rotasi manual lewat perintah rotate"
Cohesion: 0.22
Nodes (9): Path data (Linux /var/lib, Windows ProgramData, flag --data-dir), API-07 rotate, Direktori data (/var/lib, %ProgramData%, --data-dir), E-05 ControlMessage, FR-008 Rotasi manual lewat perintah rotate, M-1 Waktu rotasi manual <= 3 detik p95, NFR-001 Performa (rotate <= 3 dtk p95), NFR-009 Privasi jaringan dan kunci WireGuard lokal (+1 more)

### Community 2 - "Run Session & Rotation"
Cohesion: 0.20
Nodes (14): E-01 Config, FR-003 Alokasi alamat IPv6 dan penandaan terpakai, FR-006 Penegakan hak administrator/root, NFR-004 Keamanan hak akses (admin-only, 0700/0600), NFR-005 Keamanan input (validasi, tanpa shell), NFR-010 Skalabilitas (64 route, hingga 2^32 subnet), Q-1 Apakah Windows menerima /62 dan /64 di loopback, R-1 Windows menolak alamat global IPv6 /62 di Loopback Pseudo-Interface (+6 more)

### Community 3 - "Config Profile & Routes"
Cohesion: 0.18
Nodes (13): API-01 config set, API-02 config show, API-03 config route add, API-04 config route remove, API-05 config route list, E-02 RouteConfig, FR-001 Profil konfigurasi persisten, FR-002 Pengelolaan route persisten (+5 more)

### Community 4 - "T-007 Sesi run end-to-end"
Cohesion: 0.27
Nodes (10): Prompt konfirmasi reset [y/N], API-09 reset, FR-010 Reset pool terpakai, S-05 Reset, T-101 Timer rotasi otomatis, T-102 Kanal kontrol rotate, T-103 Perintah status, T-104 Perintah reset (+2 more)

### Community 5 - "invokeWithOpts"
Cohesion: 0.15
Nodes (28): acquireLock(), assertTreeUnchanged(), invokeWithOpts(), selectProfile(), snapshotTree(), TestHelpStyle_API10(), TestHelpTopics_API10_FR014(), TestHelpUnknown_API10() (+20 more)

### Community 10 - "Fake"
Cohesion: 0.11
Nodes (9): TestFakeRunner_ConcurrentCalls_T005(), TestFakeRunner_ConfiguredErrors_T005(), TestFakeRunner_ErrFuncPerCall_T005(), TestFakeRunner_InterfacesAndLoopbackOverride_T005(), TestFakeRunner_RecordsAndErrors_T005(), New(), New(), Call (+1 more)

### Community 11 - "daemon_test.go"
Cohesion: 0.12
Nodes (11): trayClass, trayIcon, trayMessage, trayPoint, ProfileSelection, checkEuid(), CheckPrivilege(), TestPrivilege_NonAdminDenied() (+3 more)

### Community 12 - "daemon_test.go"
Cohesion: 0.06
Nodes (98): Error, openCodeStats, openCodeTokens, tokenResult, controlClaimPath(), TestControl_FR015_StopRequest(), TestControl_FR008_MalformedOversizedRejected(), TestControl_FR008_PoolExhaustedResponse() (+90 more)

### Community 13 - "pool.Pool"
Cohesion: 0.19
Nodes (3): errf(), isSHA256Hex(), Rotation

### Community 15 - "build.py"
Cohesion: 0.05
Nodes (36): env, AUTHOR, CGO_ENABLED, GH_REPO, GH_TOKEN, jobs, linux, publish (+28 more)

### Community 16 - "config/config_test.go"
Cohesion: 0.05
Nodes (111): cliRun, Config, HostMap, RouteConfig, SetInput, snapshot, API-18 config map add/remove/list, FR-019 Pemetaan DNS per profil (+103 more)

### Community 17 - "steps"
Cohesion: 0.09
Nodes (30): runs-on, steps, runs-on, steps, strategy, jobs, build, integration (+22 more)

### Community 18 - "Urutan Pemakaian"
Cohesion: 0.08
Nodes (24): Build dan rilis, Diagnosis dan pemulihan, DNS dan rute IPv6, Filter IPv4 dan pemetaan DNS per profil, Impor WireGuard, Instalasi, Layanan, tray, backup dan pembaruan, Linux (+16 more)

### Community 20 - "cli/config.go"
Cohesion: 0.26
Nodes (29): parseFlags(), parseIntervalSeconds(), parseTokenThresholdMillions(), permissionDenied(), renderCommandError(), requireProfile(), routeSummaryRows(), runBlockAdd() (+21 more)

### Community 21 - "saveConfig"
Cohesion: 0.25
Nodes (20): baseConfig(), newTestSession(), saveConfig(), saveSession(), TestRunInteractive_ResetConfirmation_FR014(), TestProfile_FlagOnlyForConfigSet_FR017(), TestProfile_IndependentLock_FR017(), TestProfile_LegacyRootConfig_FR017() (+12 more)

### Community 22 - "device"
Cohesion: 0.15
Nodes (11): TestEmbeddedDriver_FR020(), TestMain(), device(), TunnelPeers(), tunnelReady(), checkDriver(), preflightTunnel(), RunTunnelService() (+3 more)

### Community 23 - "ControlRequestPath"
Cohesion: 0.11
Nodes (33): controlResult, readControlResponse(), assertControlClean(), rotateErrorResponse(), rotateOKResponse(), serveRotate(), TestRotate_SuccessPipeAndTTY(), TestStop_ControlFailureAndTimeout() (+25 more)

### Community 24 - "unblockHost"
Cohesion: 0.18
Nodes (9): hostBlockLine(), resolveHostsTarget(), TestHostsBlock_FollowsSymlink_FR012(), TestHostsBlock_InvalidHostAndContext_FR012(), TestLegacyHostsCleanup_FR012(), unblockHost(), validHost(), writeHostsFile() (+1 more)

### Community 25 - "context.Context"
Cohesion: 0.09
Nodes (30): applyDNS(), dnsRuleNames(), nrpt(), firewallObject(), Guard(), TestIPRunner_RejectsUnsafeInputBeforeExec_T005(), runNetsh(), TestNetshRunner_DeleteAbsentMapsNotExist_T006() (+22 more)

### Community 26 - "Daemon"
Cohesion: 0.09
Nodes (12): Daemon, recoveryBudget, persistedError(), nextDaily(), TestMonitor_FR022(), alreadyAbsent(), cloneRunSession(), durationMillis() (+4 more)

### Community 27 - "runWith"
Cohesion: 0.26
Nodes (19): commandContext, trayCommand(), configErrorHint(), errorCode(), runConfigUse(), cleanupStaleSession(), resetCommand(), handleRotateResponse() (+11 more)

### Community 29 - "net/netip.Addr"
Cohesion: 0.06
Nodes (30): domainResolver, domainRoutes, lease, refreshResult, routeRunner, RouteAnswer, RouteRequest, Server (+22 more)

### Community 30 - "state.RunSession"
Cohesion: 0.19
Nodes (5): validRotationReason(), validSessionState(), validActiveAddress(), validUnicastIPv6(), SessionState

### Community 31 - "TestBackgroundSession_SuccessEventsAndCleanStop"
Cohesion: 0.28
Nodes (13): TestStart_SelectedProfileUsesProfileDir_FR017(), canceledSignalContext(), TestBackgroundSession_FailureWritesResult(), TestBackgroundSession_SuccessEventsAndCleanStop(), TestStart_BackgroundFailureResult(), TestStart_LaunchesBackgroundAndReportsSuccess(), TestStart_SpawnFailureAndTimeout(), importedConfig() (+5 more)

### Community 32 - "context.Context"
Cohesion: 0.08
Nodes (26): ctxSpyRunner, legacySubnetAddress(), deletion(), routeExists(), TestIPRunner_DeleteAbsentMapsNotExist_T005(), interfaceLUID(), netshAddrArgs(), netshRouteArgs() (+18 more)

### Community 33 - "event.go"
Cohesion: 0.48
Nodes (4): Field, Level, formatEventValue(), writeEvent()

### Community 34 - "NewRunSession"
Cohesion: 0.27
Nodes (13): ErrorCode(), TestSession_LegacyMissingOwnedHosts_FR012(), TestSession_OwnedHosts_RoundTrip_FR012(), TestSession_OwnedHostsLimitAndValidate_FR012(), LoadRunSession(), NewRunSession(), testSession(), TestSession_E04_LoadErrors() (+5 more)

### Community 35 - "testing.T"
Cohesion: 0.07
Nodes (37): main(), Run(), TestAbout_ShowsVersionAuthorLicense(), TestDispatchVersionAndHelp(), TestHelp_ConfigSetOptionsDetailed(), TestHelp_RouteBlockOptionsDetailed(), TestPublicCommandsSkipPrivateProfile_FR014(), TestSubcommandHelp() (+29 more)

### Community 36 - "startTunnel"
Cohesion: 0.12
Nodes (15): Guard(), ReattachGuard(), ipNetwork(), TestNativeConfig_FR020(), parseTunnel(), hasLinkRoute(), policyTable(), removeRules() (+7 more)

### Community 37 - "E-03 PoolState"
Cohesion: 0.25
Nodes (8): API-08 status, Penulisan atomik temp + fsync + rename, config_fingerprint (SHA-256 ruang alamat), E-03 PoolState, FR-009 Status sesi dan pool, NFR-002 Keandalan (tulis atomik, crash-injection 100 iterasi), R-6 Perubahan prefix saat pool terisi, S-04 Status

### Community 39 - "nfpm.yaml"
Cohesion: 0.12
Nodes (16): arch, contents, dst, file_info, src, description, mode, homepage (+8 more)

### Community 43 - "render.go"
Cohesion: 0.08
Nodes (44): EventField, helpPage, Level, Style, SummaryRow, TableColumn, Token, aboutCommand() (+36 more)

### Community 44 - "FR-018 Impor dan siklus hidup WireGuard per profil"
Cohesion: 0.14
Nodes (21): Konvensi Implementasi (error berkode, exec tanpa shell, tulis atomik, owned_routes), API-06 run, E-04 RunSession, FR-004 Sesi start dan penerapan route dan alamat, FR-005 Penghentian bersih dan pelepasan sumber daya, FR-007 Rotasi otomatis berbasis interval, FR-011 Rekonsiliasi sesi basi, FR-018 Impor dan siklus hidup WireGuard per profil (+13 more)

### Community 47 - "New"
Cohesion: 0.23
Nodes (25): TestReset_CleansStaleOwnedHosts_FR012(), TestReset_StaleHostCleanupFailure_FR012(), poolFor(), savePoolState(), TestReset_NextRunStartsAtIndexZero(), TestReset_PromptAnswers(), TestReset_StateMismatchRepaired(), TestReset_StateNextIndexExceedsPool() (+17 more)

### Community 48 - "Load"
Cohesion: 0.14
Nodes (21): releaseAsset, releaseInfo, doctor(), prepareMaintenance(), trayCall(), trayCommand(), trayMenu(), trayText() (+13 more)

### Community 50 - "testclock_test.go"
Cohesion: 0.15
Nodes (8): EmitFunc, fakeClock, fakeTimer, Options, serveHarness, formatRotateTimeout(), remainingUntil(), newFakeClock()

### Community 51 - "rules"
Cohesion: 0.15
Nodes (9): answerCache, cached, rules, ValidDomain(), TestDoHCache_FR023(), matches(), TestWildcard_FR023(), routeAnswer() (+1 more)

### Community 52 - "runWith"
Cohesion: 0.16
Nodes (16): bootService, runOptions, extractDataDir(), extractOption(), extractProfile(), isTTYReader(), isTTYWriter(), runWith() (+8 more)

### Community 56 - "tty_windows.go"
Cohesion: 0.38
Nodes (4): enableVirtualTerminal(), isTTYFile(), enableVirtualTerminal(), isTTYFile()

### Community 58 - "LoadSelectedProfile"
Cohesion: 0.22
Nodes (11): autostart(), unitText(), autostart(), resolveProfile(), LoadSelectedProfile(), ProfilePath(), SaveSelectedProfile(), TestLoadSelectedProfile_Invalid() (+3 more)

### Community 60 - "OwnedRoute"
Cohesion: 0.50
Nodes (3): routeFromOwned(), ownedRouteFromConfig(), OwnedRoute

### Community 62 - "os/exec.Cmd"
Cohesion: 0.40
Nodes (4): configureDetached(), configureDetached(), hideWindow(), hideWindow()

### Community 67 - "Baris event run (time= level= event=)"
Cohesion: 0.67
Nodes (3): Baris event run (time= level= event=), Event log run (§15), NFR-007 Observabilitas (log event UTC RFC 3339)

## Knowledge Gaps
- **44 isolated node(s):** `wgshift`, `Perintah build, vet, gofmt, test, integration, cross-compile`, `Jangan (Prohibitions)`, `Struktur Proyek (cmd, internal/cli, config, pool, state, runner, daemon)`, `Pinned Stack (Go 1.27.5, netip, JSON, os/exec, flock, x/sys)` (+39 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 206 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **14 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `FR-018 Impor dan siklus hidup WireGuard per profil` connect `FR-018 Impor dan siklus hidup WireGuard per profil` to `Agent Guide & Conventions`, `FR-008 Rotasi manual lewat perintah rotate`, `Run Session & Rotation`, `Config Profile & Routes`, `daemon_test.go`, `Load`, `config/config_test.go`, `context.Context`?**
  _High betweenness centrality (0.133) - this node is a cross-community bridge._
- **Are the 40 inferred relationships involving `newFixture()` (e.g. with `TestControl_FR015_StopRequest()` and `TestControl_FR008_MalformedOversizedRejected()`) actually correct?**
  _`newFixture()` has 40 INFERRED edges - model-reasoned connections that need verification._
- **What connects `wgshift`, `Perintah build, vet, gofmt, test, integration, cross-compile`, `Jangan (Prohibitions)` to the rest of the system?**
  _44 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `Agent Guide & Conventions` be split into smaller, more focused modules?**
  _Cohesion score 0.13043478260869565 - nodes in this community are weakly interconnected._
- **Why does `wg-out-change DESIGN v0.1` connect `Agent Guide & Conventions` to `FR-008 Rotasi manual lewat perintah rotate`, `Config Profile & Routes`, `T-007 Sesi run end-to-end`, `E-03 PoolState`, `FR-018 Impor dan siklus hidup WireGuard per profil`?**
  _High betweenness centrality (0.052) - this node is a cross-community bridge._
- **Should `invokeWithOpts` be split into smaller, more focused modules?**
  _Cohesion score 0.1455026455026455 - nodes in this community are weakly interconnected._
- **Why does `TestImport_FR018()` connect `Load` to `config/config_test.go`, `testing.T`, `daemon_test.go`, `FR-018 Impor dan siklus hidup WireGuard per profil`?**
  _High betweenness centrality (0.037) - this node is a cross-community bridge._