# wgshift

CLI native Windows/Linux untuk merotasi alamat IPv6 dari prefix yang di-route
lewat WireGuard dan memasang alamat aktif di interface WireGuard. Prefix utama
(mis. `/60`) dibagi menjadi subnet `/loopback-prefix` (mis. 16 subnet `/64`);
setiap rotasi memakai subnet
acak yang belum dipakai, tanda terpakai disimpan persisten, dan route yang
ditambahkan sesi aktif dilepas kembali saat sesi berhenti. Alamat aktif dipakai
ulang saat `start` dijalankan lagi setelah `stop`, sampai operator menjalankan
`rotate` atau `reset`. Daftar block hosts memblokir resolusi IPv4 domain tertentu
selama sesi aktif dan dibersihkan otomatis saat stop.

Spesifikasi lengkap ada di `docs/product/PRD.md`, desain CLI di
`docs/product/DESIGN.md`, dan rencana kerja di `docs/product/TASKS.md`.

## Panduan v1.4.0

Buka `wgshift shell` di terminal administrator Windows atau `sudo wgshift shell`
di Linux. Tab melengkapi perintah, opsi dan nama profil. Panah atas/bawah
menelusuri 100 perintah terakhir dalam memori sesi. Perintah berisi URL
privat dilewati. Gunakan `clear` atau `cls` untuk membersihkan layar.
Ctrl+L juga mempertahankan teks dan posisi kursor saat menyunting perintah.
Ketik `exit` untuk keluar. Klik ganda di Windows tetap bisa.

`config diff work lab` menampilkan perubahan konfigurasi tanpa menampilkan
isi WireGuard atau URL privat. State dan waktu penyimpanan tidak dibandingkan.

`config profiles rename work office` mengganti nama profil yang berhenti.
Nama lama bisa langsung digunakan kembali. Jika versi sebelumnya meninggalkan
`tunnel/log.bin` di tujuan, log lama disimpan di subfolder `previous-<id>`
agar log kedua profil tetap utuh. Profil atau file lain di tujuan tidak ditimpa.
Pilihan, log dan pool ikut berpindah. Nonaktifkan autostart lebih dulu.
Nama `default` tetap karena memakai akar data.

`config profiles clone work lab` menyalin konfigurasi, kunci dan state pool
profil yang berhenti. Pilihan profil tidak berubah. Jangan jalankan kedua
salinan bersamaan karena identitas WireGuard sama.

`wgshift route check example.com` memeriksa AAAA dari resolver sistem,
interface pilihan OS, alamat sumber dan kecocokan dengan IP aktif.
Tambahkan `--probe` untuk mencoba TCP 443 pada jalur yang cocok.
Kegagalan TCP juga bisa berarti port situs tersebut tertutup.

`wgshift dns lookup example.com` membandingkan A dan AAAA dari upstream
dengan jawaban proxy aktif. Pemeriksaan ini juga mengirim nama yang diblokir
atau dipetakan ke upstream. Tanpa proxy aktif hanya resolver sistem yang dipakai.

`wgshift route list` menampilkan rute domain yang sedang aktif, sisa TTL,
waktu pembaruan lokal dan status tiap alamat. Nama wildcard baru muncul
sesudah ada permintaan AAAA. Untuk daftar statis gunakan `config route list`.

Jalankan `wgshift watch` untuk memantau IP aktif, pemakaian pool, handshake
terbaru, trafik seluruh peer dan jadwal lokal. Laju muncul setelah dua sampel.
Gunakan `watch --interval 5s` atau `watch --once`. Ctrl+C menutup tampilan
tanpa menghentikan tunnel. Output pipa hanya berisi satu sampel.


Gunakan terminal Administrator di Windows atau sudo di Linux untuk mengubah
profil. Bantuan dapat dibuka tanpa hak admin. Jalankan `wgshift config --help`
untuk melihat semua kelompok perintah.

### Mengelola konfigurasi

Gunakan `wgshift config show` untuk memeriksa profil terpilih. Perintah
`config route`, `config domain`, `config block` dan `config map` langsung
berlaku pada sesi aktif, termasuk add, remove dan clear. Daftar domain
juga dapat diganti dengan `config set --domains` atau dihapus dengan
`config unset domains`. Daemon mempertahankan tunnel, IPv6 aktif dan pool.
Perubahan DNS berlaku untuk kueri baru. Aplikasi dapat menyimpan jawaban
lama hingga TTL berakhir. Hentikan sesi sebelum impor WireGuard, mengubah
opsi lain atau membuat backup.

