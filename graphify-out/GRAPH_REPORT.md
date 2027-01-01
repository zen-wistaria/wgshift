# Graph Report - wgshift  (2027-01-01)

## Corpus Check
- 205 files · ~144,899 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 5 file(s) not represented in the graph (top: (none) 3, .syso 1, .iss 1)

## Summary
- 1648 nodes · 8748 edges · 65 communities (47 shown, 18 thin omitted)
- Extraction: 84% EXTRACTED · 16% INFERRED · 0% AMBIGUOUS · INFERRED: 1387 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `fe30bfab`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- Agent Guide & Conventions
- E-03 PoolState
- NewPoolState
- invokeWithOpts
- commandContext
- state/control.go
- CLI Errors & Exit Codes
- Help & Read-Only Access
- Compatibility & CI Matrix
- Operator Role & Packaging
- context.Context
- daemon_test.go
- testConfig
- .Validate
- ErrorCode
- build.py
- cli/config_test.go
- steps
- Urutan Pemakaian
- Error
- cli/config.go
- config/config_test.go
- state.RunSession
- Route
- unblockHost
- newFixture
- Daemon
- ProfileDataDir
- wgshift
- time.Time
- FR-001 Profil konfigurasi persisten
- net/netip.Addr
- ControlRequestPath
- Load
- FR-011 Rekonsiliasi sesi basi
- testing.T
- startTunnel
- New
- Error
- nfpm.yaml
- io.Writer
- FR-010 Reset pool terpakai
- FR-006 Penegakan hak administrator/root
- render.go
- device
- state.Lock
- TestFakeRunner_ConcurrentCalls_T005
- domainRoutes
- rotate_test.go
- smoke.ps1
- Error
- rules
- FR-018 Impor dan siklus hidup WireGuard per profil
- maintenance.sh
- backupUser
- os/exec.Cmd
- runConfigProfiles
- waitTunnel
- trayMenu
- interfaceStatus
- Error
- Error
- trayIcon

## God Nodes (most connected - your core abstractions)
1. `newFixture()` - 78 edges
2. `Daemon` - 77 edges
3. `testConfig()` - 64 edges
4. `ConfigPath()` - 58 edges
5. `invokeWithOpts()` - 58 edges
6. `Load()` - 55 edges
7. `commandContext` - 54 edges
8. `writeCLIError()` - 51 edges
9. `saveConfig()` - 49 edges
10. `runCLI()` - 47 edges

## Surprising Connections (you probably didn't know these)
- `runConfigMap()` --implements--> `API-18 config map add/remove/list`  [EXTRACTED]
  internal/cli/map.go → docs/product/PRD.md
- `TestTunnelLifecycle_FR018()` --tests--> `FR-018 Impor dan siklus hidup WireGuard per profil`  [EXTRACTED]
  internal/daemon/wireguard_test.go → docs/product/PRD.md
- `TestRules_FR012_FR019()` --tests--> `FR-012 Block hosts IPv4 selama sesi aktif`  [EXTRACTED]
  internal/dnsproxy/proxy_test.go → docs/product/PRD.md
- `TestRules_FR012_FR019()` --tests--> `FR-019 Pemetaan DNS per profil`  [EXTRACTED]
  internal/dnsproxy/proxy_test.go → docs/product/PRD.md
- `TestMap_FR019()` --tests--> `FR-019 Pemetaan DNS per profil`  [EXTRACTED]
  internal/cli/map_test.go → docs/product/PRD.md

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Alur reset pool dan rekonsiliasi sesi basi** — docs_product_prd_fr_003, docs_product_prd_fr_010, docs_product_prd_fr_011, docs_product_prd_e_03, docs_product_prd_e_04 [EXTRACTED 1.00]
- **Alur setup config, run, dan rotasi sesi** — docs_product_prd_fr_001, docs_product_prd_fr_002, docs_product_prd_fr_004, docs_product_prd_fr_007, docs_product_prd_fr_008 [EXTRACTED 1.00]
- **Sistem gaya output terminal, blok error, dan QA visual** — docs_product_design_style_terminal, docs_product_design_color_rules, docs_product_design_error_block, agents_cli_output_rules, docs_product_design_cli_visual_qa [INFERRED 0.85]

