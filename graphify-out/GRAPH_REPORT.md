# Graph Report - wgshift  (2027-01-01)

## Corpus Check
- 205 files · ~145,590 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 5 file(s) not represented in the graph (top: (none) 3, .syso 1, .iss 1)

## Summary
- 1655 nodes · 8777 edges · 69 communities (49 shown, 20 thin omitted)
- Extraction: 84% EXTRACTED · 16% INFERRED · 0% AMBIGUOUS · INFERRED: 1394 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `72807e8d`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- Agent Guide & Conventions
- FR-008 Rotasi manual lewat perintah rotate
- invokeWithOpts
- ControlRequestPath
- commandContext
- ErrorCode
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
- RemoveHostMap
- wgshift
- ControlMessage
- FR-001 Profil konfigurasi persisten
- net/netip.Addr
- E-03 PoolState
- config.Config
- FR-010 Reset pool terpakai
- testing.T
- context.Context
- liveRunner
- Error
- nfpm.yaml
- io.Writer
- event.go
- FR-006 Penegakan hak administrator/root
- render.go
- device
- state.Lock
- TestFakeRunner_ConcurrentCalls_T005
- domainRoutes
- verifiedCopy
- smoke.ps1
- Error
- rules
- .Validate
- maintenance.sh
- backupUser
- os/exec.Cmd
- runConfigProfiles
- waitTunnel
- trayMenu
- serveHarness
- Error
- sync.Mutex
- writeFileAtomic
- Options
- Baris event run (time= level= event=)
- TestDefaultDataDir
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
- `TestDNSRecovery_FR012()` --tests--> `FR-012 Block hosts IPv4 selama sesi aktif`  [EXTRACTED]
  internal/daemon/hosts_test.go → docs/product/PRD.md
- `TestTunnelLifecycle_FR018()` --tests--> `FR-018 Impor dan siklus hidup WireGuard per profil`  [EXTRACTED]
  internal/daemon/wireguard_test.go → docs/product/PRD.md
- `TestTunnelPreflight_FR018()` --tests--> `FR-018 Impor dan siklus hidup WireGuard per profil`  [EXTRACTED]
  internal/daemon/wireguard_test.go → docs/product/PRD.md
- `TestMap_FR019()` --tests--> `FR-019 Pemetaan DNS per profil`  [EXTRACTED]
  internal/cli/map_test.go → docs/product/PRD.md

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Alur reset pool dan rekonsiliasi sesi basi** — docs_product_prd_fr_003, docs_product_prd_fr_010, docs_product_prd_fr_011, docs_product_prd_e_03, docs_product_prd_e_04 [EXTRACTED 1.00]
- **Alur setup config, run, dan rotasi sesi** — docs_product_prd_fr_001, docs_product_prd_fr_002, docs_product_prd_fr_004, docs_product_prd_fr_007, docs_product_prd_fr_008 [EXTRACTED 1.00]
- **Sistem gaya output terminal, blok error, dan QA visual** — docs_product_design_style_terminal, docs_product_design_color_rules, docs_product_design_error_block, agents_cli_output_rules, docs_product_design_cli_visual_qa [INFERRED 0.85]

## Communities (69 total, 20 thin omitted)

### Community 0 - "Agent Guide & Conventions"
Cohesion: 0.13
Nodes (23): AGENTS.md — wg-out-change, Agent Tooling, Aturan Output CLI (gaya terminal, warna token, status berlabel), Perintah build, vet, gofmt, test, integration, cross-compile, Graphify (graf pengetahuan repo), karpathy-guidelines (think before coding, simplicity, surgical, goal-driven), Jangan (Prohibitions), Struktur Proyek (cmd, internal/cli, config, pool, state, runner, daemon) (+15 more)

### Community 1 - "FR-008 Rotasi manual lewat perintah rotate"
Cohesion: 0.22
Nodes (9): Path data (Linux /var/lib, Windows ProgramData, flag --data-dir), API-07 rotate, Direktori data (/var/lib, %ProgramData%, --data-dir), E-05 ControlMessage, FR-008 Rotasi manual lewat perintah rotate, M-1 Waktu rotasi manual <= 3 detik p95, NFR-001 Performa (rotate <= 3 dtk p95), NFR-009 Privasi jaringan dan kunci WireGuard lokal (+1 more)

