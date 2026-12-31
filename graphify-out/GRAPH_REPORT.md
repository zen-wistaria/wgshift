# Graph Report - wgshift  (2027-01-01)

## Corpus Check
- 185 files · ~134,952 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 5 file(s) not represented in the graph (top: (none) 3, .syso 1, .iss 1)

## Summary
- 1554 nodes · 7799 edges · 69 communities (53 shown, 16 thin omitted)
- Extraction: 84% EXTRACTED · 16% INFERRED · 0% AMBIGUOUS · INFERRED: 1264 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `405847dc`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- Agent Guide & Conventions
- E-03 PoolState
- config/config_test.go
- Config Profile & Routes
- writeCLIError
- saveConfig
- CLI Errors & Exit Codes
- Help & Read-Only Access
- Compatibility & CI Matrix
- Operator Role & Packaging
- Fake
- daemon_test.go
- newFixture
- New
- FR-010 Reset pool terpakai
- build.py
- cli/config_test.go
- steps
- Urutan Pemakaian
- Error
- cli/config.go
- Config
- device
- config.RouteConfig
- unblockHost
- fixture
- Daemon
- net/netip.Prefix
- wgshift
- NewRunSession
- LoadSelectedProfile
- Config
- state/control.go
- ControlRequestPath
- FR-006 Penegakan hak administrator/root
- testing.T
- startTunnel
- FR-018 Impor dan siklus hidup WireGuard per profil
- Error
- nfpm.yaml
- scroll_windows.go
- commandNeedsElevation
- TestBackgroundSession_SuccessEventsAndCleanStop
- render.go
- writeJSONAtomic
- state.Lock
- FR-011 Rekonsiliasi sesi basi
- net/netip.Addr
- New
- smoke.ps1
- ErrorCode
- rules
- runWith
- maintenance.sh
- backupUser
- os/exec.Cmd
- New
- Error
- statusCommand
- cli_test.go
- Error
- .Validate
- waitTunnel
- mustPool
- openCodeTokenUsage
- Error
- trayIcon

## God Nodes (most connected - your core abstractions)
1. `Daemon` - 75 edges
2. `newFixture()` - 75 edges
3. `testConfig()` - 61 edges
4. `invokeWithOpts()` - 58 edges
5. `Config` - 53 edges
6. `ConfigPath()` - 53 edges
7. `Load()` - 50 edges
8. `testRoute()` - 46 edges
9. `commandContext` - 45 edges
10. `writeCLIError()` - 45 edges

## Surprising Connections (you probably didn't know these)
- `runConfigMap()` --implements--> `API-18 config map add/remove/list`  [EXTRACTED]
  internal/cli/map.go → docs/product/PRD.md
- `TestMap_FR019()` --tests--> `FR-019 Pemetaan DNS per profil`  [EXTRACTED]
  internal/cli/map_test.go → docs/product/PRD.md
- `TestImport_FR018()` --tests--> `FR-018 Impor dan siklus hidup WireGuard per profil`  [EXTRACTED]
  internal/cli/wireguard_test.go → docs/product/PRD.md
- `runConfigMap()` --implements--> `FR-019 Pemetaan DNS per profil`  [EXTRACTED]
  internal/cli/map.go → docs/product/PRD.md
- `readWireGuard()` --implements--> `FR-018 Impor dan siklus hidup WireGuard per profil`  [EXTRACTED]
  internal/config/wireguard.go → docs/product/PRD.md

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Alur reset pool dan rekonsiliasi sesi basi** — docs_product_prd_fr_003, docs_product_prd_fr_010, docs_product_prd_fr_011, docs_product_prd_e_03, docs_product_prd_e_04 [EXTRACTED 1.00]
- **Alur setup config, run, dan rotasi sesi** — docs_product_prd_fr_001, docs_product_prd_fr_002, docs_product_prd_fr_004, docs_product_prd_fr_007, docs_product_prd_fr_008 [EXTRACTED 1.00]
- **Sistem gaya output terminal, blok error, dan QA visual** — docs_product_design_style_terminal, docs_product_design_color_rules, docs_product_design_error_block, agents_cli_output_rules, docs_product_design_cli_visual_qa [INFERRED 0.85]