## Communities (65 total, 18 thin omitted)

### Community 0 - "Agent Guide & Conventions"
Cohesion: 0.12
Nodes (25): AGENTS.md — wg-out-change, Agent Tooling, Aturan Output CLI (gaya terminal, warna token, status berlabel), Perintah build, vet, gofmt, test, integration, cross-compile, Graphify (graf pengetahuan repo), karpathy-guidelines (think before coding, simplicity, surgical, goal-driven), Jangan (Prohibitions), Struktur Proyek (cmd, internal/cli, config, pool, state, runner, daemon) (+17 more)

### Community 1 - "E-03 PoolState"
Cohesion: 0.12
Nodes (23): Konvensi Implementasi (error berkode, exec tanpa shell, tulis atomik, owned_routes), Path data (Linux /var/lib, Windows ProgramData, flag --data-dir), API-07 rotate, API-09 reset, Penulisan atomik temp + fsync + rename, config_fingerprint (SHA-256 ruang alamat), Direktori data (/var/lib, %ProgramData%, --data-dir), E-03 PoolState (+15 more)

### Community 2 - "NewPoolState"
Cohesion: 0.13
Nodes (30): TestReset_CleansStaleOwnedHosts_FR012(), TestReset_StaleHostCleanupFailure_FR012(), poolFor(), TestReset_StateMismatchRepaired(), TestRestorePicker_FR024(), rejectIfPoolInUse(), TestRun_AdoptsFingerprintWhenNextIndexZero(), TestLargePool_FR021() (+22 more)

### Community 3 - "invokeWithOpts"
Cohesion: 0.14
Nodes (50): TestBackupDirectory_FR024(), assertTreeUnchanged(), baseConfig(), invokeWithOpts(), newTestSession(), saveConfig(), savePoolState(), saveSession() (+42 more)

### Community 4 - "commandContext"
Cohesion: 0.12
Nodes (51): commandContext, trayCommand(), checkProfileService(), configErrorHint(), errorCode(), permissionDenied(), writeCLIError(), configDiff() (+43 more)

### Community 5 - "state/control.go"
Cohesion: 0.15
Nodes (29): controlResult, writeControlResponseRetry(), TestRouteSnapshot_FR031(), MatchControlID(), NewControlID(), NewControlRequest(), newControlRequest(), NewControlResponse() (+21 more)

### Community 10 - "context.Context"
Cohesion: 0.10
Nodes (12): download(), alreadyAbsent(), openCodeTokenUsage(), parseOpenCodeTokenUsage(), TestParseOpenCodeTokenUsage_FR013(), firewallObject(), Guard(), New() (+4 more)

### Community 11 - "daemon_test.go"
Cohesion: 0.11
Nodes (8): trayClass, trayMessage, trayPoint, ProfileSelection, openCodeStats, openCodeTokens, tokenResult, span

### Community 12 - "testConfig"
Cohesion: 0.14
Nodes (35): countOp(), ops(), runnerRoute(), testConfig(), TestRotate_SuccessAndShutdown(), testRoute(), TestRun_AddrAddFailedRollback(), TestRun_CleanShutdown() (+27 more)

### Community 14 - "ErrorCode"
Cohesion: 0.10
Nodes (26): FR-012 Block hosts IPv4 selama sesi aktif, persistedError(), TestRotate_AttachFailureRestoresOld(), TestRotate_NotRunning(), TestRotate_PoolExhausted(), TestRun_CleanupFailureAddressKept(), TestRun_DefaultRouteRemoveFailure(), TestRun_PoolExhaustedInitial() (+18 more)

### Community 15 - "build.py"
Cohesion: 0.05
Nodes (36): env, AUTHOR, CGO_ENABLED, GH_REPO, GH_TOKEN, jobs, linux, publish (+28 more)

### Community 16 - "cli/config_test.go"
Cohesion: 0.17
Nodes (35): cliRun, TestBlockHost_AddCommaList_FR012(), TestBlockHost_AddListRemove_FR012(), TestBlockHost_ErrorsAndPermissions_FR012(), baseSetArgs(), mustConfig(), runCLI(), snapshotFile() (+27 more)

