# wg-out-change

CLI native Windows/Linux untuk merotasi alamat IPv6 dari prefix yang di-route
lewat WireGuard ke interface loopback. Setiap subnet pool dipakai berurutan,
tanda terpakai disimpan persisten, dan route yang ditambahkan sesi `run`
dilepas kembali saat sesi berhenti.

Spesifikasi lengkap ada di `docs/product/PRD.md`, desain CLI di
`docs/product/DESIGN.md`, dan rencana kerja di `docs/product/TASKS.md`.

## Prasyarat

- Windows 10/11 22H2+ (amd64) atau Linux dengan iproute2 (amd64/arm64).
- Tunnel WireGuard sudah tersambung dan server me-route prefix routed ke mesin.
- Hak administrator (Windows) atau root (Linux) untuk perintah yang
  menyentuh config, state, atau jaringan. `version`, `help`, dan `status`
  (bila file data dapat dibaca) tetap bisa dijalankan tanpa hak tersebut.
- Direktori data default:
  - Linux: `/var/lib/wg-out-change`
  - Windows: `%ProgramData%\wg-out-change`

Gunakan `--data-dir <path>` (di posisi mana pun) untuk mengganti direktori
data, misalnya saat pengujian.

## Build

```bash
go build -o bin/wg-out-change ./cmd/wg-out-change
```

Windows PowerShell:

```powershell
go build -o bin\wg-out-change.exe .\cmd\wg-out-change
```

Cross-compile:

```bash
GOOS=windows GOARCH=amd64 go build ./cmd/wg-out-change
GOOS=linux GOARCH=amd64 go build ./cmd/wg-out-change
GOOS=linux GOARCH=arm64 go build ./cmd/wg-out-change
```

## Urutan Pemakaian

Contoh memakai prefix routed `2001:db8:abcd:1200::/56`, pool `/60` (16 subnet),
loopback `/64`, dan interface WireGuard `wg0`. Ganti `wg0` dengan nama
interface WireGuard yang sebenarnya (`ip link` di Linux atau
`netsh interface show interface` di Windows).

Semua perintah di bawah dijalankan dari terminal dengan hak admin/root
(kecuali `version`, `help`, dan `status` bila file terbaca).

### Linux

```bash
sudo wg-out-change config set \
  --prefix 2001:db8:abcd:1200::/56 \
  --pool-prefix 60 \
  --loopback-prefix 64 \
  --interface wg0 \
  --interval 10m

sudo wg-out-change config route add --dst ::/0 --dev wg0 --via fe80::1 --metric 100
sudo wg-out-change config route list
sudo wg-out-change config show
```

### Windows

Jalankan PowerShell/cmd sebagai Administrator:

```powershell
wg-out-change.exe config set --prefix 2001:db8:abcd:1200::/56 --pool-prefix 60 --loopback-prefix 64 --interface wg0 --interval 10m
wg-out-change.exe config route add --dst ::/0 --dev wg0 --via fe80::1 --metric 100
wg-out-change.exe config route list
wg-out-change.exe config show
```

Catatan: dukungan alamat `/62` di Loopback Pseudo-Interface Windows masih
menunggu hasil spike Q-1 di PRD; `/64` adalah default yang disarankan sampai
spike dicatat.

### Menjalankan sesi dan rotasi

Terminal 1 (foreground, berhenti dengan Ctrl+C atau SIGTERM):

```bash
sudo wg-out-change run
```

Terminal 2 (rotasi manual ke sesi aktif, menunggu maksimal 10 detik):

```bash
sudo wg-out-change rotate
```

`run` memasang route dari config lebih dulu, lalu alamat `subnet::1/<loopback>`
pada loopback. Saat berhenti, hanya alamat aktif dan route milik sesi yang
dilepas; `next_index` dan tanda terpakai dipertahankan. Jika interval > 0,
rotasi otomatis berjalan setiap interval dan timer dijadwalkan ulang setelah
setiap rotasi sukses (otomatis maupun manual).

### Status dan reset

```bash
wg-out-change status
sudo wg-out-change reset          # prompt konfirmasi di terminal interaktif
sudo wg-out-change reset --yes    # tanpa prompt (wajib di mode non-TTY)
```

`reset` menolak bila sesi `run` masih aktif, membersihkan sisa sesi basi lebih
dulu, lalu mengosongkan `next_index` sehingga alokasi berikutnya dimulai dari
indeks 0. Di mode non-TTY tanpa `--yes`, perintah keluar dengan
`error[confirmation_required]` (exit 2).

## Format Output dan Kode Keluar

- stdout hanya berisi data/event; error ke stderr dengan format
  `error[kode]: pesan` dan baris `saran:` opsional.
- Exit code: `0` sukses, `1` error operasional, `2` error penggunaan/validasi.
- Warna hanya aktif bila stdout TTY, `NO_COLOR` tidak diset, dan `TERM` bukan
  `dumb`; status selalu memiliki label teks.

## Pengujian

```bash
gofmt -l .
go vet ./...
go test ./...
go test -tags=integration ./...   # butuh admin/root; mengubah loopback/route OS
```

Integration test runner Linux/Windows berjalan di CI (`ubuntu-latest` dan
`windows-latest`). Uji end-to-end dengan WireGuard nyata dan pilot 7 hari
mengikuti checklist T-106 di `docs/product/TASKS.md`.
