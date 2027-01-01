# Graph Report - wgshift  (2027-01-01)

## Corpus Check
- 187 files · ~137,246 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 5 file(s) not represented in the graph (top: (none) 3, .syso 1, .iss 1)

## Summary
- 1568 nodes · 8036 edges · 62 communities (46 shown, 16 thin omitted)
- Extraction: 84% EXTRACTED · 16% INFERRED · 0% AMBIGUOUS · INFERRED: 1310 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `9a07b79e`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- Agent Guide & Conventions
- E-03 PoolState
- ControlRequestPath
- Config Profile & Routes
- resetCommand
- invokeWithOpts
- CLI Errors & Exit Codes
- Help & Read-Only Access
- Compatibility & CI Matrix
- Operator Role & Packaging
- Fake
- daemon_test.go
- newFixture
- New
- pool.Pool
- build.py
- config/config_test.go
- steps
- Urutan Pemakaian
- Error
- cli/config.go
- config.RouteConfig
- device
- context.Context
- unblockHost
- fixture
- Daemon
- net/netip.Prefix
- wgshift
- NewRunSession
- NewLock
- ErrorCode
- state/control.go
- state.RunSession
- FR-006 Penegakan hak administrator/root
- testing.T
- startTunnel
- waitTunnel
- Error
- nfpm.yaml
- scroll_windows.go
- T-106 Pilot 7 hari dan dokumentasi
- render.go
- state.Lock
- E-03 PoolState
- net/netip.Addr
- smoke.ps1
- rules
- runWith
- maintenance.sh
- backupUser
- os/exec.Cmd
- New
- Error
- statusCommand
- time.Time
- Error
- FR-018 Impor dan siklus hidup WireGuard per profil
- Error
- trayIcon

## God Nodes (most connected - your core abstractions)
1. `newFixture()` - 77 edges
2. `Daemon` - 75 edges
3. `testConfig()` - 63 edges
4. `invokeWithOpts()` - 58 edges
5. `ConfigPath()` - 55 edges
6. `Load()` - 51 edges
7. `testRoute()` - 46 edges
8. `commandContext` - 45 edges
9. `writeCLIError()` - 45 edges
10. `saveConfig()` - 45 edges

## Surprising Connections (you probably didn't know these)
- `runConfigMap()` --implements--> `API-18 config map add/remove/list`  [EXTRACTED]
  internal/cli/map.go → docs/product/PRD.md
- `applyDNS()` --implements--> `FR-012 Block hosts IPv4 selama sesi aktif`  [EXTRACTED]
  internal/runner/dns_windows.go → docs/product/PRD.md
- `TestTunnelPreflight_FR018()` --tests--> `FR-018 Impor dan siklus hidup WireGuard per profil`  [EXTRACTED]
  internal/daemon/wireguard_test.go → docs/product/PRD.md
- `TestImport_FR018()` --tests--> `FR-018 Impor dan siklus hidup WireGuard per profil`  [EXTRACTED]
  internal/cli/wireguard_test.go → docs/product/PRD.md
- `runConfigMap()` --implements--> `FR-019 Pemetaan DNS per profil`  [EXTRACTED]
  internal/cli/map.go → docs/product/PRD.md

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Alur reset pool dan rekonsiliasi sesi basi** — docs_product_prd_fr_003, docs_product_prd_fr_010, docs_product_prd_fr_011, docs_product_prd_e_03, docs_product_prd_e_04 [EXTRACTED 1.00]
- **Alur setup config, run, dan rotasi sesi** — docs_product_prd_fr_001, docs_product_prd_fr_002, docs_product_prd_fr_004, docs_product_prd_fr_007, docs_product_prd_fr_008 [EXTRACTED 1.00]
- **Sistem gaya output terminal, blok error, dan QA visual** — docs_product_design_style_terminal, docs_product_design_color_rules, docs_product_design_error_block, agents_cli_output_rules, docs_product_design_cli_visual_qa [INFERRED 0.85]

## Communities (62 total, 16 thin omitted)