### Community 2 - "invokeWithOpts"
Cohesion: 0.05
Nodes (112): snapshot, TestBackupDirectory_FR024(), TestReset_CleansStaleOwnedHosts_FR012(), TestReset_StaleHostCleanupFailure_FR012(), acquireLock(), assertTreeUnchanged(), baseConfig(), invokeWithOpts() (+104 more)

### Community 3 - "ControlRequestPath"
Cohesion: 0.31
Nodes (18): assertControlClean(), serveRotate(), TestStop_ControlFailureAndTimeout(), TestStop_ControlSuccess(), controlClaimPath(), TestControl_FR015_StopRequest(), TestControl_FR008_MalformedOversizedRejected(), TestControl_FR008_PoolExhaustedResponse() (+10 more)

### Community 4 - "commandContext"
Cohesion: 0.11
Nodes (46): commandContext, trayCommand(), checkProfileService(), errorCode(), doctor(), extended(), applyLiveRules(), exchangeControl() (+38 more)

### Community 5 - "ErrorCode"
Cohesion: 0.09
Nodes (25): FR-012 Block hosts IPv4 selama sesi aktif, TestErrorCode(), TestRoute_Validation(), TestRotate_NotRunning(), TestRun_CleanupFailureAddressKept(), TestRun_DefaultRouteRemoveFailure(), TestRun_PoolExhaustedInitial(), TestRun_StateMismatch() (+17 more)

### Community 10 - "FR-018 Impor dan siklus hidup WireGuard per profil"
Cohesion: 0.14
Nodes (21): Konvensi Implementasi (error berkode, exec tanpa shell, tulis atomik, owned_routes), API-06 run, E-04 RunSession, FR-004 Sesi start dan penerapan route dan alamat, FR-005 Penghentian bersih dan pelepasan sumber daya, FR-007 Rotasi otomatis berbasis interval, FR-011 Rekonsiliasi sesi basi, FR-018 Impor dan siklus hidup WireGuard per profil (+13 more)

### Community 11 - "daemon_test.go"
Cohesion: 0.11
Nodes (9): trayClass, trayMessage, trayPoint, ProfileSelection, openCodeStats, openCodeTokens, tokenResult, Error (+1 more)

### Community 12 - "newFixture"
Cohesion: 0.11
Nodes (59): countOp(), newFixture(), ops(), runnerRoute(), testConfig(), TestRotate_AttachFailureRestoresOld(), TestRotate_PoolExhausted(), TestRotate_SuccessAndShutdown() (+51 more)

### Community 13 - "time.Time"
Cohesion: 0.19
Nodes (11): transfer, fakeClock, fakeTimer, fixedNow(), formatRotateTimeout(), byteRate(), dailySlot(), NextDaily() (+3 more)

### Community 14 - "fixture"
Cohesion: 0.18
Nodes (3): fixture, recordedEvent, routeFromOwned()

### Community 15 - "build.py"
Cohesion: 0.05
Nodes (36): env, AUTHOR, CGO_ENABLED, GH_REPO, GH_TOKEN, jobs, linux, publish (+28 more)

### Community 16 - "cli/config_test.go"
Cohesion: 0.14
Nodes (43): cliRun, TestBlockHost_AddCommaList_FR012(), TestBlockHost_AddListRemove_FR012(), TestBlockHost_ErrorsAndPermissions_FR012(), baseSetArgs(), mustConfig(), runCLI(), snapshotFile() (+35 more)

### Community 17 - "steps"
Cohesion: 0.09
Nodes (30): runs-on, steps, runs-on, steps, strategy, jobs, build, integration (+22 more)

