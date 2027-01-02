# Graph Report - wgshift  (2027-01-02)

## Corpus Check
- 211 files · ~149,227 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 5 file(s) not represented in the graph (top: (none) 3, .syso 1, .iss 1)

## Summary
- 1686 nodes · 8943 edges · 64 communities (47 shown, 17 thin omitted)
- Extraction: 84% EXTRACTED · 16% INFERRED · 0% AMBIGUOUS · INFERRED: 1425 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `67e7b483`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- Agent Guide & Conventions
- E-03 PoolState
- New
- ControlRequestPath
- commandContext
- .Validate
- CLI Errors & Exit Codes
- Help & Read-Only Access
- Compatibility & CI Matrix
- Operator Role & Packaging
- FR-011 Rekonsiliasi sesi basi
- daemon_test.go
- daemon_test.go
- saveConfig
- .apply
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
- NewRunSession
- Daemon
- statusCommand
- wgshift
- ControlMessage
- FR-001 Profil konfigurasi persisten
- cli_test.go
- newFixture
- time.Time
- FR-010 Reset pool terpakai
- testing.T
- startTunnel
- installKind
- Error
- nfpm.yaml
- io.Writer
- TestPrivilege_NonAdminDenied
- FR-006 Penegakan hak administrator/root
- render.go
- os/exec.Cmd
- state.Lock
- TestFakeRunner_ConcurrentCalls_T005
- domainRoutes
- Error
- smoke.ps1
- FR-018 Impor dan siklus hidup WireGuard per profil
- rules
- New
- maintenance.sh
- backupUser
- runConfigProfiles
- waitTunnel
- config.Config
- Error
- .Validate
- Error
- trayIcon

## God Nodes (most connected - your core abstractions)
1. `newFixture()` - 78 edges
2. `Daemon` - 77 edges
3. `testConfig()` - 64 edges
4. `invokeWithOpts()` - 59 edges
5. `ConfigPath()` - 58 edges
6. `commandContext` - 57 edges
7. `Load()` - 55 edges
8. `saveConfig()` - 52 edges
9. `writeCLIError()` - 51 edges
10. `runCLI()` - 49 edges

## Surprising Connections (you probably didn't know these)
- `runConfigMap()` --implements--> `API-18 config map add/remove/list`  [EXTRACTED]
  internal/cli/map.go → docs/product/PRD.md
- `TestMap_FR019()` --tests--> `FR-019 Pemetaan DNS per profil`  [EXTRACTED]
  internal/cli/map_test.go → docs/product/PRD.md
- `TestImport_FR018()` --tests--> `FR-018 Impor dan siklus hidup WireGuard per profil`  [EXTRACTED]
  internal/cli/wireguard_test.go → docs/product/PRD.md
- `runConfigMap()` --implements--> `FR-019 Pemetaan DNS per profil`  [EXTRACTED]
  internal/cli/map.go → docs/product/PRD.md
- `applyDNS()` --implements--> `FR-012 Block hosts IPv4 selama sesi aktif`  [EXTRACTED]
  internal/runner/dns_windows.go → docs/product/PRD.md

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Alur reset pool dan rekonsiliasi sesi basi** — docs_product_prd_fr_003, docs_product_prd_fr_010, docs_product_prd_fr_011, docs_product_prd_e_03, docs_product_prd_e_04 [EXTRACTED 1.00]
- **Alur setup config, run, dan rotasi sesi** — docs_product_prd_fr_001, docs_product_prd_fr_002, docs_product_prd_fr_004, docs_product_prd_fr_007, docs_product_prd_fr_008 [EXTRACTED 1.00]
- **Sistem gaya output terminal, blok error, dan QA visual** — docs_product_design_style_terminal, docs_product_design_color_rules, docs_product_design_error_block, agents_cli_output_rules, docs_product_design_cli_visual_qa [INFERRED 0.85]

## Communities (64 total, 17 thin omitted)