### Community 0 - "Agent Guide & Conventions"
Cohesion: 0.12
Nodes (24): AGENTS.md — wg-out-change, Agent Tooling, Aturan Output CLI (gaya terminal, warna token, status berlabel), Perintah build, vet, gofmt, test, integration, cross-compile, Graphify (graf pengetahuan repo), karpathy-guidelines (think before coding, simplicity, surgical, goal-driven), Jangan (Prohibitions), Struktur Proyek (cmd, internal/cli, config, pool, state, runner, daemon) (+16 more)

### Community 1 - "E-03 PoolState"
Cohesion: 0.16
Nodes (16): Konvensi Implementasi (error berkode, exec tanpa shell, tulis atomik, owned_routes), Path data (Linux /var/lib, Windows ProgramData, flag --data-dir), API-07 rotate, Direktori data (/var/lib, %ProgramData%, --data-dir), E-04 RunSession, E-05 ControlMessage, FR-005 Penghentian bersih dan pelepasan sumber daya, FR-008 Rotasi manual lewat perintah rotate (+8 more)

### Community 2 - "ControlRequestPath"
Cohesion: 0.31
Nodes (18): assertControlClean(), serveRotate(), TestStop_ControlFailureAndTimeout(), TestStop_ControlSuccess(), controlClaimPath(), TestControl_FR015_StopRequest(), TestControl_FR008_MalformedOversizedRejected(), TestControl_FR008_PoolExhaustedResponse() (+10 more)

### Community 3 - "Config Profile & Routes"
Cohesion: 0.11
Nodes (28): API-01 config set, API-02 config show, API-03 config route add, API-04 config route remove, API-05 config route list, API-06 run, E-01 Config, E-02 RouteConfig (+20 more)

### Community 4 - "resetCommand"
Cohesion: 0.22
Nodes (17): configErrorHint(), errorCode(), prepareMaintenance(), cleanupStaleSession(), handleRotateResponse(), readControlResponse(), rotateCommand(), rotateFailureMessage() (+9 more)

### Community 5 - "invokeWithOpts"
Cohesion: 0.08
Nodes (94): TestBackupDirectory_FR024(), TestReset_CleansStaleOwnedHosts_FR012(), TestReset_StaleHostCleanupFailure_FR012(), acquireLock(), assertTreeUnchanged(), baseConfig(), invokeWithOpts(), newTestSession() (+86 more)

### Community 10 - "Fake"
Cohesion: 0.13
Nodes (11): TestFakeRunner_ConcurrentCalls_T005(), TestFakeRunner_ConfiguredErrors_T005(), TestFakeRunner_ErrFuncPerCall_T005(), TestFakeRunner_InterfacesAndLoopbackOverride_T005(), TestFakeRunner_RecordsAndErrors_T005(), New(), New(), Call (+3 more)

### Community 11 - "daemon_test.go"
Cohesion: 0.11
Nodes (8): trayClass, trayMessage, trayPoint, ProfileSelection, openCodeStats, openCodeTokens, tokenResult, span

### Community 12 - "newFixture"
Cohesion: 0.10
Nodes (58): countOp(), newFixture(), ops(), runnerRoute(), testConfig(), TestRotate_AttachFailureRestoresOld(), TestRotate_PoolExhausted(), TestRotate_SuccessAndShutdown() (+50 more)

### Community 13 - "New"
Cohesion: 0.15
Nodes (13): Options, serveHarness, New(), Run(), TestNew_InvalidConfig(), TestRun_RejectsSecondSession(), answer(), TestDomainRollback_FR025() (+5 more)

### Community 14 - "pool.Pool"
Cohesion: 0.19
Nodes (3): errf(), isSHA256Hex(), Rotation

### Community 15 - "build.py"
Cohesion: 0.05
Nodes (36): env, AUTHOR, CGO_ENABLED, GH_REPO, GH_TOKEN, jobs, linux, publish (+28 more)

