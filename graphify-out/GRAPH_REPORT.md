# Graph Report - wgshift  (2026-12-31)

## Corpus Check
- 163 files · ~119,515 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 5 file(s) not represented in the graph (top: (none) 3, .syso 1, .iss 1)

## Summary
- 1392 nodes · 6805 edges · 71 communities (49 shown, 22 thin omitted)
- Extraction: 83% EXTRACTED · 17% INFERRED · 0% AMBIGUOUS · INFERRED: 1142 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `ae0117c8`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- Agent Guide & Conventions
- FR-008 Rotasi manual lewat perintah rotate
- Run Session & Rotation
- Config Profile & Routes
- Status, Recovery & Testing
- FR-018 Impor dan siklus hidup WireGuard per profil
- CLI Errors & Exit Codes
- Help & Read-Only Access
- Compatibility & CI Matrix
- Operator Role & Packaging
- Fake
- daemon_test.go
- newFixture
- Config
- fixture
- build.py
- cli/config_test.go
- steps
- Urutan Pemakaian
- Error
- cli/config.go
- Error
- net/netip.Addr
- state.ControlMessage
- unblockHost
- net/netip.Prefix
- Daemon
- sync.Mutex
- wgshift
- extended
- state.PoolState
- Error
- context.Context
- FR-019 Pemetaan DNS per profil
- .Validate
- testing.T
- startTunnel
- checkDriver
- Error
- nfpm.yaml
- shellExecuteInfo
- Error
- SaveRunSession
- render.go
- event.go
- statusCommand
- config/config_test.go
- testing.T
- resetCommand
- smoke.ps1
- testclock_test.go
- rules
- runWith
- maintenance.sh
- tty_windows.go
- ErrorCode
- pool.Pool
- E-03 PoolState
- .Validate
- writeJSONAtomic
- os/exec.Cmd
- Baris event run (time= level= event=)
- ControlRequestPath
- time.Time
- .Execute
- nextDaily
- releaseAsset
- TestDefaultDataDir
- trayIcon

## God Nodes (most connected - your core abstractions)
1. `newFixture()` - 65 edges
2. `Daemon` - 55 edges
3. `testConfig()` - 52 edges
4. `invokeWithOpts()` - 50 edges
5. `Config` - 47 edges
6. `ConfigPath()` - 47 edges
7. `testRoute()` - 45 edges
8. `Load()` - 43 edges
9. `commandContext` - 41 edges
10. `writeCLIError()` - 40 edges

## Surprising Connections (you probably didn't know these)
- `Migrasi dari Skema Lama` --references--> `RunSession`  [INFERRED]
  README.md → internal/state/session.go
- `runConfigMap()` --implements--> `API-18 config map add/remove/list`  [EXTRACTED]
  internal/cli/map.go → docs/product/PRD.md
- `readWireGuard()` --implements--> `FR-018 Impor dan siklus hidup WireGuard per profil`  [EXTRACTED]
  internal/config/wireguard.go → docs/product/PRD.md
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

## Communities (71 total, 22 thin omitted)

### Community 0 - "Agent Guide & Conventions"
Cohesion: 0.13
Nodes (23): AGENTS.md — wg-out-change, Agent Tooling, Aturan Output CLI (gaya terminal, warna token, status berlabel), Perintah build, vet, gofmt, test, integration, cross-compile, Graphify (graf pengetahuan repo), karpathy-guidelines (think before coding, simplicity, surgical, goal-driven), Jangan (Prohibitions), Struktur Proyek (cmd, internal/cli, config, pool, state, runner, daemon) (+15 more)

### Community 1 - "FR-008 Rotasi manual lewat perintah rotate"
Cohesion: 0.22
Nodes (9): Path data (Linux /var/lib, Windows ProgramData, flag --data-dir), API-07 rotate, Direktori data (/var/lib, %ProgramData%, --data-dir), E-05 ControlMessage, FR-008 Rotasi manual lewat perintah rotate, M-1 Waktu rotasi manual <= 3 detik p95, NFR-001 Performa (rotate <= 3 dtk p95), NFR-009 Privasi jaringan dan kunci WireGuard lokal (+1 more)

