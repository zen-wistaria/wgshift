# AGENTS.md — wgshift

Sumber kebenaran: `docs/product/PRD.md` (apa), `docs/product/DESIGN.md` (tampilan output CLI), `docs/product/TASKS.md` (apa berikutnya). Jika kode dan dokumen berbeda, berhenti dan tanya; jangan diam-diam memilih salah satu.

## Stack (pinned)

| Layer | Pilihan | Versi |
|---|---|---|
| Runtime / bahasa | Go | 1.27.5 |
| Parser CLI | `flag` + dispatcher internal (stdlib) | Go 1.27.5 |
| Aritmetika IPv6 | `net/netip` (stdlib) | Go 1.27.5 |
| Config / state | JSON + `encoding/json`, tulis atomik | Go 1.27.5 |
| Adapter OS | Netlink dan wgctrl di Linux, WireGuardNT tertanam dan `netsh` di Windows | Versi modul di go.mod, WireGuardNT 1.1; `netsh` Windows 10/11 22H2+ |
| Cek admin | `os.Geteuid` + `golang.org/x/sys/windows` | `x/sys` v0.51.0 |
| Lock sesi | `github.com/gofrs/flock` | v0.13.2 |
| Tes | `testing` (stdlib) + fake runner + tag `integration` | Go 1.27.5 |

Jangan menambah dependensi tanpa alasan di deskripsi PR. Utamakan fitur stdlib sebelum library baru. Tanpa CGO; binary harus cross-compile untuk `windows/amd64`, `linux/amd64`, `linux/arm64`.

## Perintah

```bash
go build -o bin/wgshift ./cmd/wgshift        # Linux
./packaging/windows/build.ps1                  # Windows PowerShell, EXE mandiri dalam dist/
gofmt -l .                                               # harus kosong
go vet ./...
go test ./...
go test -tags=integration ./...                          # Linux dengan root di namespace terisolasi
./packaging/windows/build.ps1 -Integration               # Windows, lalu bin/runner-integration.exe sebagai admin
GOOS=linux GOARCH=amd64 go build ./cmd/wgshift
GOOS=linux GOARCH=arm64 go build ./cmd/wgshift
GOOS=windows GOARCH=amd64 go build ./cmd/wgshift
govulncheck ./...
```

Task belum selesai sampai `gofmt`, `go vet`, dan test yang relevan lulus.

## Struktur Proyek

```
cmd/wgshift/   composition root dan dispatch perintah
internal/cli/        definisi perintah, flag, render, exit code
internal/config/     skema config, validasi route, load/save atomik
internal/pool/       aritmetika prefix IPv6 dan alokasi indeks
internal/state/      state, session, lock, request/response, rekonsiliasi
internal/runner/     interface Runner, adapter Netlink (Linux), adapter netsh (Windows), editor file hosts OS
internal/daemon/     loop run, timer, rotasi, rollback, cleanup
docs/product/        PRD, DESIGN, TASKS, tokens-terminal.json
```

## Konvensi

- Penamaan file `snake_case.go`; paket pendek huruf kecil; error domain bertipe dengan kode (`invalid_config`, `pool_exhausted`, `run_active`, `cleanup_failed`, sesuai PRD §10).
- Validasi di batas: prefix/route/interval di `internal/config`, request kontrol di `internal/state`, nama interface dicocokkan dengan `net.Interfaces()` saat `run`.
- Perintah OS hanya lewat `exec.CommandContext` dengan argumen terpisah; tidak ada shell, tidak ada parsing output `ip`/`netsh` yang terlokalisasi; verifikasi keberhasilan dari exit code.
- Tulis file state dengan temp + `fsync` + rename; tulis niat route/alamat ke `RunSession` sebelum perintah OS dijalankan; cleanup hanya menyentuh item di `owned_routes`.
- Semua waktu UTC RFC 3339; state dan config memakai field `version`.
- Path data: Linux `/var/lib/wgshift`; Windows `%ProgramData%\wgshift`; flag global `--data-dir` untuk pengujian. Direktori data admin-only.
- Error CLI: `error[kode]: pesan` di stderr + baris `saran:` opsional; exit code 0 sukses, 1 operasional, 2 penggunaan/validasi. stdout hanya data/event.
- ID requirement (`FR-`, `E-`, `API-`, `NFR-`, `T-`) ditulis di komentar kode dan nama test agar dapat ditelusuri Graphify.
- Urutan commit disarankan: Conventional Commits, satu task per PR.

