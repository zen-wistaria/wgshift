# Graph Report - wgshift  (2026-12-31)

## Corpus Check
- 169 files · ~126,961 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 5 file(s) not represented in the graph (top: (none) 3, .syso 1, .iss 1)

## Summary
- 1457 nodes · 7188 edges · 64 communities (46 shown, 18 thin omitted)
- Extraction: 83% EXTRACTED · 17% INFERRED · 0% AMBIGUOUS · INFERRED: 1187 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `db33b29b`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- Agent Guide & Conventions
- E-03 PoolState
- Run Session & Rotation
- Config Profile & Routes
- T-007 Sesi run end-to-end
- config/config_test.go
- CLI Errors & Exit Codes
- Help & Read-Only Access
- Compatibility & CI Matrix
- Operator Role & Packaging
- Fake
- daemon_test.go
- newFixture
- RouteAnswer
- RemoveHostMap
- build.py
- cli/config_test.go
- steps
- Urutan Pemakaian
- Error
- cli/config.go
- Error
- ControlRequestPath
- ControlRequestPath
- unblockHost
- ErrorCode
- Daemon
- runWith
- wgshift
- net/netip.Addr
- state.RunSession
- net/netip.Prefix
- context.Context
- NewRunSession
- .Validate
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
- writeConfigSummary
- Error
- testing.T
- extended
- smoke.ps1
- fixture
- rules
- runWith
- maintenance.sh
- tty_windows.go
- LoadSelectedProfile
- writeJSONAtomic
- .Validate
- os/exec.Cmd
- New
- trayIcon

## God Nodes (most connected - your core abstractions)
1. `newFixture()` - 68 edges
2. `Daemon` - 65 edges
3. `testConfig()` - 55 edges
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
- `TestRules_FR012_FR019()` --tests--> `FR-012 Block hosts IPv4 selama sesi aktif`  [EXTRACTED]
  internal/dnsproxy/proxy_test.go → docs/product/PRD.md
- `TestRules_FR012_FR019()` --tests--> `FR-019 Pemetaan DNS per profil`  [EXTRACTED]
  internal/dnsproxy/proxy_test.go → docs/product/PRD.md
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

## Communities (64 total, 18 thin omitted)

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

### Community 5 - "config/config_test.go"
Cohesion: 0.24
Nodes (27): fixedTime(), intPtr(), laterTime(), stringPtr(), TestAtomic_NoTempFilesLeft(), TestConfigLoadErrors(), TestConfigSet_AddressChangeAllowedWhenPoolUnused(), TestConfigSet_FirstSetRejectsPoolInUse() (+19 more)

### Community 10 - "Fake"
Cohesion: 0.11
Nodes (12): TestFakeRunner_ConcurrentCalls_T005(), TestFakeRunner_ConfiguredErrors_T005(), TestFakeRunner_ErrFuncPerCall_T005(), TestFakeRunner_InterfacesAndLoopbackOverride_T005(), TestFakeRunner_RecordsAndErrors_T005(), New(), interfaceLUID(), New() (+4 more)

### Community 11 - "daemon_test.go"
Cohesion: 0.11
Nodes (8): trayClass, trayMessage, trayPoint, ProfileSelection, openCodeStats, openCodeTokens, tokenResult, span

### Community 12 - "newFixture"
Cohesion: 0.11
Nodes (52): Run(), countOp(), newFixture(), ops(), runnerRoute(), testConfig(), TestRotate_AttachFailureRestoresOld(), TestRotate_NotRunning() (+44 more)

### Community 13 - "RouteAnswer"
Cohesion: 0.23
Nodes (4): domainResolver, routeRunner, RouteAnswer, RouteRequest

### Community 14 - "RemoveHostMap"
Cohesion: 0.29
Nodes (10): HostMap, API-18 config map add/remove/list, FR-019 Pemetaan DNS per profil, T-119 Impor .conf per profil dan kontrol tunnel Windows/Linux, T-120 Proxy DNS lokal, block A persis dan config map IPv4/IPv6, errf(), parseMap(), RemoveHostMap() (+2 more)

