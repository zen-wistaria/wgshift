# Graph Report - wgshift  (2026-12-31)

## Corpus Check
- 177 files · ~131,412 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 5 file(s) not represented in the graph (top: (none) 3, .syso 1, .iss 1)

## Summary
- 1516 nodes · 7563 edges · 67 communities (51 shown, 16 thin omitted)
- Extraction: 84% EXTRACTED · 16% INFERRED · 0% AMBIGUOUS · INFERRED: 1227 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `816de536`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- Agent Guide & Conventions
- FR-008 Rotasi manual lewat perintah rotate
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
- cli/config_test.go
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
- config/config_test.go
- fixture
- FR-012 Block hosts IPv4 selama sesi aktif
- New
- Load
- FR-006 Penegakan hak administrator/root
- testing.T
- startTunnel
- LoadSelectedProfile
- Error
- nfpm.yaml
- scroll_windows.go
- writeCLIError
- NewRunSession
- render.go
- newServeHarness
- state.Lock
- FR-018 Impor dan siklus hidup WireGuard per profil
- NewControlResponse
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
- statusCommand
- E-03 PoolState
- writeJSONAtomic
- Error
- Baris event run (time= level= event=)
- TestDefaultDataDir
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
- `TestMap_FR019()` --tests--> `FR-019 Pemetaan DNS per profil`  [EXTRACTED]
  internal/cli/map_test.go → docs/product/PRD.md
- `runConfigMap()` --implements--> `FR-019 Pemetaan DNS per profil`  [EXTRACTED]
  internal/cli/map.go → docs/product/PRD.md
- `TestTunnelLifecycle_FR018()` --tests--> `FR-018 Impor dan siklus hidup WireGuard per profil`  [EXTRACTED]
  internal/daemon/wireguard_test.go → docs/product/PRD.md
- `TestTunnelPreflight_FR018()` --tests--> `FR-018 Impor dan siklus hidup WireGuard per profil`  [EXTRACTED]
  internal/daemon/wireguard_test.go → docs/product/PRD.md

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Alur reset pool dan rekonsiliasi sesi basi** — docs_product_prd_fr_003, docs_product_prd_fr_010, docs_product_prd_fr_011, docs_product_prd_e_03, docs_product_prd_e_04 [EXTRACTED 1.00]
- **Alur setup config, run, dan rotasi sesi** — docs_product_prd_fr_001, docs_product_prd_fr_002, docs_product_prd_fr_004, docs_product_prd_fr_007, docs_product_prd_fr_008 [EXTRACTED 1.00]
- **Sistem gaya output terminal, blok error, dan QA visual** — docs_product_design_style_terminal, docs_product_design_color_rules, docs_product_design_error_block, agents_cli_output_rules, docs_product_design_cli_visual_qa [INFERRED 0.85]

## Communities (67 total, 16 thin omitted)

### Community 0 - "Agent Guide & Conventions"
Cohesion: 0.13
Nodes (23): AGENTS.md — wg-out-change, Agent Tooling, Aturan Output CLI (gaya terminal, warna token, status berlabel), Perintah build, vet, gofmt, test, integration, cross-compile, Graphify (graf pengetahuan repo), karpathy-guidelines (think before coding, simplicity, surgical, goal-driven), Jangan (Prohibitions), Struktur Proyek (cmd, internal/cli, config, pool, state, runner, daemon) (+15 more)

### Community 1 - "FR-008 Rotasi manual lewat perintah rotate"
Cohesion: 0.22
Nodes (9): Path data (Linux /var/lib, Windows ProgramData, flag --data-dir), API-07 rotate, Direktori data (/var/lib, %ProgramData%, --data-dir), E-05 ControlMessage, FR-008 Rotasi manual lewat perintah rotate, M-1 Waktu rotasi manual <= 3 detik p95, NFR-001 Performa (rotate <= 3 dtk p95), NFR-009 Privasi jaringan dan kunci WireGuard lokal (+1 more)

### Community 2 - "invokeWithOpts"
Cohesion: 0.06
Nodes (91): TestReset_CleansStaleOwnedHosts_FR012(), TestReset_StaleHostCleanupFailure_FR012(), acquireLock(), assertTreeUnchanged(), baseConfig(), invokeWithOpts(), newTestSession(), poolFor() (+83 more)