## Communities (69 total, 16 thin omitted)

### Community 0 - "Agent Guide & Conventions"
Cohesion: 0.12
Nodes (25): AGENTS.md — wg-out-change, Agent Tooling, Aturan Output CLI (gaya terminal, warna token, status berlabel), Perintah build, vet, gofmt, test, integration, cross-compile, Graphify (graf pengetahuan repo), karpathy-guidelines (think before coding, simplicity, surgical, goal-driven), Jangan (Prohibitions), Struktur Proyek (cmd, internal/cli, config, pool, state, runner, daemon) (+17 more)

### Community 1 - "E-03 PoolState"
Cohesion: 0.12
Nodes (23): Konvensi Implementasi (error berkode, exec tanpa shell, tulis atomik, owned_routes), Path data (Linux /var/lib, Windows ProgramData, flag --data-dir), API-07 rotate, API-09 reset, Penulisan atomik temp + fsync + rename, config_fingerprint (SHA-256 ruang alamat), Direktori data (/var/lib, %ProgramData%, --data-dir), E-03 PoolState (+15 more)

### Community 2 - "config/config_test.go"
Cohesion: 0.22
Nodes (29): AddRoute(), fixedTime(), intPtr(), laterTime(), stringPtr(), TestAtomic_NoTempFilesLeft(), TestConfigLoadErrors(), TestConfigSet_AddressChangeAllowedWhenPoolUnused() (+21 more)

### Community 3 - "Config Profile & Routes"
Cohesion: 0.18
Nodes (13): API-01 config set, API-02 config show, API-03 config route add, API-04 config route remove, API-05 config route list, E-02 RouteConfig, FR-001 Profil konfigurasi persisten, FR-002 Pengelolaan route persisten (+5 more)

### Community 4 - "writeCLIError"
Cohesion: 0.15
Nodes (33): trayCommand(), configErrorHint(), errorCode(), permissionDenied(), writeCLIError(), doctor(), extended(), liveRuleEdit() (+25 more)

### Community 5 - "saveConfig"
Cohesion: 0.21
Nodes (31): TestBackupDirectory_FR024(), TestReset_CleansStaleOwnedHosts_FR012(), TestReset_StaleHostCleanupFailure_FR012(), acquireLock(), baseConfig(), newTestSession(), poolFor(), saveConfig() (+23 more)

### Community 10 - "Fake"
Cohesion: 0.11
Nodes (13): ctxSpyRunner, TestFakeRunner_ConcurrentCalls_T005(), TestFakeRunner_ConfiguredErrors_T005(), TestFakeRunner_ErrFuncPerCall_T005(), TestFakeRunner_InterfacesAndLoopbackOverride_T005(), TestFakeRunner_RecordsAndErrors_T005(), firewallObject(), Guard() (+5 more)

### Community 11 - "daemon_test.go"
Cohesion: 0.11
Nodes (8): trayClass, trayMessage, trayPoint, ProfileSelection, openCodeStats, openCodeTokens, tokenResult, span

### Community 12 - "newFixture"
Cohesion: 0.10
Nodes (57): Run(), countOp(), newFixture(), ops(), runnerRoute(), testConfig(), TestRotate_AttachFailureRestoresOld(), TestRotate_NotRunning() (+49 more)

### Community 13 - "New"
Cohesion: 0.12
Nodes (18): TestReset_StateMismatchRepaired(), TestStatus_CorruptAndMismatchState(), TestRun_AdoptsFingerprintWhenNextIndexZero(), errf(), New(), TestLargePool_FR021(), TestRandom_FR021(), isSHA256Hex() (+10 more)

