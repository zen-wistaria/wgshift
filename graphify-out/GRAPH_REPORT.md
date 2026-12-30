# Graph Report - wgshift  (2026-12-30)

## Corpus Check
- 139 files · ~109,882 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 5 file(s) not represented in the graph (top: (none) 3, .syso 1, .iss 1)

## Summary
- 1276 nodes · 5972 edges · 58 communities (41 shown, 17 thin omitted)
- Extraction: 82% EXTRACTED · 18% INFERRED · 0% AMBIGUOUS · INFERRED: 1081 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `ca04e1ec`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- Agent Guide & Conventions
- State, Data & Control Channel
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
- RunSession
- FR-019 Pemetaan DNS per profil
- build.py
- cli/config_test.go
- steps
- Urutan Pemakaian
- Error
- cli/config.go
- Error
- net/netip.Addr
- NewRunSession
- unblockHost
- net/netip.Prefix
- Daemon
- fixture
- wgshift
- testing.T
- Server
- Error
- config/config_test.go
- ControlMessage
- Config
- LoadSelectedProfile
- startTunnel
- context.Context
- Error
- nfpm.yaml
- shellExecuteInfo
- Error
- invokeWithOpts
- event.go
- importedConfig
- device
- tunnelPath
- cli_test.go
- tokenStub
- smoke.ps1
- time.Time
- .Validate
- TestDefaultDataDir
- maintenance.sh
- tty_windows.go
- os/exec.Cmd

## God Nodes (most connected - your core abstractions)
1. `newFixture()` - 62 edges
2. `Daemon` - 52 edges
3. `testConfig()` - 49 edges
4. `invokeWithOpts()` - 49 edges
5. `ConfigPath()` - 46 edges
6. `testRoute()` - 45 edges
7. `Load()` - 42 edges
8. `saveConfig()` - 38 edges
9. `runCLI()` - 37 edges
10. `writeCLIError()` - 35 edges

## Surprising Connections (you probably didn't know these)
- `runConfigMap()` --implements--> `API-18 config map add/remove/list`  [EXTRACTED]
  internal/cli/map.go → docs/product/PRD.md
- `readWireGuard()` --implements--> `FR-018 Impor dan siklus hidup WireGuard per profil`  [EXTRACTED]
  internal/config/wireguard.go → docs/product/PRD.md
- `applyDNS()` --implements--> `FR-012 Block hosts IPv4 selama sesi aktif`  [EXTRACTED]
  internal/runner/dns_linux.go → docs/product/PRD.md
- `applyDNS()` --implements--> `FR-012 Block hosts IPv4 selama sesi aktif`  [EXTRACTED]
  internal/runner/dns_windows.go → docs/product/PRD.md
- `TestTunnelLifecycle_FR018()` --tests--> `FR-018 Impor dan siklus hidup WireGuard per profil`  [EXTRACTED]
  internal/daemon/wireguard_test.go → docs/product/PRD.md

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Alur reset pool dan rekonsiliasi sesi basi** — docs_product_prd_fr_003, docs_product_prd_fr_010, docs_product_prd_fr_011, docs_product_prd_e_03, docs_product_prd_e_04 [EXTRACTED 1.00]
- **Alur setup config, run, dan rotasi sesi** — docs_product_prd_fr_001, docs_product_prd_fr_002, docs_product_prd_fr_004, docs_product_prd_fr_007, docs_product_prd_fr_008 [EXTRACTED 1.00]
- **Sistem gaya output terminal, blok error, dan QA visual** — docs_product_design_style_terminal, docs_product_design_color_rules, docs_product_design_error_block, agents_cli_output_rules, docs_product_design_cli_visual_qa [INFERRED 0.85]

## Communities (58 total, 17 thin omitted)

### Community 0 - "Agent Guide & Conventions"
Cohesion: 0.12
Nodes (25): AGENTS.md — wg-out-change, Agent Tooling, Aturan Output CLI (gaya terminal, warna token, status berlabel), Perintah build, vet, gofmt, test, integration, cross-compile, Graphify (graf pengetahuan repo), karpathy-guidelines (think before coding, simplicity, surgical, goal-driven), Jangan (Prohibitions), Struktur Proyek (cmd, internal/cli, config, pool, state, runner, daemon) (+17 more)

### Community 1 - "State, Data & Control Channel"
Cohesion: 0.18
Nodes (14): Path data (Linux /var/lib, Windows ProgramData, flag --data-dir), API-07 rotate, Direktori data (/var/lib, %ProgramData%, --data-dir), E-04 RunSession, E-05 ControlMessage, FR-005 Penghentian bersih dan pelepasan sumber daya, FR-008 Rotasi manual lewat perintah rotate, M-1 Waktu rotasi manual <= 3 detik p95 (+6 more)

