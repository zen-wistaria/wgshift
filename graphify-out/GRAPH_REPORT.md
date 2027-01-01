# Graph Report - wgshift  (2027-01-01)

## Corpus Check
- 205 files · ~144,281 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 5 file(s) not represented in the graph (top: (none) 3, .syso 1, .iss 1)

## Summary
- 1641 nodes · 8721 edges · 65 communities (45 shown, 20 thin omitted)
- Extraction: 84% EXTRACTED · 16% INFERRED · 0% AMBIGUOUS · INFERRED: 1378 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `79ece246`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- Agent Guide & Conventions
- E-03 PoolState
- saveConfig
- net/netip.Prefix
- commandContext
- time.Time
- CLI Errors & Exit Codes
- Help & Read-Only Access
- Compatibility & CI Matrix
- Operator Role & Packaging
- Fake
- daemon_test.go
- newFixture
- config.Config
- state.RunSession
- build.py
- cli/config_test.go
- steps
- Urutan Pemakaian
- Error
- cli/config.go
- config/config_test.go
- Server
- Route
- unblockHost
- DefaultDataDir
- Daemon
- importedConfig
- wgshift
- cli_test.go
- FR-001 Profil konfigurasi persisten
- net/netip.Addr
- openCodeTokenUsage
- RemoveHostMap
- FR-011 Rekonsiliasi sesi basi
- testing.T
- startTunnel
- SaveRunSession
- Error
- nfpm.yaml
- io.Writer
- FR-010 Reset pool terpakai
- FR-006 Penegakan hak administrator/root
- render.go
- LoadSelectedProfile
- state.Lock
- TestIntegrationDNSWindows_FR019
- domainRoutes
- .ServeDNS
- smoke.ps1
- Error
- rules
- .Validate
- maintenance.sh
- backupUser
- os/exec.Cmd
- ProfileDataDir
- interfaceStatus
- sync.Mutex
- firewallObject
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
- `TestTunnelPreflight_FR018()` --tests--> `FR-018 Impor dan siklus hidup WireGuard per profil`  [EXTRACTED]
  internal/daemon/wireguard_test.go → docs/product/PRD.md
- `readWireGuard()` --implements--> `FR-018 Impor dan siklus hidup WireGuard per profil`  [EXTRACTED]
  internal/config/wireguard.go → docs/product/PRD.md
- `TestMap_FR019()` --tests--> `FR-019 Pemetaan DNS per profil`  [EXTRACTED]
  internal/cli/map_test.go → docs/product/PRD.md

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Alur reset pool dan rekonsiliasi sesi basi** — docs_product_prd_fr_003, docs_product_prd_fr_010, docs_product_prd_fr_011, docs_product_prd_e_03, docs_product_prd_e_04 [EXTRACTED 1.00]
- **Alur setup config, run, dan rotasi sesi** — docs_product_prd_fr_001, docs_product_prd_fr_002, docs_product_prd_fr_004, docs_product_prd_fr_007, docs_product_prd_fr_008 [EXTRACTED 1.00]
- **Sistem gaya output terminal, blok error, dan QA visual** — docs_product_design_style_terminal, docs_product_design_color_rules, docs_product_design_error_block, agents_cli_output_rules, docs_product_design_cli_visual_qa [INFERRED 0.85]

## Communities (65 total, 20 thin omitted)

### Community 0 - "Agent Guide & Conventions"
Cohesion: 0.12
Nodes (25): AGENTS.md — wg-out-change, Agent Tooling, Aturan Output CLI (gaya terminal, warna token, status berlabel), Perintah build, vet, gofmt, test, integration, cross-compile, Graphify (graf pengetahuan repo), karpathy-guidelines (think before coding, simplicity, surgical, goal-driven), Jangan (Prohibitions), Struktur Proyek (cmd, internal/cli, config, pool, state, runner, daemon) (+17 more)

### Community 1 - "E-03 PoolState"
Cohesion: 0.14
Nodes (20): Konvensi Implementasi (error berkode, exec tanpa shell, tulis atomik, owned_routes), Path data (Linux /var/lib, Windows ProgramData, flag --data-dir), API-07 rotate, Penulisan atomik temp + fsync + rename, config_fingerprint (SHA-256 ruang alamat), Direktori data (/var/lib, %ProgramData%, --data-dir), E-03 PoolState, E-04 RunSession (+12 more)

### Community 2 - "saveConfig"
Cohesion: 0.13
Nodes (51): TestBackupDirectory_FR024(), TestReset_CleansStaleOwnedHosts_FR012(), TestReset_StaleHostCleanupFailure_FR012(), baseConfig(), newTestSession(), poolFor(), saveConfig(), savePoolState() (+43 more)

