# wgshift

CLI native Windows/Linux untuk merotasi alamat IPv6 dari prefix yang di-route
lewat WireGuard dan memasang alamat aktif di interface WireGuard. Prefix utama
(mis. `/60`) dibagi menjadi subnet `/loopback-prefix` (mis. 16 subnet `/64`);
setiap rotasi memakai subnet
berikutnya secara berurutan, tanda terpakai disimpan persisten, dan route yang
ditambahkan sesi aktif dilepas kembali saat sesi berhenti. Alamat aktif dipakai
ulang saat `start` dijalankan lagi setelah `stop`, sampai operator menjalankan
`rotate` atau `reset`. Daftar block hosts memblokir resolusi IPv4 domain tertentu
selama sesi aktif dan dibersihkan otomatis saat stop.

Spesifikasi lengkap ada di `docs/product/PRD.md`, desain CLI di
`docs/product/DESIGN.md`, dan rencana kerja di `docs/product/TASKS.md`.

## Prasyarat

- Windows 10/11 22H2+ (amd64) atau Linux dengan iproute2 (amd64/arm64).
- Windows memerlukan [WireGuard for Windows](https://www.wireguard.com/install/)
  dengan `wireguard.exe` dan `wg.exe` di `C:\Program Files\WireGuard\`.
  Linux memerlukan dukungan WireGuard, `wg` dan `wg-quick` dari
  `wireguard-tools`. Tanpa aturan proxy, `wg-quick` membutuhkan `resolvconf`
  bila file berisi `DNS`. Untuk sesi dengan aturan lihat bagian filter IPv4.
- Siapkan file klien WireGuard `.conf` dan matikan tunnel bernama sama
  di aplikasi lain sebelum menjalankan `wgshift start`.
- Untuk egress IPv6 yang memakai alamat aktif, server harus me-route prefix
  utama kembali ke klien, mengizinkannya di `AllowedIPs` peer klien, dan tidak
  melakukan NAT66. `wgshift` memasang alamat aktif di interface WireGuard
  sehingga source address selection OS memilih alamat dari prefix untuk tujuan
  global (lihat bagian Verifikasi Egress di bawah).
- Hak administrator (Windows) atau root (Linux) untuk perintah yang
  menyentuh config, state, atau jaringan. `version`, `about`, `help`, dan
  `status` (bila file data dapat dibaca) tetap bisa dijalankan tanpa hak
  tersebut. Di Windows, menjalankan `wgshift.exe` dari PowerShell/cmd biasa
  akan meminta elevasi UAC otomatis untuk perintah yang membutuhkan admin;
  `help`, `version`, dan `about` tetap berjalan tanpa UAC.
- Direktori data default:
  - Linux: `/var/lib/wgshift`
  - Windows: `%ProgramData%\wgshift`

Gunakan `--data-dir <path>` (di posisi mana pun) untuk mengganti direktori
data, misalnya saat pengujian.

## Build

```bash
go build -o bin/wgshift ./cmd/wgshift
```

Versi dan author dapat diisi saat build lewat `-ldflags -X`; keduanya
ditampilkan oleh `wgshift about` (default `Version=0.1.0`, author
`zen-wistaria`, lisensi MIT):

```bash
go build \
  -ldflags "-X wgshift/internal/cli.Version=1.0.0 -X wgshift/internal/cli.Author=zen-wistaria" \
  -o bin/wgshift ./cmd/wgshift
```

Windows PowerShell:

```powershell
go build -o bin\wgshift.exe .\cmd\wgshift
go build -ldflags "-X wgshift/internal/cli.Version=1.0.0 -X wgshift/internal/cli.Author=zen-wistaria" -o bin\wgshift.exe .\cmd\wgshift
```

Cross-compile:

```bash
GOOS=windows GOARCH=amd64 go build ./cmd/wgshift
GOOS=linux GOARCH=amd64 go build ./cmd/wgshift
GOOS=linux GOARCH=arm64 go build ./cmd/wgshift
```

Push tag `v*` (mis. `v1.0.0`) untuk memicu `.github/workflows/release.yml`:
workflow membangun `wgshift-windows-amd64.exe`, `wgshift-linux-amd64`, dan
`wgshift-linux-arm64` dengan versi dari tag (tanpa awalan `v`) serta author dari
variabel repository `AUTHOR` (fallback `zen-wistaria`), lalu menerbitkan GitHub
Release beserta `SHA256SUMS`.

## Urutan Pemakaian

Contoh memakai prefix utama `2001:db8:abcd:1200::/60` (16 subnet `/64`),
`--loopback-prefix 64` (panjang prefix alamat aktif), dan interface WireGuard
`wg0`. Pilih prefix utama sebagai blok yang di-route server ke mesin dan cukup
besar untuk dibagi ke panjang prefix alamat. File `wg0.conf` menghasilkan
interface `wg0`. Pakai nama file tanpa spasi, maksimum 15 karakter di Linux
atau 32 di Windows sebelum ekstensi.

Semua perintah di bawah dijalankan dari terminal dengan hak admin/root
(kecuali `version`, `about`, `help`, dan `status` bila file terbaca).

### Profil

`wgshift` mendukung beberapa profil lokal (misalnya satu akun WireGuard per
profil). Profil `default` memakai akar direktori data; profil bernama `<name>`
memakai `<data-dir>/profiles/<name>` (Linux `/var/lib/wgshift/profiles/<name>`,
Windows `%ProgramData%\wgshift\profiles\<name>`). Setiap profil punya config,
state, session, lock, kanal kontrol, dan log sendiri sehingga satu sesi dapat
berjalan per profil.

Pilih profil saat menjalankan `config set --profile <name>`; profil itu dibuat
atau diperbarui sekaligus dijadikan default terpilih. Semua perintah berikutnya
tanpa `--profile` (`config set/show/route/block`, `start`, `stop`, `rotate`,
`status`, `reset`) memakai profil default terpilih, sehingga perubahan config
tidak menimpa profil lain. Ganti default dengan `config use <name>`, dan
tampilkan default aktif dengan `config use` (`Default profile: <name>`). Lihat
semua profil yang sudah dibuat beserta penanda default dengan:

```bash
wgshift config profiles
```

Outputnya tabel `PROFILE`/`DEFAULT` (mis. `work  yes`, `default  no`), terurut
abjad; profil dianggap ada bila `config.json`-nya ada. Perintah ini juga
berfungsi di direktori data kosong (hanya header tabel) dan tidak menulis file.
`--profile` hanya diterima oleh `config set`; `start --profile ...` ditolak agar
profil yang dikonfigurasi dan dijalankan selalu sama. Output config, `start`,
dan `status` menampilkan profil aktif (`Profile: <name>` / baris `profile`).
Direktori data kosong tanpa profil terpilih menolak perintah berprofil dengan
`error[profile_required]`; instalasi lama dengan `config.json` di akar otomatis
memakai profil `default`.

### Impor WireGuard

Setiap profil memerlukan satu file `.conf` sebelum `start`, termasuk profil
lama yang sudah memiliki `--interface`. Untuk profil yang sudah ada, jalankan
`wgshift config set --profile work --wg-config wg0.conf`.
Impor ulang saat sesi berhenti mengganti config WireGuard dan nama interface
sekaligus. Prefix, route dan riwayat pool tetap tersimpan. Jangan gabungkan
`--interface` dengan `--wg-config`. File dengan hook perintah atau `SaveConfig`
ditolak. Gunakan file tepercaya karena pengaturan DNS dan route memengaruhi OS.

**Jaga kerahasiaan profil.** Isi file, termasuk kunci privat, disimpan sebagai
teks biasa dalam `wireguard_config` di `config.json`. File sumber tidak diperlukan
lagi setelah impor. Perubahan file sumber memerlukan impor ulang. Gunakan
direktori data khusus admin/root. Jangan bagikan atau commit file tersebut.
`config show` hanya menampilkan status impor dan nama interface. Salinan
`tunnel/<interface>.conf` diperlukan layanan selama sesi dan dihapus setelah
tunnel berhenti. Jika cleanup gagal, jalankan `start` lagi setelah memperbaiki
penyebabnya untuk mencoba pembersihan ulang.

### Linux

```bash
sudo wgshift config set --profile default \
  --prefix 2001:db8:abcd:1200::/60 \
  --loopback-prefix 64 \
  --wg-config /etc/wireguard/wg0.conf

sudo wgshift config route add --dst ::/0 --via fe80::1 --metric 100
sudo wgshift config route list
sudo wgshift config show
```

### Windows

Jalankan dari PowerShell/cmd biasa; UAC diminta otomatis untuk tiap perintah
admin. Output perintah satu-kali muncul di jendela elevated yang baru dan
menunggu Enter sebelum ditutup (`Press Enter to close...`), lalu exit code
dikembalikan ke terminal asal.

```powershell
wgshift.exe config set --profile default --prefix 2001:db8:abcd:1200::/60 --loopback-prefix 64 --wg-config "C:\VPN\wg0.conf"
wgshift.exe config route add --dst ::/0 --via fe80::1 --metric 100
wgshift.exe config route list
wgshift.exe config show
```

`--interval` opsional dengan default `0` (rotasi berbasis waktu nonaktif).
Isi hanya bila ingin rotasi berkala, misalnya `sudo wgshift config set --interval 10m`.
Untuk rotasi berbasis ambang token OpenCode, gunakan `--auto-rotate-tokens
--token-threshold 15m` tanpa `--interval` agar kedua pemicu tidak bentrok.
Jalankan `wgshift help` untuk penjelasan semua perintah, `config route`, dan
`config block`; bantuan spesifik subcommand tersedia lewat `wgshift config set
--help`, `wgshift config route add -h`, `wgshift config block add help`, dan
sejenisnya.

Alternatif tanpa mengetik UAC berulang: double-click `wgshift.exe` (atau jalankan
`wgshift.exe` tanpa argumen dari terminal) untuk membuka prompt interaktif
`wgshift> `. Perintah bisa diketik berulang setelah UAC disetujui, mis.
`config show`, `status`, `start`, `stop`, `rotate`, `reset`; `exit` atau `quit` menutup
prompt. Argumen berspasi memakai kutip ganda/tunggal. Jika UAC dibatalkan,
pemanggil keluar dengan `error[permission_denied]` dan exit code 1 tanpa
mengubah state.

Route tidak menyimpan `--dev`: semua route memakai interface dari profil
(nama file yang diimpor), sehingga `config route add` dan `config route
remove` cukup memakai `--dst` (plus `--via`/`--metric` saat menambah). Config
harus sudah ada dan punya interface sebelum route bisa ditambahkan. Beberapa
route bisa ditambahkan sekaligus dengan prefix IPv6 dipisah koma, misalnya
`config route add --dst 2001:db8::/48,2001:db8:1::/48` (semua memakai
`--via`/`--metric` yang sama; IPv4 tetap invalid). Mengimpor
file dengan nama berbeda otomatis membuat `config route list`, `status`, dan `start`
berikutnya memakai interface baru untuk semua route.

Saat `start`, wgshift menjalankan layanan tunnel WireGuard di Windows atau
`wg-quick up` di Linux. Ia menunggu hingga 15 detik untuk proses ini, termasuk
interface berstatus UP dan pemeriksaan `wg show` berhasil. Kesiapan lokal ini
tidak menjamin handshake dengan peer. Setelah itu wgshift menghapus route default di
interface WireGuard: `::/0`, serta `::/1` dan `8000::/1` yang dipasang
WireGuard Windows untuk `AllowedIPs ::/0`, agar hanya route yang terdaftar di
config yang memakai tunnel. Untuk
meneruskan semua trafik IPv6 lewat tunnel, tambahkan `::/0` ke config seperti
contoh di atas; route itu ditambahkan dan menjadi milik sesi (dilepas saat
stop). Di Linux, `wg-quick` bisa membuat aturan policy routing tersendiri
untuk `AllowedIPs = ::/0`. Jika seluruh route akan diatur oleh wgshift, gunakan
`Table = off` di bagian `[Interface]` sebelum impor dan tambahkan route yang
diperlukan secara eksplisit. Pengaturan itu juga mematikan pembuatan route IPv4
otomatis oleh wg-quick.

Catatan: dukungan alamat `/62` di interface WireGuard masih menunggu hasil
spike Q-1 di PRD; `/64` adalah default yang disarankan sampai spike dicatat.

### Filter IPv4 dan pemetaan DNS per profil

Gunakan perintah berikut untuk memfilter jawaban IPv4 `fb.com` dan memetakan
`app.example` ke alamat IPv6 dan IPv4. Di Windows gunakan `wgshift.exe` tanpa
`sudo`. Semua aturan disimpan di profil terpilih dan berlaku pada `start` berikutnya.

```bash
sudo wgshift config block add --host fb.com
sudo wgshift config block list
sudo wgshift config map add --host app.example --ip 2001:db8::123
sudo wgshift config map add --host app.example --ip 192.0.2.1
sudo wgshift config map list
```

- Untuk `fb.com`, kueri A mendapat jawaban kosong (NOERROR/NODATA). Kueri
  AAAA tetap memakai DNS asli. Tambahkan `www.fb.com` secara terpisah jika
  diperlukan. Daftar blok menerima hingga 64 nama persis, dipisahkan koma.
- Pemetaan hanya mengganti jawaban untuk jenis alamat yang ditambahkan.
  Jika hanya IPv6 yang dipetakan, IPv4 tetap memakai DNS asli. Blok IPv4
  selalu didahulukan, termasuk jika ada pemetaan IPv4 untuk nama yang sama.
- Ulangi `map add` untuk beberapa alamat. Gunakan `--ip` untuk menghapus
  satu alamat saja atau hapus seluruh pemetaan nama dengan menghilangkan flag itu.

```bash
sudo wgshift config map remove --host app.example --ip 192.0.2.1
sudo wgshift config map remove --host app.example
sudo wgshift config block remove --host fb.com
```

Jika ada aturan, proxy bawaan memakai `127.0.0.85:53` (UDP dan TCP).
Hanya satu sesi dengan aturan DNS dapat aktif per mesin. Alamat server DNS
diambil dari file WireGuard, atau dari resolver sistem jika tidak tersedia.
Jika port sibuk atau tidak ada server DNS yang dapat dipakai tanpa loop,
`start` gagal. Pastikan ada route ke server DNS dan tujuan IPv6.

Windows memakai NRPT untuk nama yang terdaftar. Linux memerlukan
`systemd-resolved` dengan `resolvectl` atau `resolvconf` yang mendukung
`-x` (openresolv). Linux dapat meneruskan kueri lain lewat proxy ke DNS
upstream. Tidak perlu memasang aplikasi proxy tambahan. `stop` melepas
aturan dan menghentikan proxy. Sesi baru tidak menulis file hosts OS.

Aplikasi dengan DNS sendiri (misalnya DoH), cache, alamat IP langsung atau
petunjuk alamat dalam record HTTPS dapat melewati filter ini. Uji dengan
resolver sistem, misalnya `ping -6 fb.com` di Windows. Periksa apakah nama
berhasil diterjemahkan ke IPv6 meskipun server tidak menjawab ping.

### Rotasi otomatis berbasis token OpenCode

Selain interval, sesi dapat merotasi alamat saat total token OpenCode hari ini
mencapai kelipatan ambang (mis. `15m`, `30m`, `45m`) sampai pool habis. Aktifkan
lewat flag `config set`:

```bash
sudo wgshift config set --auto-rotate-tokens --token-threshold 15m
sudo wgshift config show
```

Di Windows jalankan perintah yang sama (`wgshift.exe config set ...`). Nilai
`--token-threshold` adalah bilangan bulat positif dalam juta token: `15m`
berarti tepat 15.000.000 token, `1000m` berarti tepat 1.000.000.000 token.
Nonaktifkan dengan `--auto-rotate-tokens=false`; `--token-threshold` boleh
diubah tanpa mengaktifkan rotasi token.

Selama sesi aktif, `wgshift` menjalankan `opencode stats --days 1 --json` setiap
30 detik tanpa shell dan menjumlahkan angka exact `tokens.input`,
`tokens.output`, `tokens.reasoning`, `tokens.cache.read`, dan
`tokens.cache.write`; teks tampilan seperti `12.2m` atau `1b` tidak dipakai
untuk hitungan. Progres ambang (`token_tier`) dan tanggalnya (`token_day`)
disimpan di `state.json` dan diingat antar `stop`/`start`: bila selama sesi
tidak aktif total sudah melewati kelipatan ambang, `start` langsung mengejar
rotasi untuk kelipatan yang terlewat sebelum lanjut, sehingga alamat aktif
tidak melewati batas token. Bila belum ada `token_tier` tersimpan, polling
pertama yang berhasil menjadi baseline tanpa rotasi; bila tanggal polling
berganti atau total turun, tier direset ke 0. `reset` juga mengosongkan
`token_tier` dan `token_day`. Bila `opencode` tidak ada, gagal, atau
timeout, sesi tetap `running` dan log mencatat WARN `token_stats_failed`,
lalu pemeriksaan diulang 30 detik kemudian. Setelah pool habis, sesi berhenti
memeriksa token dan tetap `running` dengan alamat terakhir; lakukan stop lalu
`reset` untuk memakai ulang pool.

### Menjalankan sesi background, stop, dan rotasi

Jalankan sesi sebagai proses background (kembali setelah sesi siap atau gagal):

```bash
sudo wgshift start
```

Output menampilkan `Session started in background`, `Profile: <name>`, dan path
log (`Log: /var/lib/wgshift/daemon.log` di Linux atau
`C:\ProgramData\wgshift\daemon.log` di Windows untuk profil `default`; profil
bernama memakai `<data-dir>/profiles/<name>/daemon.log`). Event sesi ditulis ke
log tersebut dan tetap bisa dibaca selama sesi berjalan. Hentikan sesi dan
tunggu cleanup selesai dengan:

```bash
sudo wgshift stop
```

Rotasi manual ke sesi aktif (menunggu maksimal 10 detik):

```bash
sudo wgshift rotate
```

Setelah tunnel siap, `start` memasang route dari config, lalu
alamat dari subnet terpilih dengan host identifier penuh deterministik (bukan
`subnet::1` flat) pada interface WireGuard profil. Karena
alamat aktif berada di interface yang sama dengan route keluar, OS memilihnya
sebagai source untuk tujuan global; alamat tunnel (mis. `fdab::3`) tetap dipakai
untuk trafik ke subnet tunnel. Saat `stop` atau SIGTERM, wgshift menghentikan rotasi dan
melepas kebijakan DNS, alamat aktif, dan route milik sesi sebelum menghentikan
layanan tunnel Windows atau menjalankan `wg-quick down` di Linux.
`next_index`, tanda terpakai, dan
`active_address` di state dipertahankan sehingga `start` berikutnya memakai ulang
alamat yang sama tanpa menaikkan `next_index`. Alamat lama `subnet::1` di state
dari versi sebelumnya tetap diterima dan dipakai ulang sampai rotasi berikutnya. Alamat baru hanya dipilih lewat `rotate` (manual atau
otomatis, termasuk pemicu token). Jika interval > 0, rotasi otomatis berjalan
setiap interval dan timer dijadwalkan ulang setelah setiap rotasi sukses
(otomatis maupun manual).
Jika interface WireGuard sudah diputus atau alamat/route sudah tidak ada saat
stop atau rekonsiliasi, item yang hilang dianggap bersih; `cleanup_failed`
hanya muncul untuk kegagalan penghapusan nyata atau item tersisa yang tidak
dapat dibersihkan.

### Status dan reset

```bash
wgshift status
sudo wgshift reset          # prompt konfirmasi di terminal interaktif
sudo wgshift reset --yes    # tanpa prompt (wajib di mode non-TTY)
```

`reset` menolak bila sesi aktif masih aktif, membersihkan sisa sesi basi
(termasuk aturan DNS dan entri hosts lama miliknya) lebih dulu, lalu mengosongkan `next_index`
dan `active_address` sehingga alokasi
berikutnya dimulai dari indeks 0 dan alamat pertama. Di mode non-TTY tanpa
`--yes`, perintah keluar dengan `error[confirmation_required]` (exit 2).
Prompt interaktif menerima `y` atau `yes` (tidak peka huruf besar).
Mengubah config selain `prefix` dan `loopback_prefix_len` (interface, interval,
token, route, atau aturan DNS) tidak membutuhkan `reset`; `stop` lalu `start`
tetap memakai `active_address` yang sama. Perubahan `prefix`/`loopback_prefix_len`
hanya ditolak saat pool masih terpakai (`pool_in_use`).

### Verifikasi Egress dan Source Address

Agar alamat keluar (exit IP) sama dengan alamat aktif hasil rotasi, pastikan dua
sisi berikut sudah benar sebelum sesi dijalankan:

- **Sisi server WireGuard:** prefix utama (mis. `/60` atau `/56`) di-route
  kembali ke alamat WireGuard klien, prefix tersebut diizinkan di `AllowedIPs`
  peer klien, forwarding IPv6 aktif, dan tidak ada NAT66 yang mengganti source
  address ke alamat lain. Tanyakan ke pengelola server bila prefix belum
  di-route balik, belum masuk `AllowedIPs`, atau trafik di-NAT.
- **Sisi klien:** `wgshift` memasang alamat aktif di interface WireGuard
  dari file impor. Untuk tujuan global, source address
  selection OS memilih alamat global dari prefix dan mengalahkan alamat ULA
  tunnel (mis. `fdab::3`). Tidak perlu policy routing tambahan selama alamat
  aktif terpasang di interface yang sama dengan route keluar.

Uji setelah `start` atau `rotate`:

```bash
ping -6 -S 2001:db8:abcd:1201:e65c:5c0b:6632:77e4 2001:4860:4860::8888
```

Ganti alamat setelah `-S` dengan alamat aktif dari `wgshift status` atau output
`rotate`, lalu bandingkan alamat keluar dengan layanan echo IPv6. Di Windows,
jalankan pemeriksaan yang sama dari PowerShell/cmd sebagai Administrator.
Periksa juga alamat dan route di OS bila hasilnya tidak sesuai:

```bash
ip -6 addr show dev wg0
ip -6 route get 2001:4860:4860::8888
```

```powershell
netsh interface ipv6 show address "wg0"
netsh interface ipv6 show route
```

Jika server melakukan NAT66 atau klien memilih alamat interface WireGuard lain
(mis. ULA tunnel), keluar akan memakai alamat lain meski alamat prefix sudah
terpasang.

### Migrasi dari Skema Lama

Skema config sekarang hanya memakai `prefix` (blok pool utama) dan
`loopback_prefix_len`; field lama `pool_prefix_len` dan flag `--pool-prefix`
tidak lagi dipakai dan tidak dimigrasikan otomatis. Route juga tidak lagi
menyimpan field `dev`; nilai lama diabaikan saat load dan hilang saat config
ditulis ulang. Bila `config.json` masih berisi skema pool lama: hentikan sesi dengan `wgshift stop`,
jalankan `wgshift reset --yes`, lalu jalankan ulang `config set` dengan prefix
utama yang baru (blok pool sebelumnya, mis. `/60`) dan `--loopback-prefix 64`.
Perintah route tidak perlu diubah karena tidak memakai `--dev` lagi.
Alamat aktif kini dipasang di interface WireGuard, bukan loopback; sesi basi
dari versi lama yang belum mencatat `active_address_dev` tetap dibersihkan dari
loopback saat rekonsiliasi atau `reset`. Field `blocked_hosts` di config dan
`owned_hosts` di `RunSession` bersifat opsional: file lama tanpa field itu
dimuat sebagai daftar kosong dan file hosts OS tidak disentuh. Instalasi lama
dengan `config.json` di akar direktori data otomatis terpakai sebagai profil
`default` saat belum ada `profile.json`; `config use default` atau `config set`
berikutnya menulis pilihan profil `default` tanpa memindahkan config lama.


## Pengujian

```bash
gofmt -l .
go vet ./...
go test ./...
go test -tags=integration ./...   # butuh admin/root; mengubah alamat/route OS
```

Integration test runner Linux/Windows berjalan di CI (`ubuntu-latest` dan
`windows-latest`). Uji end-to-end dengan WireGuard nyata dan pilot 7 hari
mengikuti checklist T-106 di `docs/product/TASKS.md`.

## Lisensi

MIT. Lihat [LICENSE](LICENSE).