### Community 17 - "steps"
Cohesion: 0.09
Nodes (30): runs-on, steps, runs-on, steps, strategy, jobs, build, integration (+22 more)

### Community 18 - "Urutan Pemakaian"
Cohesion: 0.08
Nodes (25): Build dan rilis, Diagnosis dan pemulihan, DNS dan rute IPv6, Filter IPv4 dan pemetaan DNS per profil, Impor WireGuard, Instalasi, Layanan, tray, backup dan pembaruan, Linux (+17 more)

### Community 20 - "cli/config.go"
Cohesion: 0.20
Nodes (32): editConfig(), formatInterval(), formatTokenThreshold(), parseFlags(), parseIntervalSeconds(), parseTokenThresholdMillions(), renderCommandError(), requireProfile() (+24 more)

### Community 21 - "config/config_test.go"
Cohesion: 0.14
Nodes (37): AddBlockedHost(), AddRoute(), defaultDataDirFor(), fixedTime(), intPtr(), laterTime(), stringPtr(), TestAtomic_FailedRenameCleansTemp() (+29 more)

### Community 22 - "state.RunSession"
Cohesion: 0.09
Nodes (8): configRouteRows(), ownedRouteRows(), errf(), validRotationReason(), validSessionState(), validActiveAddress(), validUnicastIPv6(), SessionState

### Community 23 - "Route"
Cohesion: 0.07
Nodes (38): ctxSpyRunner, legacySubnetAddress(), deletion(), routeExists(), TestIPRunner_DeleteAbsentMapsNotExist_T005(), interfaceLUID(), netshAddrArgs(), netshRouteArgs() (+30 more)

### Community 24 - "unblockHost"
Cohesion: 0.18
Nodes (9): hostBlockLine(), resolveHostsTarget(), TestHostsBlock_FollowsSymlink_FR012(), TestHostsBlock_InvalidHostAndContext_FR012(), TestLegacyHostsCleanup_FR012(), unblockHost(), validHost(), writeHostsFile() (+1 more)

### Community 25 - "newFixture"
Cohesion: 0.20
Nodes (19): newFixture(), TestDailyReset_FR021(), TestDailyResetRestartsTokenPolling_FR021(), TestResetBeforeScheduledRotation_FR021(), TestDailyCalendar_FR022(), TestLocalSchedule_FR022(), TestRun_AutoRotate_IntervalRotatesOnSchedule(), TestRun_AutoRotate_ManualSuccessResetsTimer() (+11 more)

### Community 26 - "Daemon"
Cohesion: 0.09
Nodes (13): Daemon, domainRoutes, lease, recoveryBudget, refreshResult, resetUsage(), cloneRunSession(), durationMillis() (+5 more)

### Community 27 - "ProfileDataDir"
Cohesion: 0.12
Nodes (27): snapshot, TestClone_FR034(), TestDiff_FR036(), TestProfileLifecycle_FR017(), TestStart_SelectedProfileUsesProfileDir_FR017(), TestReset_NextRunStartsAtIndexZero(), canceledSignalContext(), TestBackgroundSession_FailureWritesResult() (+19 more)

### Community 29 - "time.Time"
Cohesion: 0.06
Nodes (22): transfer, EmitFunc, fakeClock, fakeTimer, Field, fixture, Level, recordedEvent (+14 more)

### Community 30 - "FR-001 Profil konfigurasi persisten"
Cohesion: 0.18
Nodes (13): API-01 config set, API-02 config show, API-03 config route add, API-04 config route remove, API-05 config route list, E-02 RouteConfig, FR-001 Profil konfigurasi persisten, FR-002 Pengelolaan route persisten (+5 more)

### Community 31 - "net/netip.Addr"
Cohesion: 0.09
Nodes (23): isPoolPath(), selectedPath(), WireGuardDNS(), Start(), queryWindowsDNS(), TestIntegrationDNSWindows_FR019(), applyDNS(), checkDNSManager() (+15 more)

### Community 32 - "ControlRequestPath"
Cohesion: 0.38
Nodes (15): removeProfileFiles(), controlClaimPath(), TestControl_FR015_StopRequest(), TestControl_FR008_MalformedOversizedRejected(), TestControl_FR008_PoolExhaustedResponse(), TestControl_FR008_RotateInProgressRejected(), TestControl_FR008_RotateRepeated(), TestControl_FR008_ShuttingDownAndCleanup() (+7 more)

