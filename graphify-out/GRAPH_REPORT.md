# Graph Report - wg-out-change  (2026-12-29)

## Corpus Check
- Corpus is ~13,831 words - fits in a single context window. You may not need a graph.

## Summary
- 106 nodes · 179 edges · 10 communities (6 shown, 4 thin omitted)
- Extraction: 87% EXTRACTED · 13% INFERRED · 0% AMBIGUOUS · INFERRED: 23 edges (avg confidence: 0.88)
- Token cost: 0 input · 0 output

## Community Hubs (Navigation)
- Agent Guide & Conventions
- State, Data & Control Channel
- Run Session & Rotation
- Config Profile & Routes
- Status, Recovery & Testing
- Atomic State & Recovery
- CLI Errors & Exit Codes
- Help & Read-Only Access
- Compatibility & CI Matrix
- Operator Role & Packaging

## God Nodes (most connected - your core abstractions)
1. `FR-006 Penegakan hak administrator/root` - 15 edges
2. `AGENTS.md — wg-out-change` - 14 edges
3. `E-03 PoolState` - 13 edges
4. `wg-out-change DESIGN v0.1` - 11 edges
5. `FR-004 Sesi run: penerapan route dan alamat` - 11 edges
6. `E-04 RunSession` - 11 edges
7. `FR-008 Rotasi manual lewat perintah rotate` - 9 edges
8. `S-02 Sesi run` - 9 edges
9. `wg-out-change Build Plan (TASKS)` - 9 edges
10. `FR-011 Rekonsiliasi sesi basi` - 8 edges

## Surprising Connections (you probably didn't know these)
- `Path data (Linux /var/lib, Windows ProgramData, flag --data-dir)` --semantically_similar_to--> `Direktori data (/var/lib, %ProgramData%, --data-dir)`  [INFERRED] [semantically similar]
  AGENTS.md → docs/product/PRD.md
- `Konvensi Implementasi (error berkode, exec tanpa shell, tulis atomik, owned_routes)` --references--> `owned_routes (route milik sesi)`  [EXTRACTED]
  AGENTS.md → docs/product/PRD.md
- `Konvensi Implementasi (error berkode, exec tanpa shell, tulis atomik, owned_routes)` --conceptually_related_to--> `Write-ahead RunSession (catat niat sebelum perintah OS)`  [INFERRED]
  AGENTS.md → docs/product/PRD.md
- `Aturan Output CLI (gaya terminal, warna token, status berlabel)` --conceptually_related_to--> `Aturan mode warna (TTY, NO_COLOR, TERM bukan dumb)`  [INFERRED]
  AGENTS.md → docs/product/DESIGN.md
- `Aturan Output CLI (gaya terminal, warna token, status berlabel)` --conceptually_related_to--> `Prompt konfirmasi reset [y/N]`  [INFERRED]
  AGENTS.md → docs/product/DESIGN.md

## Hyperedges (group relationships)
- **Alur setup config, run, dan rotasi sesi** — docs_product_prd_fr_001, docs_product_prd_fr_002, docs_product_prd_fr_004, docs_product_prd_fr_007, docs_product_prd_fr_008 [EXTRACTED 1.00]
- **Alur reset pool dan rekonsiliasi sesi basi** — docs_product_prd_fr_003, docs_product_prd_fr_010, docs_product_prd_fr_011, docs_product_prd_e_03, docs_product_prd_e_04 [EXTRACTED 1.00]
- **Sistem gaya output terminal, blok error, dan QA visual** — docs_product_design_style_terminal, docs_product_design_color_rules, docs_product_design_error_block, agents_cli_output_rules, docs_product_design_cli_visual_qa [INFERRED 0.85]

## Communities (10 total, 4 thin omitted)

### Community 0 - "Agent Guide & Conventions"
Cohesion: 0.11
Nodes (26): AGENTS.md — wg-out-change, Agent Tooling, Aturan Output CLI (gaya terminal, warna token, status berlabel), Perintah build, vet, gofmt, test, integration, cross-compile, Graphify (graf pengetahuan repo), karpathy-guidelines (think before coding, simplicity, surgical, goal-driven), Jangan (Prohibitions), Struktur Proyek (cmd, internal/cli, config, pool, state, runner, daemon) (+18 more)

