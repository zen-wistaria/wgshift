# Graph Report - wgshift  (2027-01-01)

## Corpus Check
- 210 files · ~147,440 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 5 file(s) not represented in the graph (top: (none) 3, .syso 1, .iss 1)

## Summary
- 1678 nodes · 8870 edges · 70 communities (50 shown, 20 thin omitted)
- Extraction: 84% EXTRACTED · 16% INFERRED · 0% AMBIGUOUS · INFERRED: 1404 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `820f3534`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- Agent Guide & Conventions
- FR-006 Penegakan hak administrator/root
- invokeWithOpts
- ControlRequestPath
- commandContext
- FR-012 Block hosts IPv4 selama sesi aktif
- CLI Errors & Exit Codes
- Help & Read-Only Access
- Compatibility & CI Matrix
- Operator Role & Packaging
- FR-018 Impor dan siklus hidup WireGuard per profil
- daemon_test.go
- newFixture
- time.Time
- fixture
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
- New
- Daemon
- statusCommand
- wgshift
- ControlMessage
- FR-001 Profil konfigurasi persisten
- net/netip.Addr
- Konvensi Implementasi (error berkode, exec tanpa shell, tulis atomik, owned_routes)
- Load
- FR-010 Reset pool terpakai
- testing.T
- startTunnel
- installKind
- Error
- nfpm.yaml
- io.Writer
- NewRunSession
- FR-006 Penegakan hak administrator/root
- render.go
- device
- state.Lock
- TestFakeRunner_ConcurrentCalls_T005
- domainRoutes
- .apply
- smoke.ps1
- Error
- rules
- ProfileDataDir
- maintenance.sh
- backupUser
- os/exec.Cmd
- runConfigProfiles
- waitTunnel
- state/routes.go
- .Validate
- Error
- sync.Mutex
- writeFileAtomic
- TestMonitor_FR022
- S-02 Sesi start dan stop
- TestDefaultDataDir
- Error
- trayIcon

## God Nodes (most connected - your core abstractions)
1. `newFixture()` - 78 edges
2. `Daemon` - 77 edges
3. `testConfig()` - 64 edges
4. `invokeWithOpts()` - 59 edges
5. `ConfigPath()` - 58 edges
6. `commandContext` - 56 edges
7. `Load()` - 55 edges
8. `writeCLIError()` - 51 edges
9. `saveConfig()` - 50 edges
10. `runCLI()` - 47 edges

## Surprising Connections (you probably didn't know these)
- `runConfigMap()` --implements--> `API-18 config map add/remove/list`  [EXTRACTED]
  internal/cli/map.go → docs/product/PRD.md
- `TestTunnelLifecycle_FR018()` --tests--> `FR-018 Impor dan siklus hidup WireGuard per profil`  [EXTRACTED]
  internal/daemon/wireguard_test.go → docs/product/PRD.md
- `TestTunnelPreflight_FR018()` --tests--> `FR-018 Impor dan siklus hidup WireGuard per profil`  [EXTRACTED]
  internal/daemon/wireguard_test.go → docs/product/PRD.md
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

## Communities (70 total, 20 thin omitted)

### Community 0 - "Agent Guide & Conventions"
Cohesion: 0.12
Nodes (25): AGENTS.md — wg-out-change, Agent Tooling, Aturan Output CLI (gaya terminal, warna token, status berlabel), Perintah build, vet, gofmt, test, integration, cross-compile, Graphify (graf pengetahuan repo), karpathy-guidelines (think before coding, simplicity, surgical, goal-driven), Jangan (Prohibitions), Struktur Proyek (cmd, internal/cli, config, pool, state, runner, daemon) (+17 more)

### Community 1 - "FR-006 Penegakan hak administrator/root"
Cohesion: 0.12
Nodes (24): Path data (Linux /var/lib, Windows ProgramData, flag --data-dir), API-07 rotate, API-08 status, config_fingerprint (SHA-256 ruang alamat), Direktori data (/var/lib, %ProgramData%, --data-dir), E-03 PoolState, E-04 RunSession, E-05 ControlMessage (+16 more)

