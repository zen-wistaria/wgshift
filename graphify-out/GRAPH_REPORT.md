# Graph Report - wgshift  (2026-12-31)

## Corpus Check
- 167 files · ~123,109 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 5 file(s) not represented in the graph (top: (none) 3, .syso 1, .iss 1)

## Summary
- 1442 nodes · 7086 edges · 63 communities (44 shown, 19 thin omitted)
- Extraction: 84% EXTRACTED · 16% INFERRED · 0% AMBIGUOUS · INFERRED: 1166 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `d728fe60`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- Agent Guide & Conventions
- E-03 PoolState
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
- newFixture
- config.Config
- fixture
- build.py
- config/config_test.go
- steps
- Urutan Pemakaian
- Error
- cli/config.go
- Error
- ControlRequestPath
- ControlRequestPath
- unblockHost
- context.Context
- Daemon
- runWith
- wgshift
- net/netip.Addr
- state.RunSession
- FR-018 Impor dan siklus hidup WireGuard per profil
- context.Context
- NewRunSession
- ErrorCode
- testing.T
- startTunnel
- checkDriver
- Error
- nfpm.yaml
- shellExecuteInfo
- Error
- Load
- render.go
- Baris event run (time= level= event=)
- statusCommand
- Error
- testing.T
- extended
- smoke.ps1
- time.Time
- rules
- runWith
- maintenance.sh
- tty_windows.go
- event.go
- sync.Mutex
- os/exec.Cmd
- FR-012 Block hosts IPv4 selama sesi aktif
- trayIcon

## God Nodes (most connected - your core abstractions)
1. `newFixture()` - 67 edges
2. `Daemon` - 64 edges
3. `testConfig()` - 54 edges
4. `invokeWithOpts()` - 53 edges
5. `ConfigPath()` - 47 edges
6. `testRoute()` - 46 edges
7. `Load()` - 43 edges
8. `commandContext` - 41 edges
9. `writeCLIError()` - 41 edges
10. `saveConfig()` - 39 edges

## Surprising Connections (you probably didn't know these)
- `runConfigMap()` --implements--> `API-18 config map add/remove/list`  [EXTRACTED]
  internal/cli/map.go → docs/product/PRD.md
- `runConfigMap()` --implements--> `FR-019 Pemetaan DNS per profil`  [EXTRACTED]
  internal/cli/map.go → docs/product/PRD.md
- `applyDNS()` --implements--> `FR-012 Block hosts IPv4 selama sesi aktif`  [EXTRACTED]
  internal/runner/dns_windows.go → docs/product/PRD.md
- `TestMap_FR019()` --tests--> `FR-019 Pemetaan DNS per profil`  [EXTRACTED]
  internal/cli/map_test.go → docs/product/PRD.md
- `TestImport_FR018()` --tests--> `FR-018 Impor dan siklus hidup WireGuard per profil`  [EXTRACTED]
  internal/cli/wireguard_test.go → docs/product/PRD.md

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Alur reset pool dan rekonsiliasi sesi basi** — docs_product_prd_fr_003, docs_product_prd_fr_010, docs_product_prd_fr_011, docs_product_prd_e_03, docs_product_prd_e_04 [EXTRACTED 1.00]
- **Alur setup config, run, dan rotasi sesi** — docs_product_prd_fr_001, docs_product_prd_fr_002, docs_product_prd_fr_004, docs_product_prd_fr_007, docs_product_prd_fr_008 [EXTRACTED 1.00]
- **Sistem gaya output terminal, blok error, dan QA visual** — docs_product_design_style_terminal, docs_product_design_color_rules, docs_product_design_error_block, agents_cli_output_rules, docs_product_design_cli_visual_qa [INFERRED 0.85]

## Communities (63 total, 19 thin omitted)

