# wgshift — Build Plan

Linked: [PRD.md](PRD.md) · [DESIGN.md](DESIGN.md) · [AGENTS.md](../../AGENTS.md)

## Konvensi

- ID task `T-<fase><nn>` (contoh T-001, T-101). Satu task = satu PR.
- Setiap task mencantumkan FR, acceptance, dan **verify** berupa perintah atau cek manual.
- Status: todo · doing · review · done · blocked.
- Jangan mulai task yang dependensinya belum selesai.
- Agen mengikuti `karpathy-guidelines` (berpikir sebelum koding, simplicity first, perubahan surgical, eksekusi berbasis tujuan): tulis asumsi dulu, ubah hanya yang dibutuhkan task, selesai hanya setelah langkah **verify** lulus.
- Graphify dipakai (PRD §13.1): jika `graphify-out/graph.json` ada, jawab pertanyaan "di mana / apa / kenapa" dari graf lebih dulu; setelah mengubah PRD/DESIGN/TASKS jalankan `/graphify . --update`.
- Setiap task wajib mempertahankan pemisahan stdout (data) dan stderr (error), serta format `error[kode]: pesan` sesuai PRD §10.

## Fase 0 — Walking Skeleton

Goal: satu jalur nyata berjalan end-to-end di Linux dan Windows — `config` → `run` memasang route + alamat pertama → Ctrl+C membersihkan keduanya — dan spike Windows membuktikan `/62` serta `/64` bekerja dengan WireGuard nyata.

