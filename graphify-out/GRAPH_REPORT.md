# Graph Report - wgshift  (2026-12-31)

## Corpus Check
- 169 files · ~126,029 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 5 file(s) not represented in the graph (top: (none) 3, .syso 1, .iss 1)

## Summary
- 1454 nodes · 7191 edges · 63 communities (45 shown, 18 thin omitted)
- Extraction: 83% EXTRACTED · 17% INFERRED · 0% AMBIGUOUS · INFERRED: 1187 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `65ca3c61`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- Agent Guide & Conventions
- E-03 PoolState
- Run Session & Rotation
- Config Profile & Routes
- T-007 Sesi run end-to-end
- New
- CLI Errors & Exit Codes
- Help & Read-Only Access
- Compatibility & CI Matrix
- Operator Role & Packaging
- Fake
- daemon_test.go
- newFixture
- net/netip.Prefix
- newFixture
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
- fixture
- context.Context
- NewRunSession
- FR-018 Impor dan siklus hidup WireGuard per profil
- testing.T
- startTunnel
- checkDriver
- Error
- nfpm.yaml
- shellExecuteInfo
- Error
- Load
- render.go
- FR-011 Rekonsiliasi sesi basi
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
- TestPrivilegeWindows_T006
- os/exec.Cmd
- FR-012 Block hosts IPv4 selama sesi aktif
- trayIcon

## God Nodes (most connected - your core abstractions)
1. `newFixture()` - 67 edges
2. `Daemon` - 64 edges
3. `testConfig()` - 54 edges
4. `invokeWithOpts()` - 53 edges
5. `Config` - 49 edges
6. `ConfigPath()` - 49 edges
7. `Load()` - 46 edges
8. `testRoute()` - 46 edges
9. `commandContext` - 42 edges
10. `writeCLIError()` - 42 edges

## Surprising Connections (you probably didn't know these)
- `runConfigMap()` --implements--> `API-18 config map add/remove/list`  [EXTRACTED]
  internal/cli/map.go → docs/product/PRD.md
- `runConfigMap()` --implements--> `FR-019 Pemetaan DNS per profil`  [EXTRACTED]
  internal/cli/map.go → docs/product/PRD.md
- `TestMap_FR019()` --tests--> `FR-019 Pemetaan DNS per profil`  [EXTRACTED]
  internal/cli/map_test.go → docs/product/PRD.md
- `applyDNS()` --implements--> `FR-012 Block hosts IPv4 selama sesi aktif`  [EXTRACTED]
  internal/runner/dns_windows.go → docs/product/PRD.md
- `TestImport_FR018()` --tests--> `FR-018 Impor dan siklus hidup WireGuard per profil`  [EXTRACTED]
  internal/cli/wireguard_test.go → docs/product/PRD.md

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Alur reset pool dan rekonsiliasi sesi basi** — docs_product_prd_fr_003, docs_product_prd_fr_010, docs_product_prd_fr_011, docs_product_prd_e_03, docs_product_prd_e_04 [EXTRACTED 1.00]
- **Alur setup config, run, dan rotasi sesi** — docs_product_prd_fr_001, docs_product_prd_fr_002, docs_product_prd_fr_004, docs_product_prd_fr_007, docs_product_prd_fr_008 [EXTRACTED 1.00]
- **Sistem gaya output terminal, blok error, dan QA visual** — docs_product_design_style_terminal, docs_product_design_color_rules, docs_product_design_error_block, agents_cli_output_rules, docs_product_design_cli_visual_qa [INFERRED 0.85]

## Communities (63 total, 18 thin omitted)

### Community 0 - "Agent Guide & Conventions"
Cohesion: 0.12
Nodes (25): AGENTS.md — wg-out-change, Agent Tooling, Aturan Output CLI (gaya terminal, warna token, status berlabel), Perintah build, vet, gofmt, test, integration, cross-compile, Graphify (graf pengetahuan repo), karpathy-guidelines (think before coding, simplicity, surgical, goal-driven), Jangan (Prohibitions), Struktur Proyek (cmd, internal/cli, config, pool, state, runner, daemon) (+17 more)

### Community 1 - "E-03 PoolState"
Cohesion: 0.12
Nodes (23): Konvensi Implementasi (error berkode, exec tanpa shell, tulis atomik, owned_routes), Path data (Linux /var/lib, Windows ProgramData, flag --data-dir), API-07 rotate, API-09 reset, Penulisan atomik temp + fsync + rename, config_fingerprint (SHA-256 ruang alamat), Direktori data (/var/lib, %ProgramData%, --data-dir), E-03 PoolState (+15 more)