### Community 18 - "Urutan Pemakaian"
Cohesion: 0.08
Nodes (25): Build dan rilis, Diagnosis dan pemulihan, DNS dan rute IPv6, Filter IPv4 dan pemetaan DNS per profil, Impor WireGuard, Instalasi, Layanan, tray, backup dan pembaruan, Linux (+17 more)

### Community 20 - "cli/config.go"
Cohesion: 0.20
Nodes (37): configErrorHint(), editConfig(), formatInterval(), formatTokenThreshold(), parseFlags(), parseIntervalSeconds(), parseTokenThresholdMillions(), permissionDenied() (+29 more)

### Community 21 - "config/config_test.go"
Cohesion: 0.27
Nodes (23): fixedTime(), intPtr(), laterTime(), stringPtr(), TestAtomic_NoTempFilesLeft(), TestConfigSet_AddressChangeAllowedWhenPoolUnused(), TestConfigSet_FirstSetRejectsPoolInUse(), TestConfigSet_IntervalOptionalDefaultsZero() (+15 more)

### Community 22 - "state.RunSession"
Cohesion: 0.16
Nodes (5): validRotationReason(), validSessionState(), validActiveAddress(), validUnicastIPv6(), SessionState

### Community 23 - "Route"
Cohesion: 0.07
Nodes (32): tunnelSource, legacySubnetAddress(), routeExists(), netshAddrArgs(), netshRouteArgs(), routeExists(), runNetsh(), TestNetshAddrArgs_T006() (+24 more)

### Community 24 - "unblockHost"
Cohesion: 0.18
Nodes (9): hostBlockLine(), resolveHostsTarget(), TestHostsBlock_FollowsSymlink_FR012(), TestHostsBlock_InvalidHostAndContext_FR012(), TestLegacyHostsCleanup_FR012(), unblockHost(), validHost(), writeHostsFile() (+1 more)

### Community 25 - "New"
Cohesion: 0.24
Nodes (11): New(), Run(), TestNew_InvalidConfig(), TestRun_RejectsSecondSession(), answer(), TestDomainRollback_FR025(), TestDomainTTL_FR025(), TestExistingDNSRoute_FR028() (+3 more)

### Community 26 - "Daemon"
Cohesion: 0.09
Nodes (14): Daemon, recoveryBudget, persistedError(), resetUsage(), TestMonitor_FR022(), alreadyAbsent(), cloneRunSession(), ownedRouteFromConfig() (+6 more)

### Community 27 - "RemoveHostMap"
Cohesion: 0.39
Nodes (9): HostMap, API-18 config map add/remove/list, FR-019 Pemetaan DNS per profil, errf(), AddHostMap(), parseMap(), RemoveHostMap(), validateMaps() (+1 more)

### Community 29 - "ControlMessage"
Cohesion: 0.14
Nodes (28): controlResult, rotateErrorResponse(), rotateOKResponse(), writeControlResponseRetry(), TestRouteSnapshot_FR031(), MatchControlID(), NewControlID(), NewControlRequest() (+20 more)

### Community 30 - "FR-001 Profil konfigurasi persisten"
Cohesion: 0.18
Nodes (13): API-01 config set, API-02 config show, API-03 config route add, API-04 config route remove, API-05 config route list, E-02 RouteConfig, FR-001 Profil konfigurasi persisten, FR-002 Pengelolaan route persisten (+5 more)

### Community 31 - "net/netip.Addr"
Cohesion: 0.06
Nodes (28): Server, selectedPath(), WireGuardDNS(), localExpiry(), Start(), queryWindowsDNS(), applyDNS(), checkDNSManager() (+20 more)

### Community 32 - "E-03 PoolState"
Cohesion: 0.25
Nodes (8): API-08 status, Penulisan atomik temp + fsync + rename, config_fingerprint (SHA-256 ruang alamat), E-03 PoolState, FR-009 Status sesi dan pool, NFR-002 Keandalan (tulis atomik, crash-injection 100 iterasi), R-6 Perubahan prefix saat pool terisi, S-04 Status