| Kebutuhan | Contoh |
|---|---|
| Memilih profil | `wgshift config use work` |
| Menjadwalkan rotasi | `wgshift config set --schedule 02:30` |
| Menjadwalkan reset harian | `wgshift config set --reset-schedule 00:00` |
| Menghapus jadwal reset | `wgshift config unset reset-schedule` |
| Menghapus jadwal rotasi | `wgshift config unset schedule` |
| Menonaktifkan cache DNS dan DoH | `wgshift config unset cache doh` |
| Menghentikan pemeriksaan dan pemulihan otomatis | `wgshift config unset health probe` |
| Menonaktifkan recycle dan menghapus jedanya | `wgshift config unset recycle recycle-after` |
| Menghapus pemicu interval dan ambang token | `wgshift config unset interval token-threshold` |

`config unset health` turut menonaktifkan reconnect dan rotasi saat gagal.
`config unset probe` mematikan rotasi saat gagal. Menghapus ambang token
juga menonaktifkan rotasi berbasis token. Perintah ini mempertahankan
file WireGuard dan riwayat pool.

### Mengubah daftar aturan

Setiap kelompok aturan mendukung `add`, `list`, `remove` dan `clear`.
Gunakan `remove` dengan nilai persis dari `list`. `clear` mengosongkan
seluruh daftar yang dipilih tanpa konfirmasi.

| Daftar | Tambahkan aturan | Hapus satu aturan |
|---|---|---|
| Domain | `wgshift config domain add --host "*.abc.com"` | `wgshift config domain remove --host "*.abc.com"` |
| Proteksi | `wgshift config protect add --dst 2001:db8:5::/48` | `wgshift config protect remove --dst 2001:db8:5::/48` |
| Blacklist | `wgshift config blacklist add --ip 2001:db8::1` | `wgshift config blacklist remove --ip 2001:db8::1` |
| Rute statis | `wgshift config route add --dst 2001:db8::/48` | `wgshift config route remove --dst 2001:db8::/48` |
| Filter IPv4 | `wgshift config block add --host abc.com` | `wgshift config block remove --host abc.com` |
| Pemetaan IP | `wgshift config map add --host abc.com --ip 192.0.2.1` | `wgshift config map remove --host abc.com --ip 192.0.2.1` |

Contoh berikut menyisakan `abc.com` setelah pola subdomain dihapus.

```text
wgshift config domain add --host "abc.com,*.abc.com"
wgshift config domain remove --host "*.abc.com"
wgshift config domain list
```

Untuk menghapus semua domain gunakan `wgshift config domain clear`.
`wgshift config set --domains "abc.com,*.abc.com"` mengganti seluruh daftar.
Opsi `--protect` dan `--blacklist` juga mengganti seluruh daftar masing-masing.
Untuk skrip lama, ganti `settings` dengan `config show` atau `config set` dan
`pool blacklist` dengan `config blacklist`. Gunakan `config domain clear` untuk
mengosongkan daftar domain. File profil tetap kompatibel.

### Rotasi acak dan riwayat

```text
wgshift pool status
wgshift config blacklist add --ip 2001:db8:abcd:1204::/64
wgshift config blacklist list
wgshift start
wgshift rotate
wgshift history --limit 10
wgshift stop
```

Setiap rotasi memilih secara acak dari subnet yang masih tersedia. Alamat
dalam subnet tersebut konsisten untuk satu pool. Tidak ada opsi `--random`.
`next_index` menghitung jumlah alokasi pada siklus ini. Saat migrasi, indeks
lama dari 0 sampai `next_index - 1` tetap terpakai. Riwayat menampilkan
maksimal 1.000 alokasi terbaru sejak v1.3.0. Batas riwayat tidak menghapus
tanda terpakai. Hindari menjalankan versi lama pada state yang sudah dimigrasi.

Start ulang melanjutkan alamat terakhir. Blacklist per IP mengecualikan
subnet yang memuat IP itu dari pengundian selanjutnya. Gunakan
`wgshift config blacklist remove --ip 2001:db8:abcd:1204::/64` untuk melepasnya.
Jika pool habis, alamat aktif dipertahankan dan rotasi gagal dengan
`pool_exhausted`. Dua pilihan untuk memakai alamat lama lagi ialah reset
atau mengaktifkan recycle secara eksplisit.