### Community 3 - "Config Profile & Routes"
Cohesion: 0.18
Nodes (13): API-01 config set, API-02 config show, API-03 config route add, API-04 config route remove, API-05 config route list, E-02 RouteConfig, FR-001 Profil konfigurasi persisten, FR-002 Pengelolaan route persisten (+5 more)

### Community 4 - "net/netip.Prefix"
Cohesion: 0.08
Nodes (30): alreadyAbsent(), applyDNS(), dnsRuleNames(), nrpt(), firewallObject(), Guard(), TestIPRunner_RejectsUnsafeInputBeforeExec_T005(), runNetsh() (+22 more)

### Community 5 - "net/netip.Addr"
Cohesion: 0.12
Nodes (16): tunnelSource, WireGuardDNS(), localExpiry(), queryWindowsDNS(), applyDNS(), checkDNSManager(), systemDNS(), usesResolved() (+8 more)

### Community 10 - "Fake"
Cohesion: 0.13
Nodes (9): TestFakeRunner_ConcurrentCalls_T005(), TestFakeRunner_ConfiguredErrors_T005(), TestFakeRunner_ErrFuncPerCall_T005(), TestFakeRunner_InterfacesAndLoopbackOverride_T005(), TestFakeRunner_RecordsAndErrors_T005(), New(), New(), Call (+1 more)

### Community 11 - "daemon_test.go"
Cohesion: 0.10
Nodes (14): trayClass, trayIcon, trayMessage, trayPoint, ProfileSelection, openCodeStats, openCodeTokens, tokenResult (+6 more)

### Community 12 - "newFixture"
Cohesion: 0.17
Nodes (43): countOp(), newFixture(), ops(), runnerRoute(), testConfig(), TestRotate_AttachFailureRestoresOld(), TestRotate_NotRunning(), TestRotate_PoolExhausted() (+35 more)

### Community 13 - "ControlRequestPath"
Cohesion: 0.31
Nodes (18): assertControlClean(), serveRotate(), TestStop_ControlFailureAndTimeout(), TestStop_ControlSuccess(), controlClaimPath(), TestControl_FR015_StopRequest(), TestControl_FR008_MalformedOversizedRejected(), TestControl_FR008_PoolExhaustedResponse() (+10 more)

### Community 14 - "FR-010 Reset pool terpakai"
Cohesion: 0.27
Nodes (10): Prompt konfirmasi reset [y/N], API-09 reset, FR-010 Reset pool terpakai, S-05 Reset, T-101 Timer rotasi otomatis, T-102 Kanal kontrol rotate, T-103 Perintah status, T-104 Perintah reset (+2 more)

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
Nodes (24): Build dan rilis, Diagnosis dan pemulihan, DNS dan rute IPv6, Filter IPv4 dan pemetaan DNS per profil, Impor WireGuard, Instalasi, Layanan, tray, backup dan pembaruan, Linux (+16 more)

### Community 20 - "cli/config.go"
Cohesion: 0.31
Nodes (28): commandContext, trayCommand(), editConfig(), parseFlags(), parseIntervalSeconds(), parseTokenThresholdMillions(), permissionDenied(), renderCommandError() (+20 more)

### Community 21 - "Load"
Cohesion: 0.09
Nodes (18): Config, SetInput, snapshot, Backup(), AddBlockedHost(), AddBlockedHosts(), missingSetFlags(), rejectIfPoolInUse() (+10 more)

### Community 22 - "device"
Cohesion: 0.20
Nodes (9): TestEmbeddedDriver_FR020(), TestMain(), TunnelPeers(), checkDriver(), preflightTunnel(), RunTunnelService(), TunnelPeers(), tunnelReady() (+1 more)

### Community 23 - "ControlRequestPath"
Cohesion: 0.27
Nodes (19): MatchControlID(), NewControlID(), NewControlRequest(), newControlRequest(), NewRulesRequest(), NewStopRequest(), readControlJSON(), ReadControlRequest() (+11 more)