### Community 33 - "Load"
Cohesion: 0.12
Nodes (24): HostMap, SetInput, API-18 config map add/remove/list, FR-019 Pemetaan DNS per profil, AddBlockedHosts(), AddRoutes(), Load(), missingSetFlags() (+16 more)

### Community 34 - "FR-011 Rekonsiliasi sesi basi"
Cohesion: 0.29
Nodes (7): API-08 status, FR-009 Status sesi dan pool, FR-011 Rekonsiliasi sesi basi, NFR-003 Pemulihan sesi basi, R-5 Proses mati mendadak meninggalkan state tidak sinkron, Rekonsiliasi sesi basi, S-04 Status

### Community 35 - "testing.T"
Cohesion: 0.06
Nodes (47): main(), Run(), TestAbout_ShowsVersionAuthorLicense(), TestDispatchVersionAndHelp(), TestHelp_ConfigSetOptionsDetailed(), TestHelp_RouteBlockOptionsDetailed(), TestPublicCommandsSkipPrivateProfile_FR014(), TestSubcommandHelp() (+39 more)

### Community 36 - "startTunnel"
Cohesion: 0.11
Nodes (18): Guard(), ReattachGuard(), ipNetwork(), TestNativeConfig_FR020(), parseTunnel(), TestImportedSource_FR027(), importedGlobal(), hasLinkRoute() (+10 more)

### Community 37 - "New"
Cohesion: 0.20
Nodes (12): Options, New(), Run(), TestNew_InvalidConfig(), TestRun_RejectsSecondSession(), answer(), TestDomainRollback_FR025(), TestDomainTTL_FR025() (+4 more)

### Community 39 - "nfpm.yaml"
Cohesion: 0.12
Nodes (16): arch, contents, dst, file_info, src, description, mode, homepage (+8 more)

### Community 40 - "io.Writer"
Cohesion: 0.09
Nodes (29): bootService, keyReader, releaseAsset, releaseInfo, runOptions, aboutCommand(), profileUsesDefaultDir(), profileUsesDefaultDir() (+21 more)

### Community 41 - "FR-010 Reset pool terpakai"
Cohesion: 0.48
Nodes (7): T-007 Sesi run end-to-end, T-101 Timer rotasi otomatis, T-102 Kanal kontrol rotate, T-103 Perintah status, T-104 Perintah reset, T-105 Rekonsiliasi sesi basi, T-106 Pilot 7 hari dan dokumentasi

### Community 42 - "FR-006 Penegakan hak administrator/root"
Cohesion: 0.13
Nodes (23): Baris event run (time= level= event=), API-06 run, E-01 Config, Event log run (§15), FR-003 Alokasi alamat IPv6 dan penandaan terpakai, FR-004 Sesi start dan penerapan route dan alamat, FR-006 Penegakan hak administrator/root, FR-007 Rotasi otomatis berbasis interval (+15 more)

### Community 43 - "render.go"
Cohesion: 0.07
Nodes (41): EventField, helpPage, Level, Style, SummaryRow, TableColumn, Token, editLine() (+33 more)

### Community 44 - "device"
Cohesion: 0.15
Nodes (11): TestEmbeddedDriver_FR020(), TestMain(), device(), TunnelPeers(), tunnelReady(), checkDriver(), preflightTunnel(), RunTunnelService() (+3 more)

### Community 46 - "TestFakeRunner_ConcurrentCalls_T005"
Cohesion: 0.23
Nodes (7): TestFakeRunner_ConcurrentCalls_T005(), TestFakeRunner_ConfiguredErrors_T005(), TestFakeRunner_ErrFuncPerCall_T005(), TestFakeRunner_InterfacesAndLoopbackOverride_T005(), TestFakeRunner_RecordsAndErrors_T005(), Call, Op

### Community 47 - "domainRoutes"
Cohesion: 0.09
Nodes (5): liveRunner, domainResolver, routeRunner, Server, answerText()