### Community 0 - "Agent Guide & Conventions"
Cohesion: 0.13
Nodes (23): AGENTS.md — wg-out-change, Agent Tooling, Aturan Output CLI (gaya terminal, warna token, status berlabel), Perintah build, vet, gofmt, test, integration, cross-compile, Graphify (graf pengetahuan repo), karpathy-guidelines (think before coding, simplicity, surgical, goal-driven), Jangan (Prohibitions), Struktur Proyek (cmd, internal/cli, config, pool, state, runner, daemon) (+15 more)

### Community 1 - "E-03 PoolState"
Cohesion: 0.22
Nodes (9): Path data (Linux /var/lib, Windows ProgramData, flag --data-dir), API-07 rotate, Direktori data (/var/lib, %ProgramData%, --data-dir), E-05 ControlMessage, FR-008 Rotasi manual lewat perintah rotate, M-1 Waktu rotasi manual <= 3 detik p95, NFR-001 Performa (rotate <= 3 dtk p95), NFR-009 Privasi jaringan dan kunci WireGuard lokal (+1 more)

### Community 2 - "Run Session & Rotation"
Cohesion: 0.20
Nodes (14): E-01 Config, FR-003 Alokasi alamat IPv6 dan penandaan terpakai, FR-006 Penegakan hak administrator/root, NFR-004 Keamanan hak akses (admin-only, 0700/0600), NFR-005 Keamanan input (validasi, tanpa shell), NFR-010 Skalabilitas (64 route, hingga 2^32 subnet), Q-1 Apakah Windows menerima /62 dan /64 di loopback, R-1 Windows menolak alamat global IPv6 /62 di Loopback Pseudo-Interface (+6 more)

### Community 3 - "Config Profile & Routes"
Cohesion: 0.18
Nodes (13): API-01 config set, API-02 config show, API-03 config route add, API-04 config route remove, API-05 config route list, E-02 RouteConfig, FR-001 Profil konfigurasi persisten, FR-002 Pengelolaan route persisten (+5 more)

### Community 4 - "Status, Recovery & Testing"
Cohesion: 0.27
Nodes (10): Prompt konfirmasi reset [y/N], API-09 reset, FR-010 Reset pool terpakai, S-05 Reset, T-101 Timer rotasi otomatis, T-102 Kanal kontrol rotate, T-103 Perintah status, T-104 Perintah reset (+2 more)

### Community 5 - "E-03 PoolState"
Cohesion: 0.25
Nodes (8): API-08 status, Penulisan atomik temp + fsync + rename, config_fingerprint (SHA-256 ruang alamat), E-03 PoolState, FR-009 Status sesi dan pool, NFR-002 Keandalan (tulis atomik, crash-injection 100 iterasi), R-6 Perubahan prefix saat pool terisi, S-04 Status

### Community 10 - "Fake"
Cohesion: 0.12
Nodes (10): TestFakeRunner_ConcurrentCalls_T005(), TestFakeRunner_ConfiguredErrors_T005(), TestFakeRunner_ErrFuncPerCall_T005(), TestFakeRunner_InterfacesAndLoopbackOverride_T005(), TestFakeRunner_RecordsAndErrors_T005(), New(), New(), Call (+2 more)

### Community 11 - "daemon_test.go"
Cohesion: 0.11
Nodes (8): trayClass, trayMessage, trayPoint, ProfileSelection, openCodeStats, openCodeTokens, tokenResult, span

### Community 12 - "newFixture"
Cohesion: 0.09
Nodes (61): Options, validRouteDestination(), validRouteGateway(), New(), Run(), countOp(), newFixture(), ops() (+53 more)

### Community 13 - "config.Config"
Cohesion: 0.11
Nodes (14): Features, snapshot, Server, Backup(), TestTunnelDNS_FR012(), listen(), Start(), start() (+6 more)

### Community 15 - "build.py"
Cohesion: 0.05
Nodes (36): env, AUTHOR, CGO_ENABLED, GH_REPO, GH_TOKEN, jobs, linux, publish (+28 more)

