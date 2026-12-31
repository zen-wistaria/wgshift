# Graph Report - wgshift  (2026-12-31)

## Corpus Check
- 170 files · ~127,619 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 5 file(s) not represented in the graph (top: (none) 3, .syso 1, .iss 1)

## Summary
- 1470 nodes · 7243 edges · 66 communities (47 shown, 19 thin omitted)
- Extraction: 83% EXTRACTED · 17% INFERRED · 0% AMBIGUOUS · INFERRED: 1199 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `feefb8ee`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- Agent Guide & Conventions
- E-03 PoolState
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
- newFixture
- pool.Pool
- fixture
- build.py
- cli/config_test.go
- steps
- Urutan Pemakaian
- Error
- cli/config.go
- config/config.go
- device
- ControlRequestPath
- unblockHost
- FR-018 Impor dan siklus hidup WireGuard per profil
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
- context.Context
- config/config_test.go
- Error
- nfpm.yaml
- shellExecuteInfo
- statusCommand
- .Validate
- render.go
- FR-011 Rekonsiliasi sesi basi
- ControlRequestPath
- New
- New
- Load
- smoke.ps1
- testclock_test.go
- rules
- runWith
- maintenance.sh
- tty_windows.go
- .Validate
- ProfileDataDir
- Error
- OwnedRoute
- sync.Mutex
- os/exec.Cmd
- Error
- Error
- trayIcon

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
- `applyDNS()` --implements--> `FR-012 Block hosts IPv4 selama sesi aktif`  [EXTRACTED]
  internal/runner/dns_windows.go → docs/product/PRD.md
- `TestTunnelLifecycle_FR018()` --tests--> `FR-018 Impor dan siklus hidup WireGuard per profil`  [EXTRACTED]
  internal/daemon/wireguard_test.go → docs/product/PRD.md
- `TestTunnelPreflight_FR018()` --tests--> `FR-018 Impor dan siklus hidup WireGuard per profil`  [EXTRACTED]
  internal/daemon/wireguard_test.go → docs/product/PRD.md
- `TestIntegrationDNSWindows_FR019()` --tests--> `FR-019 Pemetaan DNS per profil`  [EXTRACTED]
  internal/runner/dns_integration_windows_test.go → docs/product/PRD.md

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Alur reset pool dan rekonsiliasi sesi basi** — docs_product_prd_fr_003, docs_product_prd_fr_010, docs_product_prd_fr_011, docs_product_prd_e_03, docs_product_prd_e_04 [EXTRACTED 1.00]
- **Alur setup config, run, dan rotasi sesi** — docs_product_prd_fr_001, docs_product_prd_fr_002, docs_product_prd_fr_004, docs_product_prd_fr_007, docs_product_prd_fr_008 [EXTRACTED 1.00]
- **Sistem gaya output terminal, blok error, dan QA visual** — docs_product_design_style_terminal, docs_product_design_color_rules, docs_product_design_error_block, agents_cli_output_rules, docs_product_design_cli_visual_qa [INFERRED 0.85]

## Communities (66 total, 19 thin omitted)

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

### Community 5 - "invokeWithOpts"
Cohesion: 0.14
Nodes (46): acquireLock(), assertTreeUnchanged(), baseConfig(), invokeWithOpts(), newTestSession(), saveConfig(), savePoolState(), saveSession() (+38 more)

### Community 10 - "Fake"
Cohesion: 0.12
Nodes (11): TestFakeRunner_ConcurrentCalls_T005(), TestFakeRunner_ConfiguredErrors_T005(), TestFakeRunner_ErrFuncPerCall_T005(), TestFakeRunner_InterfacesAndLoopbackOverride_T005(), TestFakeRunner_RecordsAndErrors_T005(), New(), New(), Call (+3 more)

### Community 11 - "daemon_test.go"
Cohesion: 0.12
Nodes (8): trayClass, trayMessage, trayPoint, ProfileSelection, openCodeStats, openCodeTokens, tokenResult, span

### Community 12 - "newFixture"
Cohesion: 0.09
Nodes (65): FR-012 Block hosts IPv4 selama sesi aktif, Run(), countOp(), newFixture(), ops(), runnerRoute(), testConfig(), TestRotate_AttachFailureRestoresOld() (+57 more)

