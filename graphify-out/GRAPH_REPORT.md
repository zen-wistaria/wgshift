# Graph Report - wgshift  (2026-12-31)

## Corpus Check
- 174 files · ~130,742 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 5 file(s) not represented in the graph (top: (none) 3, .syso 1, .iss 1)

## Summary
- 1505 nodes · 7530 edges · 67 communities (45 shown, 22 thin omitted)
- Extraction: 84% EXTRACTED · 16% INFERRED · 0% AMBIGUOUS · INFERRED: 1223 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `0528398c`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- Agent Guide & Conventions
- FR-006 Penegakan hak administrator/root
- invokeWithOpts
- Config Profile & Routes
- net/netip.Prefix
- net/netip.Addr
- CLI Errors & Exit Codes
- Help & Read-Only Access
- Compatibility & CI Matrix
- Operator Role & Packaging
- Fake
- daemon_test.go
- newFixture
- ControlRequestPath
- FR-010 Reset pool terpakai
- build.py
- config/config_test.go
- steps
- Urutan Pemakaian
- Error
- cli/config.go
- Load
- device
- ControlRequestPath
- unblockHost
- state.RunSession
- Daemon
- net/netip.Prefix
- wgshift
- routeRunner
- fixture
- FR-012 Block hosts IPv4 selama sesi aktif
- New
- event.go
- FR-018 Impor dan siklus hidup WireGuard per profil
- testing.T
- startTunnel
- FR-018 Impor dan siklus hidup WireGuard per profil
- Error
- nfpm.yaml
- shellExecuteInfo
- writeCLIError
- NewRunSession
- render.go
- state.OwnedRoute
- state.Lock
- Konvensi Implementasi (error berkode, exec tanpa shell, tulis atomik, owned_routes)
- ErrorCode
- start
- smoke.ps1
- time.Time
- rules
- runWith
- maintenance.sh
- tty_windows.go
- sync.Mutex
- New
- Error
- interfaceStatus
- firewallObject
- os/exec.Cmd
- Error
- Error
- trayIcon
- RouteConfig

## God Nodes (most connected - your core abstractions)
1. `Daemon` - 73 edges
2. `newFixture()` - 70 edges
3. `testConfig()` - 57 edges
4. `invokeWithOpts()` - 55 edges
5. `Config` - 53 edges
6. `ConfigPath()` - 52 edges
7. `Load()` - 49 edges
8. `testRoute()` - 46 edges
9. `commandContext` - 44 edges
10. `writeCLIError()` - 44 edges

## Surprising Connections (you probably didn't know these)
- `runConfigMap()` --implements--> `API-18 config map add/remove/list`  [EXTRACTED]
  internal/cli/map.go → docs/product/PRD.md
- `applyDNS()` --implements--> `FR-012 Block hosts IPv4 selama sesi aktif`  [EXTRACTED]
  internal/runner/dns_windows.go → docs/product/PRD.md
- `TestTunnelLifecycle_FR018()` --tests--> `FR-018 Impor dan siklus hidup WireGuard per profil`  [EXTRACTED]
  internal/daemon/wireguard_test.go → docs/product/PRD.md
- `TestMap_FR019()` --tests--> `FR-019 Pemetaan DNS per profil`  [EXTRACTED]
  internal/cli/map_test.go → docs/product/PRD.md
- `runConfigMap()` --implements--> `FR-019 Pemetaan DNS per profil`  [EXTRACTED]
  internal/cli/map.go → docs/product/PRD.md

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Alur reset pool dan rekonsiliasi sesi basi** — docs_product_prd_fr_003, docs_product_prd_fr_010, docs_product_prd_fr_011, docs_product_prd_e_03, docs_product_prd_e_04 [EXTRACTED 1.00]
- **Alur setup config, run, dan rotasi sesi** — docs_product_prd_fr_001, docs_product_prd_fr_002, docs_product_prd_fr_004, docs_product_prd_fr_007, docs_product_prd_fr_008 [EXTRACTED 1.00]
- **Sistem gaya output terminal, blok error, dan QA visual** — docs_product_design_style_terminal, docs_product_design_color_rules, docs_product_design_error_block, agents_cli_output_rules, docs_product_design_cli_visual_qa [INFERRED 0.85]