```text
wgshift config set --recycle --recycle-after 24h
wgshift config set --schedule 02:30
```

Setelah pool habis, rotasi berikutnya boleh membuka siklus baru ketika
jeda sejak alokasi terakhir terpenuhi. Tanpa jeda, `--recycle` mengizinkan
siklus baru langsung setelah pool habis. Alamat yang sedang aktif selalu
dikecualikan dari pengundian pertama. `--recycle=false` mematikan recycle.
Jadwal rotasi dan reset memakai jam lokal komputer tempat wgshift berjalan.
Nilai lama tidak dikonversi. Misalnya, `17:00` yang semula UTC sekarang
berarti pukul 17.00 lokal. Periksa keduanya dengan `wgshift config show`.
Matikan rotasi harian dengan `wgshift config unset schedule`.

### Reset pool harian

Saat profil berhenti, jalankan `wgshift config set --reset-schedule 00:00`
untuk reset setiap pukul 00.00 waktu lokal, lalu jalankan `wgshift start`.
Lihat jadwal dengan `wgshift config show` dan matikan dengan
`wgshift config unset reset-schedule` saat profil berhenti.

Reset harian mempertahankan IP aktif sehingga pemakaian kembali ke 1/N.
Subnet lain tersedia lagi kecuali yang masuk blacklist. Tunnel, riwayat
dan progres token tetap utuh. Jika jadwal rotasi sama, reset berjalan
lebih dahulu, lalu rotasi memakai subnet kedua. Jika profil berhenti saat
jadwal terlewat sejak perubahan konfigurasi terakhir, start berikutnya
menjalankan satu reset. Reset manual tetap memerlukan sesi berhenti.

### Diagnosis dan pemulihan

```text
wgshift doctor
wgshift doctor --host fb.com --public
wgshift config set --health 60 --reconnect
wgshift config set --probe https://api6.ipify.org --rotate-failure
```

Jalankan doctor ketika sesi aktif. `--host` menguji A dan AAAA melalui
resolver OS. `--public` menghubungi endpoint HTTPS IPv6 dan membandingkan
alamat yang terlihat oleh server dengan alamat aktif. Endpoint menerima
alamat IP Anda. Tanpa opsi ini doctor hanya melakukan pemeriksaan lokal,
kecuali nama yang diminta lewat `--host`. Handshake yang belum terjadi dapat
berarti tunnel belum mengirim trafik.

Pemantauan diaktifkan dengan `--health` dalam detik (10 sampai 86400).
Probe eksternal hanya dipakai berkala jika `--probe` diatur ke URL HTTPS
yang mengembalikan IP teks biasa. Tanpa probe, pemeriksaan lokal tidak
menjamin koneksi internet. Tiga kegagalan berturut-turut memicu tindakan
pilihan, maksimal tiga tindakan sebelum ada pemeriksaan sehat. Reconnect
memakai ulang alamat terakhir. Jika kedua opsi aktif, sesi tersambung dulu
lalu alamat dirotasi. Jika pembangunan ulang tunnel gagal, cek daemon.log
dan jalankan start kembali. Nonaktifkan dengan
`wgshift config unset health probe`.

### DNS dan rute IPv6

```text
wgshift config block add --host "*.example.com"
wgshift config set --cache --doh https://1.1.1.1/dns-query
wgshift config set --domains "abc.com,*.abc.com"
wgshift config set --protect 2001:db8:5::/48
```

Wildcard mencakup semua tingkat subdomain, tanpa nama induk. Filter hanya
memblokir A. Pemetaan tetap memakai nama persis. Cache lokal menyimpan
maksimal 512 jawaban positif A/AAAA sederhana dengan TTL maksimal lima
menit dan dibuang saat stop. Cache atau DoH mengarahkan DNS sistem ke
proxy untuk semua nama. URL DoH memakai IP literal dengan sertifikat TLS
yang valid agar tidak terjadi loop. Jika DoH gagal, proxy mengembalikan
SERVFAIL. Gunakan `--doh= --cache=false` untuk menonaktifkannya.

Gunakan `wgshift config domain add --host "abc.com,*.abc.com"` untuk
menambah aturan pada profil aktif maupun yang sedang berhenti. Pola `*.abc.com` mencakup
`api.abc.com` dan `img.api.abc.com`. Tambahkan `abc.com` secara terpisah
untuk domain induk. Opsi `config set --domains` mengganti seluruh daftar.