### Community 16 - "config/config_test.go"
Cohesion: 0.06
Nodes (100): cliRun, HostMap, SetInput, API-18 config map add/remove/list, FR-019 Pemetaan DNS per profil, TestBlockHost_AddCommaList_FR012(), TestBlockHost_AddListRemove_FR012(), TestBlockHost_ErrorsAndPermissions_FR012() (+92 more)

### Community 17 - "steps"
Cohesion: 0.09
Nodes (30): runs-on, steps, runs-on, steps, strategy, jobs, build, integration (+22 more)

### Community 18 - "Urutan Pemakaian"
Cohesion: 0.08
Nodes (25): Build dan rilis, Diagnosis dan pemulihan, DNS dan rute IPv6, Filter IPv4 dan pemetaan DNS per profil, Impor WireGuard, Instalasi, Layanan, tray, backup dan pembaruan, Linux (+17 more)

### Community 20 - "cli/config.go"
Cohesion: 0.25
Nodes (33): commandContext, trayCommand(), editConfig(), parseFlags(), parseIntervalSeconds(), parseTokenThresholdMillions(), permissionDenied(), renderCommandError() (+25 more)

### Community 21 - "config.RouteConfig"
Cohesion: 0.36
Nodes (4): validRouteDestination(), validRouteGateway(), ownedRouteFromConfig(), runnerRouteFromOwned()

### Community 22 - "device"
Cohesion: 0.15
Nodes (11): TestEmbeddedDriver_FR020(), TestMain(), device(), TunnelPeers(), tunnelReady(), checkDriver(), preflightTunnel(), RunTunnelService() (+3 more)

### Community 23 - "context.Context"
Cohesion: 0.15
Nodes (18): applyDNS(), dnsRuleNames(), nrpt(), firewallObject(), Guard(), routeExists(), runNetsh(), TestNetshRunner_DeleteAbsentMapsNotExist_T006() (+10 more)

### Community 24 - "unblockHost"
Cohesion: 0.18
Nodes (9): hostBlockLine(), resolveHostsTarget(), TestHostsBlock_FollowsSymlink_FR012(), TestHostsBlock_InvalidHostAndContext_FR012(), TestLegacyHostsCleanup_FR012(), unblockHost(), validHost(), writeHostsFile() (+1 more)

### Community 25 - "fixture"
Cohesion: 0.12
Nodes (7): EmitFunc, Field, fixture, Level, recordedEvent, formatEventValue(), writeEvent()

### Community 26 - "Daemon"
Cohesion: 0.08
Nodes (15): controlResult, Daemon, domainRoutes, lease, recoveryBudget, refreshResult, writeControlResponseRetry(), persistedError() (+7 more)

### Community 27 - "net/netip.Prefix"
Cohesion: 0.08
Nodes (27): ctxSpyRunner, routeFromOwned(), legacySubnetAddress(), deletion(), ipNetwork(), routeExists(), TestIPRunner_DeleteAbsentMapsNotExist_T005(), netshAddrArgs() (+19 more)

### Community 29 - "NewRunSession"
Cohesion: 0.29
Nodes (11): TestRecovery_RemovesStaleOwnedHosts_FR012(), TestRecovery_UnblockHostFailureBlocksStart_FR012(), ErrorCode(), TestSession_OwnedHosts_RoundTrip_FR012(), TestSession_OwnedHostsLimitAndValidate_FR012(), NewRunSession(), testSession(), TestSession_E04_RoundTrip() (+3 more)

### Community 30 - "NewLock"
Cohesion: 0.18
Nodes (15): releaseAsset, releaseInfo, doctor(), extended(), trayCall(), trayCommand(), trayMenu(), trayText() (+7 more)

### Community 31 - "ErrorCode"
Cohesion: 0.10
Nodes (24): FR-012 Block hosts IPv4 selama sesi aktif, TestErrorCode(), TestRoute_Validation(), TestRotate_NotRunning(), TestRun_CleanupFailureAddressKept(), TestRun_DefaultRouteRemoveFailure(), TestRun_PoolExhaustedInitial(), TestRun_StateMismatch() (+16 more)