### Community 15 - "build.py"
Cohesion: 0.05
Nodes (36): env, AUTHOR, CGO_ENABLED, GH_REPO, GH_TOKEN, jobs, linux, publish (+28 more)

### Community 16 - "cli/config_test.go"
Cohesion: 0.17
Nodes (34): cliRun, TestBlockHost_AddCommaList_FR012(), TestBlockHost_AddListRemove_FR012(), TestBlockHost_ErrorsAndPermissions_FR012(), baseSetArgs(), mustConfig(), runCLI(), snapshotFile() (+26 more)

### Community 17 - "steps"
Cohesion: 0.09
Nodes (30): runs-on, steps, runs-on, steps, strategy, jobs, build, integration (+22 more)

### Community 18 - "Urutan Pemakaian"
Cohesion: 0.08
Nodes (24): Build dan rilis, Diagnosis dan pemulihan, DNS dan rute IPv6, Filter IPv4 dan pemetaan DNS per profil, Impor WireGuard, Instalasi, Layanan, tray, backup dan pembaruan, Linux (+16 more)

### Community 20 - "cli/config.go"
Cohesion: 0.31
Nodes (29): commandContext, trayCommand(), parseFlags(), parseIntervalSeconds(), parseTokenThresholdMillions(), permissionDenied(), renderCommandError(), requireProfile() (+21 more)

### Community 22 - "ControlRequestPath"
Cohesion: 0.31
Nodes (18): assertControlClean(), serveRotate(), TestStop_ControlFailureAndTimeout(), TestStop_ControlSuccess(), controlClaimPath(), TestControl_FR015_StopRequest(), TestControl_FR008_MalformedOversizedRejected(), TestControl_FR008_PoolExhaustedResponse() (+10 more)

### Community 23 - "ControlRequestPath"
Cohesion: 0.18
Nodes (24): controlResult, rotateErrorResponse(), rotateOKResponse(), writeControlResponseRetry(), MatchControlID(), NewControlID(), NewControlRequest(), newControlRequest() (+16 more)

### Community 24 - "unblockHost"
Cohesion: 0.18
Nodes (9): hostBlockLine(), resolveHostsTarget(), TestHostsBlock_FollowsSymlink_FR012(), TestHostsBlock_InvalidHostAndContext_FR012(), TestLegacyHostsCleanup_FR012(), unblockHost(), validHost(), writeHostsFile() (+1 more)

### Community 25 - "ErrorCode"
Cohesion: 0.09
Nodes (20): FR-018 Impor dan siklus hidup WireGuard per profil, checkEuid(), CheckPrivilege(), TestIPRunner_RejectsUnsafeInputBeforeExec_T005(), TestPrivilege_NonAdminDenied(), TestServiceOwnership_FR020(), checkElevated(), CheckPrivilege() (+12 more)

### Community 26 - "Daemon"
Cohesion: 0.09
Nodes (14): Daemon, domainRoutes, lease, recoveryBudget, refreshResult, legacySubnetAddress(), persistedError(), nextDaily() (+6 more)

### Community 27 - "runWith"
Cohesion: 0.15
Nodes (25): configErrorHint(), errorCode(), TestInterfaceStatus_FR020(), cleanupStaleSession(), resetCommand(), handleRotateResponse(), readControlResponse(), rotateCommand() (+17 more)

### Community 29 - "net/netip.Addr"
Cohesion: 0.09
Nodes (20): Server, listen(), Start(), start(), TestRules_FR012_FR019(), TestUpstreamFailure_FR012(), TestWildcardRoutes_FR025(), queryWindowsDNS() (+12 more)

### Community 30 - "state.RunSession"
Cohesion: 0.11
Nodes (13): routeFromOwned(), configRouteRows(), ownedRouteRows(), cloneRunSession(), durationMillis(), ownedRouteFromConfig(), validRotationReason(), validSessionState() (+5 more)

### Community 31 - "net/netip.Prefix"
Cohesion: 0.11
Nodes (16): ctxSpyRunner, netshAddrArgs(), netshRouteArgs(), TestNetshAddrArgs_T006(), TestNetshRouteArgs_T006(), addrArgs(), routeArgs(), TestAddrArgs_T005() (+8 more)