### Community 16 - "config/config_test.go"
Cohesion: 0.09
Nodes (71): cliRun, TestBlockHost_AddCommaList_FR012(), TestBlockHost_AddListRemove_FR012(), TestBlockHost_ErrorsAndPermissions_FR012(), baseSetArgs(), mustConfig(), runCLI(), snapshotFile() (+63 more)

### Community 17 - "steps"
Cohesion: 0.09
Nodes (30): runs-on, steps, runs-on, steps, strategy, jobs, build, integration (+22 more)

### Community 18 - "Urutan Pemakaian"
Cohesion: 0.09
Nodes (22): Build dan rilis, Diagnosis dan pemulihan, DNS dan rute IPv6, Filter IPv4 dan pemetaan DNS per profil, Impor WireGuard, Instalasi, Layanan, tray, backup dan pembaruan, Linux (+14 more)

### Community 20 - "cli/config.go"
Cohesion: 0.30
Nodes (28): commandContext, trayCommand(), parseFlags(), parseIntervalSeconds(), parseTokenThresholdMillions(), permissionDenied(), renderCommandError(), requireProfile() (+20 more)

### Community 22 - "ControlRequestPath"
Cohesion: 0.33
Nodes (17): assertControlClean(), TestStop_ControlFailureAndTimeout(), TestStop_ControlSuccess(), controlClaimPath(), TestControl_FR015_StopRequest(), TestControl_FR008_MalformedOversizedRejected(), TestControl_FR008_PoolExhaustedResponse(), TestControl_FR008_RotateInProgressRejected() (+9 more)

### Community 23 - "ControlRequestPath"
Cohesion: 0.15
Nodes (30): controlResult, readControlResponse(), rotateErrorResponse(), rotateOKResponse(), serveRotate(), TestRotate_SuccessPipeAndTTY(), writeControlResponseRetry(), writeFileAtomic() (+22 more)

### Community 24 - "unblockHost"
Cohesion: 0.18
Nodes (9): hostBlockLine(), resolveHostsTarget(), TestHostsBlock_FollowsSymlink_FR012(), TestHostsBlock_InvalidHostAndContext_FR012(), TestLegacyHostsCleanup_FR012(), unblockHost(), validHost(), writeHostsFile() (+1 more)

### Community 25 - "context.Context"
Cohesion: 0.14
Nodes (19): download(), applyDNS(), dnsRuleNames(), nrpt(), firewallObject(), Guard(), runNetsh(), TestNetshRunner_DeleteAbsentMapsNotExist_T006() (+11 more)

### Community 26 - "Daemon"
Cohesion: 0.10
Nodes (9): Daemon, recoveryBudget, alreadyAbsent(), cloneRunSession(), runnerRouteFromOwned(), DeleteRunSession(), SaveRunSession(), TestSession_Delete() (+1 more)

### Community 27 - "runWith"
Cohesion: 0.20
Nodes (21): configErrorHint(), errorCode(), prepareMaintenance(), cleanupStaleSession(), resetCommand(), handleRotateResponse(), rotateCommand(), rotateFailureMessage() (+13 more)

### Community 29 - "net/netip.Addr"
Cohesion: 0.11
Nodes (19): domainResolver, domainRoutes, lease, refreshResult, routeRunner, RouteAnswer, RouteRequest, routeAnswer() (+11 more)

### Community 30 - "state.RunSession"
Cohesion: 0.15
Nodes (8): routeFromOwned(), ownedRouteFromConfig(), validRotationReason(), validSessionState(), validActiveAddress(), validUnicastIPv6(), OwnedRoute, SessionState

### Community 31 - "FR-018 Impor dan siklus hidup WireGuard per profil"
Cohesion: 0.14
Nodes (21): Konvensi Implementasi (error berkode, exec tanpa shell, tulis atomik, owned_routes), API-06 run, E-04 RunSession, FR-004 Sesi start dan penerapan route dan alamat, FR-005 Penghentian bersih dan pelepasan sumber daya, FR-007 Rotasi otomatis berbasis interval, FR-011 Rekonsiliasi sesi basi, FR-018 Impor dan siklus hidup WireGuard per profil (+13 more)

