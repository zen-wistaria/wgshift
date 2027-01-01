# Graph Report - wgshift  (2027-01-02)

## Corpus Check
- 211 files · ~147,831 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 5 file(s) not represented in the graph (top: (none) 3, .syso 1, .iss 1)

## Summary
- 1680 nodes · 8898 edges · 67 communities (49 shown, 18 thin omitted)
- Extraction: 84% EXTRACTED · 16% INFERRED · 0% AMBIGUOUS · INFERRED: 1407 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `25bfca43`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- Agent Guide & Conventions
- FR-008 Rotasi manual lewat perintah rotate
- invokeWithOpts
- ControlRequestPath
- commandContext
- Set
- CLI Errors & Exit Codes
- Help & Read-Only Access
- Compatibility & CI Matrix
- Operator Role & Packaging
- FR-018 Impor dan siklus hidup WireGuard per profil
- daemon_test.go
- newFixture
- trayMenu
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
- firewallObject
- Daemon
- statusCommand
- wgshift
- ControlMessage
- FR-001 Profil konfigurasi persisten
- net/netip.Addr
- E-03 PoolState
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
- device
- state.Lock
- TestFakeRunner_ConcurrentCalls_T005
- domainRoutes
- .apply
- smoke.ps1
- Error
- rules
- maintenance.sh
- backupUser
- os/exec.Cmd
- runConfigProfiles
- waitTunnel
- config.Config
- Error
- sync.Mutex
- writeFileAtomic
- Baris event run (time= level= event=)
- DefaultDataDir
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
- `applyDNS()` --implements--> `FR-012 Block hosts IPv4 selama sesi aktif`  [EXTRACTED]
  internal/runner/dns_linux.go → docs/product/PRD.md
- `readWireGuard()` --implements--> `FR-018 Impor dan siklus hidup WireGuard per profil`  [EXTRACTED]
  internal/config/wireguard.go → docs/product/PRD.md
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

## Communities (67 total, 18 thin omitted)

### Community 0 - "Agent Guide & Conventions"
Cohesion: 0.13
Nodes (23): AGENTS.md — wg-out-change, Agent Tooling, Aturan Output CLI (gaya terminal, warna token, status berlabel), Perintah build, vet, gofmt, test, integration, cross-compile, Graphify (graf pengetahuan repo), karpathy-guidelines (think before coding, simplicity, surgical, goal-driven), Jangan (Prohibitions), Struktur Proyek (cmd, internal/cli, config, pool, state, runner, daemon) (+15 more)

### Community 1 - "FR-008 Rotasi manual lewat perintah rotate"
Cohesion: 0.22
Nodes (9): Path data (Linux /var/lib, Windows ProgramData, flag --data-dir), API-07 rotate, Direktori data (/var/lib, %ProgramData%, --data-dir), E-05 ControlMessage, FR-008 Rotasi manual lewat perintah rotate, M-1 Waktu rotasi manual <= 3 detik p95, NFR-001 Performa (rotate <= 3 dtk p95), NFR-009 Privasi jaringan dan kunci WireGuard lokal (+1 more)

### Community 2 - "invokeWithOpts"
Cohesion: 0.08
Nodes (84): TestBackupDirectory_FR024(), TestReset_CleansStaleOwnedHosts_FR012(), TestReset_StaleHostCleanupFailure_FR012(), assertTreeUnchanged(), baseConfig(), invokeWithOpts(), newTestSession(), poolFor() (+76 more)

### Community 3 - "ControlRequestPath"
Cohesion: 0.23
Nodes (24): acquireLock(), assertControlClean(), serveRotate(), setupLockedDir(), TestRotate_ErrorResponses(), TestRotate_SuccessPipeAndTTY(), TestRotate_TimeoutCleansControl(), TestStop_ControlFailureAndTimeout() (+16 more)

### Community 4 - "commandContext"
Cohesion: 0.14
Nodes (45): commandContext, trayCommand(), checkProfileService(), configErrorHint(), errorCode(), writeCLIError(), doctor(), extended() (+37 more)

### Community 5 - "Set"
Cohesion: 0.16
Nodes (9): SetInput, missingSetFlags(), rejectIfPoolInUse(), Set(), validBlock(), validInterfaceName(), validTimestamp(), readWireGuard() (+1 more)