### Community 14 - "FR-010 Reset pool terpakai"
Cohesion: 0.48
Nodes (7): T-007 Sesi run end-to-end, T-101 Timer rotasi otomatis, T-102 Kanal kontrol rotate, T-103 Perintah status, T-104 Perintah reset, T-105 Rekonsiliasi sesi basi, T-106 Pilot 7 hari dan dokumentasi

### Community 15 - "build.py"
Cohesion: 0.05
Nodes (36): env, AUTHOR, CGO_ENABLED, GH_REPO, GH_TOKEN, jobs, linux, publish (+28 more)

### Community 16 - "cli/config_test.go"
Cohesion: 0.19
Nodes (32): cliRun, TestBlockHost_AddCommaList_FR012(), TestBlockHost_AddListRemove_FR012(), TestBlockHost_ErrorsAndPermissions_FR012(), baseSetArgs(), mustConfig(), runCLI(), snapshotFile() (+24 more)

### Community 17 - "steps"
Cohesion: 0.09
Nodes (30): runs-on, steps, runs-on, steps, strategy, jobs, build, integration (+22 more)

### Community 18 - "Urutan Pemakaian"
Cohesion: 0.08
Nodes (25): Build dan rilis, Diagnosis dan pemulihan, DNS dan rute IPv6, Filter IPv4 dan pemetaan DNS per profil, Impor WireGuard, Instalasi, Layanan, tray, backup dan pembaruan, Linux (+17 more)

### Community 20 - "cli/config.go"
Cohesion: 0.24
Nodes (29): commandContext, Features, editConfig(), parseFlags(), parseIntervalSeconds(), parseTokenThresholdMillions(), renderCommandError(), requireProfile() (+21 more)

### Community 21 - "Config"
Cohesion: 0.10
Nodes (32): Config, HostMap, fakeClock, fakeTimer, API-18 config map add/remove/list, FR-019 Pemetaan DNS per profil, fixedNow(), sampleTunnel() (+24 more)

### Community 22 - "device"
Cohesion: 0.20
Nodes (9): TestEmbeddedDriver_FR020(), TestMain(), TunnelPeers(), checkDriver(), preflightTunnel(), RunTunnelService(), TunnelPeers(), tunnelReady() (+1 more)

### Community 23 - "config.RouteConfig"
Cohesion: 0.31
Nodes (3): validRouteDestination(), validRouteGateway(), ownedRouteFromConfig()

### Community 24 - "unblockHost"
Cohesion: 0.18
Nodes (9): hostBlockLine(), resolveHostsTarget(), TestHostsBlock_FollowsSymlink_FR012(), TestHostsBlock_InvalidHostAndContext_FR012(), TestLegacyHostsCleanup_FR012(), unblockHost(), validHost(), writeHostsFile() (+1 more)

### Community 25 - "fixture"
Cohesion: 0.07
Nodes (14): EmitFunc, Field, fixture, Level, recordedEvent, serveHarness, routeFromOwned(), formatEventValue() (+6 more)

### Community 26 - "Daemon"
Cohesion: 0.07
Nodes (21): controlResult, Daemon, domainRoutes, lease, recoveryBudget, refreshResult, writeControlResponseRetry(), legacySubnetAddress() (+13 more)

### Community 27 - "net/netip.Prefix"
Cohesion: 0.08
Nodes (35): deletion(), ipNetwork(), routeExists(), TestIPRunner_DeleteAbsentMapsNotExist_T005(), netshAddrArgs(), netshRouteArgs(), routeExists(), runNetsh() (+27 more)

### Community 29 - "NewRunSession"
Cohesion: 0.29
Nodes (11): ErrorCode(), TestSession_OwnedHosts_RoundTrip_FR012(), TestSession_OwnedHostsLimitAndValidate_FR012(), NewRunSession(), testSession(), TestSession_E04_LoadErrors(), TestSession_E04_RoundTrip(), TestSession_E04_Transitions() (+3 more)