### Community 0 - "Agent Guide & Conventions"
Cohesion: 0.12
Nodes (25): AGENTS.md — wg-out-change, Agent Tooling, Aturan Output CLI (gaya terminal, warna token, status berlabel), Perintah build, vet, gofmt, test, integration, cross-compile, Graphify (graf pengetahuan repo), karpathy-guidelines (think before coding, simplicity, surgical, goal-driven), Jangan (Prohibitions), Struktur Proyek (cmd, internal/cli, config, pool, state, runner, daemon) (+17 more)

### Community 1 - "E-03 PoolState"
Cohesion: 0.12
Nodes (23): Konvensi Implementasi (error berkode, exec tanpa shell, tulis atomik, owned_routes), Path data (Linux /var/lib, Windows ProgramData, flag --data-dir), API-07 rotate, API-09 reset, Penulisan atomik temp + fsync + rename, config_fingerprint (SHA-256 ruang alamat), Direktori data (/var/lib, %ProgramData%, --data-dir), E-03 PoolState (+15 more)

### Community 2 - "New"
Cohesion: 0.13
Nodes (43): TestReset_CleansStaleOwnedHosts_FR012(), TestReset_StaleHostCleanupFailure_FR012(), newTestSession(), poolFor(), savePoolState(), saveSession(), TestConfigEdits_NonPrefixPreservePoolState_CLI(), TestProfileLifecycle_FR017() (+35 more)

### Community 3 - "ControlRequestPath"
Cohesion: 0.23
Nodes (25): assertControlClean(), serveRotate(), TestStop_ControlFailureAndTimeout(), TestStop_ControlSuccess(), controlClaimPath(), TestControl_FR015_StopRequest(), TestControl_FR008_MalformedOversizedRejected(), TestControl_FR008_PoolExhaustedResponse() (+17 more)

### Community 4 - "commandContext"
Cohesion: 0.13
Nodes (44): commandContext, trayCommand(), checkProfileService(), configErrorHint(), errorCode(), lockProfileSwitch(), profileFields(), doctor() (+36 more)

### Community 5 - ".Validate"
Cohesion: 0.09
Nodes (21): HostMap, errf(), validBlock(), parseMap(), RemoveHostMap(), validateMaps(), validHost(), validInterfaceName() (+13 more)

### Community 10 - "FR-011 Rekonsiliasi sesi basi"
Cohesion: 0.29
Nodes (7): API-08 status, FR-009 Status sesi dan pool, FR-011 Rekonsiliasi sesi basi, NFR-003 Pemulihan sesi basi, R-5 Proses mati mendadak meninggalkan state tidak sinkron, Rekonsiliasi sesi basi, S-04 Status

### Community 11 - "daemon_test.go"
Cohesion: 0.11
Nodes (8): trayClass, trayMessage, trayPoint, ProfileSelection, openCodeStats, openCodeTokens, tokenResult, span

### Community 12 - "daemon_test.go"
Cohesion: 0.12
Nodes (45): persistedError(), countOp(), ops(), runnerRoute(), testConfig(), TestRotate_AttachFailureRestoresOld(), TestRotate_NotRunning(), TestRotate_PoolExhausted() (+37 more)

### Community 13 - "saveConfig"
Cohesion: 0.11
Nodes (42): TestBackupDirectory_FR024(), baseConfig(), saveConfig(), TestRunInteractive_ResetConfirmation_FR014(), TestLiveRules_FR029(), TestDailyResetOptions_FR021(), TestClone_FR034(), TestDiff_FR036() (+34 more)

### Community 14 - ".apply"
Cohesion: 0.12
Nodes (15): bootService, releaseAsset, releaseInfo, updater, autostart(), profileUsesDefaultDir(), unitText(), profileUsesDefaultDir() (+7 more)

### Community 15 - "build.py"
Cohesion: 0.05
Nodes (36): env, AUTHOR, CGO_ENABLED, GH_REPO, GH_TOKEN, jobs, linux, publish (+28 more)

### Community 16 - "cli/config_test.go"
Cohesion: 0.15
Nodes (40): cliRun, TestBlockHost_AddCommaList_FR012(), TestBlockHost_AddListRemove_FR012(), TestBlockHost_ErrorsAndPermissions_FR012(), baseSetArgs(), mustConfig(), runCLI(), snapshotFile() (+32 more)

### Community 17 - "steps"
Cohesion: 0.09
Nodes (30): runs-on, steps, runs-on, steps, strategy, jobs, build, integration (+22 more)