### Community 2 - "invokeWithOpts"
Cohesion: 0.06
Nodes (101): TestBackupDirectory_FR024(), TestReset_CleansStaleOwnedHosts_FR012(), TestReset_StaleHostCleanupFailure_FR012(), acquireLock(), assertTreeUnchanged(), baseConfig(), invokeWithOpts(), newTestSession() (+93 more)

### Community 3 - "ControlRequestPath"
Cohesion: 0.41
Nodes (14): controlClaimPath(), TestControl_FR015_StopRequest(), TestControl_FR008_MalformedOversizedRejected(), TestControl_FR008_PoolExhaustedResponse(), TestControl_FR008_RotateInProgressRejected(), TestControl_FR008_RotateRepeated(), TestControl_FR008_ShuttingDownAndCleanup(), waitTestGone() (+6 more)

### Community 4 - "commandContext"
Cohesion: 0.13
Nodes (42): commandContext, trayCommand(), checkProfileService(), configErrorHint(), errorCode(), profileFields(), doctor(), extended() (+34 more)

### Community 5 - "FR-012 Block hosts IPv4 selama sesi aktif"
Cohesion: 0.19
Nodes (13): FR-012 Block hosts IPv4 selama sesi aktif, hostsTestConfig(), TestDNSLifecycle_FR012(), TestDNSPortBusy_FR012(), TestDNSRecovery_FR012(), TestDNSRollback_FR012(), listen(), start() (+5 more)

### Community 10 - "FR-018 Impor dan siklus hidup WireGuard per profil"
Cohesion: 0.21
Nodes (10): FR-018 Impor dan siklus hidup WireGuard per profil, T-119 Impor .conf per profil dan kontrol tunnel Windows/Linux, T-120 Proxy DNS lokal, block A persis dan config map IPv4/IPv6, readWireGuard(), ValidTunnelName(), ValidWireGuard(), WriteTunnelFile(), TestIntegrationTunnel_FR018() (+2 more)

### Community 11 - "daemon_test.go"
Cohesion: 0.11
Nodes (8): trayClass, trayMessage, trayPoint, ProfileSelection, openCodeStats, openCodeTokens, tokenResult, span

### Community 12 - "newFixture"
Cohesion: 0.12
Nodes (53): countOp(), newFixture(), ops(), runnerRoute(), testConfig(), TestRotate_AttachFailureRestoresOld(), TestRotate_SuccessAndShutdown(), testRoute() (+45 more)

### Community 13 - "time.Time"
Cohesion: 0.18
Nodes (12): transfer, fakeClock, fakeTimer, fixedNow(), formatRotateTimeout(), byteRate(), localExpiry(), dailySlot() (+4 more)

### Community 14 - "fixture"
Cohesion: 0.11
Nodes (7): Field, fixture, Level, recordedEvent, routeFromOwned(), formatEventValue(), writeEvent()

### Community 15 - "build.py"
Cohesion: 0.05
Nodes (36): env, AUTHOR, CGO_ENABLED, GH_REPO, GH_TOKEN, jobs, linux, publish (+28 more)

### Community 16 - "cli/config_test.go"
Cohesion: 0.18
Nodes (33): cliRun, TestBlockHost_AddCommaList_FR012(), TestBlockHost_AddListRemove_FR012(), TestBlockHost_ErrorsAndPermissions_FR012(), baseSetArgs(), mustConfig(), runCLI(), snapshotFile() (+25 more)

### Community 17 - "steps"
Cohesion: 0.09
Nodes (30): runs-on, steps, runs-on, steps, strategy, jobs, build, integration (+22 more)

### Community 18 - "Urutan Pemakaian"
Cohesion: 0.08
Nodes (25): Build dan rilis, Diagnosis dan pemulihan, DNS dan rute IPv6, Filter IPv4 dan pemetaan DNS per profil, Impor WireGuard, Instalasi, Layanan, tray, backup dan pembaruan, Linux (+17 more)

### Community 20 - "cli/config.go"
Cohesion: 0.23
Nodes (31): editConfig(), parseFlags(), parseIntervalSeconds(), parseTokenThresholdMillions(), permissionDenied(), renderCommandError(), requireProfile(), routeSummaryRows() (+23 more)