### Community 33 - "config.Config"
Cohesion: 0.14
Nodes (17): SetInput, AddBlockedHost(), AddBlockedHosts(), AddRoute(), AddRoutes(), missingSetFlags(), rejectIfPoolInUse(), RemoveBlockedHost() (+9 more)

### Community 34 - "FR-010 Reset pool terpakai"
Cohesion: 0.27
Nodes (10): Prompt konfirmasi reset [y/N], API-09 reset, FR-010 Reset pool terpakai, S-05 Reset, T-101 Timer rotasi otomatis, T-102 Kanal kontrol rotate, T-103 Perintah status, T-104 Perintah reset (+2 more)

### Community 35 - "testing.T"
Cohesion: 0.06
Nodes (48): main(), Run(), TestAbout_ShowsVersionAuthorLicense(), TestDispatchVersionAndHelp(), TestHelp_ConfigSetOptionsDetailed(), TestHelp_RouteBlockOptionsDetailed(), TestPublicCommandsSkipPrivateProfile_FR014(), TestSubcommandHelp() (+40 more)

### Community 36 - "context.Context"
Cohesion: 0.07
Nodes (29): ctxSpyRunner, openCodeTokenUsage(), parseOpenCodeTokenUsage(), TestParseOpenCodeTokenUsage_FR013(), applyDNS(), dnsRuleNames(), nrpt(), Guard() (+21 more)

### Community 39 - "nfpm.yaml"
Cohesion: 0.12
Nodes (16): arch, contents, dst, file_info, src, description, mode, homepage (+8 more)

### Community 40 - "io.Writer"
Cohesion: 0.08
Nodes (41): helpPage, keyReader, runOptions, Style, aboutCommand(), extractDataDir(), extractOption(), extractProfile() (+33 more)

### Community 41 - "event.go"
Cohesion: 0.48
Nodes (4): Field, Level, formatEventValue(), writeEvent()

### Community 42 - "FR-006 Penegakan hak administrator/root"
Cohesion: 0.20
Nodes (14): E-01 Config, FR-003 Alokasi alamat IPv6 dan penandaan terpakai, FR-006 Penegakan hak administrator/root, NFR-004 Keamanan hak akses (admin-only, 0700/0600), NFR-005 Keamanan input (validasi, tanpa shell), NFR-010 Skalabilitas (64 route, hingga 2^32 subnet), Q-1 Apakah Windows menerima /62 dan /64 di loopback, R-1 Windows menolak alamat global IPv6 /62 di Loopback Pseudo-Interface (+6 more)

### Community 43 - "render.go"
Cohesion: 0.11
Nodes (30): EventField, Level, SummaryRow, TableColumn, Token, TestPeerStatus_FR020(), formatEventValue(), ParseResetAnswer() (+22 more)

### Community 44 - "device"
Cohesion: 0.15
Nodes (11): TestEmbeddedDriver_FR020(), TestMain(), device(), TunnelPeers(), tunnelReady(), checkDriver(), preflightTunnel(), RunTunnelService() (+3 more)

### Community 46 - "TestFakeRunner_ConcurrentCalls_T005"
Cohesion: 0.12
Nodes (9): TestFakeRunner_ConcurrentCalls_T005(), TestFakeRunner_ConfiguredErrors_T005(), TestFakeRunner_ErrFuncPerCall_T005(), TestFakeRunner_InterfacesAndLoopbackOverride_T005(), TestFakeRunner_RecordsAndErrors_T005(), New(), New(), Call (+1 more)

### Community 47 - "domainRoutes"
Cohesion: 0.11
Nodes (5): domainResolver, domainRoutes, lease, refreshResult, routeRunner

### Community 48 - "verifiedCopy"
Cohesion: 0.38
Nodes (5): releaseAsset, releaseInfo, download(), updateCommand(), verifiedCopy()

### Community 51 - "rules"
Cohesion: 0.15
Nodes (8): answerCache, cached, rules, TestDoHCache_FR023(), matches(), TestWildcard_FR023(), routeAnswer(), TestRouteAnswers_FR025()