### Community 10 - "FR-018 Impor dan siklus hidup WireGuard per profil"
Cohesion: 0.14
Nodes (21): Konvensi Implementasi (error berkode, exec tanpa shell, tulis atomik, owned_routes), API-06 run, E-04 RunSession, FR-004 Sesi start dan penerapan route dan alamat, FR-005 Penghentian bersih dan pelepasan sumber daya, FR-007 Rotasi otomatis berbasis interval, FR-011 Rekonsiliasi sesi basi, FR-018 Impor dan siklus hidup WireGuard per profil (+13 more)

### Community 11 - "daemon_test.go"
Cohesion: 0.11
Nodes (8): trayClass, trayMessage, trayPoint, ProfileSelection, openCodeStats, openCodeTokens, tokenResult, span

### Community 12 - "newFixture"
Cohesion: 0.07
Nodes (91): Options, FR-012 Block hosts IPv4 selama sesi aktif, TestErrorCode(), TestRoute_Validation(), New(), Run(), countOp(), newFixture() (+83 more)

### Community 13 - "trayMenu"
Cohesion: 0.83
Nodes (4): trayCall(), trayCommand(), trayMenu(), trayText()

### Community 14 - "fixture"
Cohesion: 0.10
Nodes (8): Field, fixture, Level, recordedEvent, serveHarness, routeFromOwned(), formatEventValue(), writeEvent()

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
Cohesion: 0.19
Nodes (33): editConfig(), formatInterval(), formatTokenThreshold(), parseFlags(), parseIntervalSeconds(), parseTokenThresholdMillions(), permissionDenied(), renderCommandError() (+25 more)

### Community 21 - "config/config_test.go"
Cohesion: 0.22
Nodes (27): AddBlockedHost(), fixedTime(), intPtr(), laterTime(), stringPtr(), TestAtomic_NoTempFilesLeft(), TestConfigSet_AddressChangeAllowedWhenPoolUnused(), TestConfigSet_FirstSetRejectsPoolInUse() (+19 more)

### Community 22 - "state.RunSession"
Cohesion: 0.09
Nodes (8): errf(), validRotationReason(), validSessionState(), isSHA256Hex(), validActiveAddress(), validUnicastIPv6(), Rotation, SessionState

### Community 23 - "Route"
Cohesion: 0.07
Nodes (42): legacySubnetAddress(), TestIntegrationResolvedLoopback_FR012(), resolvedProxyRoute(), Guard(), ReattachGuard(), deletion(), ipNetwork(), routeExists() (+34 more)

### Community 24 - "unblockHost"
Cohesion: 0.18
Nodes (9): hostBlockLine(), resolveHostsTarget(), TestHostsBlock_FollowsSymlink_FR012(), TestHostsBlock_InvalidHostAndContext_FR012(), TestLegacyHostsCleanup_FR012(), unblockHost(), validHost(), writeHostsFile() (+1 more)

### Community 26 - "Daemon"
Cohesion: 0.08
Nodes (18): Daemon, EmitFunc, recoveryBudget, persistedError(), resetUsage(), dailySlot(), NextDaily(), TestMonitor_FR022() (+10 more)

### Community 27 - "statusCommand"
Cohesion: 0.33
Nodes (6): TestInterfaceStatus_FR020(), configRouteRows(), derefAddress(), interfaceStatus(), ownedRouteRows(), statusCommand()

### Community 29 - "ControlMessage"
Cohesion: 0.15
Nodes (30): controlResult, rotateErrorResponse(), rotateOKResponse(), writeControlResponseRetry(), MatchControlID(), NewControlID(), NewControlRequest(), newControlRequest() (+22 more)

### Community 30 - "FR-001 Profil konfigurasi persisten"
Cohesion: 0.18
Nodes (13): API-01 config set, API-02 config show, API-03 config route add, API-04 config route remove, API-05 config route list, E-02 RouteConfig, FR-001 Profil konfigurasi persisten, FR-002 Pengelolaan route persisten (+5 more)

### Community 31 - "net/netip.Addr"
Cohesion: 0.07
Nodes (26): domainRoutes, lease, refreshResult, Server, tunnelSource, formatRotateTimeout(), selectedPath(), byteRate() (+18 more)

### Community 32 - "E-03 PoolState"
Cohesion: 0.25
Nodes (8): API-08 status, Penulisan atomik temp + fsync + rename, config_fingerprint (SHA-256 ruang alamat), E-03 PoolState, FR-009 Status sesi dan pool, NFR-002 Keandalan (tulis atomik, crash-injection 100 iterasi), R-6 Perubahan prefix saat pool terisi, S-04 Status