### Community 13 - "pool.Pool"
Cohesion: 0.19
Nodes (3): errf(), isSHA256Hex(), Rotation

### Community 15 - "build.py"
Cohesion: 0.05
Nodes (36): env, AUTHOR, CGO_ENABLED, GH_REPO, GH_TOKEN, jobs, linux, publish (+28 more)

### Community 16 - "cli/config_test.go"
Cohesion: 0.16
Nodes (39): cliRun, TestBlockHost_AddCommaList_FR012(), TestBlockHost_AddListRemove_FR012(), TestBlockHost_ErrorsAndPermissions_FR012(), baseSetArgs(), mustConfig(), runCLI(), snapshotFile() (+31 more)

### Community 17 - "steps"
Cohesion: 0.09
Nodes (30): runs-on, steps, runs-on, steps, strategy, jobs, build, integration (+22 more)

### Community 18 - "Urutan Pemakaian"
Cohesion: 0.08
Nodes (24): Build dan rilis, Diagnosis dan pemulihan, DNS dan rute IPv6, Filter IPv4 dan pemetaan DNS per profil, Impor WireGuard, Instalasi, Layanan, tray, backup dan pembaruan, Linux (+16 more)

### Community 20 - "cli/config.go"
Cohesion: 0.30
Nodes (29): commandContext, trayCommand(), parseFlags(), parseIntervalSeconds(), parseTokenThresholdMillions(), permissionDenied(), renderCommandError(), requireProfile() (+21 more)

### Community 21 - "config/config.go"
Cohesion: 0.14
Nodes (26): Config, RouteConfig, SetInput, snapshot, fixedNow(), Backup(), AddBlockedHost(), AddBlockedHosts() (+18 more)

### Community 22 - "device"
Cohesion: 0.15
Nodes (11): TestEmbeddedDriver_FR020(), TestMain(), device(), TunnelPeers(), tunnelReady(), checkDriver(), preflightTunnel(), RunTunnelService() (+3 more)

### Community 23 - "ControlRequestPath"
Cohesion: 0.12
Nodes (27): controlResult, readControlResponse(), rotateErrorResponse(), rotateOKResponse(), writeControlResponseRetry(), writeFileAtomic(), writeJSONAtomic(), MatchControlID() (+19 more)

### Community 24 - "unblockHost"
Cohesion: 0.18
Nodes (9): hostBlockLine(), resolveHostsTarget(), TestHostsBlock_FollowsSymlink_FR012(), TestHostsBlock_InvalidHostAndContext_FR012(), TestLegacyHostsCleanup_FR012(), unblockHost(), validHost(), writeHostsFile() (+1 more)

### Community 25 - "FR-018 Impor dan siklus hidup WireGuard per profil"
Cohesion: 0.09
Nodes (22): FR-018 Impor dan siklus hidup WireGuard per profil, persistedError(), checkEuid(), CheckPrivilege(), TestIPRunner_RejectsUnsafeInputBeforeExec_T005(), TestPrivilege_NonAdminDenied(), TestServiceOwnership_FR020(), checkElevated() (+14 more)

### Community 26 - "Daemon"
Cohesion: 0.10
Nodes (11): Daemon, recoveryBudget, nextDaily(), TestMonitor_FR022(), alreadyAbsent(), cloneRunSession(), durationMillis(), runnerRouteFromOwned() (+3 more)

### Community 27 - "runWith"
Cohesion: 0.30
Nodes (16): runWith(), configErrorHint(), errorCode(), prepareMaintenance(), cleanupStaleSession(), resetCommand(), handleRotateResponse(), rotateCommand() (+8 more)

### Community 29 - "net/netip.Addr"
Cohesion: 0.06
Nodes (29): domainResolver, domainRoutes, lease, refreshResult, routeRunner, RouteAnswer, RouteRequest, Server (+21 more)

### Community 30 - "state.RunSession"
Cohesion: 0.19
Nodes (5): validRotationReason(), validSessionState(), validActiveAddress(), validUnicastIPv6(), SessionState

### Community 31 - "TestBackgroundSession_SuccessEventsAndCleanStop"
Cohesion: 0.26
Nodes (13): TestStart_SelectedProfileUsesProfileDir_FR017(), TestBackgroundSession_FailureWritesResult(), TestStart_BackgroundFailureResult(), TestStart_LaunchesBackgroundAndReportsSuccess(), TestStart_SpawnFailureAndTimeout(), importedConfig(), sampleTunnel(), readJSONFile() (+5 more)