### Community 2 - "Run Session & Rotation"
Cohesion: 0.12
Nodes (25): Baris event run (time= level= event=), API-06 run, E-01 Config, Event log run (§15), FR-003 Alokasi alamat IPv6 dan penandaan terpakai, FR-004 Sesi start dan penerapan route dan alamat, FR-006 Penegakan hak administrator/root, FR-007 Rotasi otomatis berbasis interval (+17 more)

### Community 3 - "Config Profile & Routes"
Cohesion: 0.18
Nodes (13): API-01 config set, API-02 config show, API-03 config route add, API-04 config route remove, API-05 config route list, E-02 RouteConfig, FR-001 Profil konfigurasi persisten, FR-002 Pengelolaan route persisten (+5 more)

### Community 4 - "Status, Recovery & Testing"
Cohesion: 0.36
Nodes (8): API-09 reset, FR-010 Reset pool terpakai, T-101 Timer rotasi otomatis, T-102 Kanal kontrol rotate, T-103 Perintah status, T-104 Perintah reset, T-105 Rekonsiliasi sesi basi, T-106 Pilot 7 hari dan dokumentasi

### Community 5 - "E-03 PoolState"
Cohesion: 0.16
Nodes (14): Konvensi Implementasi (error berkode, exec tanpa shell, tulis atomik, owned_routes), API-08 status, Penulisan atomik temp + fsync + rename, config_fingerprint (SHA-256 ruang alamat), E-03 PoolState, FR-009 Status sesi dan pool, FR-011 Rekonsiliasi sesi basi, NFR-002 Keandalan (tulis atomik, crash-injection 100 iterasi) (+6 more)

### Community 10 - "Fake"
Cohesion: 0.25
Nodes (8): TestFakeRunner_ConcurrentCalls_T005(), TestFakeRunner_ConfiguredErrors_T005(), TestFakeRunner_ErrFuncPerCall_T005(), TestFakeRunner_InterfacesAndLoopbackOverride_T005(), TestFakeRunner_RecordsAndErrors_T005(), Call, Fake, Op

### Community 11 - "daemon_test.go"
Cohesion: 0.13
Nodes (4): ProfileSelection, openCodeStats, openCodeTokens, tokenResult

### Community 12 - "newFixture"
Cohesion: 0.08
Nodes (84): FR-012 Block hosts IPv4 selama sesi aktif, controlClaimPath(), TestControl_FR015_StopRequest(), TestControl_FR008_MalformedOversizedRejected(), TestControl_FR008_PoolExhaustedResponse(), TestControl_FR008_RotateInProgressRejected(), TestControl_FR008_RotateRepeated(), TestControl_FR008_ShuttingDownAndCleanup() (+76 more)

### Community 13 - "RunSession"
Cohesion: 0.12
Nodes (10): routeFromOwned(), validRouteDestination(), validRouteGateway(), ownedRouteFromConfig(), validRotationReason(), validSessionState(), validActiveAddress(), validUnicastIPv6() (+2 more)

### Community 14 - "FR-019 Pemetaan DNS per profil"
Cohesion: 0.28
Nodes (5): rules, API-18 config map add/remove/list, FR-019 Pemetaan DNS per profil, T-119 Impor .conf per profil dan kontrol tunnel Windows/Linux, T-120 Proxy DNS lokal, block A persis dan config map IPv4/IPv6

### Community 15 - "build.py"
Cohesion: 0.05
Nodes (36): env, AUTHOR, CGO_ENABLED, GH_REPO, GH_TOKEN, jobs, linux, publish (+28 more)

### Community 16 - "cli/config_test.go"
Cohesion: 0.19
Nodes (35): cliRun, TestBlockHost_AddCommaList_FR012(), TestBlockHost_AddListRemove_FR012(), TestBlockHost_ErrorsAndPermissions_FR012(), baseSetArgs(), mustConfig(), runCLI(), snapshotFile() (+27 more)

### Community 17 - "steps"
Cohesion: 0.09
Nodes (30): runs-on, steps, runs-on, steps, strategy, jobs, build, integration (+22 more)

### Community 18 - "Urutan Pemakaian"
Cohesion: 0.11
Nodes (17): Build dan rilis, Filter IPv4 dan pemetaan DNS per profil, Impor WireGuard, Instalasi, Linux, Lisensi, Menjalankan sesi background, stop, dan rotasi, Migrasi dari Skema Lama (+9 more)

### Community 20 - "cli/config.go"
Cohesion: 0.05
Nodes (110): commandContext, EventField, Level, runOptions, Style, SummaryRow, TableColumn, Token (+102 more)