## Communities (67 total, 22 thin omitted)

### Community 0 - "Agent Guide & Conventions"
Cohesion: 0.12
Nodes (25): AGENTS.md — wg-out-change, Agent Tooling, Aturan Output CLI (gaya terminal, warna token, status berlabel), Perintah build, vet, gofmt, test, integration, cross-compile, Graphify (graf pengetahuan repo), karpathy-guidelines (think before coding, simplicity, surgical, goal-driven), Jangan (Prohibitions), Struktur Proyek (cmd, internal/cli, config, pool, state, runner, daemon) (+17 more)

### Community 1 - "FR-006 Penegakan hak administrator/root"
Cohesion: 0.12
Nodes (23): Path data (Linux /var/lib, Windows ProgramData, flag --data-dir), API-07 rotate, API-09 reset, config_fingerprint (SHA-256 ruang alamat), Direktori data (/var/lib, %ProgramData%, --data-dir), E-03 PoolState, E-04 RunSession, E-05 ControlMessage (+15 more)

### Community 2 - "invokeWithOpts"
Cohesion: 0.06
Nodes (90): TestReset_CleansStaleOwnedHosts_FR012(), TestReset_StaleHostCleanupFailure_FR012(), acquireLock(), assertTreeUnchanged(), baseConfig(), invokeWithOpts(), newTestSession(), poolFor() (+82 more)

### Community 3 - "Config Profile & Routes"
Cohesion: 0.18
Nodes (13): API-01 config set, API-02 config show, API-03 config route add, API-04 config route remove, API-05 config route list, E-02 RouteConfig, FR-001 Profil konfigurasi persisten, FR-002 Pengelolaan route persisten (+5 more)

### Community 4 - "net/netip.Prefix"
Cohesion: 0.08
Nodes (33): download(), applyDNS(), checkDNSManager(), systemDNS(), usesResolved(), applyDNS(), dnsRuleNames(), nrpt() (+25 more)

### Community 5 - "net/netip.Addr"
Cohesion: 0.10
Nodes (15): domainRoutes, lease, refreshResult, Server, WireGuardDNS(), localExpiry(), Start(), NeedsDNS() (+7 more)

### Community 10 - "Fake"
Cohesion: 0.14
Nodes (9): TestFakeRunner_ConcurrentCalls_T005(), TestFakeRunner_ConfiguredErrors_T005(), TestFakeRunner_ErrFuncPerCall_T005(), TestFakeRunner_InterfacesAndLoopbackOverride_T005(), TestFakeRunner_RecordsAndErrors_T005(), New(), New(), Call (+1 more)

### Community 11 - "daemon_test.go"
Cohesion: 0.11
Nodes (8): trayClass, trayMessage, trayPoint, ProfileSelection, openCodeStats, openCodeTokens, tokenResult, span

### Community 12 - "newFixture"
Cohesion: 0.11
Nodes (51): countOp(), newFixture(), ops(), runnerRoute(), testConfig(), TestRotate_AttachFailureRestoresOld(), TestRotate_NotRunning(), TestRotate_PoolExhausted() (+43 more)

### Community 13 - "ControlRequestPath"
Cohesion: 0.41
Nodes (14): controlClaimPath(), TestControl_FR015_StopRequest(), TestControl_FR008_MalformedOversizedRejected(), TestControl_FR008_PoolExhaustedResponse(), TestControl_FR008_RotateInProgressRejected(), TestControl_FR008_RotateRepeated(), TestControl_FR008_ShuttingDownAndCleanup(), waitTestGone() (+6 more)

### Community 14 - "FR-010 Reset pool terpakai"
Cohesion: 0.25
Nodes (11): API-08 status, FR-009 Status sesi dan pool, FR-011 Rekonsiliasi sesi basi, NFR-003 Pemulihan sesi basi, S-04 Status, T-101 Timer rotasi otomatis, T-102 Kanal kontrol rotate, T-103 Perintah status (+3 more)