| ID | Task | FRs | Depends on | Acceptance | Verify | Status |
|---|---|---|---|---|---|---|
| T-000 | Agent setup: pastikan Graphify terpasang (`uv tool install graphifyy`, `graphify install --platform opencode`, `/graphify .` setelah dokumen lengkap, `graphify hook install` setelah ada kode) dan skill `karpathy-guidelines` aktif; catat di AGENTS.md | — | — | `graphify-out/graph.json` ada atau perintah setup terdokumentasi; AGENTS.md memuat bagian Agent tooling; skill karpathy aktif | `graphify query "which FR cover config?"` mengembalikan FR-001; `graphify query "FR-002 persistent route config"` mengembalikan FR-002; `/graphify .` selesai tanpa error | done |
| T-001 | Scaffold repo: `go.mod` (`go 1.27.5`), `cmd/wgshift/main.go`, dispatch `version`/`help`, CI GitHub Actions matrix Windows + Linux, cross-compile `windows/amd64`, `linux/amd64`, `linux/arm64` | — | T-000 | `go build` tiga target sukses; `wgshift version` dan `help` keluar 0; CI hijau | `gofmt -l .` kosong; `go vet ./...`; `go test ./...`; tiga perintah `GOOS=... GOARCH=... go build ./cmd/wgshift` | done |
| T-002 | Lapisan render CLI sesuai DESIGN: token ANSI + aturan TTY/`NO_COLOR`, baris event, blok `error[kode]:` berbahasa Inggris dengan `hint:` sejajar dan baris kosong akhir, ringkasan status, tabel ASCII, prompt `reset`; tanpa warna di non-TTY | NFR-008, NFR-007 | T-001 | Semua komponen DESIGN §9 punya golden test; output pipa 0 byte escape ANSI; lebar ≤ 100 kolom untuk contoh; hint sejajar kolom pesan dan blok error diakhiri baris kosong | `go test ./internal/cli/...`; jalankan `wgshift help \| cat` dan cek tidak ada byte `0x1b` | done |
| T-003 | Paket config & state: tipe E-01/E-02 (`prefix` + `loopback_prefix_len`, tanpa `pool_prefix_len`; route tanpa `dev`, memakai `E-01.interface`), validasi prefix/route/interval, fingerprint E-03, tulis JSON atomik, path data OS + `--data-dir`, perintah `config set`, `config show`, `config route add/remove/list` tanpa `--dev`; cek admin | FR-001, FR-002, FR-006 | T-002 | Semua AC FR-001/FR-002 lulus di unit test; `config set` kedua boleh parsial; perubahan `--prefix`/`--loopback-prefix` saat `next_index > 0` ditolak `pool_in_use`; `config route add` menolak sebelum config/interface ada; perubahan `--interface` mengubah dev semua route | `go test ./internal/config/... ./internal/cli/...`; uji manual urutan `config set`, `config route add`, `config route list`, `config show`, `config set --interface` | done |
| T-004 | Paket pool & sesi: aritmetika prefix `net/netip` (prefix blok pool → indeks → subnet `/loopback_len` → alamat dengan host bits penuh deterministik per indeks, mis. `/60`+`/64` berurutan dan `/60`+`/62`), batas `loopback_prefix_len - prefix_len ≤ 32`, lock `gofrs/flock`, model E-03/E-04, helper file kontrol E-05 | FR-003, FR-004 | T-001 | Unit test urutan alamat 16 subnet `/64` dan `/62`, variasi host penuh deterministik, pool habis, `state_mismatch`; lock menolak sesi kedua; tulis-baca state/session round-trip | `go test ./internal/pool/... ./internal/state/...` | done |
| T-005 | Runner interface + fake; adapter Linux (`ip -6 addr/route`), deteksi loopback via `net.Interfaces()`, cek root, validasi nama interface; integration test Ubuntu (alamat `/64` dan `/62` di `lo`, route lewat dummy/loopback) | FR-006, NFR-004, NFR-005 | T-004 | Fake runner menguji argumen tanpa shell; integration test lulus sebagai root di `ubuntu-latest`; payload injeksi ditolak | `go test ./internal/runner/...`; `sudo go test -tags=integration ./internal/runner/...` | review |
| T-006 | Adapter Windows (`netsh interface ipv6 add/delete address` dan `route` dengan `store=active`), cek admin via `x/sys/windows`, deteksi loopback; integration test Windows runner; **spike manual**: alamat `/64` dan `/62` di Loopback Pseudo-Interface dengan WireGuard nyata, `curl -6` memakai alamat aktif (Q-1, Q-2) | FR-006, NFR-004, NFR-005, NFR-006 | T-004 | Integration test lulus di `windows-latest`; hasil spike Q-1/Q-2 dicatat di PRD §20 (lulus atau fallback diputuskan) | `go test -tags=integration ./internal/runner/...` di Windows admin; checklist manual spike: `netsh interface ipv6 show address`, `curl -6` ke layanan echo, ulangi untuk `/62` | review |
| T-007 | Sesi `run` end-to-end: lock, pra-cek, write-ahead session, tambah route, alokasi/pakai ulang `active_address` + pasang alamat, rollback saat gagal, tetap hidup, tangani Ctrl+C/SIGTERM, cleanup alamat + route milik sesi, pertahankan `next_index` dan `active_address` untuk start berikutnya | FR-003, FR-004, FR-005 | T-005, T-006 | Semua AC FR-003/FR-004/FR-005 lulus; stop→start memakai alamat yang sama tanpa menaikkan `next_index`; skenario route kedua gagal tidak meninggalkan perubahan; SIGTERM selesai ≤ 5 detik; route asing tidak disentuh | `go test ./internal/daemon/...`; integration `run` di Linux dan Windows: start → cek `ip`/`netsh` → SIGTERM → cek bersih; catat hasil di PR | review |

## Fase 1 — MVP

Goal: rotasi otomatis (interval dan ambang token OpenCode) dan manual, `status`, `reset`, pemulihan sesi basi, lalu pilot 7 hari di Windows dan Linux.