### Community 21 - "config/config_test.go"
Cohesion: 0.25
Nodes (25): AddRoute(), fixedTime(), intPtr(), laterTime(), stringPtr(), TestAtomic_NoTempFilesLeft(), TestConfigSet_AddressChangeAllowedWhenPoolUnused(), TestConfigSet_FirstSetRejectsPoolInUse() (+17 more)

### Community 22 - "state.RunSession"
Cohesion: 0.12
Nodes (5): validRotationReason(), validSessionState(), validActiveAddress(), validUnicastIPv6(), SessionState

### Community 23 - "Route"
Cohesion: 0.08
Nodes (36): legacySubnetAddress(), deletion(), routeExists(), TestIPRunner_DeleteAbsentMapsNotExist_T005(), netshAddrArgs(), netshRouteArgs(), routeExists(), runNetsh() (+28 more)

### Community 24 - "unblockHost"
Cohesion: 0.18
Nodes (9): hostBlockLine(), resolveHostsTarget(), TestHostsBlock_FollowsSymlink_FR012(), TestHostsBlock_InvalidHostAndContext_FR012(), TestLegacyHostsCleanup_FR012(), unblockHost(), validHost(), writeHostsFile() (+1 more)

### Community 25 - "New"
Cohesion: 0.13
Nodes (16): Options, serveHarness, New(), Run(), TestNew_InvalidConfig(), TestRun_RejectsSecondSession(), answer(), TestDomainRollback_FR025() (+8 more)

### Community 26 - "Daemon"
Cohesion: 0.08
Nodes (15): controlResult, Daemon, EmitFunc, writeControlResponseRetry(), persistedError(), resetUsage(), alreadyAbsent(), cloneRunSession() (+7 more)

### Community 27 - "statusCommand"
Cohesion: 0.18
Nodes (15): SummaryRow, formatInterval(), formatTokenThreshold(), writeConfigSummary(), TestInterfaceStatus_FR020(), TestPeerStatus_FR020(), writeOptions(), WriteSummary() (+7 more)

### Community 29 - "ControlMessage"
Cohesion: 0.17
Nodes (31): assertControlClean(), rotateErrorResponse(), rotateOKResponse(), serveRotate(), TestRotate_ErrorResponses(), TestRotate_SuccessPipeAndTTY(), TestStop_ControlFailureAndTimeout(), TestStop_ControlSuccess() (+23 more)

### Community 30 - "FR-001 Profil konfigurasi persisten"
Cohesion: 0.18
Nodes (13): API-01 config set, API-02 config show, API-03 config route add, API-04 config route remove, API-05 config route list, E-02 RouteConfig, FR-001 Profil konfigurasi persisten, FR-002 Pengelolaan route persisten (+5 more)

### Community 31 - "net/netip.Addr"
Cohesion: 0.10
Nodes (19): selectedPath(), WireGuardDNS(), Start(), queryWindowsDNS(), applyDNS(), checkDNSManager(), systemDNS(), usesResolved() (+11 more)

### Community 32 - "Konvensi Implementasi (error berkode, exec tanpa shell, tulis atomik, owned_routes)"
Cohesion: 0.33
Nodes (6): Konvensi Implementasi (error berkode, exec tanpa shell, tulis atomik, owned_routes), Penulisan atomik temp + fsync + rename, NFR-002 Keandalan (tulis atomik, crash-injection 100 iterasi), R-5 Proses mati mendadak meninggalkan state tidak sinkron, Rekonsiliasi sesi basi, Write-ahead RunSession (catat niat sebelum perintah OS)

### Community 33 - "Load"
Cohesion: 0.11
Nodes (31): HostMap, SetInput, API-18 config map add/remove/list, FR-019 Pemetaan DNS per profil, TestImportDNSRoutes_FR028(), AddBlockedHost(), AddBlockedHosts(), AddRoutes() (+23 more)

### Community 34 - "FR-010 Reset pool terpakai"
Cohesion: 0.36
Nodes (8): API-09 reset, FR-010 Reset pool terpakai, T-101 Timer rotasi otomatis, T-102 Kanal kontrol rotate, T-103 Perintah status, T-104 Perintah reset, T-105 Rekonsiliasi sesi basi, T-106 Pilot 7 hari dan dokumentasi