### Community 30 - "LoadSelectedProfile"
Cohesion: 0.22
Nodes (10): resolveProfile(), profileSetArgs(), TestProfile_DefaultAndNamedDirs_FR017(), TestProfile_ListProfiles_FR017(), TestProfile_StickySelection_FR017(), TestProfile_UseSwitchesDefault_FR017(), LoadSelectedProfile(), ProfilePath() (+2 more)

### Community 31 - "Config"
Cohesion: 0.08
Nodes (24): tunnelSource, WireGuardDNS(), Start(), queryWindowsDNS(), TestIntegrationDNSWindows_FR019(), applyDNS(), checkDNSManager(), systemDNS() (+16 more)

### Community 32 - "state/control.go"
Cohesion: 0.21
Nodes (24): rotateErrorResponse(), rotateOKResponse(), MatchControlID(), NewControlID(), NewControlRequest(), newControlRequest(), NewControlResponse(), NewRulesRequest() (+16 more)

### Community 33 - "ControlRequestPath"
Cohesion: 0.31
Nodes (18): assertControlClean(), serveRotate(), TestStop_ControlFailureAndTimeout(), TestStop_ControlSuccess(), controlClaimPath(), TestControl_FR015_StopRequest(), TestControl_FR008_MalformedOversizedRejected(), TestControl_FR008_PoolExhaustedResponse() (+10 more)

### Community 34 - "FR-006 Penegakan hak administrator/root"
Cohesion: 0.13
Nodes (23): Baris event run (time= level= event=), API-06 run, E-01 Config, Event log run (§15), FR-003 Alokasi alamat IPv6 dan penandaan terpakai, FR-004 Sesi start dan penerapan route dan alamat, FR-006 Penegakan hak administrator/root, FR-007 Rotasi otomatis berbasis interval (+15 more)

### Community 35 - "testing.T"
Cohesion: 0.12
Nodes (40): assertTreeUnchanged(), invokeWithOpts(), selectProfile(), snapshotTree(), TestRunEntry_ElevatesAdminCommand_FR014(), TestRunEntry_ElevationCancelled_FR014(), TestRunEntry_NoElevationForHelpVersion_FR014(), TestRunEntry_StripsHoldMarker_FR014() (+32 more)

### Community 36 - "startTunnel"
Cohesion: 0.09
Nodes (20): Guard(), ReattachGuard(), TestNativeConfig_FR020(), interfaceLUID(), parseTunnel(), TestImportedSource_FR027(), importedGlobal(), device() (+12 more)

### Community 37 - "FR-018 Impor dan siklus hidup WireGuard per profil"
Cohesion: 0.18
Nodes (16): FR-012 Block hosts IPv4 selama sesi aktif, FR-018 Impor dan siklus hidup WireGuard per profil, T-119 Impor .conf per profil dan kontrol tunnel Windows/Linux, T-120 Proxy DNS lokal, block A persis dan config map IPv4/IPv6, ErrorCode(), hostsTestConfig(), TestDNSLifecycle_FR012(), TestDNSPortBusy_FR012() (+8 more)

### Community 39 - "nfpm.yaml"
Cohesion: 0.12
Nodes (16): arch, contents, dst, file_info, src, description, mode, homepage (+8 more)

### Community 40 - "scroll_windows.go"
Cohesion: 0.24
Nodes (7): shellExecuteInfo, TestIntegrationPromptScroll_FR014(), fitConsolePrompt(), promptHeight(), readPromptLine(), resizeConsole(), TestPromptBuffer_FR014()

### Community 41 - "commandNeedsElevation"
Cohesion: 0.15
Nodes (12): TestHelpStyle_API10(), TestHelpTopics_API10_FR014(), TestHelpUnknown_API10(), TestRemovedCommands_FR026(), commandNeedsElevation(), configNeedsElevation(), splitCommandLine(), TestCommandNeedsElevation_FR014() (+4 more)