### Community 22 - "net/netip.Addr"
Cohesion: 0.14
Nodes (10): Start(), applyDNS(), checkDNSManager(), systemDNS(), usesResolved(), NeedsDNS(), systemDNS(), wireGuardDNS() (+2 more)

### Community 23 - "NewRunSession"
Cohesion: 0.23
Nodes (15): TestRecovery_RemovesStaleOwnedHosts_FR012(), ErrorCode(), TestSession_LegacyMissingOwnedHosts_FR012(), TestSession_OwnedHosts_RoundTrip_FR012(), TestSession_OwnedHostsLimitAndValidate_FR012(), LoadRunSession(), NewRunSession(), SaveRunSession() (+7 more)

### Community 24 - "unblockHost"
Cohesion: 0.18
Nodes (9): hostBlockLine(), resolveHostsTarget(), TestHostsBlock_FollowsSymlink_FR012(), TestHostsBlock_InvalidHostAndContext_FR012(), TestLegacyHostsCleanup_FR012(), unblockHost(), validHost(), writeHostsFile() (+1 more)

### Community 25 - "net/netip.Prefix"
Cohesion: 0.08
Nodes (38): legacySubnetAddress(), deletion(), ipNetwork(), routeExists(), TestIPRunner_DeleteAbsentMapsNotExist_T005(), interfaceLUID(), netshAddrArgs(), netshRouteArgs() (+30 more)

### Community 26 - "Daemon"
Cohesion: 0.12
Nodes (7): Daemon, persistedError(), alreadyAbsent(), cloneRunSession(), durationMillis(), runnerRouteFromOwned(), DeleteRunSession()

### Community 29 - "testing.T"
Cohesion: 0.09
Nodes (44): acquireLock(), assertTreeUnchanged(), selectProfile(), TestRunEntry_ElevatesAdminCommand_FR014(), TestRunEntry_ElevationCancelled_FR014(), TestRunEntry_NoElevationForHelpVersion_FR014(), TestRunEntry_StripsHoldMarker_FR014(), TestProfile_InvalidNames_FR017() (+36 more)

### Community 30 - "Server"
Cohesion: 0.28
Nodes (5): Server, listen(), start(), TestRules_FR012_FR019(), TestUpstreamFailure_FR012()

### Community 32 - "config/config_test.go"
Cohesion: 0.23
Nodes (28): fixedTime(), intPtr(), laterTime(), stringPtr(), TestAtomic_NoTempFilesLeft(), TestConfigLoadErrors(), TestConfigSet_AddressChangeAllowedWhenPoolUnused(), TestConfigSet_FirstSetRejectsPoolInUse() (+20 more)

### Community 33 - "ControlMessage"
Cohesion: 0.08
Nodes (31): controlResult, readControlResponse(), rotateErrorResponse(), rotateOKResponse(), writeControlResponseRetry(), errf(), writeFileAtomic(), MatchControlID() (+23 more)

### Community 34 - "Config"
Cohesion: 0.20
Nodes (16): Config, RouteConfig, SetInput, AddBlockedHost(), AddBlockedHosts(), AddRoute(), AddRoutes(), missingSetFlags() (+8 more)

### Community 35 - "LoadSelectedProfile"
Cohesion: 0.14
Nodes (20): resolveProfile(), TestProfile_FlagOnlyForConfigSet_FR017(), TestProfile_IndependentLock_FR017(), TestAtomic_FailedRenameCleansTemp(), TestWriteJSONAtomic_MarshalError(), wrapWriteError(), writeFileAtomic(), writeJSONAtomic() (+12 more)

### Community 36 - "startTunnel"
Cohesion: 0.14
Nodes (12): TestNativeConfig_FR020(), parseTunnel(), hasLinkRoute(), policyTable(), removeRules(), routeDefault(), startTunnel(), stopTunnel() (+4 more)

### Community 37 - "context.Context"
Cohesion: 0.09
Nodes (17): ctxSpyRunner, WriteTunnelFile(), openCodeTokenUsage(), parseOpenCodeTokenUsage(), TestParseOpenCodeTokenUsage_FR013(), applyDNS(), dnsRuleNames(), nrpt() (+9 more)

### Community 39 - "nfpm.yaml"
Cohesion: 0.12
Nodes (16): arch, contents, dst, file_info, src, description, mode, homepage (+8 more)

### Community 42 - "invokeWithOpts"
Cohesion: 0.16
Nodes (47): TestReset_CleansStaleOwnedHosts_FR012(), TestReset_StaleHostCleanupFailure_FR012(), baseConfig(), invokeWithOpts(), newTestSession(), poolFor(), saveConfig(), savePoolState() (+39 more)

### Community 43 - "event.go"
Cohesion: 0.39
Nodes (4): Field, Level, formatEventValue(), writeEvent()