### Community 32 - "context.Context"
Cohesion: 0.08
Nodes (26): ctxSpyRunner, legacySubnetAddress(), deletion(), routeExists(), TestIPRunner_DeleteAbsentMapsNotExist_T005(), interfaceLUID(), netshAddrArgs(), netshRouteArgs() (+18 more)

### Community 33 - "NewRunSession"
Cohesion: 0.21
Nodes (16): TestRun_StartAndApply(), TestRun_StateMismatch(), ErrorCode(), TestSession_LegacyMissingOwnedHosts_FR012(), TestSession_OwnedHosts_RoundTrip_FR012(), TestSession_OwnedHostsLimitAndValidate_FR012(), LoadRunSession(), NewRunSession() (+8 more)

### Community 34 - "ErrorCode"
Cohesion: 0.12
Nodes (16): WriteTunnelFile(), persistedError(), TestIPRunner_RejectsUnsafeInputBeforeExec_T005(), TestServiceOwnership_FR020(), TestIntegrationLocalPeers_FR020(), ErrorCode(), TestErrorType_T005(), TestIntegrationTunnel_FR018() (+8 more)

### Community 35 - "testing.T"
Cohesion: 0.05
Nodes (48): main(), Run(), TestAbout_ShowsVersionAuthorLicense(), TestDispatchVersionAndHelp(), TestHelp_ConfigSetOptionsDetailed(), TestHelp_RouteBlockOptionsDetailed(), TestPublicCommandsSkipPrivateProfile_FR014(), TestSubcommandHelp() (+40 more)

### Community 36 - "startTunnel"
Cohesion: 0.12
Nodes (15): Guard(), ReattachGuard(), ipNetwork(), TestNativeConfig_FR020(), parseTunnel(), hasLinkRoute(), policyTable(), removeRules() (+7 more)

### Community 37 - "checkDriver"
Cohesion: 0.15
Nodes (11): TestEmbeddedDriver_FR020(), TestMain(), device(), TunnelPeers(), tunnelReady(), checkDriver(), preflightTunnel(), RunTunnelService() (+3 more)

### Community 39 - "nfpm.yaml"
Cohesion: 0.12
Nodes (16): arch, contents, dst, file_info, src, description, mode, homepage (+8 more)

### Community 42 - "Load"
Cohesion: 0.15
Nodes (25): HostMap, SetInput, API-18 config map add/remove/list, FR-019 Pemetaan DNS per profil, AddBlockedHosts(), AddRoutes(), Load(), missingSetFlags() (+17 more)

### Community 43 - "render.go"
Cohesion: 0.12
Nodes (28): EventField, Level, Style, TableColumn, Token, writeSections(), formatEventValue(), ParseResetAnswer() (+20 more)

### Community 44 - "Baris event run (time= level= event=)"
Cohesion: 0.67
Nodes (3): Baris event run (time= level= event=), Event log run (§15), NFR-007 Observabilitas (log event UTC RFC 3339)

### Community 45 - "statusCommand"
Cohesion: 0.21
Nodes (13): SummaryRow, formatInterval(), formatTokenThreshold(), writeConfigSummary(), TestPeerStatus_FR020(), TestSummaryRows_T002_NFR008(), WriteSummary(), configRouteRows() (+5 more)

### Community 47 - "testing.T"
Cohesion: 0.06
Nodes (88): TestReset_CleansStaleOwnedHosts_FR012(), TestReset_StaleHostCleanupFailure_FR012(), acquireLock(), assertTreeUnchanged(), baseConfig(), invokeWithOpts(), newTestSession(), poolFor() (+80 more)