### Community 2 - "Run Session & Rotation"
Cohesion: 0.20
Nodes (14): E-01 Config, FR-003 Alokasi alamat IPv6 dan penandaan terpakai, FR-006 Penegakan hak administrator/root, NFR-004 Keamanan hak akses (admin-only, 0700/0600), NFR-005 Keamanan input (validasi, tanpa shell), NFR-010 Skalabilitas (64 route, hingga 2^32 subnet), Q-1 Apakah Windows menerima /62 dan /64 di loopback, R-1 Windows menolak alamat global IPv6 /62 di Loopback Pseudo-Interface (+6 more)

### Community 3 - "Config Profile & Routes"
Cohesion: 0.18
Nodes (13): API-01 config set, API-02 config show, API-03 config route add, API-04 config route remove, API-05 config route list, E-02 RouteConfig, FR-001 Profil konfigurasi persisten, FR-002 Pengelolaan route persisten (+5 more)

### Community 4 - "Status, Recovery & Testing"
Cohesion: 0.27
Nodes (10): Prompt konfirmasi reset [y/N], API-09 reset, FR-010 Reset pool terpakai, S-05 Reset, T-101 Timer rotasi otomatis, T-102 Kanal kontrol rotate, T-103 Perintah status, T-104 Perintah reset (+2 more)

### Community 5 - "FR-018 Impor dan siklus hidup WireGuard per profil"
Cohesion: 0.14
Nodes (21): Konvensi Implementasi (error berkode, exec tanpa shell, tulis atomik, owned_routes), API-06 run, E-04 RunSession, FR-004 Sesi start dan penerapan route dan alamat, FR-005 Penghentian bersih dan pelepasan sumber daya, FR-007 Rotasi otomatis berbasis interval, FR-011 Rekonsiliasi sesi basi, FR-018 Impor dan siklus hidup WireGuard per profil (+13 more)

### Community 10 - "Fake"
Cohesion: 0.12
Nodes (8): TestFakeRunner_ConcurrentCalls_T005(), TestFakeRunner_ConfiguredErrors_T005(), TestFakeRunner_ErrFuncPerCall_T005(), TestFakeRunner_InterfacesAndLoopbackOverride_T005(), TestFakeRunner_RecordsAndErrors_T005(), New(), New(), Fake

### Community 11 - "daemon_test.go"
Cohesion: 0.11
Nodes (8): trayClass, trayMessage, trayPoint, ProfileSelection, openCodeStats, openCodeTokens, tokenResult, span

### Community 12 - "newFixture"
Cohesion: 0.12
Nodes (55): FR-012 Block hosts IPv4 selama sesi aktif, countOp(), newFixture(), ops(), runnerRoute(), testConfig(), TestRotate_AttachFailureRestoresOld(), TestRotate_NotRunning() (+47 more)

### Community 13 - "Config"
Cohesion: 0.16
Nodes (20): Config, SetInput, snapshot, Backup(), AddBlockedHost(), AddBlockedHosts(), AddRoute(), AddRoutes() (+12 more)

### Community 15 - "build.py"
Cohesion: 0.05
Nodes (36): env, AUTHOR, CGO_ENABLED, GH_REPO, GH_TOKEN, jobs, linux, publish (+28 more)

### Community 16 - "cli/config_test.go"
Cohesion: 0.16
Nodes (37): cliRun, TestBlockHost_AddCommaList_FR012(), TestBlockHost_AddListRemove_FR012(), TestBlockHost_ErrorsAndPermissions_FR012(), baseSetArgs(), mustConfig(), runCLI(), snapshotFile() (+29 more)

### Community 17 - "steps"
Cohesion: 0.09
Nodes (30): runs-on, steps, runs-on, steps, strategy, jobs, build, integration (+22 more)