Tunnel dan rotasi tetap berjalan meskipun sebagian atau semua nama belum
punya AAAA. wgshift mencari nama persis di latar belakang melalui resolver
profil. Jika kueri gagal, wgshift mencoba lagi setelah 5 detik. Jika DNS
menjawab tanpa AAAA, wgshift mencoba lagi setelah 30 detik. Percobaan
berlanjut sampai berhasil atau sesi dihentikan. Begitu AAAA tersedia,
wgshift otomatis memasang rute /128. Periksa daftar nama dengan
`wgshift config domain list` dan rute aktif dengan `wgshift status`.
Log mencatat `domain_pending` saat terjadi masalah dan `domain_ready`
saat pulih, tanpa menyimpan nama kueri.

Koneksi ke endpoint WireGuard dapat memakai IPv4. Untuk memakai DNS IPv6
melalui tunnel, misalnya `2001:4860:4860::8888`, pastikan alamat itu
tercakup dalam `AllowedIPs` dan rute profil, misalnya
`2001:4860:4860::8888/128`. Proxy memakai IPv6 aktif dari pool sebagai
sumber koneksi baru ke resolver IPv6 yang tercakup rute statis atau
proteksi profil. Sumber ini mengikuti rotasi. Server WireGuard harus
meneruskan trafik dan memiliki rute balik untuk prefix pool. OS tetap
memilih sumber untuk resolver lain.

Proxy lokal mempelajari subdomain saat menerima kueri AAAA. Aplikasi yang
memakai DNS sendiri, termasuk DoH peramban, bisa melewati proxy. Rute /128
dipasang sebelum jawaban dikirim. wgshift memeriksa ulang nama yang aktif
sesuai TTL AAAA dan CNAME melalui DNS profil atau DoH tanpa restart.
Pemetaan IPv6 lokal berlaku sepanjang sesi. Periksa rute lewat `wgshift status`.
Situs lain yang berbagi IP ikut memakai rute yang sama. Aturan ini tidak
mengubah lalu lintas IPv4.

`--protect` memasang kill switch khusus prefix IPv6 pilihan
selama sesi. Pastikan peer mengizinkan tujuan di AllowedIPs. Hindari
melindungi alamat endpoint WireGuard. Batas gabungan rute sesi adalah 64.
Gunakan `wgshift config unset domains protect` untuk menghapus kedua daftar.

Linux memakai tabel rute khusus dengan rute cadangan unreachable. Windows
memerlukan Windows Firewall aktif dan membatasi adapter selain tunnel yang
tersedia ketika sesi dimulai. Setelah menambah adapter baru, hentikan dan
mulai ulang sesi. Perlindungan tidak mencakup IPv4 atau waktu di luar sesi.

### Layanan, tray, backup dan pembaruan

```text
wgshift autostart enable
wgshift autostart disable
wgshift tray
wgshift backup
wgshift backup "D:\Backup Pribadi"
wgshift backup profil-pribadi.json
wgshift restore
wgshift restore "D:\Backup Pribadi"
wgshift restore profil-pribadi.json --as cadangan
wgshift update
wgshift update --apply
```

Autostart memakai profil yang dipilih saat enable, direktori data standar
dan instalasi Windows di Program Files atau Linux systemd di /usr/bin atau
/usr/local/bin. Enable berlaku saat boot berikutnya. Disable tidak
menghentikan sesi aktif. Lihat log dengan journalctl untuk unit systemd
`wgshift-profile-<nama>.service`. Tray Windows menyediakan start, stop,
rotasi, pemilihan profil, interval, status, diagnosis, log dan cek pembaruan.
Keluar dari tray membiarkan tunnel tetap aktif.

Hentikan profil sebelum menjalankan `wgshift backup`. Tanpa argumen, file
disimpan di Documents akun Windows atau `~/Documents` di Linux. Saat memakai
`sudo`, wgshift memakai direktori home dan pemilik pengguna asal. Untuk
memilih lokasi lain, berikan path folder yang sudah ada atau nama file baru.
Jika tujuannya folder, wgshift menamai file dengan profil, waktu UTC dan akhiran acak.
Perintah menampilkan path lengkap dan tidak menimpa file lama.