## Aturan Output CLI

- Gaya `terminal` (DESIGN.md): monospace, ASCII saja, tanpa emoji, tanpa animasi/spinner, tanpa banner.
- Warna hanya token semantik di `internal/cli/style.go`; tidak ada hex langsung di kode tampilan. Warna aktif hanya saat stdout TTY, `NO_COLOR` tidak diset, dan `TERM` bukan `dumb`.
- Status tidak pernah hanya warna; selalu ada label teks (`OK`, `WARN`, `ERR`, `INFO` atau nama status PRD).
- Setiap permukaan CLI (S-01 sampai S-05) menangani state kosong, progres, error, tanpa izin, dan domain yang tercantum di PRD §11.
- Prompt interaktif hanya untuk `reset`; default `N`; mode non-TTY tanpa `--yes` menghasilkan `confirmation_required` exit 2.
- Istilah mengikuti glosarium PRD §22; nama event/status/kode error Inggris.
- Semua kode, komentar kode, nama test, dan pesan test di Go memakai Bahasa Inggris; Bahasa Indonesia hanya untuk dokumen (`docs/`, README).

## Agent Tooling

- **Graphify** (diadopsi 2026-12-29; PRD §13.1): jika `graphify-out/graph.json` ada, jawab pertanyaan "di mana / apa / kenapa" dari graf lebih dulu (`graphify query "..."`, `graphify path "A" "B"`, `graphify explain "X"`, `graphify def NAMA`, `graphify callers NAMA`; ringkasan di `graphify-out/GRAPH_REPORT.md`), lalu buka hanya file yang ditunjuk. Setelah mengubah PRD/DESIGN/TASKS jalankan `/graphify . --update`; commit kode memperbarui graf lewat hook. Jangan indeks secret; jaga `.gitignore`.
- **karpathy-guidelines** (diadopsi 2026-12-29; skill tersedia, aturan ditulis ulang di sini):
  1. *Think before coding* — sebutkan asumsi, trade-off, tanya bila tidak jelas, tolak overkomplikasi.
  2. *Simplicity first* — kode minimum yang menyelesaikan task; tanpa fitur spekulatif, tanpa abstraksi untuk pemakaian tunggal.
  3. *Surgical changes* — sentuh hanya yang dibutuhkan task; ikuti gaya sekitar; sebut (jangan hapus) kode mati yang tidak terkait; bersihkan hanya orphan buatan sendiri.
  4. *Goal-driven execution* — ubah task menjadi tujuan terverifikasi (test dulu, lalu buat lulus), tulis rencana singkat dengan langkah verify di tiap langkah, ulangi sampai lulus.

## Alur Kerja Agen

1. Ambil task `todo` berikutnya di `docs/product/TASKS.md` yang dependensinya selesai; baca FR, AC, dan spesifikasi DESIGN terkait (gunakan graf bila ada). Tulis asumsi sebelum koding.
2. Tulis atau perbarui test dari AC PRD lebih dulu.
3. Implementasikan perubahan terkecil yang membuat test lulus. Tanpa refactor di luar lingkup.
4. Jalankan `gofmt -l .`, `go vet ./...`, `go test ./...`; untuk task OS jalankan juga tes integrasi sesuai README dengan hak admin/root.
5. Untuk perubahan tampilan CLI, jalankan checklist **CLI visual QA** di DESIGN.md §13 (Windows Terminal/cmd/PowerShell/Linux, 80 dan 120 kolom, `NO_COLOR`, pipa).
6. Perbarui status TASKS.md; bila perilaku berubah, perbarui PRD/DESIGN dan change log, lalu `/graphify . --update`.

## Jangan

- Commit secret, kunci WireGuard, atau file `.env`.
- Menjalankan perintah OS lewat shell atau merangkai string perintah dari input pengguna.
- Mematikan lint, test, atau pengecekan tipe agar CI hijau.
- Mengubah stack, skema data, format kode error, atau perilaku cleanup tanpa memperbarui PRD lebih dulu.
- Mengarang requirement; bila tidak jelas, tambahkan Open Question di PRD §20 dan tanya.
- Menganggap proporsi Web/UI peramban berlaku untuk proyek ini: produk adalah CLI native Windows/Linux.