### Community 32 - "context.Context"
Cohesion: 0.07
Nodes (35): ctxSpyRunner, tunnelSource, legacySubnetAddress(), routeExists(), interfaceLUID(), netshAddrArgs(), netshRouteArgs(), routeExists() (+27 more)

### Community 33 - "event.go"
Cohesion: 0.33
Nodes (5): EmitFunc, Field, Level, formatEventValue(), writeEvent()

### Community 34 - "NewRunSession"
Cohesion: 0.23
Nodes (15): TestControl_E05_Validation(), ErrorCode(), TestSession_LegacyMissingOwnedHosts_FR012(), TestSession_OwnedHosts_RoundTrip_FR012(), TestSession_OwnedHostsLimitAndValidate_FR012(), LoadRunSession(), NewRunSession(), testSession() (+7 more)

### Community 35 - "testing.T"
Cohesion: 0.09
Nodes (31): main(), Run(), TestAbout_ShowsVersionAuthorLicense(), TestDispatchVersionAndHelp(), TestHelp_ConfigSetOptionsDetailed(), TestHelp_RouteBlockOptionsDetailed(), TestPublicCommandsSkipPrivateProfile_FR014(), TestSubcommandHelp() (+23 more)

### Community 36 - "context.Context"
Cohesion: 0.08
Nodes (28): openCodeTokenUsage(), parseOpenCodeTokenUsage(), TestParseOpenCodeTokenUsage_FR013(), applyDNS(), dnsRuleNames(), nrpt(), Guard(), ReattachGuard() (+20 more)

### Community 37 - "config/config_test.go"
Cohesion: 0.23
Nodes (28): fixedTime(), intPtr(), laterTime(), stringPtr(), TestAtomic_NoTempFilesLeft(), TestConfigLoadErrors(), TestConfigSet_AddressChangeAllowedWhenPoolUnused(), TestConfigSet_FirstSetRejectsPoolInUse() (+20 more)

### Community 39 - "nfpm.yaml"
Cohesion: 0.12
Nodes (16): arch, contents, dst, file_info, src, description, mode, homepage (+8 more)

### Community 41 - "statusCommand"
Cohesion: 0.12
Nodes (20): SummaryRow, aboutCommand(), formatInterval(), formatTokenThreshold(), routeSummaryRows(), writeConfigSummary(), TestInterfaceStatus_FR020(), TestPeerStatus_FR020() (+12 more)

### Community 42 - ".Validate"
Cohesion: 0.13
Nodes (18): HostMap, API-18 config map add/remove/list, FR-019 Pemetaan DNS per profil, T-119 Impor .conf per profil dan kontrol tunnel Windows/Linux, T-120 Proxy DNS lokal, block A persis dan config map IPv4/IPv6, errf(), validBlock(), AddHostMap() (+10 more)

### Community 43 - "render.go"
Cohesion: 0.10
Nodes (30): EventField, helpPage, Level, Style, TableColumn, Token, helpRequest(), writeHelp() (+22 more)

### Community 44 - "FR-011 Rekonsiliasi sesi basi"
Cohesion: 0.29
Nodes (7): API-08 status, FR-009 Status sesi dan pool, FR-011 Rekonsiliasi sesi basi, NFR-003 Pemulihan sesi basi, R-5 Proses mati mendadak meninggalkan state tidak sinkron, Rekonsiliasi sesi basi, S-04 Status

### Community 45 - "ControlRequestPath"
Cohesion: 0.31
Nodes (18): assertControlClean(), serveRotate(), TestStop_ControlFailureAndTimeout(), TestStop_ControlSuccess(), controlClaimPath(), TestControl_FR015_StopRequest(), TestControl_FR008_MalformedOversizedRejected(), TestControl_FR008_PoolExhaustedResponse() (+10 more)

### Community 46 - "New"
Cohesion: 0.23
Nodes (10): Options, New(), TestNew_InvalidConfig(), TestRun_RejectsSecondSession(), answer(), TestDomainRollback_FR025(), TestDomainTTL_FR025(), TestStartDomainRetry_FR025() (+2 more)