### Community 18 - "Urutan Pemakaian"
Cohesion: 0.08
Nodes (25): Build dan rilis, Diagnosis dan pemulihan, DNS dan rute IPv6, Filter IPv4 dan pemetaan DNS per profil, Impor WireGuard, Instalasi, Layanan, tray, backup dan pembaruan, Linux (+17 more)

### Community 20 - "cli/config.go"
Cohesion: 0.21
Nodes (34): editConfig(), formatInterval(), formatTokenThreshold(), parseFlags(), parseIntervalSeconds(), parseTokenThresholdMillions(), permissionDenied(), renderCommandError() (+26 more)

### Community 21 - "config/config_test.go"
Cohesion: 0.16
Nodes (33): AddRoute(), defaultDataDirFor(), fixedTime(), intPtr(), laterTime(), stringPtr(), TestAtomic_FailedRenameCleansTemp(), TestAtomic_NoTempFilesLeft() (+25 more)

### Community 22 - "state.RunSession"
Cohesion: 0.10
Nodes (6): errf(), validRotationReason(), validSessionState(), validActiveAddress(), validUnicastIPv6(), SessionState

### Community 23 - "Route"
Cohesion: 0.06
Nodes (47): ctxSpyRunner, legacySubnetAddress(), openCodeTokenUsage(), parseOpenCodeTokenUsage(), TestParseOpenCodeTokenUsage_FR013(), applyDNS(), dnsRuleNames(), nrpt() (+39 more)

### Community 24 - "unblockHost"
Cohesion: 0.18
Nodes (9): hostBlockLine(), resolveHostsTarget(), TestHostsBlock_FollowsSymlink_FR012(), TestHostsBlock_InvalidHostAndContext_FR012(), TestLegacyHostsCleanup_FR012(), unblockHost(), validHost(), writeHostsFile() (+1 more)

### Community 25 - "NewRunSession"
Cohesion: 0.26
Nodes (12): TestRecovery_RemovesStaleOwnedHosts_FR012(), TestRecovery_UnblockHostFailureBlocksStart_FR012(), TestControl_E05_Validation(), ErrorCode(), TestSession_OwnedHosts_RoundTrip_FR012(), TestSession_OwnedHostsLimitAndValidate_FR012(), NewRunSession(), testSession() (+4 more)

### Community 26 - "Daemon"
Cohesion: 0.09
Nodes (11): Daemon, resetUsage(), alreadyAbsent(), cloneRunSession(), ownedRouteFromConfig(), runnerRouteFromOwned(), RulesDir(), DeleteRunSession() (+3 more)

### Community 27 - "statusCommand"
Cohesion: 0.33
Nodes (6): TestInterfaceStatus_FR020(), configRouteRows(), derefAddress(), interfaceStatus(), ownedRouteRows(), statusCommand()

### Community 29 - "ControlMessage"
Cohesion: 0.12
Nodes (23): controlResult, readControlResponse(), rotateErrorResponse(), rotateOKResponse(), writeControlResponseRetry(), TestRouteSnapshot_FR031(), MatchControlID(), NewControlID() (+15 more)

### Community 30 - "FR-001 Profil konfigurasi persisten"
Cohesion: 0.18
Nodes (13): API-01 config set, API-02 config show, API-03 config route add, API-04 config route remove, API-05 config route list, E-02 RouteConfig, FR-001 Profil konfigurasi persisten, FR-002 Pengelolaan route persisten (+5 more)

### Community 31 - "cli_test.go"
Cohesion: 0.31
Nodes (8): main(), Run(), TestAbout_ShowsVersionAuthorLicense(), TestDispatchVersionAndHelp(), TestHelp_ConfigSetOptionsDetailed(), TestHelp_RouteBlockOptionsDetailed(), TestPublicCommandsSkipPrivateProfile_FR014(), TestSubcommandHelp()

### Community 32 - "newFixture"
Cohesion: 0.20
Nodes (19): newFixture(), TestDailyReset_FR021(), TestDailyResetRestartsTokenPolling_FR021(), TestResetBeforeScheduledRotation_FR021(), TestDailyCalendar_FR022(), TestLocalSchedule_FR022(), TestRun_AutoRotate_IntervalRotatesOnSchedule(), TestRun_AutoRotate_ManualSuccessResetsTimer() (+11 more)