| ID | Task | FRs | Depends on | Acceptance | Verify | Status |
|---|---|---|---|---|---|---|
| T-101 | Timer rotasi otomatis: interval 0 = nonaktif; rotasi sukses (otomatis/manual) menjadwalkan ulang timer; kegagalan pool tidak menghentikan sesi; clock/timer dapat diinjeksi | FR-007 | T-007 | AC1–AC4 FR-007 lulus dengan fake clock; tidak ada `time.Sleep` panjang di test | `go test ./internal/daemon/... -run TestRun_AutoRotate -v` | done |
| T-102 | Kanal kontrol `rotate`: tulis `control/request.json` atomik, `run` poll 250 ms, tulis response dengan `id` cocok, batas 4 KiB, tolak request kedua, timeout 10 detik, perintah `rotate` menampilkan hasil dan kode error | FR-008 | T-101 | AC1–AC4 FR-008 lulus; tidak ada request/response tertinggal setelah selesai; output pipa hanya hasil/error | `go test ./internal/state/... ./internal/daemon/... ./internal/cli/...`; manual: terminal 1 `run`, terminal 2 `rotate` 2 kali | review |
| T-103 | Perintah `status`: baca-only, tampilkan config, sesi (`running`/`stopped`/`recovery_needed`), alamat aktif, `next_index/pool_size`, interval, route; tetap 0 saat config belum ada dengan `config_missing` | FR-009 | T-007 | AC1–AC4 FR-009 lulus; status tidak menulis file apa pun | `go test ./internal/cli/... -run TestStatus`; bandingkan mtime file sebelum/sesudah `status` | done |
| T-104 | Perintah `reset`: tolak saat lock dipegang (`run_active`); prompt TTY (`y`/`yes`) atau `--yes`; non-TTY tanpa `--yes` → `confirmation_required` exit 2; bersihkan sisa sesi basi lalu `next_index = 0` dan `active_address = null`; bila cleanup gagal, pool tidak diubah | FR-010 | T-103 | AC1–AC4 FR-010 lulus; jawaban `n`/Enter tidak mengubah file; reset setelah 3 rotasi membuat `run` berikutnya memakai indeks 0 | `go test ./internal/cli/... ./internal/daemon/... -run TestReset`; uji manual TTY dan `reset --yes` | review |
| T-105 | Rekonsiliasi sesi basi di awal `run` dan `reset`: deteksi lock bebas + `RunSession` sisa, hapus alamat dan route tercatat, lanjutkan dengan memakai ulang `active_address`; uji kill paksa saat aktif dan saat rotasi | FR-011 | T-104 | AC1–AC4 FR-011 lulus; start ulang memakai alamat sama dan indeks yang belum tercatat dialokasikan saat rotate; 0 alamat/route milik aplikasi tersisa setelah 20 siklus crash; crash-injection 100 iterasi tidak merusak JSON | `go test ./internal/daemon/... -run TestRecovery -v`; integration kill test di Linux dan Windows | review |
| T-107 | Block hosts IPv4: `blocked_hosts` di config, `owned_hosts` di `RunSession`, `config block add/remove/list`, tulis/hapus baris `0.0.0.0 <host> # wgshift-block` di file hosts OS saat `run` dan cleanup | FR-012 | T-007, T-105 | AC1–AC5 FR-012 lulus; host divalidasi lowercase DNS tanpa IP; error `invalid_host` exit 2, `host_exists`/`host_not_found`/`host_limit`; gagal tulis hosts → rollback + `host_block_failed`; stop/rekonsiliasi/reset menghapus hanya baris bertanda milik sesi, baris pengguna/mode/symlink dipertahankan | `go test ./internal/config/... ./internal/state/... ./internal/runner/... ./internal/daemon/... ./internal/cli/...`; `go test ./...`; manual: `config block add --host fb.com`, `run`, cek hosts lalu stop dan cek baris hilang | done |
| T-108 | Alamat aktif FR-003 memakai host bits penuh deterministik per indeks subnet (SHA-256 dari `wgshift-address-v1|<prefix>|<loopback_prefix_len>|<index>`) sehingga tiap rotasi tidak flat `subnet::1`; `PoolState` lama berisi `subnet::1` tetap diterima saat `run` memakai ulang alamat | FR-003 | T-004, T-007 | AC1–AC5 FR-003 lulus; alamat `/64` dan `/62` deterministik dan berbeda tiap indeks; alamat lama `subnet::1` dipakai ulang tanpa `state_mismatch`; rotasi berikutnya memakai format baru | `go test ./internal/pool/... ./internal/daemon/... ./internal/cli/...`; `go test ./...` | done |
| T-109 | Rotasi otomatis berbasis token OpenCode harian: `opencode stats --days 1 --json` via `exec.CommandContext` (timeout 5 detik, tanpa shell), jumlah exact semua counter `tokens` (`input`, `output`, `reasoning`, `cache.read`, `cache.write`) sebagai `uint64`, config `auto_rotate_tokens` + `token_threshold_millions`, flag `--auto-rotate-tokens`/`--token-threshold <N>m`, rotasi `reason=token` tiap kelipatan ambang, baseline saat start/perubahan hari, WARN `token_stats_failed`, berhenti mencoba saat pool habis | FR-013 | T-101, T-103 | AC1–AC5 FR-013 lulus dengan fake clock dan stub provider; `12.2m` dan `1000m` dihitung exact; rotasi interval/manual tetap jalan; output `config show`/`status` memuat baris token | `go test ./internal/daemon/... -run 'TestParseOpenCodeTokenUsage_FR013|TestRun_TokenRotate' -v`; `go test ./...` | done |
| T-106 | Pilot & dokumentasi: README (urutan pemakaian Windows/Linux, prefix utama `/60` + loopback `/64`, contoh interface, migrasi skema lama, verifikasi egress `ping -6 -S`, Q-3/Q-5), jalankan pilot 7 hari, ukur M-1 sampai M-3, catat hasil dan perbaiki temuan | NFR-006, M-1, M-2, M-3 | T-101, T-102, T-103, T-104, T-105, T-109 | Pilot 7 hari selesai di Windows dan Linux; exit IP sama dengan alamat aktif via `ping -6 -S`; M-1 ≤ 3 detik p95; M-2 ≥ 99%; M-3 = 0 dari 20 siklus; CI dan `govulncheck` hijau | Checklist pilot dan log hasil; `go test ./...`; `go test -tags=integration ./...`; `govulncheck ./...` | review |