### Community 42 - "TestBackgroundSession_SuccessEventsAndCleanStop"
Cohesion: 0.19
Nodes (17): TestLiveRules_FR029(), TestStart_SelectedProfileUsesProfileDir_FR017(), canceledSignalContext(), TestBackgroundSession_FailureWritesResult(), TestBackgroundSession_SuccessEventsAndCleanStop(), TestStart_BackgroundFailureResult(), TestStart_ImportRequiredAndPrivilege_FR018(), TestStart_LaunchesBackgroundAndReportsSuccess() (+9 more)

### Community 43 - "render.go"
Cohesion: 0.10
Nodes (30): EventField, helpPage, Level, Style, TableColumn, Token, helpRequest(), writeSections() (+22 more)

### Community 44 - "writeJSONAtomic"
Cohesion: 0.40
Nodes (5): TestAtomic_FailedRenameCleansTemp(), TestWriteJSONAtomic_MarshalError(), wrapWriteError(), writeFileAtomic(), writeJSONAtomic()

### Community 46 - "FR-011 Rekonsiliasi sesi basi"
Cohesion: 0.29
Nodes (7): API-08 status, FR-009 Status sesi dan pool, FR-011 Rekonsiliasi sesi basi, NFR-003 Pemulihan sesi basi, R-5 Proses mati mendadak meninggalkan state tidak sinkron, Rekonsiliasi sesi basi, S-04 Status

### Community 47 - "net/netip.Addr"
Cohesion: 0.10
Nodes (4): liveRunner, domainResolver, routeRunner, Server

### Community 48 - "New"
Cohesion: 0.19
Nodes (11): Options, New(), TestNew_InvalidConfig(), TestRun_RejectsSecondSession(), answer(), TestDomainRollback_FR025(), TestDomainTTL_FR025(), TestExistingDNSRoute_FR028() (+3 more)

### Community 50 - "ErrorCode"
Cohesion: 0.18
Nodes (10): checkEuid(), CheckPrivilege(), TestIPRunner_RejectsUnsafeInputBeforeExec_T005(), TestPrivilege_NonAdminDenied(), checkElevated(), CheckPrivilege(), TestPrivilegeWindows_T006(), ErrorCode() (+2 more)

### Community 51 - "rules"
Cohesion: 0.09
Nodes (16): tokenStub, answerCache, cached, rules, ValidDomain(), TestDoHCache_FR023(), matches(), TestWildcard_FR023() (+8 more)

### Community 52 - "runWith"
Cohesion: 0.15
Nodes (19): releaseAsset, releaseInfo, runOptions, aboutCommand(), extractDataDir(), extractOption(), extractProfile(), isTTYReader() (+11 more)

### Community 56 - "backupUser"
Cohesion: 0.16
Nodes (7): backupUser, enableVirtualTerminal(), isTTYFile(), enableVirtualTerminal(), isTTYFile(), backupOwner(), backupOwner()

### Community 57 - "os/exec.Cmd"
Cohesion: 0.40
Nodes (4): configureDetached(), configureDetached(), hideWindow(), hideWindow()

### Community 58 - "New"
Cohesion: 0.11
Nodes (24): bootService, snapshot, autostart(), unitText(), autostart(), runConfigUse(), runRestore(), trayCall() (+16 more)

### Community 60 - "statusCommand"
Cohesion: 0.18
Nodes (15): SummaryRow, formatInterval(), formatTokenThreshold(), writeConfigSummary(), TestInterfaceStatus_FR020(), TestPeerStatus_FR020(), writeOptions(), WriteSummary() (+7 more)