### Community 35 - "testing.T"
Cohesion: 0.07
Nodes (47): main(), Run(), TestAbout_ShowsVersionAuthorLicense(), TestDispatchVersionAndHelp(), TestHelp_ConfigSetOptionsDetailed(), TestHelp_RouteBlockOptionsDetailed(), TestPublicCommandsSkipPrivateProfile_FR014(), TestSubcommandHelp() (+39 more)

### Community 36 - "startTunnel"
Cohesion: 0.10
Nodes (19): Guard(), ReattachGuard(), ipNetwork(), TestNativeConfig_FR020(), interfaceLUID(), parseTunnel(), TestImportedSource_FR027(), importedGlobal() (+11 more)

### Community 37 - "installKind"
Cohesion: 0.19
Nodes (7): installKind, detectInstall(), linuxInstall(), TestLinuxInstall_FR024(), detectInstall(), TestWindowsInstall_FR024(), windowsInstall()

### Community 39 - "nfpm.yaml"
Cohesion: 0.12
Nodes (16): arch, contents, dst, file_info, src, description, mode, homepage (+8 more)

### Community 40 - "io.Writer"
Cohesion: 0.10
Nodes (31): keyReader, runOptions, aboutCommand(), extractDataDir(), extractOption(), extractProfile(), isTTYReader(), isTTYWriter() (+23 more)

### Community 41 - "NewRunSession"
Cohesion: 0.26
Nodes (12): TestRecovery_RemovesStaleOwnedHosts_FR012(), TestRecovery_UnblockHostFailureBlocksStart_FR012(), TestRecovery_CleanupUsesRecordedAddressDev(), ErrorCode(), TestSession_OwnedHosts_RoundTrip_FR012(), TestSession_OwnedHostsLimitAndValidate_FR012(), NewRunSession(), testSession() (+4 more)

### Community 42 - "FR-006 Penegakan hak administrator/root"
Cohesion: 0.19
Nodes (16): API-06 run, E-01 Config, FR-003 Alokasi alamat IPv6 dan penandaan terpakai, FR-004 Sesi start dan penerapan route dan alamat, FR-007 Rotasi otomatis berbasis interval, M-2 Rotasi terjadwal >= 99% selama pilot, NFR-010 Skalabilitas (64 route, hingga 2^32 subnet), Q-1 Apakah Windows menerima /62 dan /64 di loopback (+8 more)

### Community 43 - "render.go"
Cohesion: 0.08
Nodes (38): EventField, helpPage, Level, Style, TableColumn, Token, editLine(), remember() (+30 more)

### Community 44 - "device"
Cohesion: 0.15
Nodes (11): TestEmbeddedDriver_FR020(), TestMain(), device(), TunnelPeers(), tunnelReady(), checkDriver(), preflightTunnel(), RunTunnelService() (+3 more)

### Community 46 - "TestFakeRunner_ConcurrentCalls_T005"
Cohesion: 0.10
Nodes (16): ctxSpyRunner, openCodeTokenUsage(), parseOpenCodeTokenUsage(), TestParseOpenCodeTokenUsage_FR013(), TestFakeRunner_ConcurrentCalls_T005(), TestFakeRunner_ConfiguredErrors_T005(), TestFakeRunner_ErrFuncPerCall_T005(), TestFakeRunner_InterfacesAndLoopbackOverride_T005() (+8 more)

### Community 47 - "domainRoutes"
Cohesion: 0.08
Nodes (8): liveRunner, domainResolver, domainRoutes, lease, refreshResult, routeRunner, Server, answerText()

### Community 48 - ".apply"
Cohesion: 0.12
Nodes (15): bootService, releaseAsset, releaseInfo, updater, autostart(), profileUsesDefaultDir(), unitText(), profileUsesDefaultDir() (+7 more)

### Community 51 - "rules"
Cohesion: 0.14
Nodes (9): answerCache, cached, rules, tunnelSource, TestDoHCache_FR023(), matches(), TestWildcard_FR023(), routeAnswer() (+1 more)

### Community 52 - "ProfileDataDir"
Cohesion: 0.20
Nodes (11): profileSetArgs(), TestProfile_DefaultAndNamedDirs_FR017(), TestProfile_ListProfiles_FR017(), TestProfile_StickySelection_FR017(), TestProfile_UseSwitchesDefault_FR017(), TestProfileLifecycle_FR017(), sampleTunnel(), TestImport_FR018() (+3 more)