### Community 32 - "state/control.go"
Cohesion: 0.21
Nodes (24): rotateErrorResponse(), rotateOKResponse(), MatchControlID(), NewControlID(), NewControlRequest(), newControlRequest(), NewControlResponse(), NewRulesRequest() (+16 more)

### Community 33 - "state.RunSession"
Cohesion: 0.16
Nodes (5): validRotationReason(), validSessionState(), validActiveAddress(), validUnicastIPv6(), SessionState

### Community 34 - "FR-006 Penegakan hak administrator/root"
Cohesion: 0.25
Nodes (8): Baris event run (time= level= event=), Event log run (§15), FR-007 Rotasi otomatis berbasis interval, M-2 Rotasi terjadwal >= 99% selama pilot, NFR-007 Observabilitas (log event UTC RFC 3339), Q-2 Alamat interface WireGuard dan source selection OS, R-2 Source address selection memilih alamat WireGuard, S-02 Sesi start dan stop

### Community 35 - "testing.T"
Cohesion: 0.07
Nodes (41): main(), Run(), TestAbout_ShowsVersionAuthorLicense(), TestDispatchVersionAndHelp(), TestHelp_ConfigSetOptionsDetailed(), TestHelp_RouteBlockOptionsDetailed(), TestPublicCommandsSkipPrivateProfile_FR014(), TestSubcommandHelp() (+33 more)

### Community 36 - "startTunnel"
Cohesion: 0.10
Nodes (18): Guard(), ReattachGuard(), TestNativeConfig_FR020(), interfaceLUID(), parseTunnel(), TestImportedSource_FR027(), importedGlobal(), hasLinkRoute() (+10 more)

### Community 37 - "waitTunnel"
Cohesion: 0.29
Nodes (7): TestServiceOwnership_FR020(), TestIntegrationLocalPeers_FR020(), TestTunnelWait_FR018(), waitTunnel(), ownsService(), stopOwnedService(), stopTunnel()

### Community 39 - "nfpm.yaml"
Cohesion: 0.12
Nodes (16): arch, contents, dst, file_info, src, description, mode, homepage (+8 more)

### Community 40 - "scroll_windows.go"
Cohesion: 0.24
Nodes (7): shellExecuteInfo, TestIntegrationPromptScroll_FR014(), fitConsolePrompt(), promptHeight(), readPromptLine(), resizeConsole(), TestPromptBuffer_FR014()

### Community 41 - "T-106 Pilot 7 hari dan dokumentasi"
Cohesion: 0.53
Nodes (6): T-101 Timer rotasi otomatis, T-102 Kanal kontrol rotate, T-103 Perintah status, T-104 Perintah reset, T-105 Rekonsiliasi sesi basi, T-106 Pilot 7 hari dan dokumentasi

### Community 43 - "render.go"
Cohesion: 0.08
Nodes (40): EventField, helpPage, Level, Style, SummaryRow, TableColumn, Token, aboutCommand() (+32 more)

### Community 46 - "E-03 PoolState"
Cohesion: 0.14
Nodes (16): Prompt konfirmasi reset [y/N], API-08 status, API-09 reset, Penulisan atomik temp + fsync + rename, config_fingerprint (SHA-256 ruang alamat), E-03 PoolState, FR-009 Status sesi dan pool, FR-010 Reset pool terpakai (+8 more)

### Community 47 - "net/netip.Addr"
Cohesion: 0.06
Nodes (21): liveRunner, domainResolver, routeRunner, Server, tunnelSource, WireGuardDNS(), Start(), queryWindowsDNS() (+13 more)

### Community 51 - "rules"
Cohesion: 0.14
Nodes (9): answerCache, cached, rules, ValidDomain(), TestDoHCache_FR023(), matches(), TestWildcard_FR023(), routeAnswer() (+1 more)

### Community 52 - "runWith"
Cohesion: 0.08
Nodes (30): bootService, runOptions, autostart(), profileUsesDefaultDir(), unitText(), profileUsesDefaultDir(), extractDataDir(), extractOption() (+22 more)