### Community 61 - "cli_test.go"
Cohesion: 0.31
Nodes (8): main(), Run(), TestAbout_ShowsVersionAuthorLicense(), TestDispatchVersionAndHelp(), TestHelp_ConfigSetOptionsDetailed(), TestHelp_RouteBlockOptionsDetailed(), TestPublicCommandsSkipPrivateProfile_FR014(), TestSubcommandHelp()

### Community 63 - ".Validate"
Cohesion: 0.28
Nodes (7): validBlock(), validInterfaceName(), validTimestamp(), readWireGuard(), ValidTunnelName(), ValidWireGuard(), WriteTunnelFile()

### Community 64 - "waitTunnel"
Cohesion: 0.29
Nodes (7): TestServiceOwnership_FR020(), TestIntegrationLocalPeers_FR020(), TestTunnelWait_FR018(), waitTunnel(), ownsService(), stopOwnedService(), stopTunnel()

### Community 65 - "mustPool"
Cohesion: 0.29
Nodes (8): ErrorCode(), mustPool(), TestPool_AddressFullVariant(), TestPool_AllocateSequence(), TestPool_Exhausted(), TestPool_Fingerprint(), TestPool_InvalidConfig(), TestPool_NFR010_MaxPool32()

### Community 66 - "openCodeTokenUsage"
Cohesion: 0.67
Nodes (3): openCodeTokenUsage(), parseOpenCodeTokenUsage(), TestParseOpenCodeTokenUsage_FR013()

## Knowledge Gaps
- **44 isolated node(s):** `wgshift`, `Perintah build, vet, gofmt, test, integration, cross-compile`, `Jangan (Prohibitions)`, `Struktur Proyek (cmd, internal/cli, config, pool, state, runner, daemon)`, `Pinned Stack (Go 1.27.5, netip, JSON, os/exec, flock, x/sys)` (+39 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 218 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **16 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `FR-018 Impor dan siklus hidup WireGuard per profil` connect `FR-018 Impor dan siklus hidup WireGuard per profil` to `Agent Guide & Conventions`, `E-03 PoolState`, `FR-006 Penegakan hak administrator/root`, `Config Profile & Routes`, `FR-011 Rekonsiliasi sesi basi`, `Config`, `Config`, `.Validate`?**
  _High betweenness centrality (0.130) - this node is a cross-community bridge._
- **Are the 46 inferred relationships involving `newFixture()` (e.g. with `TestControl_FR015_StopRequest()` and `TestControl_FR008_MalformedOversizedRejected()`) actually correct?**
  _`newFixture()` has 46 INFERRED edges - model-reasoned connections that need verification._
- **What connects `wgshift`, `Perintah build, vet, gofmt, test, integration, cross-compile`, `Jangan (Prohibitions)` to the rest of the system?**
  _44 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `Agent Guide & Conventions` be split into smaller, more focused modules?**
  _Cohesion score 0.12 - nodes in this community are weakly interconnected._
- **Why does `TestImport_FR018()` connect `Config` to `testing.T`, `writeCLIError`, `FR-018 Impor dan siklus hidup WireGuard per profil`, `daemon_test.go`, `cli/config_test.go`, `New`?**
  _High betweenness centrality (0.034) - this node is a cross-community bridge._
- **Should `E-03 PoolState` be split into smaller, more focused modules?**
  _Cohesion score 0.11857707509881422 - nodes in this community are weakly interconnected._
- **Why does `Config` connect `Config` to `config/config_test.go`, `writeCLIError`, `saveConfig`, `Fake`, `daemon_test.go`, `newFixture`, `cli/config.go`, `config.RouteConfig`, `fixture`, `Daemon`, `Config`, `testing.T`, `FR-018 Impor dan siklus hidup WireGuard per profil`, `TestBackgroundSession_SuccessEventsAndCleanStop`, `net/netip.Addr`, `New`, `rules`, `New`, `statusCommand`, `.Validate`?**
  _High betweenness centrality (0.032) - this node is a cross-community bridge._