### Community 2 - "Run Session & Rotation"
Cohesion: 0.13
Nodes (23): Baris event run (time= level= event=), API-06 run, E-01 Config, Event log run (§15), FR-003 Alokasi alamat IPv6 dan penandaan terpakai, FR-004 Sesi start dan penerapan route dan alamat, FR-006 Penegakan hak administrator/root, FR-007 Rotasi otomatis berbasis interval (+15 more)

### Community 3 - "Config Profile & Routes"
Cohesion: 0.18
Nodes (13): API-01 config set, API-02 config show, API-03 config route add, API-04 config route remove, API-05 config route list, E-02 RouteConfig, FR-001 Profil konfigurasi persisten, FR-002 Pengelolaan route persisten (+5 more)

### Community 4 - "T-007 Sesi run end-to-end"
Cohesion: 0.48
Nodes (7): T-007 Sesi run end-to-end, T-101 Timer rotasi otomatis, T-102 Kanal kontrol rotate, T-103 Perintah status, T-104 Perintah reset, T-105 Rekonsiliasi sesi basi, T-106 Pilot 7 hari dan dokumentasi

### Community 5 - "New"
Cohesion: 0.27
Nodes (8): Options, New(), Run(), TestNew_InvalidConfig(), TestRun_RejectsSecondSession(), answer(), TestDomainRollback_FR025(), TestDomainTTL_FR025()

### Community 10 - "Fake"
Cohesion: 0.24
Nodes (8): TestFakeRunner_ConcurrentCalls_T005(), TestFakeRunner_ConfiguredErrors_T005(), TestFakeRunner_ErrFuncPerCall_T005(), TestFakeRunner_InterfacesAndLoopbackOverride_T005(), TestFakeRunner_RecordsAndErrors_T005(), Call, Fake, Op

### Community 11 - "daemon_test.go"
Cohesion: 0.11
Nodes (8): trayClass, trayMessage, trayPoint, ProfileSelection, openCodeStats, openCodeTokens, tokenResult, span

### Community 12 - "newFixture"
Cohesion: 0.12
Nodes (40): countOp(), ops(), runnerRoute(), testConfig(), TestRotate_AttachFailureRestoresOld(), TestRotate_NotRunning(), TestRotate_PoolExhausted(), TestRotate_SuccessAndShutdown() (+32 more)

### Community 13 - "net/netip.Prefix"
Cohesion: 0.15
Nodes (13): legacySubnetAddress(), cloneRunSession(), netshAddrArgs(), TestNetshAddrArgs_T006(), addrArgs(), TestAddrArgs_T005(), TestValidInterfaceName_NFR005(), validateAddress() (+5 more)

### Community 14 - "newFixture"
Cohesion: 0.32
Nodes (14): newFixture(), TestRun_AutoRotate_IntervalRotatesOnSchedule(), TestRun_AutoRotate_ManualSuccessResetsTimer(), TestRun_AutoRotate_PoolExhaustedKeepsRunning(), TestRun_AutoRotate_ZeroIntervalDisabled(), newServeHarness(), TestRun_TokenRotate_CatchUpAfterRestart_FR013(), TestRun_TokenRotate_RestartBeforeThresholdAndDayReset_FR013() (+6 more)

### Community 15 - "build.py"
Cohesion: 0.05
Nodes (36): env, AUTHOR, CGO_ENABLED, GH_REPO, GH_TOKEN, jobs, linux, publish (+28 more)

### Community 16 - "config/config_test.go"
Cohesion: 0.08
Nodes (77): cliRun, TestBlockHost_AddCommaList_FR012(), TestBlockHost_AddListRemove_FR012(), TestBlockHost_ErrorsAndPermissions_FR012(), resolveProfile(), baseSetArgs(), mustConfig(), runCLI() (+69 more)

### Community 17 - "steps"
Cohesion: 0.09
Nodes (30): runs-on, steps, runs-on, steps, strategy, jobs, build, integration (+22 more)

### Community 18 - "Urutan Pemakaian"
Cohesion: 0.08
Nodes (24): Build dan rilis, Diagnosis dan pemulihan, DNS dan rute IPv6, Filter IPv4 dan pemetaan DNS per profil, Impor WireGuard, Instalasi, Layanan, tray, backup dan pembaruan, Linux (+16 more)

### Community 20 - "cli/config.go"
Cohesion: 0.29
Nodes (30): commandContext, trayCommand(), parseFlags(), parseIntervalSeconds(), parseTokenThresholdMillions(), permissionDenied(), renderCommandError(), requireProfile() (+22 more)

### Community 22 - "ControlRequestPath"
Cohesion: 0.33
Nodes (17): assertControlClean(), TestStop_ControlFailureAndTimeout(), TestStop_ControlSuccess(), controlClaimPath(), TestControl_FR015_StopRequest(), TestControl_FR008_MalformedOversizedRejected(), TestControl_FR008_PoolExhaustedResponse(), TestControl_FR008_RotateInProgressRejected() (+9 more)