### Community 15 - "build.py"
Cohesion: 0.05
Nodes (36): env, AUTHOR, CGO_ENABLED, GH_REPO, GH_TOKEN, jobs, linux, publish (+28 more)

### Community 16 - "config/config_test.go"
Cohesion: 0.08
Nodes (74): cliRun, TestBlockHost_AddCommaList_FR012(), TestBlockHost_AddListRemove_FR012(), TestBlockHost_ErrorsAndPermissions_FR012(), baseSetArgs(), mustConfig(), runCLI(), snapshotFile() (+66 more)

### Community 17 - "steps"
Cohesion: 0.09
Nodes (30): runs-on, steps, runs-on, steps, strategy, jobs, build, integration (+22 more)

### Community 18 - "Urutan Pemakaian"
Cohesion: 0.08
Nodes (24): Build dan rilis, Diagnosis dan pemulihan, DNS dan rute IPv6, Filter IPv4 dan pemetaan DNS per profil, Impor WireGuard, Instalasi, Layanan, tray, backup dan pembaruan, Linux (+16 more)

### Community 20 - "cli/config.go"
Cohesion: 0.22
Nodes (32): commandContext, editConfig(), formatInterval(), formatTokenThreshold(), parseFlags(), parseIntervalSeconds(), parseTokenThresholdMillions(), renderCommandError() (+24 more)

### Community 21 - "Load"
Cohesion: 0.12
Nodes (26): Config, HostMap, SetInput, snapshot, API-18 config map add/remove/list, FR-019 Pemetaan DNS per profil, Backup(), AddBlockedHosts() (+18 more)

### Community 22 - "device"
Cohesion: 0.15
Nodes (11): TestEmbeddedDriver_FR020(), TestMain(), device(), TunnelPeers(), tunnelReady(), checkDriver(), preflightTunnel(), RunTunnelService() (+3 more)

### Community 23 - "ControlRequestPath"
Cohesion: 0.15
Nodes (32): controlResult, assertControlClean(), rotateErrorResponse(), rotateOKResponse(), serveRotate(), TestRotate_ErrorResponses(), TestRotate_SuccessPipeAndTTY(), TestStop_ControlFailureAndTimeout() (+24 more)

### Community 24 - "unblockHost"
Cohesion: 0.18
Nodes (9): hostBlockLine(), resolveHostsTarget(), TestHostsBlock_FollowsSymlink_FR012(), TestHostsBlock_InvalidHostAndContext_FR012(), TestLegacyHostsCleanup_FR012(), unblockHost(), validHost(), writeHostsFile() (+1 more)

### Community 25 - "state.RunSession"
Cohesion: 0.19
Nodes (5): validRotationReason(), validSessionState(), validActiveAddress(), validUnicastIPv6(), SessionState

### Community 26 - "Daemon"
Cohesion: 0.11
Nodes (8): Daemon, persistedError(), alreadyAbsent(), cloneRunSession(), DeleteRunSession(), SaveRunSession(), TestSession_Delete(), FormatTime()

### Community 27 - "net/netip.Prefix"
Cohesion: 0.09
Nodes (20): ctxSpyRunner, tunnelSource, legacySubnetAddress(), netshAddrArgs(), netshRouteArgs(), routeExists(), TestNetshAddrArgs_T006(), TestNetshRouteArgs_T006() (+12 more)

### Community 29 - "routeRunner"
Cohesion: 0.13
Nodes (3): liveRunner, domainResolver, routeRunner

### Community 31 - "FR-012 Block hosts IPv4 selama sesi aktif"
Cohesion: 0.20
Nodes (15): FR-012 Block hosts IPv4 selama sesi aktif, ErrorCode(), hostsTestConfig(), TestDNSLifecycle_FR012(), TestDNSPortBusy_FR012(), TestDNSRecovery_FR012(), TestDNSRollback_FR012(), TestRecovery_RemovesStaleOwnedHosts_FR012() (+7 more)