### Community 52 - ".Validate"
Cohesion: 0.21
Nodes (7): validBlock(), validInterfaceName(), validTimestamp(), readWireGuard(), ValidTunnelName(), ValidWireGuard(), WriteTunnelFile()

### Community 56 - "backupUser"
Cohesion: 0.07
Nodes (24): shellExecuteInfo, backupUser, editMode(), screenRows(), editMode(), screenRows(), privateConsole(), TestIntegrationClear_FR038() (+16 more)

### Community 57 - "os/exec.Cmd"
Cohesion: 0.40
Nodes (4): configureDetached(), configureDetached(), hideWindow(), hideWindow()

### Community 58 - "runConfigProfiles"
Cohesion: 0.11
Nodes (29): bootService, autostart(), profileUsesDefaultDir(), unitText(), autostart(), profileUsesDefaultDir(), resolveProfile(), runConfigProfiles() (+21 more)

### Community 59 - "waitTunnel"
Cohesion: 0.29
Nodes (7): TestServiceOwnership_FR020(), TestIntegrationLocalPeers_FR020(), TestTunnelWait_FR018(), waitTunnel(), ownsService(), stopOwnedService(), stopTunnel()

### Community 60 - "trayMenu"
Cohesion: 0.83
Nodes (4): trayCall(), trayCommand(), trayMenu(), trayText()

### Community 64 - "writeFileAtomic"
Cohesion: 0.40
Nodes (5): TestAtomic_FailedRenameCleansTemp(), TestWriteJSONAtomic_MarshalError(), wrapWriteError(), writeFileAtomic(), writeJSONAtomic()

### Community 66 - "Baris event run (time= level= event=)"
Cohesion: 0.67
Nodes (3): Baris event run (time= level= event=), Event log run (§15), NFR-007 Observabilitas (log event UTC RFC 3339)

## Knowledge Gaps
- **44 isolated node(s):** `wgshift`, `Perintah build, vet, gofmt, test, integration, cross-compile`, `Jangan (Prohibitions)`, `Struktur Proyek (cmd, internal/cli, config, pool, state, runner, daemon)`, `Pinned Stack (Go 1.27.5, netip, JSON, os/exec, flock, x/sys)` (+39 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 220 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **20 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `FR-018 Impor dan siklus hidup WireGuard per profil` connect `FR-018 Impor dan siklus hidup WireGuard per profil` to `Agent Guide & Conventions`, `FR-008 Rotasi manual lewat perintah rotate`, `FR-006 Penegakan hak administrator/root`, `newFixture`, `cli/config_test.go`, `.Validate`, `FR-001 Profil konfigurasi persisten`, `net/netip.Addr`?**
  _High betweenness centrality (0.108) - this node is a cross-community bridge._
- **What connects `wgshift`, `Perintah build, vet, gofmt, test, integration, cross-compile`, `Jangan (Prohibitions)` to the rest of the system?**
  _44 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `Agent Guide & Conventions` be split into smaller, more focused modules?**
  _Cohesion score 0.13043478260869565 - nodes in this community are weakly interconnected._
- **Why does `TestImport_FR018()` connect `cli/config_test.go` to `invokeWithOpts`, `testing.T`, `commandContext`, `FR-018 Impor dan siklus hidup WireGuard per profil`, `daemon_test.go`?**
  _High betweenness centrality (0.031) - this node is a cross-community bridge._
- **Should `invokeWithOpts` be split into smaller, more focused modules?**
  _Cohesion score 0.050080962294702755 - nodes in this community are weakly interconnected._
- **Why does `wg-out-change DESIGN v0.1` connect `Agent Guide & Conventions` to `E-03 PoolState`, `FR-008 Rotasi manual lewat perintah rotate`, `FR-010 Reset pool terpakai`, `FR-018 Impor dan siklus hidup WireGuard per profil`, `FR-001 Profil konfigurasi persisten`?**
  _High betweenness centrality (0.031) - this node is a cross-community bridge._
- **Should `commandContext` be split into smaller, more focused modules?**
  _Cohesion score 0.1138763197586727 - nodes in this community are weakly interconnected._