### Community 33 - "time.Time"
Cohesion: 0.06
Nodes (22): transfer, fakeClock, fakeTimer, Field, fixture, Level, recordedEvent, recoveryBudget (+14 more)

### Community 34 - "FR-010 Reset pool terpakai"
Cohesion: 0.48
Nodes (7): T-007 Sesi run end-to-end, T-101 Timer rotasi otomatis, T-102 Kanal kontrol rotate, T-103 Perintah status, T-104 Perintah reset, T-105 Rekonsiliasi sesi basi, T-106 Pilot 7 hari dan dokumentasi

### Community 35 - "testing.T"
Cohesion: 0.07
Nodes (61): acquireLock(), assertTreeUnchanged(), invokeWithOpts(), selectProfile(), snapshotTree(), TestRunEntry_ElevatesAdminCommand_FR014(), TestRunEntry_ElevationCancelled_FR014(), TestRunEntry_NoElevationForHelpVersion_FR014() (+53 more)

### Community 36 - "startTunnel"
Cohesion: 0.06
Nodes (31): TestIntegrationResolvedLoopback_FR012(), applyDNS(), checkDNSManager(), resolvedProxyRoute(), systemDNS(), usesResolved(), Guard(), ReattachGuard() (+23 more)

### Community 37 - "installKind"
Cohesion: 0.19
Nodes (7): installKind, detectInstall(), linuxInstall(), TestLinuxInstall_FR024(), detectInstall(), TestWindowsInstall_FR024(), windowsInstall()

### Community 39 - "nfpm.yaml"
Cohesion: 0.12
Nodes (16): arch, contents, dst, file_info, src, description, mode, homepage (+8 more)

### Community 40 - "io.Writer"
Cohesion: 0.08
Nodes (38): helpPage, keyReader, runOptions, Style, aboutCommand(), extractDataDir(), extractOption(), extractProfile() (+30 more)

### Community 41 - "TestPrivilege_NonAdminDenied"
Cohesion: 0.27
Nodes (6): checkEuid(), CheckPrivilege(), TestPrivilege_NonAdminDenied(), checkElevated(), CheckPrivilege(), TestPrivilegeWindows_T006()

### Community 42 - "FR-006 Penegakan hak administrator/root"
Cohesion: 0.13
Nodes (23): Baris event run (time= level= event=), API-06 run, E-01 Config, Event log run (§15), FR-003 Alokasi alamat IPv6 dan penandaan terpakai, FR-004 Sesi start dan penerapan route dan alamat, FR-006 Penegakan hak administrator/root, FR-007 Rotasi otomatis berbasis interval (+15 more)

### Community 43 - "render.go"
Cohesion: 0.11
Nodes (30): EventField, Level, SummaryRow, TableColumn, Token, TestPeerStatus_FR020(), formatEventValue(), ParseResetAnswer() (+22 more)

### Community 44 - "os/exec.Cmd"
Cohesion: 0.40
Nodes (4): configureDetached(), configureDetached(), hideWindow(), hideWindow()

### Community 46 - "TestFakeRunner_ConcurrentCalls_T005"
Cohesion: 0.11
Nodes (11): TestFakeRunner_ConcurrentCalls_T005(), TestFakeRunner_ConfiguredErrors_T005(), TestFakeRunner_ErrFuncPerCall_T005(), TestFakeRunner_InterfacesAndLoopbackOverride_T005(), TestFakeRunner_RecordsAndErrors_T005(), New(), New(), Call (+3 more)

### Community 47 - "domainRoutes"
Cohesion: 0.06
Nodes (20): liveRunner, domainResolver, domainRoutes, lease, refreshResult, routeRunner, Server, tunnelSource (+12 more)