### Community 18 - "Urutan Pemakaian"
Cohesion: 0.09
Nodes (22): Build dan rilis, Diagnosis dan pemulihan, DNS dan rute IPv6, Filter IPv4 dan pemetaan DNS per profil, Impor WireGuard, Instalasi, Layanan, tray, backup dan pembaruan, Linux (+14 more)

### Community 20 - "cli/config.go"
Cohesion: 0.29
Nodes (27): commandContext, trayCommand(), parseFlags(), parseIntervalSeconds(), parseTokenThresholdMillions(), permissionDenied(), renderCommandError(), requireProfile() (+19 more)

### Community 22 - "net/netip.Addr"
Cohesion: 0.13
Nodes (14): queryWindowsDNS(), TestIntegrationDNSWindows_FR019(), applyDNS(), checkDNSManager(), systemDNS(), usesResolved(), NeedsDNS(), systemDNS() (+6 more)

### Community 23 - "state.ControlMessage"
Cohesion: 0.10
Nodes (23): controlResult, readControlResponse(), rotateErrorResponse(), rotateOKResponse(), writeControlResponseRetry(), writeFileAtomic(), writeJSONAtomic(), MatchControlID() (+15 more)

### Community 24 - "unblockHost"
Cohesion: 0.18
Nodes (9): hostBlockLine(), resolveHostsTarget(), TestHostsBlock_FollowsSymlink_FR012(), TestHostsBlock_InvalidHostAndContext_FR012(), TestLegacyHostsCleanup_FR012(), unblockHost(), validHost(), writeHostsFile() (+1 more)

### Community 25 - "net/netip.Prefix"
Cohesion: 0.08
Nodes (25): ctxSpyRunner, legacySubnetAddress(), routeExists(), TestIPRunner_DeleteAbsentMapsNotExist_T005(), interfaceLUID(), netshAddrArgs(), netshRouteArgs(), routeExists() (+17 more)

### Community 26 - "Daemon"
Cohesion: 0.09
Nodes (14): Daemon, routeFromOwned(), persistedError(), alreadyAbsent(), cloneRunSession(), ownedRouteFromConfig(), runnerRouteFromOwned(), DeleteRunSession() (+6 more)

### Community 29 - "extended"
Cohesion: 0.15
Nodes (26): autostart(), resolveProfile(), runConfigUse(), doctor(), extended(), prepareMaintenance(), stopCommand(), trayCall() (+18 more)

### Community 30 - "state.PoolState"
Cohesion: 0.24
Nodes (5): validRotationReason(), isSHA256Hex(), validActiveAddress(), validUnicastIPv6(), Rotation

### Community 32 - "context.Context"
Cohesion: 0.12
Nodes (22): download(), openCodeTokenUsage(), parseOpenCodeTokenUsage(), TestParseOpenCodeTokenUsage_FR013(), applyDNS(), dnsRuleNames(), nrpt(), firewallObject() (+14 more)

### Community 33 - "FR-019 Pemetaan DNS per profil"
Cohesion: 0.27
Nodes (6): Server, listen(), Start(), start(), TestRules_FR012_FR019(), TestUpstreamFailure_FR012()

### Community 34 - ".Validate"
Cohesion: 0.14
Nodes (18): Features, HostMap, API-18 config map add/remove/list, FR-019 Pemetaan DNS per profil, errf(), validBlock(), ValidDomain(), AddHostMap() (+10 more)

### Community 35 - "testing.T"
Cohesion: 0.09
Nodes (36): main(), Run(), TestAbout_ShowsVersionAuthorLicense(), TestDispatchVersionAndHelp(), TestHelp_ConfigSetOptionsDetailed(), TestHelp_RouteBlockOptionsDetailed(), TestPublicCommandsSkipPrivateProfile_FR014(), TestSubcommandHelp() (+28 more)

### Community 36 - "startTunnel"
Cohesion: 0.10
Nodes (18): Guard(), ReattachGuard(), deletion(), ipNetwork(), TestNativeConfig_FR020(), parseTunnel(), device(), hasLinkRoute() (+10 more)