### Community 33 - "time.Time"
Cohesion: 0.15
Nodes (21): transfer, HostMap, fakeClock, fakeTimer, API-18 config map add/remove/list, FR-019 Pemetaan DNS per profil, fixedNow(), CloneProfile() (+13 more)

### Community 34 - "FR-010 Reset pool terpakai"
Cohesion: 0.27
Nodes (10): Prompt konfirmasi reset [y/N], API-09 reset, FR-010 Reset pool terpakai, S-05 Reset, T-101 Timer rotasi otomatis, T-102 Kanal kontrol rotate, T-103 Perintah status, T-104 Perintah reset (+2 more)

### Community 35 - "testing.T"
Cohesion: 0.06
Nodes (60): main(), Run(), TestAbout_ShowsVersionAuthorLicense(), TestDispatchVersionAndHelp(), TestHelp_ConfigSetOptionsDetailed(), TestHelp_RouteBlockOptionsDetailed(), TestPublicCommandsSkipPrivateProfile_FR014(), TestSubcommandHelp() (+52 more)

### Community 36 - "startTunnel"
Cohesion: 0.12
Nodes (14): interfaceLUID(), TestImportedSource_FR027(), importedGlobal(), device(), hasLinkRoute(), removeRules(), routeDefault(), startTunnel() (+6 more)

### Community 37 - "installKind"
Cohesion: 0.19
Nodes (7): installKind, detectInstall(), linuxInstall(), TestLinuxInstall_FR024(), detectInstall(), TestWindowsInstall_FR024(), windowsInstall()

### Community 39 - "nfpm.yaml"
Cohesion: 0.12
Nodes (16): arch, contents, dst, file_info, src, description, mode, homepage (+8 more)

### Community 40 - "io.Writer"
Cohesion: 0.08
Nodes (42): helpPage, keyReader, runOptions, Style, aboutCommand(), extractDataDir(), extractOption(), extractProfile() (+34 more)

### Community 41 - "TestPrivilege_NonAdminDenied"
Cohesion: 0.67
Nodes (3): checkEuid(), CheckPrivilege(), TestPrivilege_NonAdminDenied()

### Community 42 - "FR-006 Penegakan hak administrator/root"
Cohesion: 0.20
Nodes (14): E-01 Config, FR-003 Alokasi alamat IPv6 dan penandaan terpakai, FR-006 Penegakan hak administrator/root, NFR-004 Keamanan hak akses (admin-only, 0700/0600), NFR-005 Keamanan input (validasi, tanpa shell), NFR-010 Skalabilitas (64 route, hingga 2^32 subnet), Q-1 Apakah Windows menerima /62 dan /64 di loopback, R-1 Windows menolak alamat global IPv6 /62 di Loopback Pseudo-Interface (+6 more)

### Community 43 - "render.go"
Cohesion: 0.11
Nodes (30): EventField, Level, SummaryRow, TableColumn, Token, TestPeerStatus_FR020(), formatEventValue(), ParseResetAnswer() (+22 more)

### Community 44 - "device"
Cohesion: 0.20
Nodes (9): TestEmbeddedDriver_FR020(), TestMain(), TunnelPeers(), checkDriver(), preflightTunnel(), RunTunnelService(), TunnelPeers(), tunnelReady() (+1 more)

### Community 46 - "TestFakeRunner_ConcurrentCalls_T005"
Cohesion: 0.10
Nodes (19): ctxSpyRunner, openCodeTokenUsage(), parseOpenCodeTokenUsage(), TestParseOpenCodeTokenUsage_FR013(), applyDNS(), dnsRuleNames(), nrpt(), TestFakeRunner_ConcurrentCalls_T005() (+11 more)

### Community 47 - "domainRoutes"
Cohesion: 0.10
Nodes (4): liveRunner, domainResolver, routeRunner, answerText()

### Community 48 - ".apply"
Cohesion: 0.31
Nodes (6): releaseAsset, releaseInfo, updater, download(), sameDirectory(), verifiedCopy()

### Community 51 - "rules"
Cohesion: 0.15
Nodes (8): answerCache, cached, rules, TestDoHCache_FR023(), matches(), TestWildcard_FR023(), routeAnswer(), TestRouteAnswers_FR025()