### Community 32 - "context.Context"
Cohesion: 0.09
Nodes (28): download(), openCodeTokenUsage(), parseOpenCodeTokenUsage(), TestParseOpenCodeTokenUsage_FR013(), applyDNS(), dnsRuleNames(), nrpt(), firewallObject() (+20 more)

### Community 33 - "NewRunSession"
Cohesion: 0.19
Nodes (17): TestRun_StartAndApply(), TestRun_StateMismatch(), TestControl_E05_Validation(), ErrorCode(), TestSession_LegacyMissingOwnedHosts_FR012(), TestSession_OwnedHosts_RoundTrip_FR012(), TestSession_OwnedHostsLimitAndValidate_FR012(), LoadRunSession() (+9 more)

### Community 34 - ".Validate"
Cohesion: 0.24
Nodes (7): validBlock(), validInterfaceName(), validTimestamp(), readWireGuard(), ValidTunnelName(), ValidWireGuard(), WriteTunnelFile()

### Community 35 - "testing.T"
Cohesion: 0.09
Nodes (34): main(), Run(), TestAbout_ShowsVersionAuthorLicense(), TestDispatchVersionAndHelp(), TestHelp_ConfigSetOptionsDetailed(), TestHelp_RouteBlockOptionsDetailed(), TestPublicCommandsSkipPrivateProfile_FR014(), TestSubcommandHelp() (+26 more)

### Community 36 - "startTunnel"
Cohesion: 0.11
Nodes (17): Guard(), ReattachGuard(), ipNetwork(), TestNativeConfig_FR020(), parseTunnel(), device(), hasLinkRoute(), policyTable() (+9 more)

### Community 37 - "checkDriver"
Cohesion: 0.20
Nodes (9): TestEmbeddedDriver_FR020(), TestMain(), TunnelPeers(), checkDriver(), preflightTunnel(), RunTunnelService(), TunnelPeers(), tunnelReady() (+1 more)

### Community 39 - "nfpm.yaml"
Cohesion: 0.12
Nodes (16): arch, contents, dst, file_info, src, description, mode, homepage (+8 more)

### Community 42 - "Load"
Cohesion: 0.18
Nodes (21): Config, RouteConfig, SetInput, snapshot, fixedNow(), Backup(), AddBlockedHost(), AddBlockedHosts() (+13 more)

### Community 43 - "render.go"
Cohesion: 0.09
Nodes (36): EventField, helpPage, Level, Style, SummaryRow, TableColumn, Token, routeSummaryRows() (+28 more)

### Community 44 - "FR-011 Rekonsiliasi sesi basi"
Cohesion: 0.29
Nodes (7): API-08 status, FR-009 Status sesi dan pool, FR-011 Rekonsiliasi sesi basi, NFR-003 Pemulihan sesi basi, R-5 Proses mati mendadak meninggalkan state tidak sinkron, Rekonsiliasi sesi basi, S-04 Status

### Community 45 - "writeConfigSummary"
Cohesion: 0.29
Nodes (6): formatInterval(), formatTokenThreshold(), writeConfigSummary(), featureList(), unsetOption(), writeOptions()

### Community 47 - "testing.T"
Cohesion: 0.06
Nodes (92): TestReset_CleansStaleOwnedHosts_FR012(), TestReset_StaleHostCleanupFailure_FR012(), acquireLock(), assertTreeUnchanged(), baseConfig(), invokeWithOpts(), newTestSession(), poolFor() (+84 more)

### Community 48 - "extended"
Cohesion: 0.11
Nodes (23): bootService, releaseAsset, releaseInfo, autostart(), unitText(), autostart(), runConfigUse(), prepareMaintenance() (+15 more)

### Community 50 - "fixture"
Cohesion: 0.07
Nodes (15): EmitFunc, fakeClock, fakeTimer, Field, fixture, Level, Options, recordedEvent (+7 more)

### Community 51 - "rules"
Cohesion: 0.17
Nodes (9): answerCache, cached, rules, ValidDomain(), TestDoHCache_FR023(), matches(), TestWildcard_FR023(), routeAnswer() (+1 more)