### Community 32 - "New"
Cohesion: 0.17
Nodes (13): Options, New(), Run(), TestNew_InvalidConfig(), TestRun_ContextCancel(), TestRun_RejectsSecondSession(), answer(), TestDomainRollback_FR025() (+5 more)

### Community 33 - "event.go"
Cohesion: 0.39
Nodes (5): EmitFunc, Field, Level, formatEventValue(), writeEvent()

### Community 34 - "FR-018 Impor dan siklus hidup WireGuard per profil"
Cohesion: 0.15
Nodes (20): Baris event run (time= level= event=), API-06 run, E-01 Config, Event log run (§15), FR-003 Alokasi alamat IPv6 dan penandaan terpakai, FR-004 Sesi start dan penerapan route dan alamat, FR-007 Rotasi otomatis berbasis interval, M-2 Rotasi terjadwal >= 99% selama pilot (+12 more)

### Community 35 - "testing.T"
Cohesion: 0.06
Nodes (46): main(), Run(), TestAbout_ShowsVersionAuthorLicense(), TestDispatchVersionAndHelp(), TestHelp_ConfigSetOptionsDetailed(), TestHelp_RouteBlockOptionsDetailed(), TestPublicCommandsSkipPrivateProfile_FR014(), TestSubcommandHelp() (+38 more)

### Community 36 - "startTunnel"
Cohesion: 0.11
Nodes (18): Guard(), ReattachGuard(), ipNetwork(), interfaceLUID(), parseTunnel(), TestImportedSource_FR027(), importedGlobal(), hasLinkRoute() (+10 more)

### Community 37 - "FR-018 Impor dan siklus hidup WireGuard per profil"
Cohesion: 0.22
Nodes (10): FR-018 Impor dan siklus hidup WireGuard per profil, T-119 Impor .conf per profil dan kontrol tunnel Windows/Linux, T-120 Proxy DNS lokal, block A persis dan config map IPv4/IPv6, readWireGuard(), ValidTunnelName(), ValidWireGuard(), WriteTunnelFile(), TestIntegrationTunnel_FR018() (+2 more)

### Community 39 - "nfpm.yaml"
Cohesion: 0.12
Nodes (16): arch, contents, dst, file_info, src, description, mode, homepage (+8 more)

### Community 41 - "writeCLIError"
Cohesion: 0.15
Nodes (36): trayCommand(), configErrorHint(), errorCode(), permissionDenied(), writeCLIError(), doctor(), extended(), liveRuleEdit() (+28 more)

### Community 42 - "NewRunSession"
Cohesion: 0.39
Nodes (9): ErrorCode(), TestSession_OwnedHosts_RoundTrip_FR012(), TestSession_OwnedHostsLimitAndValidate_FR012(), NewRunSession(), testSession(), TestSession_E04_RoundTrip(), TestSession_E04_Transitions(), TestSession_E04_Validation() (+1 more)

### Community 43 - "render.go"
Cohesion: 0.09
Nodes (36): EventField, helpPage, Level, Style, SummaryRow, TableColumn, Token, helpRequest() (+28 more)

### Community 46 - "Konvensi Implementasi (error berkode, exec tanpa shell, tulis atomik, owned_routes)"
Cohesion: 0.33
Nodes (6): Konvensi Implementasi (error berkode, exec tanpa shell, tulis atomik, owned_routes), Penulisan atomik temp + fsync + rename, NFR-002 Keandalan (tulis atomik, crash-injection 100 iterasi), R-5 Proses mati mendadak meninggalkan state tidak sinkron, Rekonsiliasi sesi basi, Write-ahead RunSession (catat niat sebelum perintah OS)

### Community 47 - "ErrorCode"
Cohesion: 0.22
Nodes (9): checkEuid(), CheckPrivilege(), TestIPRunner_RejectsUnsafeInputBeforeExec_T005(), TestPrivilege_NonAdminDenied(), checkElevated(), CheckPrivilege(), TestPrivilegeWindows_T006(), ErrorCode() (+1 more)

### Community 48 - "start"
Cohesion: 0.33
Nodes (6): listen(), start(), TestRules_FR012_FR019(), TestTunnelDNSSource_FR025(), TestUpstreamFailure_FR012(), TestWildcardRoutes_FR025()