### Community 56 - "backupUser"
Cohesion: 0.06
Nodes (27): shellExecuteInfo, backupUser, snapshot, editMode(), screenRows(), editMode(), screenRows(), privateConsole() (+19 more)

### Community 57 - "os/exec.Cmd"
Cohesion: 0.40
Nodes (4): configureDetached(), configureDetached(), hideWindow(), hideWindow()

### Community 58 - "runConfigProfiles"
Cohesion: 0.14
Nodes (27): autostart(), resolveProfile(), runConfigProfiles(), runConfigUse(), completeLine(), TestClearScreen_FR038(), TestCompletion_FR037(), runRestore() (+19 more)

### Community 59 - "waitTunnel"
Cohesion: 0.11
Nodes (14): ValidWireGuard(), WriteTunnelFile(), TestNativeConfig_FR020(), TestServiceOwnership_FR020(), parseTunnel(), TestIntegrationLocalPeers_FR020(), TestIntegrationTunnel_FR018(), TestTunnelWait_FR018() (+6 more)

### Community 61 - "config.Config"
Cohesion: 0.21
Nodes (7): AddRoute(), AddRoutes(), TestTunnelDNS_FR012(), validRouteDestination(), validRouteGateway(), NeedsDNS(), TestNativeProfileDNS_FR020()

### Community 64 - "writeFileAtomic"
Cohesion: 0.40
Nodes (5): TestAtomic_FailedRenameCleansTemp(), TestWriteJSONAtomic_MarshalError(), wrapWriteError(), writeFileAtomic(), writeJSONAtomic()

### Community 66 - "Baris event run (time= level= event=)"
Cohesion: 0.67
Nodes (3): Baris event run (time= level= event=), Event log run (§15), NFR-007 Observabilitas (log event UTC RFC 3339)

### Community 67 - "DefaultDataDir"
Cohesion: 0.20
Nodes (7): bootService, autostart(), profileUsesDefaultDir(), unitText(), profileUsesDefaultDir(), DefaultDataDir(), defaultDataDirFor()

## Knowledge Gaps
- **44 isolated node(s):** `wgshift`, `Perintah build, vet, gofmt, test, integration, cross-compile`, `Jangan (Prohibitions)`, `Struktur Proyek (cmd, internal/cli, config, pool, state, runner, daemon)`, `Pinned Stack (Go 1.27.5, netip, JSON, os/exec, flock, x/sys)` (+39 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 221 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **18 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `FR-018 Impor dan siklus hidup WireGuard per profil` connect `FR-018 Impor dan siklus hidup WireGuard per profil` to `Agent Guide & Conventions`, `FR-008 Rotasi manual lewat perintah rotate`, `Set`, `FR-006 Penegakan hak administrator/root`, `newFixture`, `cli/config_test.go`, `waitTunnel`, `FR-001 Profil konfigurasi persisten`?**
  _High betweenness centrality (0.100) - this node is a cross-community bridge._
- **What connects `wgshift`, `Perintah build, vet, gofmt, test, integration, cross-compile`, `Jangan (Prohibitions)` to the rest of the system?**
  _44 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `Agent Guide & Conventions` be split into smaller, more focused modules?**
  _Cohesion score 0.13043478260869565 - nodes in this community are weakly interconnected._
- **Why does `wg-out-change DESIGN v0.1` connect `Agent Guide & Conventions` to `E-03 PoolState`, `FR-008 Rotasi manual lewat perintah rotate`, `FR-010 Reset pool terpakai`, `FR-018 Impor dan siklus hidup WireGuard per profil`, `FR-001 Profil konfigurasi persisten`?**
  _High betweenness centrality (0.039) - this node is a cross-community bridge._
- **Should `invokeWithOpts` be split into smaller, more focused modules?**
  _Cohesion score 0.08403361344537816 - nodes in this community are weakly interconnected._
- **Why does `Daemon` connect `Daemon` to `time.Time`, `commandContext`, `daemon_test.go`, `newFixture`, `TestFakeRunner_ConcurrentCalls_T005`, `domainRoutes`, `fixture`, `sync.Mutex`, `Route`, `ControlMessage`, `net/netip.Addr`?**
  _High betweenness centrality (0.031) - this node is a cross-community bridge._
- **Should `commandContext` be split into smaller, more focused modules?**
  _Cohesion score 0.14352941176470588 - nodes in this community are weakly interconnected._