### Community 24 - "unblockHost"
Cohesion: 0.18
Nodes (9): hostBlockLine(), resolveHostsTarget(), TestHostsBlock_FollowsSymlink_FR012(), TestHostsBlock_InvalidHostAndContext_FR012(), TestLegacyHostsCleanup_FR012(), unblockHost(), validHost(), writeHostsFile() (+1 more)

### Community 25 - "state.RunSession"
Cohesion: 0.15
Nodes (6): routeFromOwned(), validRotationReason(), validSessionState(), validActiveAddress(), validUnicastIPv6(), SessionState

### Community 26 - "Daemon"
Cohesion: 0.09
Nodes (12): Daemon, domainRoutes, lease, recoveryBudget, refreshResult, legacySubnetAddress(), persistedError(), cloneRunSession() (+4 more)

### Community 27 - "net/netip.Prefix"
Cohesion: 0.09
Nodes (25): ctxSpyRunner, deletion(), routeExists(), TestIPRunner_DeleteAbsentMapsNotExist_T005(), netshAddrArgs(), netshRouteArgs(), routeExists(), TestNetshAddrArgs_T006() (+17 more)

### Community 29 - "config/config_test.go"
Cohesion: 0.23
Nodes (28): AddRoute(), fixedTime(), intPtr(), laterTime(), stringPtr(), TestAtomic_NoTempFilesLeft(), TestConfigLoadErrors(), TestConfigSet_AddressChangeAllowedWhenPoolUnused() (+20 more)

### Community 30 - "fixture"
Cohesion: 0.15
Nodes (7): EmitFunc, Field, fixture, Level, recordedEvent, formatEventValue(), writeEvent()

### Community 31 - "FR-012 Block hosts IPv4 selama sesi aktif"
Cohesion: 0.23
Nodes (14): FR-012 Block hosts IPv4 selama sesi aktif, ErrorCode(), hostsTestConfig(), TestDNSLifecycle_FR012(), TestDNSPortBusy_FR012(), TestDNSRecovery_FR012(), TestDNSRollback_FR012(), TestRecovery_RemovesStaleOwnedHosts_FR012() (+6 more)

### Community 32 - "New"
Cohesion: 0.22
Nodes (11): Options, New(), Run(), TestNew_InvalidConfig(), answer(), TestDomainRollback_FR025(), TestDomainTTL_FR025(), TestExistingDNSRoute_FR028() (+3 more)

### Community 33 - "Load"
Cohesion: 0.19
Nodes (20): HostMap, API-18 config map add/remove/list, FR-019 Pemetaan DNS per profil, sampleTunnel(), TestImport_FR018(), TestImportDNSRoutes_FR028(), AddRoutes(), Load() (+12 more)

### Community 34 - "FR-006 Penegakan hak administrator/root"
Cohesion: 0.20
Nodes (14): E-01 Config, FR-003 Alokasi alamat IPv6 dan penandaan terpakai, FR-006 Penegakan hak administrator/root, NFR-004 Keamanan hak akses (admin-only, 0700/0600), NFR-005 Keamanan input (validasi, tanpa shell), NFR-010 Skalabilitas (64 route, hingga 2^32 subnet), Q-1 Apakah Windows menerima /62 dan /64 di loopback, R-1 Windows menolak alamat global IPv6 /62 di Loopback Pseudo-Interface (+6 more)

### Community 35 - "testing.T"
Cohesion: 0.06
Nodes (46): main(), Run(), TestAbout_ShowsVersionAuthorLicense(), TestDispatchVersionAndHelp(), TestHelp_ConfigSetOptionsDetailed(), TestHelp_RouteBlockOptionsDetailed(), TestPublicCommandsSkipPrivateProfile_FR014(), TestSubcommandHelp() (+38 more)

### Community 36 - "startTunnel"
Cohesion: 0.09
Nodes (21): Guard(), ReattachGuard(), ipNetwork(), TestNativeConfig_FR020(), interfaceLUID(), parseTunnel(), TestImportedSource_FR027(), importedGlobal() (+13 more)