### Community 37 - "checkDriver"
Cohesion: 0.20
Nodes (9): TestEmbeddedDriver_FR020(), TestMain(), TunnelPeers(), checkDriver(), preflightTunnel(), RunTunnelService(), TunnelPeers(), tunnelReady() (+1 more)

### Community 39 - "nfpm.yaml"
Cohesion: 0.12
Nodes (16): arch, contents, dst, file_info, src, description, mode, homepage (+8 more)

### Community 42 - "SaveRunSession"
Cohesion: 0.19
Nodes (17): TestRecovery_RemovesStaleOwnedHosts_FR012(), TestControl_E05_Validation(), ErrorCode(), TestSession_LegacyMissingOwnedHosts_FR012(), TestSession_OwnedHosts_RoundTrip_FR012(), TestSession_OwnedHostsLimitAndValidate_FR012(), LoadRunSession(), NewRunSession() (+9 more)

### Community 43 - "render.go"
Cohesion: 0.12
Nodes (27): EventField, Level, Style, TableColumn, Token, formatEventValue(), ParseResetAnswer(), testColorStyle() (+19 more)

### Community 44 - "event.go"
Cohesion: 0.48
Nodes (4): Field, Level, formatEventValue(), writeEvent()

### Community 45 - "statusCommand"
Cohesion: 0.24
Nodes (9): formatInterval(), formatTokenThreshold(), writeConfigSummary(), TestInterfaceStatus_FR020(), configRouteRows(), derefAddress(), interfaceStatus(), ownedRouteRows() (+1 more)

### Community 46 - "config/config_test.go"
Cohesion: 0.24
Nodes (27): fixedTime(), intPtr(), laterTime(), stringPtr(), TestAtomic_NoTempFilesLeft(), TestConfigLoadErrors(), TestConfigSet_AddressChangeAllowedWhenPoolUnused(), TestConfigSet_FirstSetRejectsPoolInUse() (+19 more)

### Community 47 - "testing.T"
Cohesion: 0.10
Nodes (76): TestReset_CleansStaleOwnedHosts_FR012(), TestReset_StaleHostCleanupFailure_FR012(), assertTreeUnchanged(), baseConfig(), invokeWithOpts(), newTestSession(), poolFor(), saveConfig() (+68 more)

### Community 48 - "resetCommand"
Cohesion: 0.26
Nodes (15): configErrorHint(), errorCode(), cleanupStaleSession(), resetCommand(), handleRotateResponse(), rotateCommand(), rotateFailureMessage(), failBackgroundStart() (+7 more)

### Community 50 - "testclock_test.go"
Cohesion: 0.16
Nodes (6): EmitFunc, Options, serveHarness, formatRotateTimeout(), Run(), remainingUntil()

### Community 51 - "rules"
Cohesion: 0.21
Nodes (5): answerCache, cached, rules, TestDoHCache_FR023(), TestWildcard_FR023()

### Community 52 - "runWith"
Cohesion: 0.11
Nodes (27): runOptions, SummaryRow, aboutCommand(), extractDataDir(), extractOption(), extractProfile(), isTTYReader(), isTTYWriter() (+19 more)

### Community 56 - "tty_windows.go"
Cohesion: 0.38
Nodes (4): enableVirtualTerminal(), isTTYFile(), enableVirtualTerminal(), isTTYFile()

### Community 57 - "ErrorCode"
Cohesion: 0.10
Nodes (19): checkEuid(), CheckPrivilege(), TestIPRunner_RejectsUnsafeInputBeforeExec_T005(), TestPrivilege_NonAdminDenied(), TestServiceOwnership_FR020(), checkElevated(), CheckPrivilege(), TestPrivilegeWindows_T006() (+11 more)

### Community 59 - "E-03 PoolState"
Cohesion: 0.25
Nodes (8): API-08 status, Penulisan atomik temp + fsync + rename, config_fingerprint (SHA-256 ruang alamat), E-03 PoolState, FR-009 Status sesi dan pool, NFR-002 Keandalan (tulis atomik, crash-injection 100 iterasi), R-6 Perubahan prefix saat pool terisi, S-04 Status