### Community 23 - "ControlRequestPath"
Cohesion: 0.11
Nodes (31): controlResult, readControlResponse(), rotateErrorResponse(), rotateOKResponse(), serveRotate(), TestRotate_SuccessPipeAndTTY(), writeControlResponseRetry(), writeFileAtomic() (+23 more)

### Community 24 - "unblockHost"
Cohesion: 0.18
Nodes (9): hostBlockLine(), resolveHostsTarget(), TestHostsBlock_FollowsSymlink_FR012(), TestHostsBlock_InvalidHostAndContext_FR012(), TestLegacyHostsCleanup_FR012(), unblockHost(), validHost(), writeHostsFile() (+1 more)

### Community 25 - "context.Context"
Cohesion: 0.08
Nodes (15): ctxSpyRunner, download(), applyDNS(), dnsRuleNames(), nrpt(), firewallObject(), Guard(), New() (+7 more)

### Community 26 - "Daemon"
Cohesion: 0.10
Nodes (7): Daemon, recoveryBudget, alreadyAbsent(), runnerRouteFromOwned(), DeleteRunSession(), SaveRunSession(), TestSession_Delete()

### Community 27 - "runWith"
Cohesion: 0.18
Nodes (22): configErrorHint(), errorCode(), doctor(), prepareMaintenance(), TestConfigLists_FR026(), cleanupStaleSession(), resetCommand(), handleRotateResponse() (+14 more)

### Community 29 - "net/netip.Addr"
Cohesion: 0.06
Nodes (27): domainResolver, domainRoutes, lease, refreshResult, routeRunner, RouteAnswer, RouteRequest, Server (+19 more)

### Community 30 - "state.RunSession"
Cohesion: 0.15
Nodes (8): routeFromOwned(), ownedRouteFromConfig(), validRotationReason(), validSessionState(), validActiveAddress(), validUnicastIPv6(), OwnedRoute, SessionState

### Community 32 - "context.Context"
Cohesion: 0.10
Nodes (26): deletion(), routeExists(), TestIPRunner_DeleteAbsentMapsNotExist_T005(), interfaceLUID(), netshRouteArgs(), routeExists(), runNetsh(), TestNetshRouteArgs_T006() (+18 more)

### Community 33 - "NewRunSession"
Cohesion: 0.27
Nodes (13): ErrorCode(), TestSession_LegacyMissingOwnedHosts_FR012(), TestSession_OwnedHosts_RoundTrip_FR012(), TestSession_OwnedHostsLimitAndValidate_FR012(), LoadRunSession(), NewRunSession(), testSession(), TestSession_E04_LoadErrors() (+5 more)

### Community 34 - "FR-018 Impor dan siklus hidup WireGuard per profil"
Cohesion: 0.18
Nodes (13): FR-018 Impor dan siklus hidup WireGuard per profil, readWireGuard(), ValidTunnelName(), ValidWireGuard(), WriteTunnelFile(), persistedError(), TestIPRunner_RejectsUnsafeInputBeforeExec_T005(), ErrorCode() (+5 more)

### Community 35 - "testing.T"
Cohesion: 0.06
Nodes (47): main(), Run(), TestAbout_ShowsVersionAuthorLicense(), TestDispatchVersionAndHelp(), TestHelp_ConfigSetOptionsDetailed(), TestHelp_RouteBlockOptionsDetailed(), TestPublicCommandsSkipPrivateProfile_FR014(), TestSubcommandHelp() (+39 more)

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
Cohesion: 0.12
Nodes (28): Config, HostMap, RouteConfig, SetInput, snapshot, API-18 config map add/remove/list, FR-019 Pemetaan DNS per profil, Backup() (+20 more)

### Community 43 - "render.go"
Cohesion: 0.12
Nodes (28): EventField, Level, Style, TableColumn, Token, writeSections(), formatEventValue(), ParseResetAnswer() (+20 more)

### Community 44 - "FR-011 Rekonsiliasi sesi basi"
Cohesion: 0.29
Nodes (7): API-08 status, FR-009 Status sesi dan pool, FR-011 Rekonsiliasi sesi basi, NFR-003 Pemulihan sesi basi, R-5 Proses mati mendadak meninggalkan state tidak sinkron, Rekonsiliasi sesi basi, S-04 Status

### Community 45 - "statusCommand"
Cohesion: 0.17
Nodes (16): SummaryRow, formatInterval(), formatTokenThreshold(), routeSummaryRows(), writeConfigSummary(), TestPeerStatus_FR020(), featureList(), unsetOption() (+8 more)