### Community 37 - "LoadSelectedProfile"
Cohesion: 0.22
Nodes (10): resolveProfile(), profileSetArgs(), TestProfile_DefaultAndNamedDirs_FR017(), TestProfile_ListProfiles_FR017(), TestProfile_StickySelection_FR017(), TestProfile_UseSwitchesDefault_FR017(), LoadSelectedProfile(), ProfilePath() (+2 more)

### Community 39 - "nfpm.yaml"
Cohesion: 0.12
Nodes (16): arch, contents, dst, file_info, src, description, mode, homepage (+8 more)

### Community 40 - "scroll_windows.go"
Cohesion: 0.29
Nodes (6): shellExecuteInfo, TestIntegrationPromptScroll_FR014(), fitConsolePrompt(), promptHeight(), resizeConsole(), TestPromptBuffer_FR014()

### Community 41 - "writeCLIError"
Cohesion: 0.15
Nodes (28): configErrorHint(), errorCode(), doctor(), extended(), liveRuleEdit(), runConfig(), prepareMaintenance(), cleanupStaleSession() (+20 more)

### Community 42 - "NewRunSession"
Cohesion: 0.24
Nodes (14): TestControl_E05_Validation(), ErrorCode(), TestSession_LegacyMissingOwnedHosts_FR012(), TestSession_OwnedHosts_RoundTrip_FR012(), TestSession_OwnedHostsLimitAndValidate_FR012(), LoadRunSession(), NewRunSession(), testSession() (+6 more)

### Community 43 - "render.go"
Cohesion: 0.10
Nodes (30): EventField, helpPage, Level, Style, TableColumn, Token, writeHelp(), writeSections() (+22 more)

### Community 44 - "newServeHarness"
Cohesion: 0.33
Nodes (10): TestRun_AutoRotate_ManualSuccessResetsTimer(), newServeHarness(), TestRun_TokenRotate_CatchUpAfterRestart_FR013(), TestRun_TokenRotate_RestartBeforeThresholdAndDayReset_FR013(), TestRun_TokenRotate_RetriesAfterNonPoolFailure(), TestRun_TokenRotate_StartupBaselineAndDayRollover(), TestRun_TokenRotate_StatsFailureRetries(), TestRun_TokenRotate_StopsWhenPoolExhausted() (+2 more)

### Community 46 - "FR-018 Impor dan siklus hidup WireGuard per profil"
Cohesion: 0.14
Nodes (21): Konvensi Implementasi (error berkode, exec tanpa shell, tulis atomik, owned_routes), API-06 run, E-04 RunSession, FR-004 Sesi start dan penerapan route dan alamat, FR-005 Penghentian bersih dan pelepasan sumber daya, FR-007 Rotasi otomatis berbasis interval, FR-011 Rekonsiliasi sesi basi, FR-018 Impor dan siklus hidup WireGuard per profil (+13 more)

### Community 47 - "NewControlResponse"
Cohesion: 0.33
Nodes (6): controlResult, rotateErrorResponse(), rotateOKResponse(), writeControlResponseRetry(), NewControlResponse(), TestControl_FR015_StopRoundTrip()

### Community 48 - "start"
Cohesion: 0.33
Nodes (6): listen(), start(), TestRules_FR012_FR019(), TestTunnelDNSSource_FR025(), TestUpstreamFailure_FR012(), TestWildcardRoutes_FR025()

### Community 50 - "time.Time"
Cohesion: 0.18
Nodes (10): fakeClock, fakeTimer, serveHarness, fixedNow(), formatRotateTimeout(), nextDaily(), TestMonitor_FR022(), durationMillis() (+2 more)

### Community 51 - "rules"
Cohesion: 0.07
Nodes (13): liveRunner, domainResolver, routeRunner, answerCache, cached, rules, Server, ValidDomain() (+5 more)

### Community 52 - "runWith"
Cohesion: 0.15
Nodes (21): releaseAsset, releaseInfo, runOptions, aboutCommand(), extractDataDir(), extractOption(), extractProfile(), isTTYReader() (+13 more)

### Community 56 - "tty_windows.go"
Cohesion: 0.38
Nodes (4): enableVirtualTerminal(), isTTYFile(), enableVirtualTerminal(), isTTYFile()