### Community 52 - "runWith"
Cohesion: 0.15
Nodes (23): runOptions, aboutCommand(), extractDataDir(), extractOption(), extractProfile(), isTTYReader(), isTTYWriter(), runWith() (+15 more)

### Community 56 - "tty_windows.go"
Cohesion: 0.38
Nodes (4): enableVirtualTerminal(), isTTYFile(), enableVirtualTerminal(), isTTYFile()

### Community 58 - "LoadSelectedProfile"
Cohesion: 0.22
Nodes (10): resolveProfile(), profileSetArgs(), TestProfile_DefaultAndNamedDirs_FR017(), TestProfile_ListProfiles_FR017(), TestProfile_StickySelection_FR017(), TestProfile_UseSwitchesDefault_FR017(), LoadSelectedProfile(), ProfilePath() (+2 more)

### Community 59 - "writeJSONAtomic"
Cohesion: 0.40
Nodes (5): TestAtomic_FailedRenameCleansTemp(), TestWriteJSONAtomic_MarshalError(), wrapWriteError(), writeFileAtomic(), writeJSONAtomic()

### Community 62 - "os/exec.Cmd"
Cohesion: 0.40
Nodes (4): configureDetached(), configureDetached(), hideWindow(), hideWindow()

### Community 63 - "New"
Cohesion: 0.24
Nodes (13): FR-012 Block hosts IPv4 selama sesi aktif, ErrorCode(), hostsTestConfig(), TestDNSLifecycle_FR012(), TestDNSPortBusy_FR012(), TestDNSRecovery_FR012(), TestDNSRollback_FR012(), TestRecovery_RemovesStaleOwnedHosts_FR012() (+5 more)

## Knowledge Gaps
- **44 isolated node(s):** `wgshift`, `Perintah build, vet, gofmt, test, integration, cross-compile`, `Jangan (Prohibitions)`, `Struktur Proyek (cmd, internal/cli, config, pool, state, runner, daemon)`, `Pinned Stack (Go 1.27.5, netip, JSON, os/exec, flock, x/sys)` (+39 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 204 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **18 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `FR-018 Impor dan siklus hidup WireGuard per profil` connect `ErrorCode` to `Agent Guide & Conventions`, `E-03 PoolState`, `Run Session & Rotation`, `Config Profile & Routes`, `.Validate`, `FR-011 Rekonsiliasi sesi basi`, `RemoveHostMap`, `cli/config_test.go`, `New`?**
  _High betweenness centrality (0.141) - this node is a cross-community bridge._
- **Are the 39 inferred relationships involving `newFixture()` (e.g. with `TestControl_FR015_StopRequest()` and `TestControl_FR008_MalformedOversizedRejected()`) actually correct?**
  _`newFixture()` has 39 INFERRED edges - model-reasoned connections that need verification._
- **What connects `wgshift`, `Perintah build, vet, gofmt, test, integration, cross-compile`, `Jangan (Prohibitions)` to the rest of the system?**
  _44 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `Agent Guide & Conventions` be split into smaller, more focused modules?**
  _Cohesion score 0.12 - nodes in this community are weakly interconnected._
- **Why does `wg-out-change DESIGN v0.1` connect `Agent Guide & Conventions` to `E-03 PoolState`, `Run Session & Rotation`, `Config Profile & Routes`, `FR-011 Rekonsiliasi sesi basi`, `ErrorCode`?**
  _High betweenness centrality (0.046) - this node is a cross-community bridge._
- **Should `E-03 PoolState` be split into smaller, more focused modules?**
  _Cohesion score 0.11857707509881422 - nodes in this community are weakly interconnected._
- **Why does `Daemon` connect `Daemon` to `context.Context`, `testing.T`, `Load`, `Fake`, `daemon_test.go`, `RouteAnswer`, `fixture`, `ControlRequestPath`, `ErrorCode`, `state.RunSession`, `net/netip.Prefix`?**
  _High betweenness centrality (0.045) - this node is a cross-community bridge._