### Community 61 - "writeJSONAtomic"
Cohesion: 0.40
Nodes (5): TestAtomic_FailedRenameCleansTemp(), TestWriteJSONAtomic_MarshalError(), wrapWriteError(), writeFileAtomic(), writeJSONAtomic()

### Community 62 - "os/exec.Cmd"
Cohesion: 0.40
Nodes (4): configureDetached(), configureDetached(), hideWindow(), hideWindow()

### Community 63 - "Baris event run (time= level= event=)"
Cohesion: 0.67
Nodes (3): Baris event run (time= level= event=), Event log run (§15), NFR-007 Observabilitas (log event UTC RFC 3339)

### Community 65 - "ControlRequestPath"
Cohesion: 0.19
Nodes (30): acquireLock(), assertControlClean(), serveRotate(), setupLockedDir(), TestRotate_ErrorResponses(), TestRotate_InProgress(), TestRotate_SuccessPipeAndTTY(), TestRotate_TimeoutCleansControl() (+22 more)

### Community 66 - "time.Time"
Cohesion: 0.39
Nodes (5): fakeClock, fakeTimer, fixedNow(), durationMillis(), newFakeClock()

### Community 67 - ".Execute"
Cohesion: 0.25
Nodes (5): bootService, autostart(), unitText(), DefaultDataDir(), LogPath()

### Community 68 - "nextDaily"
Cohesion: 0.50
Nodes (3): recoveryBudget, nextDaily(), TestMonitor_FR022()

## Knowledge Gaps
- **44 isolated node(s):** `wgshift`, `Perintah build, vet, gofmt, test, integration, cross-compile`, `Jangan (Prohibitions)`, `Struktur Proyek (cmd, internal/cli, config, pool, state, runner, daemon)`, `Pinned Stack (Go 1.27.5, netip, JSON, os/exec, flock, x/sys)` (+39 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 197 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **22 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `FR-018 Impor dan siklus hidup WireGuard per profil` connect `FR-018 Impor dan siklus hidup WireGuard per profil` to `Agent Guide & Conventions`, `FR-008 Rotasi manual lewat perintah rotate`, `Run Session & Rotation`, `Config Profile & Routes`, `.Validate`, `newFixture`, `cli/config_test.go`, `ErrorCode`?**
  _High betweenness centrality (0.130) - this node is a cross-community bridge._
- **Are the 36 inferred relationships involving `newFixture()` (e.g. with `TestControl_FR015_StopRequest()` and `TestControl_FR008_MalformedOversizedRejected()`) actually correct?**
  _`newFixture()` has 36 INFERRED edges - model-reasoned connections that need verification._
- **What connects `wgshift`, `Perintah build, vet, gofmt, test, integration, cross-compile`, `Jangan (Prohibitions)` to the rest of the system?**
  _44 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `Agent Guide & Conventions` be split into smaller, more focused modules?**
  _Cohesion score 0.13043478260869565 - nodes in this community are weakly interconnected._
- **Why does `RunSession` connect `Daemon` to `SaveRunSession`, `daemon_test.go`, `fixture`, `testing.T`, `Urutan Pemakaian`, `state.PoolState`?**
  _High betweenness centrality (0.049) - this node is a cross-community bridge._
- **Should `FR-018 Impor dan siklus hidup WireGuard per profil` be split into smaller, more focused modules?**
  _Cohesion score 0.14285714285714285 - nodes in this community are weakly interconnected._
- **Why does `Daemon` connect `Daemon` to `context.Context`, `ControlRequestPath`, `time.Time`, `Fake`, `daemon_test.go`, `Config`, `fixture`, `testclock_test.go`, `state.ControlMessage`, `net/netip.Prefix`, `sync.Mutex`?**
  _High betweenness centrality (0.048) - this node is a cross-community bridge._