### Community 48 - "extended"
Cohesion: 0.15
Nodes (22): releaseAsset, releaseInfo, autostart(), resolveProfile(), runConfigUse(), trayCall(), trayCommand(), trayMenu() (+14 more)

### Community 50 - "time.Time"
Cohesion: 0.15
Nodes (10): fakeClock, fakeTimer, serveHarness, fixedNow(), formatRotateTimeout(), nextDaily(), TestMonitor_FR022(), durationMillis() (+2 more)

### Community 51 - "rules"
Cohesion: 0.19
Nodes (7): answerCache, cached, rules, ValidDomain(), TestDoHCache_FR023(), matches(), TestWildcard_FR023()

### Community 52 - "runWith"
Cohesion: 0.12
Nodes (21): bootService, helpPage, runOptions, aboutCommand(), autostart(), unitText(), extractDataDir(), extractOption() (+13 more)

### Community 56 - "tty_windows.go"
Cohesion: 0.38
Nodes (4): enableVirtualTerminal(), isTTYFile(), enableVirtualTerminal(), isTTYFile()

### Community 58 - "event.go"
Cohesion: 0.39
Nodes (5): EmitFunc, Field, Level, formatEventValue(), writeEvent()

### Community 62 - "os/exec.Cmd"
Cohesion: 0.40
Nodes (4): configureDetached(), configureDetached(), hideWindow(), hideWindow()

### Community 63 - "FR-012 Block hosts IPv4 selama sesi aktif"
Cohesion: 0.27
Nodes (12): FR-012 Block hosts IPv4 selama sesi aktif, ErrorCode(), hostsTestConfig(), TestDNSLifecycle_FR012(), TestDNSPortBusy_FR012(), TestDNSRecovery_FR012(), TestDNSRollback_FR012(), TestRecovery_RemovesStaleOwnedHosts_FR012() (+4 more)

## Knowledge Gaps
- **44 isolated node(s):** `wgshift`, `Perintah build, vet, gofmt, test, integration, cross-compile`, `Jangan (Prohibitions)`, `Struktur Proyek (cmd, internal/cli, config, pool, state, runner, daemon)`, `Pinned Stack (Go 1.27.5, netip, JSON, os/exec, flock, x/sys)` (+39 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 203 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **19 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `FR-018 Impor dan siklus hidup WireGuard per profil` connect `FR-018 Impor dan siklus hidup WireGuard per profil` to `Agent Guide & Conventions`, `E-03 PoolState`, `Run Session & Rotation`, `Config Profile & Routes`, `ErrorCode`, `Load`, `runWith`, `FR-012 Block hosts IPv4 selama sesi aktif`?**
  _High betweenness centrality (0.124) - this node is a cross-community bridge._
- **What connects `wgshift`, `Perintah build, vet, gofmt, test, integration, cross-compile`, `Jangan (Prohibitions)` to the rest of the system?**
  _44 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `Agent Guide & Conventions` be split into smaller, more focused modules?**
  _Cohesion score 0.13043478260869565 - nodes in this community are weakly interconnected._
- **Why does `Daemon` connect `Daemon` to `context.Context`, `Fake`, `daemon_test.go`, `newFixture`, `config.Config`, `time.Time`, `ControlRequestPath`, `context.Context`, `event.go`, `sync.Mutex`, `net/netip.Addr`?**
  _High betweenness centrality (0.040) - this node is a cross-community bridge._
- **Should `Fake` be split into smaller, more focused modules?**
  _Cohesion score 0.12380952380952381 - nodes in this community are weakly interconnected._
- **Why does `TestImport_FR018()` connect `runWith` to `testing.T`, `Load`, `daemon_test.go`, `testing.T`, `config/config_test.go`, `extended`, `FR-018 Impor dan siklus hidup WireGuard per profil`?**
  _High betweenness centrality (0.033) - this node is a cross-community bridge._
- **Should `daemon_test.go` be split into smaller, more focused modules?**
  _Cohesion score 0.11435911063867482 - nodes in this community are weakly interconnected._