File dimiliki akun yang menjalankan wgshift. Di Windows, akses diberikan ke
akun tersebut dan SYSTEM. Gunakan akun yang sama saat elevasi UAC. Di Linux
izin file adalah `0600`. **Backup berisi kunci WireGuard tanpa enkripsi**,
konfigurasi dan state pool. Pilih folder privat di luar repositori dan
sinkronisasi cloud jika Documents tersambung ke OneDrive.

Jalankan `restore` di terminal untuk melihat backup JSON valid di Documents,
terbaru dahulu. Pilih nomor lalu ketik nama profil baru selain `default`.
Enter kosong membatalkan. Path folder lain membuka daftar di folder itu.
Untuk skrip, gunakan `restore <file> --as <nama>`.

Restore hanya boleh ke nama profil baru dan tidak mengubah pilihan
aktif. Hindari menjalankan salinan profil bersamaan atau memulihkan snapshot
lama jika ingin mempertahankan seluruh tanda terpakai.

Jalankan `wgshift update` sebagai Administrator atau root untuk memeriksa
rilis stabil GitHub. Jika tersedia pembaruan, hentikan semua sesi termasuk
yang memakai `--data-dir` khusus dan tutup tray. Jalankan
`wgshift update --apply`. Setelah ukuran dan SHA-256 cocok dengan metadata
rilis, wgshift memakai metode instalasi yang terdeteksi.

- Portable mengganti binary di lokasi asal.
- Windows di `Program Files\wgshift` menjalankan installer tanpa reboot.
- Linux memeriksa pemilik paket `/usr/bin/wgshift` dan menjalankan
  `dpkg --install` untuk DEB atau `rpm --upgrade` untuk RPM. Jika pemiliknya
  tidak dapat dipastikan, perbarui secara manual.

Profil tetap tersimpan. Setelah berhasil, prompt interaktif ditutup.
Buka kembali wgshift dan jalankan `start` saat siap. Untuk instalasi lama
yang hanya mendukung pembaruan portable, pasang versi dengan dukungan ini
sekali melalui installer atau paket yang sesuai.

## Prasyarat

- Windows 10/11 22H2+ (amd64) atau Linux amd64/arm64 dengan dukungan
  WireGuard di kernel. Binary Windows membawa WireGuardNT resmi di dalam EXE.
  Driver jaringan tetap digunakan oleh Windows. Tidak perlu menginstal aplikasi
  WireGuard, `wg`, `wg-quick` maupun `ip` untuk menjalankan wgshift.
- Linux dengan direktif `DNS` atau aturan block/map membutuhkan
  `resolvectl` dan systemd-resolved yang aktif atau openresolv (`resolvconf -x`).
  Profil tanpa DNS dapat berjalan tanpa keduanya. OpenCode hanya diperlukan
  bila rotasi berdasarkan token diaktifkan.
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

## Instalasi