### Community 48 - "rotate_test.go"
Cohesion: 0.35
Nodes (12): acquireLock(), assertControlClean(), rotateErrorResponse(), rotateOKResponse(), serveRotate(), setupLockedDir(), TestRotate_ErrorResponses(), TestRotate_InProgress() (+4 more)

### Community 51 - "rules"
Cohesion: 0.10
Nodes (15): answerCache, cached, rules, tunnelSource, TestDoHCache_FR023(), matches(), TestWildcard_FR023(), listen() (+7 more)

### Community 52 - "FR-018 Impor dan siklus hidup WireGuard per profil"
Cohesion: 0.17
Nodes (12): FR-018 Impor dan siklus hidup WireGuard per profil, T-119 Impor .conf per profil dan kontrol tunnel Windows/Linux, T-120 Proxy DNS lokal, block A persis dan config map IPv4/IPv6, readWireGuard(), ValidTunnelName(), ValidWireGuard(), WriteTunnelFile(), TestTunnelPreflight_FR018() (+4 more)

### Community 56 - "backupUser"
Cohesion: 0.08
Nodes (19): shellExecuteInfo, backupUser, editMode(), screenRows(), editMode(), screenRows(), TestIntegrationPromptScroll_FR014(), fitConsolePrompt() (+11 more)

### Community 57 - "os/exec.Cmd"
Cohesion: 0.40
Nodes (4): configureDetached(), configureDetached(), hideWindow(), hideWindow()

### Community 58 - "runConfigProfiles"
Cohesion: 0.17
Nodes (23): autostart(), unitText(), autostart(), resolveProfile(), runConfigProfiles(), runConfigUse(), CloneProfile(), AddProfile() (+15 more)

### Community 59 - "waitTunnel"
Cohesion: 0.29
Nodes (7): TestServiceOwnership_FR020(), TestIntegrationLocalPeers_FR020(), TestTunnelWait_FR018(), waitTunnel(), ownsService(), stopOwnedService(), stopTunnel()

### Community 60 - "trayMenu"
Cohesion: 0.83
Nodes (4): trayCall(), trayCommand(), trayMenu(), trayText()

## Knowledge Gaps
- **44 isolated node(s):** `wgshift`, `Perintah build, vet, gofmt, test, integration, cross-compile`, `Jangan (Prohibitions)`, `Struktur Proyek (cmd, internal/cli, config, pool, state, runner, daemon)`, `Pinned Stack (Go 1.27.5, netip, JSON, os/exec, flock, x/sys)` (+39 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 220 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **18 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `FR-018 Impor dan siklus hidup WireGuard per profil` connect `FR-018 Impor dan siklus hidup WireGuard per profil` to `Agent Guide & Conventions`, `Load`, `FR-011 Rekonsiliasi sesi basi`, `E-03 PoolState`, `FR-006 Penegakan hak administrator/root`, `testConfig`, `ProfileDataDir`, `FR-001 Profil konfigurasi persisten`?**
  _High betweenness centrality (0.101) - this node is a cross-community bridge._
- **What connects `wgshift`, `Perintah build, vet, gofmt, test, integration, cross-compile`, `Jangan (Prohibitions)` to the rest of the system?**
  _44 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `Agent Guide & Conventions` be split into smaller, more focused modules?**
  _Cohesion score 0.12 - nodes in this community are weakly interconnected._
- **Why does `Daemon` connect `Daemon` to `commandContext`, `state/control.go`, `New`, `context.Context`, `daemon_test.go`, `domainRoutes`, `Route`, `time.Time`?**
  _High betweenness centrality (0.041) - this node is a cross-community bridge._
- **Should `E-03 PoolState` be split into smaller, more focused modules?**
  _Cohesion score 0.11857707509881422 - nodes in this community are weakly interconnected._
- **Why does `TestImport_FR018()` connect `ProfileDataDir` to `Load`, `testing.T`, `commandContext`, `daemon_test.go`, `cli/config_test.go`, `FR-018 Impor dan siklus hidup WireGuard per profil`?**
  _High betweenness centrality (0.026) - this node is a cross-community bridge._
- **Should `NewPoolState` be split into smaller, more focused modules?**
  _Cohesion score 0.12701612903225806 - nodes in this community are weakly interconnected._