### Community 44 - "importedConfig"
Cohesion: 0.23
Nodes (14): TestStart_SelectedProfileUsesProfileDir_FR017(), TestBackgroundSession_FailureWritesResult(), TestStart_BackgroundFailureResult(), TestStart_LaunchesBackgroundAndReportsSuccess(), TestStart_SpawnFailureAndTimeout(), importedConfig(), sampleTunnel(), readJSONFile() (+6 more)

### Community 45 - "device"
Cohesion: 0.15
Nodes (11): TestEmbeddedDriver_FR020(), TestMain(), device(), TunnelPeers(), tunnelReady(), checkDriver(), preflightTunnel(), RunTunnelService() (+3 more)

### Community 46 - "tunnelPath"
Cohesion: 0.25
Nodes (9): TestIntegrationIPRunner_T005(), checkEuid(), CheckPrivilege(), New(), TestPrivilege_NonAdminDenied(), TestIntegrationLocalPeers_FR020(), TestIntegrationTunnel_FR018(), TestTunnelPath_FR018() (+1 more)

### Community 47 - "cli_test.go"
Cohesion: 0.36
Nodes (7): TestAbout_ShowsVersionAuthorLicense(), TestDispatchVersionAndHelp(), TestHelp_ConfigSetOptionsDetailed(), TestHelp_RouteBlockOptionsDetailed(), TestPublicCommandsSkipPrivateProfile_FR014(), TestSubcommandHelp(), Run()

### Community 50 - "time.Time"
Cohesion: 0.19
Nodes (9): EmitFunc, fakeClock, fakeTimer, Options, serveHarness, fixedNow(), formatRotateTimeout(), remainingUntil() (+1 more)

### Community 51 - ".Validate"
Cohesion: 0.25
Nodes (10): HostMap, parseMap(), RemoveHostMap(), validateMaps(), validHost(), validInterfaceName(), validTimestamp(), readWireGuard() (+2 more)

### Community 52 - "TestDefaultDataDir"
Cohesion: 0.67
Nodes (3): DefaultDataDir(), defaultDataDirFor(), TestDefaultDataDir()

### Community 56 - "tty_windows.go"
Cohesion: 0.38
Nodes (4): enableVirtualTerminal(), isTTYFile(), enableVirtualTerminal(), isTTYFile()

### Community 59 - "os/exec.Cmd"
Cohesion: 0.40
Nodes (4): configureDetached(), configureDetached(), hideWindow(), hideWindow()

## Knowledge Gaps
- **44 isolated node(s):** `wgshift`, `Perintah build, vet, gofmt, test, integration, cross-compile`, `Jangan (Prohibitions)`, `Struktur Proyek (cmd, internal/cli, config, pool, state, runner, daemon)`, `Pinned Stack (Go 1.27.5, netip, JSON, os/exec, flock, x/sys)` (+39 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 186 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **17 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `FR-018 Impor dan siklus hidup WireGuard per profil` connect `Run Session & Rotation` to `Agent Guide & Conventions`, `State, Data & Control Channel`, `Config Profile & Routes`, `E-03 PoolState`, `context.Context`, `newFixture`, `FR-019 Pemetaan DNS per profil`, `cli/config_test.go`, `.Validate`, `net/netip.Addr`?**
  _High betweenness centrality (0.138) - this node is a cross-community bridge._
- **Are the 33 inferred relationships involving `newFixture()` (e.g. with `TestControl_FR015_StopRequest()` and `TestControl_FR008_MalformedOversizedRejected()`) actually correct?**
  _`newFixture()` has 33 INFERRED edges - model-reasoned connections that need verification._
- **What connects `wgshift`, `Perintah build, vet, gofmt, test, integration, cross-compile`, `Jangan (Prohibitions)` to the rest of the system?**
  _44 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `Agent Guide & Conventions` be split into smaller, more focused modules?**
  _Cohesion score 0.12 - nodes in this community are weakly interconnected._
- **Why does `TestImport_FR018()` connect `cli/config_test.go` to `Run Session & Rotation`, `LoadSelectedProfile`, `daemon_test.go`, `importedConfig`, `cli/config.go`, `testing.T`?**
  _High betweenness centrality (0.040) - this node is a cross-community bridge._
- **Should `Run Session & Rotation` be split into smaller, more focused modules?**
  _Cohesion score 0.12307692307692308 - nodes in this community are weakly interconnected._
- **Why does `FR-004 Sesi start dan penerapan route dan alamat` connect `Run Session & Rotation` to `State, Data & Control Channel`, `Config Profile & Routes`, `E-03 PoolState`?**
  _High betweenness centrality (0.034) - this node is a cross-community bridge._