### Community 1 - "State, Data & Control Channel"
Cohesion: 0.12
Nodes (23): Path data (Linux /var/lib, Windows ProgramData, flag --data-dir), API-07 rotate, API-09 reset, config_fingerprint (SHA-256 ruang alamat), Direktori data (/var/lib, %ProgramData%, --data-dir), E-03 PoolState, E-04 RunSession, E-05 ControlMessage (+15 more)

### Community 2 - "Run Session & Rotation"
Cohesion: 0.14
Nodes (21): Baris event run (time= level= event=), API-06 run, E-01 Config, Event log run (§15), FR-003 Alokasi alamat IPv6 dan penandaan terpakai, FR-004 Sesi run: penerapan route dan alamat, FR-007 Rotasi otomatis berbasis interval, M-2 Rotasi terjadwal >= 99% selama pilot (+13 more)

### Community 3 - "Config Profile & Routes"
Cohesion: 0.22
Nodes (11): API-01 config set, API-02 config show, API-03 config route add, API-04 config route remove, API-05 config route list, E-02 RouteConfig, FR-001 Profil konfigurasi persisten, FR-002 Pengelolaan route persisten (+3 more)

### Community 4 - "Status, Recovery & Testing"
Cohesion: 0.25
Nodes (11): API-08 status, FR-009 Status sesi dan pool, FR-011 Rekonsiliasi sesi basi, NFR-003 Pemulihan sesi basi, S-04 Status, T-101 Timer rotasi otomatis, T-102 Kanal kontrol rotate, T-103 Perintah status (+3 more)

### Community 5 - "Atomic State & Recovery"
Cohesion: 0.33
Nodes (6): Konvensi Implementasi (error berkode, exec tanpa shell, tulis atomik, owned_routes), Penulisan atomik temp + fsync + rename, NFR-002 Keandalan (tulis atomik, crash-injection 100 iterasi), R-5 Proses mati mendadak meninggalkan state tidak sinkron, Rekonsiliasi sesi basi, Write-ahead RunSession (catat niat sebelum perintah OS)

## Knowledge Gaps
- **44 isolated node(s):** `Pinned Stack (Go 1.27.5, netip, JSON, os/exec, flock, x/sys)`, `Struktur Proyek (cmd, internal/cli, config, pool, state, runner, daemon)`, `Jangan (Prohibitions)`, `Perintah build, vet, gofmt, test, integration, cross-compile`, `Blok error error[kode]: pesan + saran + exit code` (+39 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 44 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **4 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `wg-out-change DESIGN v0.1` connect `Agent Guide & Conventions` to `State, Data & Control Channel`, `Run Session & Rotation`, `Config Profile & Routes`, `Status, Recovery & Testing`?**
  _High betweenness centrality (0.255) - this node is a cross-community bridge._
- **Are the 3 inferred relationships involving `FR-006 Penegakan hak administrator/root` (e.g. with `NFR-004 Keamanan hak akses (admin-only, 0700/0600)` and `NFR-005 Keamanan input (validasi, tanpa shell)`) actually correct?**
  _`FR-006 Penegakan hak administrator/root` has 3 INFERRED edges - model-reasoned connections that need verification._
- **What connects `Pinned Stack (Go 1.27.5, netip, JSON, os/exec, flock, x/sys)`, `Struktur Proyek (cmd, internal/cli, config, pool, state, runner, daemon)`, `Jangan (Prohibitions)` to the rest of the system?**
  _44 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `Agent Guide & Conventions` be split into smaller, more focused modules?**
  _Cohesion score 0.11384615384615385 - nodes in this community are weakly interconnected._
- **Why does `AGENTS.md — wg-out-change` connect `Agent Guide & Conventions` to `State, Data & Control Channel`, `Atomic State & Recovery`?**
  _High betweenness centrality (0.162) - this node is a cross-community bridge._
- **Should `State, Data & Control Channel` be split into smaller, more focused modules?**
  _Cohesion score 0.1225296442687747 - nodes in this community are weakly interconnected._
- **Why does `S-02 Sesi run` connect `Run Session & Rotation` to `Agent Guide & Conventions`, `State, Data & Control Channel`, `Status, Recovery & Testing`?**
  _High betweenness centrality (0.161) - this node is a cross-community bridge._