### Community 47 - "New"
Cohesion: 0.20
Nodes (27): TestReset_CleansStaleOwnedHosts_FR012(), TestReset_StaleHostCleanupFailure_FR012(), poolFor(), TestReset_NextRunStartsAtIndexZero(), TestReset_StateMismatchRepaired(), TestReset_StateNextIndexExceedsPool(), canceledSignalContext(), TestBackgroundSession_SuccessEventsAndCleanStop() (+19 more)

### Community 48 - "Load"
Cohesion: 0.24
Nodes (10): releaseAsset, releaseInfo, doctor(), extended(), download(), updateCommand(), TestImport_FR018(), NewLock() (+2 more)

### Community 50 - "testclock_test.go"
Cohesion: 0.17
Nodes (6): fakeClock, fakeTimer, serveHarness, formatRotateTimeout(), remainingUntil(), newFakeClock()

### Community 51 - "rules"
Cohesion: 0.15
Nodes (9): answerCache, cached, rules, ValidDomain(), TestDoHCache_FR023(), matches(), TestWildcard_FR023(), routeAnswer() (+1 more)

### Community 52 - "runWith"
Cohesion: 0.13
Nodes (20): runOptions, extractDataDir(), extractOption(), extractProfile(), isTTYReader(), isTTYWriter(), runEntry(), runEntry() (+12 more)

### Community 56 - "tty_windows.go"
Cohesion: 0.38
Nodes (4): enableVirtualTerminal(), isTTYFile(), enableVirtualTerminal(), isTTYFile()

### Community 58 - "ProfileDataDir"
Cohesion: 0.12
Nodes (21): bootService, autostart(), unitText(), autostart(), resolveProfile(), runConfigUse(), trayCall(), trayCommand() (+13 more)

### Community 60 - "OwnedRoute"
Cohesion: 0.40
Nodes (3): routeFromOwned(), ownedRouteFromConfig(), OwnedRoute

### Community 62 - "os/exec.Cmd"
Cohesion: 0.40
Nodes (4): configureDetached(), configureDetached(), hideWindow(), hideWindow()

## Knowledge Gaps
- **44 isolated node(s):** `wgshift`, `Perintah build, vet, gofmt, test, integration, cross-compile`, `Jangan (Prohibitions)`, `Struktur Proyek (cmd, internal/cli, config, pool, state, runner, daemon)`, `Pinned Stack (Go 1.27.5, netip, JSON, os/exec, flock, x/sys)` (+39 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 206 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **19 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `FR-018 Impor dan siklus hidup WireGuard per profil` connect `FR-018 Impor dan siklus hidup WireGuard per profil` to `Agent Guide & Conventions`, `E-03 PoolState`, `Run Session & Rotation`, `Config Profile & Routes`, `.Validate`, `FR-011 Rekonsiliasi sesi basi`, `newFixture`, `Load`?**
  _High betweenness centrality (0.132) - this node is a cross-community bridge._
- **Are the 40 inferred relationships involving `newFixture()` (e.g. with `TestControl_FR015_StopRequest()` and `TestControl_FR008_MalformedOversizedRejected()`) actually correct?**
  _`newFixture()` has 40 INFERRED edges - model-reasoned connections that need verification._
- **What connects `wgshift`, `Perintah build, vet, gofmt, test, integration, cross-compile`, `Jangan (Prohibitions)` to the rest of the system?**
  _44 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `Agent Guide & Conventions` be split into smaller, more focused modules?**
  _Cohesion score 0.12 - nodes in this community are weakly interconnected._
- **Why does `Daemon` connect `Daemon` to `context.Context`, `event.go`, `context.Context`, `Fake`, `daemon_test.go`, `New`, `testclock_test.go`, `sync.Mutex`, `config/config.go`, `ControlRequestPath`, `net/netip.Addr`?**
  _High betweenness centrality (0.058) - this node is a cross-community bridge._
- **Should `E-03 PoolState` be split into smaller, more focused modules?**
  _Cohesion score 0.11857707509881422 - nodes in this community are weakly interconnected._
- **Why does `wg-out-change DESIGN v0.1` connect `Agent Guide & Conventions` to `E-03 PoolState`, `Run Session & Rotation`, `Config Profile & Routes`, `FR-011 Rekonsiliasi sesi basi`, `FR-018 Impor dan siklus hidup WireGuard per profil`?**
  _High betweenness centrality (0.046) - this node is a cross-community bridge._