### Community 3 - "net/netip.Prefix"
Cohesion: 0.12
Nodes (16): legacySubnetAddress(), netshAddrArgs(), netshRouteArgs(), TestNetshAddrArgs_T006(), TestNetshRouteArgs_T006(), addrArgs(), routeArgs(), TestAddrArgs_T005() (+8 more)

### Community 4 - "commandContext"
Cohesion: 0.12
Nodes (47): commandContext, trayCommand(), checkProfileService(), configErrorHint(), errorCode(), doctor(), extended(), exchangeControl() (+39 more)

### Community 5 - "time.Time"
Cohesion: 0.06
Nodes (45): transfer, EmitFunc, fakeClock, fakeTimer, Field, fixture, Level, recordedEvent (+37 more)

### Community 10 - "Fake"
Cohesion: 0.12
Nodes (9): TestFakeRunner_ConcurrentCalls_T005(), TestFakeRunner_ConfiguredErrors_T005(), TestFakeRunner_ErrFuncPerCall_T005(), TestFakeRunner_InterfacesAndLoopbackOverride_T005(), TestFakeRunner_RecordsAndErrors_T005(), New(), New(), Call (+1 more)

### Community 11 - "daemon_test.go"
Cohesion: 0.10
Nodes (8): trayClass, trayMessage, trayPoint, ProfileSelection, openCodeStats, openCodeTokens, tokenResult, span

### Community 12 - "newFixture"
Cohesion: 0.06
Nodes (109): Options, FR-012 Block hosts IPv4 selama sesi aktif, controlClaimPath(), TestControl_FR015_StopRequest(), TestControl_FR008_MalformedOversizedRejected(), TestControl_FR008_PoolExhaustedResponse(), TestControl_FR008_RotateInProgressRejected(), TestControl_FR008_RotateRepeated() (+101 more)

### Community 13 - "config.Config"
Cohesion: 0.16
Nodes (15): SetInput, AddBlockedHost(), AddBlockedHosts(), AddRoutes(), missingSetFlags(), rejectIfPoolInUse(), RemoveBlockedHost(), RemoveRoute() (+7 more)

### Community 14 - "state.RunSession"
Cohesion: 0.15
Nodes (5): errf(), isSHA256Hex(), validActiveAddress(), validUnicastIPv6(), Rotation

### Community 15 - "build.py"
Cohesion: 0.05
Nodes (36): env, AUTHOR, CGO_ENABLED, GH_REPO, GH_TOKEN, jobs, linux, publish (+28 more)

### Community 16 - "cli/config_test.go"
Cohesion: 0.16
Nodes (41): cliRun, TestBlockHost_AddCommaList_FR012(), TestBlockHost_AddListRemove_FR012(), TestBlockHost_ErrorsAndPermissions_FR012(), baseSetArgs(), mustConfig(), runCLI(), snapshotFile() (+33 more)

### Community 17 - "steps"
Cohesion: 0.09
Nodes (30): runs-on, steps, runs-on, steps, strategy, jobs, build, integration (+22 more)

### Community 18 - "Urutan Pemakaian"
Cohesion: 0.08
Nodes (25): Build dan rilis, Diagnosis dan pemulihan, DNS dan rute IPv6, Filter IPv4 dan pemetaan DNS per profil, Impor WireGuard, Instalasi, Layanan, tray, backup dan pembaruan, Linux (+17 more)

### Community 20 - "cli/config.go"
Cohesion: 0.22
Nodes (33): editConfig(), formatInterval(), formatTokenThreshold(), parseFlags(), parseIntervalSeconds(), parseTokenThresholdMillions(), permissionDenied(), renderCommandError() (+25 more)

### Community 21 - "config/config_test.go"
Cohesion: 0.19
Nodes (30): AddRoute(), fixedTime(), intPtr(), laterTime(), stringPtr(), TestAtomic_FailedRenameCleansTemp(), TestAtomic_NoTempFilesLeft(), TestConfigSet_AddressChangeAllowedWhenPoolUnused() (+22 more)

### Community 22 - "Server"
Cohesion: 0.19
Nodes (8): Server, listen(), Start(), start(), TestRules_FR012_FR019(), TestTunnelDNSSource_FR025(), TestUpstreamFailure_FR012(), TestWildcardRoutes_FR025()

### Community 23 - "Route"
Cohesion: 0.10
Nodes (23): ctxSpyRunner, download(), deletion(), routeExists(), TestIPRunner_DeleteAbsentMapsNotExist_T005(), routeExists(), runNetsh(), TestNetshRunner_DeleteAbsentMapsNotExist_T006() (+15 more)

### Community 24 - "unblockHost"
Cohesion: 0.18
Nodes (9): hostBlockLine(), resolveHostsTarget(), TestHostsBlock_FollowsSymlink_FR012(), TestHostsBlock_InvalidHostAndContext_FR012(), TestLegacyHostsCleanup_FR012(), unblockHost(), validHost(), writeHostsFile() (+1 more)