### Community 50 - "FR-018 Impor dan siklus hidup WireGuard per profil"
Cohesion: 0.17
Nodes (16): API-18 config map add/remove/list, FR-012 Block hosts IPv4 selama sesi aktif, FR-018 Impor dan siklus hidup WireGuard per profil, FR-019 Pemetaan DNS per profil, T-119 Impor .conf per profil dan kontrol tunnel Windows/Linux, T-120 Proxy DNS lokal, block A persis dan config map IPv4/IPv6, ErrorCode(), hostsTestConfig() (+8 more)

### Community 51 - "rules"
Cohesion: 0.15
Nodes (8): answerCache, cached, rules, TestDoHCache_FR023(), matches(), TestWildcard_FR023(), routeAnswer(), TestRouteAnswers_FR025()

### Community 52 - "New"
Cohesion: 0.14
Nodes (14): EmitFunc, Options, serveHarness, New(), Run(), TestNew_InvalidConfig(), TestRun_RejectsSecondSession(), answer() (+6 more)

### Community 56 - "backupUser"
Cohesion: 0.07
Nodes (24): shellExecuteInfo, backupUser, editMode(), screenRows(), editMode(), screenRows(), privateConsole(), TestIntegrationClear_FR038() (+16 more)

### Community 58 - "runConfigProfiles"
Cohesion: 0.12
Nodes (27): snapshot, autostart(), runConfigProfiles(), completeLine(), TestClearScreen_FR038(), TestCompletion_FR037(), TestRenameDirectoryConflict_FR035(), runRestore() (+19 more)

### Community 59 - "waitTunnel"
Cohesion: 0.29
Nodes (7): TestServiceOwnership_FR020(), TestIntegrationLocalPeers_FR020(), TestTunnelWait_FR018(), waitTunnel(), ownsService(), stopOwnedService(), stopTunnel()

### Community 61 - "config.Config"
Cohesion: 0.12
Nodes (21): SetInput, AddBlockedHost(), AddBlockedHosts(), AddRoutes(), missingSetFlags(), rejectIfPoolInUse(), RemoveBlockedHost(), RemoveRoute() (+13 more)

## Knowledge Gaps
- **44 isolated node(s):** `wgshift`, `Perintah build, vet, gofmt, test, integration, cross-compile`, `Jangan (Prohibitions)`, `Struktur Proyek (cmd, internal/cli, config, pool, state, runner, daemon)`, `Pinned Stack (Go 1.27.5, netip, JSON, os/exec, flock, x/sys)` (+39 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 221 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **17 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `FR-018 Impor dan siklus hidup WireGuard per profil` connect `FR-018 Impor dan siklus hidup WireGuard per profil` to `Agent Guide & Conventions`, `E-03 PoolState`, `.Validate`, `FR-006 Penegakan hak administrator/root`, `FR-011 Rekonsiliasi sesi basi`, `cli/config_test.go`, `Route`, `config.Config`, `FR-001 Profil konfigurasi persisten`?**
  _High betweenness centrality (0.102) - this node is a cross-community bridge._
- **What connects `wgshift`, `Perintah build, vet, gofmt, test, integration, cross-compile`, `Jangan (Prohibitions)` to the rest of the system?**
  _44 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `Agent Guide & Conventions` be split into smaller, more focused modules?**
  _Cohesion score 0.12 - nodes in this community are weakly interconnected._
- **Why does `wg-out-change DESIGN v0.1` connect `Agent Guide & Conventions` to `E-03 PoolState`, `FR-011 Rekonsiliasi sesi basi`, `FR-006 Penegakan hak administrator/root`, `FR-018 Impor dan siklus hidup WireGuard per profil`, `FR-001 Profil konfigurasi persisten`?**
  _High betweenness centrality (0.035) - this node is a cross-community bridge._
- **Should `E-03 PoolState` be split into smaller, more focused modules?**
  _Cohesion score 0.11857707509881422 - nodes in this community are weakly interconnected._
- **Why does `Daemon` connect `Daemon` to `time.Time`, `commandContext`, `daemon_test.go`, `TestFakeRunner_ConcurrentCalls_T005`, `domainRoutes`, `New`, `Route`, `ControlMessage`?**
  _High betweenness centrality (0.034) - this node is a cross-community bridge._
- **Should `New` be split into smaller, more focused modules?**
  _Cohesion score 0.13333333333333333 - nodes in this community are weakly interconnected._