### Community 58 - "New"
Cohesion: 0.16
Nodes (16): bootService, autostart(), unitText(), autostart(), runConfigUse(), trayCall(), trayCommand(), trayMenu() (+8 more)

### Community 60 - "statusCommand"
Cohesion: 0.14
Nodes (18): SummaryRow, formatInterval(), formatTokenThreshold(), routeSummaryRows(), writeConfigSummary(), TestInterfaceStatus_FR020(), TestPeerStatus_FR020(), featureList() (+10 more)

### Community 61 - "E-03 PoolState"
Cohesion: 0.25
Nodes (8): API-08 status, Penulisan atomik temp + fsync + rename, config_fingerprint (SHA-256 ruang alamat), E-03 PoolState, FR-009 Status sesi dan pool, NFR-002 Keandalan (tulis atomik, crash-injection 100 iterasi), R-6 Perubahan prefix saat pool terisi, S-04 Status

### Community 62 - "writeJSONAtomic"
Cohesion: 0.40
Nodes (5): TestAtomic_FailedRenameCleansTemp(), TestWriteJSONAtomic_MarshalError(), wrapWriteError(), writeFileAtomic(), writeJSONAtomic()

### Community 64 - "Baris event run (time= level= event=)"
Cohesion: 0.67
Nodes (3): Baris event run (time= level= event=), Event log run (§15), NFR-007 Observabilitas (log event UTC RFC 3339)

### Community 68 - "RouteConfig"
Cohesion: 0.21
Nodes (5): RouteConfig, validRouteDestination(), validRouteGateway(), ownedRouteFromConfig(), runnerRouteFromOwned()

## Knowledge Gaps
- **44 isolated node(s):** `wgshift`, `Perintah build, vet, gofmt, test, integration, cross-compile`, `Jangan (Prohibitions)`, `Struktur Proyek (cmd, internal/cli, config, pool, state, runner, daemon)`, `Pinned Stack (Go 1.27.5, netip, JSON, os/exec, flock, x/sys)` (+39 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 210 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **16 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `FR-018 Impor dan siklus hidup WireGuard per profil` connect `FR-018 Impor dan siklus hidup WireGuard per profil` to `Agent Guide & Conventions`, `FR-008 Rotasi manual lewat perintah rotate`, `FR-006 Penegakan hak administrator/root`, `Config Profile & Routes`, `Load`, `net/netip.Prefix`, `Load`, `FR-012 Block hosts IPv4 selama sesi aktif`?**
  _High betweenness centrality (0.124) - this node is a cross-community bridge._
- **What connects `wgshift`, `Perintah build, vet, gofmt, test, integration, cross-compile`, `Jangan (Prohibitions)` to the rest of the system?**
  _44 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `Agent Guide & Conventions` be split into smaller, more focused modules?**
  _Cohesion score 0.13043478260869565 - nodes in this community are weakly interconnected._
- **Why does `Daemon` connect `Daemon` to `New`, `net/netip.Prefix`, `RouteConfig`, `daemon_test.go`, `NewControlResponse`, `time.Time`, `Load`, `sync.Mutex`, `net/netip.Prefix`, `fixture`?**
  _High betweenness centrality (0.040) - this node is a cross-community bridge._
- **Should `invokeWithOpts` be split into smaller, more focused modules?**
  _Cohesion score 0.05598779557589626 - nodes in this community are weakly interconnected._
- **Why does `Config` connect `Load` to `invokeWithOpts`, `net/netip.Prefix`, `net/netip.Addr`, `Fake`, `daemon_test.go`, `newFixture`, `Daemon`, `config/config_test.go`, `fixture`, `FR-012 Block hosts IPv4 selama sesi aktif`, `New`, `Load`, `writeCLIError`, `newServeHarness`, `FR-018 Impor dan siklus hidup WireGuard per profil`, `start`, `rules`, `statusCommand`, `RouteConfig`?**
  _High betweenness centrality (0.037) - this node is a cross-community bridge._
- **Should `net/netip.Prefix` be split into smaller, more focused modules?**
  _Cohesion score 0.08333333333333333 - nodes in this community are weakly interconnected._