### Community 50 - "time.Time"
Cohesion: 0.15
Nodes (11): fakeClock, fakeTimer, recoveryBudget, serveHarness, fixedNow(), formatRotateTimeout(), nextDaily(), TestMonitor_FR022() (+3 more)

### Community 51 - "rules"
Cohesion: 0.15
Nodes (9): answerCache, cached, rules, ValidDomain(), TestDoHCache_FR023(), matches(), TestWildcard_FR023(), routeAnswer() (+1 more)

### Community 52 - "runWith"
Cohesion: 0.14
Nodes (19): bootService, runOptions, aboutCommand(), autostart(), unitText(), extractDataDir(), extractOption(), extractProfile() (+11 more)

### Community 56 - "tty_windows.go"
Cohesion: 0.38
Nodes (4): enableVirtualTerminal(), isTTYFile(), enableVirtualTerminal(), isTTYFile()

### Community 58 - "New"
Cohesion: 0.15
Nodes (21): releaseAsset, releaseInfo, autostart(), resolveProfile(), runConfigUse(), trayCall(), trayCommand(), trayMenu() (+13 more)

### Community 62 - "os/exec.Cmd"
Cohesion: 0.40
Nodes (4): configureDetached(), configureDetached(), hideWindow(), hideWindow()

### Community 68 - "RouteConfig"
Cohesion: 0.36
Nodes (5): RouteConfig, validRouteDestination(), validRouteGateway(), ownedRouteFromConfig(), runnerRouteFromOwned()

## Knowledge Gaps
- **44 isolated node(s):** `wgshift`, `Perintah build, vet, gofmt, test, integration, cross-compile`, `Jangan (Prohibitions)`, `Struktur Proyek (cmd, internal/cli, config, pool, state, runner, daemon)`, `Pinned Stack (Go 1.27.5, netip, JSON, os/exec, flock, x/sys)` (+39 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 210 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **22 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `FR-018 Impor dan siklus hidup WireGuard per profil` connect `FR-018 Impor dan siklus hidup WireGuard per profil` to `Agent Guide & Conventions`, `FR-006 Penegakan hak administrator/root`, `FR-018 Impor dan siklus hidup WireGuard per profil`, `Config Profile & Routes`, `net/netip.Prefix`, `writeCLIError`, `FR-010 Reset pool terpakai`, `Load`, `FR-012 Block hosts IPv4 selama sesi aktif`?**
  _High betweenness centrality (0.123) - this node is a cross-community bridge._
- **What connects `wgshift`, `Perintah build, vet, gofmt, test, integration, cross-compile`, `Jangan (Prohibitions)` to the rest of the system?**
  _44 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `Agent Guide & Conventions` be split into smaller, more focused modules?**
  _Cohesion score 0.12 - nodes in this community are weakly interconnected._
- **Why does `Daemon` connect `Daemon` to `New`, `event.go`, `RouteConfig`, `net/netip.Addr`, `net/netip.Prefix`, `daemon_test.go`, `time.Time`, `Load`, `ControlRequestPath`, `sync.Mutex`, `net/netip.Prefix`, `routeRunner`?**
  _High betweenness centrality (0.049) - this node is a cross-community bridge._
- **Should `FR-006 Penegakan hak administrator/root` be split into smaller, more focused modules?**
  _Cohesion score 0.1225296442687747 - nodes in this community are weakly interconnected._
- **Why does `Config` connect `Load` to `New`, `invokeWithOpts`, `RouteConfig`, `net/netip.Addr`, `net/netip.Prefix`, `writeCLIError`, `Fake`, `daemon_test.go`, `newFixture`, `config/config_test.go`, `start`, `cli/config.go`, `Daemon`, `routeRunner`, `fixture`, `FR-012 Block hosts IPv4 selama sesi aktif`?**
  _High betweenness centrality (0.035) - this node is a cross-community bridge._
- **Should `invokeWithOpts` be split into smaller, more focused modules?**
  _Cohesion score 0.056731984829329965 - nodes in this community are weakly interconnected._