### Community 25 - "DefaultDataDir"
Cohesion: 0.18
Nodes (8): bootService, autostart(), profileUsesDefaultDir(), unitText(), profileUsesDefaultDir(), DefaultDataDir(), defaultDataDirFor(), TestDefaultDataDir()

### Community 26 - "Daemon"
Cohesion: 0.08
Nodes (13): controlResult, Daemon, domainRoutes, lease, recoveryBudget, refreshResult, writeControlResponseRetry(), resetUsage() (+5 more)

### Community 27 - "importedConfig"
Cohesion: 0.23
Nodes (12): TestStart_SelectedProfileUsesProfileDir_FR017(), TestStart_BackgroundFailureResult(), TestStart_LaunchesBackgroundAndReportsSuccess(), TestStart_SpawnFailureAndTimeout(), moveProfileFiles(), removeProfileFiles(), writeFileAtomic(), writeJSONAtomic() (+4 more)

### Community 29 - "cli_test.go"
Cohesion: 0.31
Nodes (8): main(), Run(), TestAbout_ShowsVersionAuthorLicense(), TestDispatchVersionAndHelp(), TestHelp_ConfigSetOptionsDetailed(), TestHelp_RouteBlockOptionsDetailed(), TestPublicCommandsSkipPrivateProfile_FR014(), TestSubcommandHelp()

### Community 30 - "FR-001 Profil konfigurasi persisten"
Cohesion: 0.16
Nodes (15): API-01 config set, API-02 config show, API-03 config route add, API-04 config route remove, API-05 config route list, E-02 RouteConfig, FR-001 Profil konfigurasi persisten, FR-002 Pengelolaan route persisten (+7 more)

### Community 31 - "net/netip.Addr"
Cohesion: 0.14
Nodes (14): tunnelSource, selectedPath(), applyDNS(), checkDNSManager(), systemDNS(), usesResolved(), appendSystemDNS(), systemDNS() (+6 more)

### Community 32 - "openCodeTokenUsage"
Cohesion: 0.67
Nodes (3): openCodeTokenUsage(), parseOpenCodeTokenUsage(), TestParseOpenCodeTokenUsage_FR013()

### Community 33 - "RemoveHostMap"
Cohesion: 0.29
Nodes (11): HostMap, API-18 config map add/remove/list, FR-019 Pemetaan DNS per profil, T-119 Impor .conf per profil dan kontrol tunnel Windows/Linux, T-120 Proxy DNS lokal, block A persis dan config map IPv4/IPv6, errf(), AddHostMap(), parseMap() (+3 more)

### Community 34 - "FR-011 Rekonsiliasi sesi basi"
Cohesion: 0.29
Nodes (7): API-08 status, FR-009 Status sesi dan pool, FR-011 Rekonsiliasi sesi basi, NFR-003 Pemulihan sesi basi, R-5 Proses mati mendadak meninggalkan state tidak sinkron, Rekonsiliasi sesi basi, S-04 Status

### Community 35 - "testing.T"
Cohesion: 0.06
Nodes (76): acquireLock(), assertTreeUnchanged(), invokeWithOpts(), selectProfile(), snapshotTree(), TestRunEntry_ElevatesAdminCommand_FR014(), TestRunEntry_ElevationCancelled_FR014(), TestRunEntry_NoElevationForHelpVersion_FR014() (+68 more)

### Community 36 - "startTunnel"
Cohesion: 0.08
Nodes (21): WireGuardDNS(), Guard(), ReattachGuard(), ipNetwork(), TestNativeConfig_FR020(), interfaceLUID(), parseTunnel(), TestImportedSource_FR027() (+13 more)

### Community 37 - "SaveRunSession"
Cohesion: 0.08
Nodes (22): routeFromOwned(), configRouteRows(), ownedRouteRows(), validRouteDestination(), validRouteGateway(), cloneRunSession(), ownedRouteFromConfig(), ErrorCode() (+14 more)

### Community 39 - "nfpm.yaml"
Cohesion: 0.12
Nodes (16): arch, contents, dst, file_info, src, description, mode, homepage (+8 more)

### Community 40 - "io.Writer"
Cohesion: 0.17
Nodes (21): keyReader, runOptions, aboutCommand(), extractDataDir(), extractOption(), extractProfile(), isTTYReader(), isTTYWriter() (+13 more)

### Community 41 - "FR-010 Reset pool terpakai"
Cohesion: 0.33
Nodes (9): API-09 reset, FR-010 Reset pool terpakai, T-007 Sesi run end-to-end, T-101 Timer rotasi otomatis, T-102 Kanal kontrol rotate, T-103 Perintah status, T-104 Perintah reset, T-105 Rekonsiliasi sesi basi (+1 more)