## Fase 2

Belum direncanakan untuk rilis ini. Kandidat dari non-tujuan: service systemd/Windows Service (NG-5, Q-4), binding per aplikasi bila Q-2 gagal (NG-2), multi-profil (NG-4), rotasi berbasis kesehatan koneksi (NG-3).

## Daftar Periksa Lintas Task

- [ ] Semua state CLI untuk permukaan yang tersentuh (kosong, progres, error, tanpa izin, domain) diimplementasikan dan diuji.
- [ ] Format `error[kode]: pesan` dan exit code 0/1/2 sesuai PRD §10; tidak ada output ANSI di non-TTY/`NO_COLOR`.
- [ ] Cek Karpathy: asumsi ditulis, tidak ada kode spekulatif, diff hanya untuk task ini, langkah verify lulus.
- [ ] Input divalidasi di batas (config, route, request kontrol, nama interface); perintah OS tanpa shell.
- [ ] Error path diuji: rollback, cleanup gagal, pool habis, sesi basi.
- [ ] Test ditambah/diperbarui; CI hijau di Windows dan Linux.
- [ ] Tidak ada dependensi baru tanpa alasan di PR; tidak ada hex warna langsung di luar token.
- [ ] PRD/DESIGN diperbarui bila perilaku berubah (baris change log).

## Daftar Periksa Rilis

- [ ] Semua FR Must fase berjalan selesai dan terverifikasi.
- [ ] NFR-001 sampai NFR-010 diuji dan hasilnya dicatat (termasuk benchmark 50 rotasi dan crash-injection 100 iterasi).
- [ ] Integration test lulus di `windows-latest` dan `ubuntu-latest` dengan hak admin/root.
- [ ] Pilot nyata dengan WireGuard di Windows dan Linux lulus; Q-1 dan Q-2 terjawab dan tercatat.
- [ ] README berisi urutan pemakaian, contoh Windows/Linux, kode error, dan prosedur rollback.
- [ ] Tidak ada PII/secret di repo; `govulncheck ./...` bersih; direktori data admin-only terverifikasi.