### Community 56 - "backupUser"
Cohesion: 0.16
Nodes (7): backupUser, enableVirtualTerminal(), isTTYFile(), enableVirtualTerminal(), isTTYFile(), backupOwner(), backupOwner()

### Community 57 - "os/exec.Cmd"
Cohesion: 0.40
Nodes (4): configureDetached(), configureDetached(), hideWindow(), hideWindow()

### Community 58 - "New"
Cohesion: 0.16
Nodes (25): snapshot, autostart(), resolveProfile(), runConfigProfiles(), runConfigUse(), runRestore(), ListBackups(), readSnapshot() (+17 more)

### Community 60 - "statusCommand"
Cohesion: 0.24
Nodes (9): formatInterval(), formatTokenThreshold(), writeConfigSummary(), TestInterfaceStatus_FR020(), configRouteRows(), derefAddress(), interfaceStatus(), ownedRouteRows() (+1 more)

### Community 61 - "time.Time"
Cohesion: 0.13
Nodes (12): fakeClock, fakeTimer, tokenStub, fixedNow(), formatRotateTimeout(), localExpiry(), dailySlot(), nextDaily() (+4 more)

### Community 64 - "FR-018 Impor dan siklus hidup WireGuard per profil"
Cohesion: 0.21
Nodes (9): FR-018 Impor dan siklus hidup WireGuard per profil, T-119 Impor .conf per profil dan kontrol tunnel Windows/Linux, T-120 Proxy DNS lokal, block A persis dan config map IPv4/IPv6, readWireGuard(), ValidTunnelName(), ValidWireGuard(), WriteTunnelFile(), TestIntegrationTunnel_FR018() (+1 more)

## Knowledge Gaps
- **44 isolated node(s):** `wgshift`, `Perintah build, vet, gofmt, test, integration, cross-compile`, `Jangan (Prohibitions)`, `Struktur Proyek (cmd, internal/cli, config, pool, state, runner, daemon)`, `Pinned Stack (Go 1.27.5, netip, JSON, os/exec, flock, x/sys)` (+39 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 218 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **16 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `FR-018 Impor dan siklus hidup WireGuard per profil` connect `FR-018 Impor dan siklus hidup WireGuard per profil` to `Agent Guide & Conventions`, `E-03 PoolState`, `FR-006 Penegakan hak administrator/root`, `Config Profile & Routes`, `newFixture`, `E-03 PoolState`, `config/config_test.go`?**
  _High betweenness centrality (0.130) - this node is a cross-community bridge._
- **Are the 48 inferred relationships involving `newFixture()` (e.g. with `TestControl_FR015_StopRequest()` and `TestControl_FR008_MalformedOversizedRejected()`) actually correct?**
  _`newFixture()` has 48 INFERRED edges - model-reasoned connections that need verification._
- **What connects `wgshift`, `Perintah build, vet, gofmt, test, integration, cross-compile`, `Jangan (Prohibitions)` to the rest of the system?**
  _44 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `Agent Guide & Conventions` be split into smaller, more focused modules?**
  _Cohesion score 0.12318840579710146 - nodes in this community are weakly interconnected._
- **Why does `Daemon` connect `Daemon` to `Fake`, `daemon_test.go`, `New`, `net/netip.Addr`, `config/config_test.go`, `config.RouteConfig`, `context.Context`, `fixture`, `net/netip.Prefix`, `time.Time`?**
  _High betweenness centrality (0.042) - this node is a cross-community bridge._
- **Should `Config Profile & Routes` be split into smaller, more focused modules?**
  _Cohesion score 0.1111111111111111 - nodes in this community are weakly interconnected._
- **Why does `wg-out-change DESIGN v0.1` connect `Agent Guide & Conventions` to `FR-018 Impor dan siklus hidup WireGuard per profil`, `E-03 PoolState`, `FR-006 Penegakan hak administrator/root`, `Config Profile & Routes`, `E-03 PoolState`?**
  _High betweenness centrality (0.041) - this node is a cross-community bridge._