### Community 42 - "FR-006 Penegakan hak administrator/root"
Cohesion: 0.12
Nodes (23): Baris event run (time= level= event=), API-06 run, E-01 Config, Event log run (§15), FR-003 Alokasi alamat IPv6 dan penandaan terpakai, FR-004 Sesi start dan penerapan route dan alamat, FR-007 Rotasi otomatis berbasis interval, FR-018 Impor dan siklus hidup WireGuard per profil (+15 more)

### Community 43 - "render.go"
Cohesion: 0.09
Nodes (35): EventField, helpPage, Level, Style, SummaryRow, TableColumn, Token, helpRequest() (+27 more)

### Community 44 - "LoadSelectedProfile"
Cohesion: 0.20
Nodes (10): resolveProfile(), TestRestorePicker_FR024(), Backup(), TestBackupDocuments_FR024(), TestBackupSudo_FR024(), TestBackupOwner_FR024(), LoadSelectedProfile(), ProfilePath() (+2 more)

### Community 46 - "TestIntegrationDNSWindows_FR019"
Cohesion: 0.40
Nodes (5): queryWindowsDNS(), TestIntegrationDNSWindows_FR019(), applyDNS(), dnsRuleNames(), nrpt()

### Community 47 - "domainRoutes"
Cohesion: 0.11
Nodes (4): liveRunner, domainResolver, routeRunner, answerText()

### Community 51 - "rules"
Cohesion: 0.19
Nodes (6): answerCache, cached, rules, TestDoHCache_FR023(), routeAnswer(), TestRouteAnswers_FR025()

### Community 52 - ".Validate"
Cohesion: 0.07
Nodes (28): validBlock(), validInterfaceName(), validTimestamp(), readWireGuard(), ValidTunnelName(), ValidWireGuard(), WriteTunnelFile(), TestEmbeddedDriver_FR020() (+20 more)

### Community 56 - "backupUser"
Cohesion: 0.09
Nodes (16): shellExecuteInfo, backupUser, editMode(), editMode(), TestIntegrationPromptScroll_FR014(), fitConsolePrompt(), limitPrompt(), promptHeight() (+8 more)

### Community 57 - "os/exec.Cmd"
Cohesion: 0.33
Nodes (4): configureDetached(), configureDetached(), hideWindow(), hideWindow()

### Community 58 - "ProfileDataDir"
Cohesion: 0.11
Nodes (33): releaseAsset, releaseInfo, snapshot, autostart(), runConfigProfiles(), runConfigUse(), configDiff(), profileFields() (+25 more)

## Knowledge Gaps
- **44 isolated node(s):** `wgshift`, `Perintah build, vet, gofmt, test, integration, cross-compile`, `Jangan (Prohibitions)`, `Struktur Proyek (cmd, internal/cli, config, pool, state, runner, daemon)`, `Pinned Stack (Go 1.27.5, netip, JSON, os/exec, flock, x/sys)` (+39 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 221 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **20 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `FR-018 Impor dan siklus hidup WireGuard per profil` connect `FR-006 Penegakan hak administrator/root` to `Agent Guide & Conventions`, `E-03 PoolState`, `FR-011 Rekonsiliasi sesi basi`, `RemoveHostMap`, `startTunnel`, `newFixture`, `config.Config`, `cli/config_test.go`, `.Validate`, `FR-001 Profil konfigurasi persisten`?**
  _High betweenness centrality (0.117) - this node is a cross-community bridge._
- **What connects `wgshift`, `Perintah build, vet, gofmt, test, integration, cross-compile`, `Jangan (Prohibitions)` to the rest of the system?**
  _44 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `Agent Guide & Conventions` be split into smaller, more focused modules?**
  _Cohesion score 0.12 - nodes in this community are weakly interconnected._
- **Why does `Daemon` connect `Daemon` to `net/netip.Prefix`, `commandContext`, `time.Time`, `SaveRunSession`, `Fake`, `daemon_test.go`, `newFixture`, `Route`, `sync.Mutex`?**
  _High betweenness centrality (0.034) - this node is a cross-community bridge._
- **Should `E-03 PoolState` be split into smaller, more focused modules?**
  _Cohesion score 0.1368421052631579 - nodes in this community are weakly interconnected._
- **Why does `TestImport_FR018()` connect `cli/config_test.go` to `testing.T`, `commandContext`, `FR-006 Penegakan hak administrator/root`, `daemon_test.go`, `ProfileDataDir`?**
  _High betweenness centrality (0.033) - this node is a cross-community bridge._
- **Should `saveConfig` be split into smaller, more focused modules?**
  _Cohesion score 0.13046757164404224 - nodes in this community are weakly interconnected._