### Community 56 - "backupUser"
Cohesion: 0.06
Nodes (25): shellExecuteInfo, backupUser, snapshot, editMode(), screenRows(), screenRows(), privateConsole(), TestIntegrationClear_FR038() (+17 more)

### Community 57 - "os/exec.Cmd"
Cohesion: 0.40
Nodes (4): configureDetached(), configureDetached(), hideWindow(), hideWindow()

### Community 58 - "runConfigProfiles"
Cohesion: 0.12
Nodes (30): autostart(), resolveProfile(), runConfigProfiles(), runConfigUse(), completeLine(), TestClearScreen_FR038(), TestCompletion_FR037(), runRestore() (+22 more)

### Community 59 - "waitTunnel"
Cohesion: 0.29
Nodes (7): TestServiceOwnership_FR020(), TestIntegrationLocalPeers_FR020(), TestTunnelWait_FR018(), waitTunnel(), ownsService(), stopOwnedService(), stopTunnel()

### Community 60 - "state/routes.go"
Cohesion: 0.83
Nodes (3): ReadRoutes(), WriteRoutes(), DomainRoute

### Community 64 - "writeFileAtomic"
Cohesion: 0.40
Nodes (5): TestAtomic_FailedRenameCleansTemp(), TestWriteJSONAtomic_MarshalError(), wrapWriteError(), writeFileAtomic(), writeJSONAtomic()

### Community 66 - "S-02 Sesi start dan stop"
Cohesion: 0.33
Nodes (6): Baris event run (time= level= event=), Event log run (§15), FR-011 Rekonsiliasi sesi basi, NFR-003 Pemulihan sesi basi, NFR-007 Observabilitas (log event UTC RFC 3339), S-02 Sesi start dan stop

## Knowledge Gaps
- **44 isolated node(s):** `wgshift`, `Perintah build, vet, gofmt, test, integration, cross-compile`, `Jangan (Prohibitions)`, `Struktur Proyek (cmd, internal/cli, config, pool, state, runner, daemon)`, `Pinned Stack (Go 1.27.5, netip, JSON, os/exec, flock, x/sys)` (+39 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 222 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **20 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `FR-018 Impor dan siklus hidup WireGuard per profil` connect `FR-018 Impor dan siklus hidup WireGuard per profil` to `Agent Guide & Conventions`, `FR-006 Penegakan hak administrator/root`, `S-02 Sesi start dan stop`, `FR-006 Penegakan hak administrator/root`, `newFixture`, `ProfileDataDir`, `FR-001 Profil konfigurasi persisten`?**
  _High betweenness centrality (0.102) - this node is a cross-community bridge._
- **What connects `wgshift`, `Perintah build, vet, gofmt, test, integration, cross-compile`, `Jangan (Prohibitions)` to the rest of the system?**
  _44 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `Agent Guide & Conventions` be split into smaller, more focused modules?**
  _Cohesion score 0.12 - nodes in this community are weakly interconnected._
- **Why does `wg-out-change DESIGN v0.1` connect `Agent Guide & Conventions` to `FR-006 Penegakan hak administrator/root`, `FR-018 Impor dan siklus hidup WireGuard per profil`, `S-02 Sesi start dan stop`, `FR-001 Profil konfigurasi persisten`?**
  _High betweenness centrality (0.031) - this node is a cross-community bridge._
- **Should `FR-006 Penegakan hak administrator/root` be split into smaller, more focused modules?**
  _Cohesion score 0.11956521739130435 - nodes in this community are weakly interconnected._
- **Why does `TestImport_FR018()` connect `ProfileDataDir` to `Load`, `testing.T`, `commandContext`, `FR-018 Impor dan siklus hidup WireGuard per profil`, `daemon_test.go`, `cli/config_test.go`?**
  _High betweenness centrality (0.030) - this node is a cross-community bridge._
- **Should `invokeWithOpts` be split into smaller, more focused modules?**
  _Cohesion score 0.05588235294117647 - nodes in this community are weakly interconnected._