### Community 47 - "testing.T"
Cohesion: 0.06
Nodes (87): TestReset_CleansStaleOwnedHosts_FR012(), TestReset_StaleHostCleanupFailure_FR012(), acquireLock(), assertTreeUnchanged(), baseConfig(), invokeWithOpts(), newTestSession(), poolFor() (+79 more)

### Community 48 - "extended"
Cohesion: 0.12
Nodes (22): bootService, releaseAsset, releaseInfo, autostart(), unitText(), autostart(), runConfigUse(), trayCall() (+14 more)

### Community 50 - "time.Time"
Cohesion: 0.15
Nodes (10): fakeClock, fakeTimer, serveHarness, fixedNow(), formatRotateTimeout(), nextDaily(), TestMonitor_FR022(), durationMillis() (+2 more)

### Community 51 - "rules"
Cohesion: 0.17
Nodes (9): answerCache, cached, rules, ValidDomain(), TestDoHCache_FR023(), matches(), TestWildcard_FR023(), routeAnswer() (+1 more)

### Community 52 - "runWith"
Cohesion: 0.17
Nodes (17): helpPage, runOptions, aboutCommand(), extractDataDir(), extractOption(), extractProfile(), isTTYReader(), isTTYWriter() (+9 more)

### Community 56 - "tty_windows.go"
Cohesion: 0.38
Nodes (4): enableVirtualTerminal(), isTTYFile(), enableVirtualTerminal(), isTTYFile()

### Community 57 - "event.go"
Cohesion: 0.39
Nodes (5): EmitFunc, Field, Level, formatEventValue(), writeEvent()

### Community 59 - "TestPrivilegeWindows_T006"
Cohesion: 0.67
Nodes (3): checkElevated(), CheckPrivilege(), TestPrivilegeWindows_T006()

### Community 62 - "os/exec.Cmd"
Cohesion: 0.40
Nodes (4): configureDetached(), configureDetached(), hideWindow(), hideWindow()

### Community 63 - "FR-012 Block hosts IPv4 selama sesi aktif"
Cohesion: 0.21
Nodes (14): FR-012 Block hosts IPv4 selama sesi aktif, T-119 Impor .conf per profil dan kontrol tunnel Windows/Linux, T-120 Proxy DNS lokal, block A persis dan config map IPv4/IPv6, ErrorCode(), hostsTestConfig(), TestDNSLifecycle_FR012(), TestDNSPortBusy_FR012(), TestDNSRecovery_FR012() (+6 more)

## Knowledge Gaps
- **44 isolated node(s):** `wgshift`, `Perintah build, vet, gofmt, test, integration, cross-compile`, `Jangan (Prohibitions)`, `Struktur Proyek (cmd, internal/cli, config, pool, state, runner, daemon)`, `Pinned Stack (Go 1.27.5, netip, JSON, os/exec, flock, x/sys)` (+39 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 205 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **18 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `FR-018 Impor dan siklus hidup WireGuard per profil` connect `FR-018 Impor dan siklus hidup WireGuard per profil` to `Agent Guide & Conventions`, `E-03 PoolState`, `Run Session & Rotation`, `Config Profile & Routes`, `FR-011 Rekonsiliasi sesi basi`, `newFixture`, `runWith`, `FR-012 Block hosts IPv4 selama sesi aktif`?**
  _High betweenness centrality (0.124) - this node is a cross-community bridge._
- **What connects `wgshift`, `Perintah build, vet, gofmt, test, integration, cross-compile`, `Jangan (Prohibitions)` to the rest of the system?**
  _44 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `Agent Guide & Conventions` be split into smaller, more focused modules?**
  _Cohesion score 0.12 - nodes in this community are weakly interconnected._
- **Why does `Daemon` connect `Daemon` to `New`, `Load`, `daemon_test.go`, `net/netip.Prefix`, `time.Time`, `ControlRequestPath`, `context.Context`, `sync.Mutex`, `net/netip.Addr`, `event.go`?**
  _High betweenness centrality (0.046) - this node is a cross-community bridge._
- **Should `E-03 PoolState` be split into smaller, more focused modules?**
  _Cohesion score 0.11857707509881422 - nodes in this community are weakly interconnected._
- **Why does `wg-out-change DESIGN v0.1` connect `Agent Guide & Conventions` to `E-03 PoolState`, `Run Session & Rotation`, `FR-018 Impor dan siklus hidup WireGuard per profil`, `Config Profile & Routes`, `FR-011 Rekonsiliasi sesi basi`?**
  _High betweenness centrality (0.041) - this node is a cross-community bridge._
- **Should `Run Session & Rotation` be split into smaller, more focused modules?**
  _Cohesion score 0.12648221343873517 - nodes in this community are weakly interconnected._