Unduh aset yang sesuai dari [GitHub Releases](https://github.com/zen-wistaria/wgshift/releases)
dan periksa hash file terhadap `SHA256SUMS`.

| Platform | Installer | Portable |
|---|---|---|
| Windows amd64 | `wgshift-setup-windows-amd64.exe` | `wgshift-windows-amd64.exe` |
| Linux amd64 | `wgshift-amd64.deb` atau `wgshift-amd64.rpm` | `wgshift-linux-amd64` |
| Linux arm64 | `wgshift-arm64.deb` atau `wgshift-arm64.rpm` | `wgshift-linux-arm64` |

Jalankan installer Windows sebagai Administrator, lalu buka terminal baru.
Installer memasang `wgshift.exe` ke `C:\Program Files\wgshift` dan menambahkan
folder ini ke PATH. Untuk mode portable, simpan EXE di lokasi tepercaya yang
tidak dapat ditulis pengguna lain. Ganti namanya menjadi `wgshift.exe` bila
diinginkan. Jangan memindahkan file selama sesi aktif.
Gunakan `Get-FileHash .\wgshift-setup-windows-amd64.exe` di PowerShell.

Contoh Linux amd64 (pilih satu sesuai distribusi, ganti `amd64` dengan
`arm64` bila perlu).

```bash
sudo apt install ./wgshift-amd64.deb
sudo dnf install ./wgshift-amd64.rpm
sudo install -m 0755 wgshift-linux-amd64 /usr/local/bin/wgshift
```

Hentikan semua sesi sebelum upgrade, terutama dari versi yang memakai
WireGuard eksternal. Jika ada sisa sesi lama, bersihkan dengan versi lama
dahulu. Installer versi baru meminta wgshift menghentikan sesi direktori
default sebelum penggantian atau penghapusan aplikasi. Untuk `--data-dir`
khusus, jalankan `stop` dengan direktori yang sama secara manual.
Profil dan kunci tetap tersimpan saat upgrade atau uninstall. Uninstaller
Windows menawarkan penghapusan data secara terpisah dengan pilihan awal Tidak.
Instalasi WireGuard lain tidak dihapus.

## Build dan rilis

Gunakan Go sesuai `go.mod`. Untuk Windows amd64, jalankan PowerShell 7 di
akar repo. Skrip mengunduh WireGuardNT 1.1, memverifikasi SHA-256, lalu
menyematkan DLL resmi beserta lisensinya ke resource EXE menggunakan
go-winres. Perintah `go build` tanpa tahap resource hanya cocok untuk
pengecekan kompilasi Windows dan tidak dapat membuka tunnel.

```powershell
./packaging/windows/build.ps1
python packaging/notices.py
./packaging/windows/setup.ps1
```

Dua langkah terakhir hanya untuk installer. Skrip setup memakai Inno Setup
portable dari folder build. Output berada di `dist/`. Build Linux biasa
tidak memerlukan Python.

```bash
CGO_ENABLED=0 go build -o bin/wgshift ./cmd/wgshift
# Untuk kedua arsitektur dan keempat paket, siapkan nFPM 2.49.2 di PATH.
python3 packaging/linux/build.py
```

Tag versi semantik seperti `v1.4.0` memicu `.github/workflows/release.yml`.
Job Linux dan Windows membangun aset secara terpisah. Job publikasi menunggu
keduanya, memeriksa kelengkapan file, membuat `SHA256SUMS`, dan menerbitkan
aset termasuk `THIRD-PARTY.txt` dan `WireGuardNT-LICENSE.txt`.
Versi berasal dari tag dan author berasal dari variabel repository `AUTHOR`
(default `zen-wistaria`). Sertakan pemberitahuan lisensi saat mendistribusikan
ulang. Installer dan EXE wgshift lokal belum ditandatangani.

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

Buat dan pilih profil kosong, lalu lengkapi konfigurasinya dengan file
WireGuard milik Anda. Sesuaikan prefix dengan blok yang diberikan penyedia.

```text
wgshift config profiles add work
wgshift config set --prefix 2001:db8:abcd:1200::/60 --loopback-prefix 64 --wg-config wg0.conf
wgshift config profiles list
```

`add` langsung memilih profil baru tanpa menyalin konfigurasi, kunci atau
state dari profil lama. Alternatif satu perintah tetap tersedia dengan
`config set --profile work` diikuti opsi konfigurasi awal yang sama.
Gunakan `config use <nama>` untuk berpindah dan `config use` untuk melihat
pilihan saat ini. Hentikan sesi dengan `wgshift stop` sebelum memilih profil
berbeda melalui `config use`, `config profiles add` atau `config set --profile`.

`config profiles list` atau `config profiles` menampilkan daftar terurut.
`DEFAULT=yes` menandai pilihan saat ini. `CONFIG=pending` berarti perlu
`config set` pertama dan `saved` berarti config sudah tersimpan.
`start` tetap memerlukan impor WireGuard.

**Penghapusan permanen.** `config profiles remove work` menghapus konfigurasi,
kunci tersimpan, state pool dan log profil tersebut tanpa konfirmasi.
Hentikan sesi dan nonaktifkan autostart profil itu terlebih dahulu jika
terpasang. Simpan backup bila dibutuhkan. File backup, file .conf sumber
dan profil lain tetap utuh. Bila profil terpilih dihapus, wgshift kembali
ke profil `default` jika sudah dikonfigurasi, atau tanpa pilihan.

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
Gunakan `wgshift help` untuk melihat perintah per kelompok. Bantuan dapat dibuka tanpa hak admin dan tanpa profil. Untuk membaca seluruh referensi di terminal, gunakan `wgshift help all | more`.

```sh
wgshift help config set
wgshift config unset --help
wgshift config route add -h
wgshift config map add help
wgshift help config domain
```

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

Saat `start`, wgshift menjalankan service sementara dari EXE yang sama
di Windows atau membuat interface WireGuard kernel melalui Netlink di Linux.
Waktu tunggu maksimal 15 detik untuk interface UP dan konfigurasi peer yang
dapat dibaca. `status` menampilkan kondisi interface, endpoint, handshake UTC,
keepalive dan jumlah byte per peer. Tanda `-` pada handshake berarti belum
ada handshake. Saat idle, periksa lagi setelah ada trafik melalui tunnel.

wgshift menghapus route IPv6 default pada interface saat startup. Tambahkan
`::/0` ke daftar route profil jika semua IPv6 harus melalui tunnel.
Linux memasang route dari AllowedIPs selain default IPv6 untuk Table otomatis.
`Table = off` menonaktifkan route otomatis. Nilai Table numerik menempatkan
route peer pada tabel itu. Untuk route default otomatis IPv4 dan route
`::/0` profil, wgshift menggunakan tabel tersendiri dan aturan yang
mengecualikan paket dengan fwmark socket WireGuard. Pengaturan ini tidak
menambahkan firewall kill switch di Linux. Uji akses jaringan lokal dan
kebijakan routing khusus sebelum menerapkan pada mesin produksi.

Catatan: dukungan alamat `/62` di interface WireGuard masih menunggu hasil
spike Q-1 di PRD; `/64` adalah default yang disarankan sampai spike dicatat.

### Filter IPv4 dan pemetaan DNS per profil

Gunakan perintah berikut untuk memfilter jawaban IPv4 `fb.com` dan memetakan
`app.example` ke alamat IPv6 dan IPv4. Di Windows gunakan `wgshift.exe` tanpa
`sudo`. Aturan disimpan di profil terpilih dan langsung berlaku bila sesi aktif.

```bash
sudo wgshift config block add --host fb.com
sudo wgshift config block list
sudo wgshift config map add --host app.example --ip 2001:db8::123
sudo wgshift config map add --host app.example --ip 192.0.2.1
sudo wgshift config map list
```

- Untuk `fb.com`, kueri A mendapat jawaban kosong (NOERROR/NODATA). Kueri
  AAAA tetap memakai DNS asli. Tambahkan `www.fb.com` secara terpisah jika
  diperlukan. Daftar blok menerima hingga 64 nama atau pola wildcard, dipisahkan koma.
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
Untuk memakai Google DNS IPv6 lewat tunnel, tulis `DNS = 2001:4860:4860::8888`
di bagian `[Interface]` sebelum impor. Saat impor, wgshift menambahkan rute
`/128` untuk tiap server DNS IPv6 ke profil. Impor ulang mempertahankan rute
dan metrik lama. Hapus rute yang tidak diperlukan dengan `config route remove`.
Rute ke alamat IP hanya menentukan jalur paket. Tanpa DNS eksplisit, wgshift memakai DNS sistem dan melewati alamat
bawaan Windows `fec0:0:0:ffff::1` hingga `::3` serta entri duplikat.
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
layanan tunnel Windows atau menghapus interface milik profil di Linux.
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
berikutnya memilih subnet baru secara acak. Di mode non-TTY tanpa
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
  dari file impor. Untuk koneksi global baru, wgshift mengutamakan IPv6 pool
  dengan menandai alamat global bawaan tunnel sebagai `SkipAsSource` di Windows
  atau mengatur preferred lifetime ke nol di Linux. Koneksi yang sudah terbuka
  dan aplikasi yang mengikat alamat tertentu dapat memakai sumber berbeda.
  Gunakan `curl -6 https://ifconfig.me/ip` sebelum dan sesudah rotasi untuk
  memeriksa alamat keluar tanpa memaksa alamat sumber.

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
# Linux dengan namespace jaringan terisolasi
go test -c -tags=integration -o /tmp/wgshift-runner.test ./internal/runner
sudo unshare --net sh -ec 'ip link set lo up
  WGSHIFT_ISOLATED_NETNS=1 PATH=/nonexistent /tmp/wgshift-runner.test -test.run "^TestIntegration" -test.v'
```

Di Windows, gunakan PowerShell Administrator pada mesin uji karena tes
integrasi mengubah interface dan route sementara.

```powershell
./packaging/windows/build.ps1 -Integration
./bin/runner-integration.exe '-test.run' '^TestIntegration' '-test.v'
```

Integration test runner Linux/Windows berjalan di CI (`ubuntu-latest` dan
`windows-latest`). Uji end-to-end dengan WireGuard nyata dan pilot 7 hari
mengikuti checklist T-106 di `docs/product/TASKS.md`.

## Lisensi

MIT. Lihat [LICENSE](LICENSE).
