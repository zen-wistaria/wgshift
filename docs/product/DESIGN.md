# wgshift — Design System & Spesifikasi Output CLI

| Field | Nilai |
|---|---|
| Base style | `terminal` — Terminal / Hacker |
| Layout modifier | tidak ada — CLI satu kolom |
| Modes | Gelap utama, terang didukung, plus mode polos tanpa warna |
| Density | compact |
| Platform & output | CLI native Go (Windows/Linux); tanpa Flutter, iOS, Android, atau Expo; output teks stdout/stderr dengan ANSI opsional |
| Linked PRD | [PRD.md](PRD.md) v0.21 |

## 1. Tesis Desain

> Operator jaringan sedang bekerja di terminal, sering saat VPN aktif dan egress IPv6 bermasalah; output harus terasa seperti alat sistem yang tenang dan presisi: alamat IPv6, status, dan penyebab error terbaca dalam satu pandangan, dengan aksen hijau fosfor hanya untuk status aktif/sukses.

- Harus terasa: presisi, tenang, dapat diaudit.
- Tidak boleh terasa: ramai, dekoratif, seperti demo peretasan.
- Dials (1–10): layout variance `2` · motion intensity `1` · visual density `6`.
- Alasan gaya: `terminal` adalah gaya yang dipetakan untuk developer tools, infrastruktur, dan keamanan; monospace dan tata letak berbasis baris cocok untuk alamat IPv6, route, dan log event.
- Batas: gaya `terminal` hanya berlaku pada tipografi monospace, palet ANSI, dan komponen baris/tabel. Tidak ada animasi typewriter, kedip kursor, atau grafik dekoratif di output perintah.
- Kalibrasi landing/marketing: N/A (CLI native, bukan halaman pemasaran).

## 2. Pola yang Dilarang untuk Produk Ini

- Tidak ada banner ASCII besar, tengkorak, atau animasi `hacking` palsu.
- Tidak ada status yang disampaikan hanya dengan warna; selalu ada label teks (`OK`, `WARN`, `ERR`, `INFO`, atau nama status).
- Tidak ada emoji di output, bantuan, atau pesan error.
- Tidak ada escape ANSI saat stdout bukan TTY, saat `NO_COLOR` diset, atau saat `TERM=dumb`.
- Tidak ada warna untuk paragraf bantuan panjang; teks bantuan memakai warna default terminal.
- Tidak ada spinner atau indikator berkedip; tunggu `rotate` ditampilkan sebagai satu baris statis.
- Tidak ada output JSON campuran di stdout manusia; format manusia dan format mesin tidak dicampur dalam satu aliran.
- Prompt interaktif meliputi konfirmasi `reset`, pemilihan backup dan nama profil pada `restore`, serta prompt `wgshift>` mode interaktif Windows (S-06).

## 3. Token Warna

Warna diambil dari ekspor `terminal` di [tokens-terminal.json](tokens-terminal.json). CLI tidak melukis latar; terminal pengguna yang menentukan latar. Token `background` dan `surface` menjadi acuan uji kontras, bukan warna yang dicetak.

| Token | Light | Dark | Pendekatan ANSI | Penggunaan |
|---|---|---|---|---|
| background | `#F5F7F2` | `#0C0F0A` | latar terminal | Acuan kontras, tidak dicetak |
| foreground | `#10170C` | `#D4F7C5` | default foreground | Teks utama, tabel, bantuan |
| surface | `#FFFFFF` | `#11160E` | latar terminal | Acuan kontras, tidak dicetak |
| muted-foreground | `#44513C` | `#8FB582` | ANSI 8 (bright black) | Meta, timestamp, kolom sekunder |
| primary | `#1F6F00` | `#7CFC00` | ANSI 2 (green) | Alamat aktif, nilai kunci, label `OK` |
| highlight | `#9A5B00` | `#FFB000` | ANSI 3 (yellow) | Aksen sekunder untuk prefix/route yang disorot |
| success | `#067647` | `#47CD89` | ANSI 2 atau 10 (green) | `rotation_succeeded`, `cleanup_completed` |
| warning | `#B54708` | `#FDB022` | ANSI 3 atau 11 (yellow) | `recovery_needed`, peringatan pool hampir habis |
| destructive | `#B42318` | `#F97066` | ANSI 1 atau 9 (red) | `error[kode]`, `cleanup_failed`, konfirmasi `reset` |
| info | `#175CD3` | `#53B1FD` | ANSI 4 atau 6 (blue/cyan) | Baris bantuan dan `INFO` |
| border | `#C6D1BA` | `#24331D` | ANSI 8 | Garis tabel ASCII (`-`, `+`, `|`) memakai warna default bila ragu |
| primary-foreground | `#FFFFFF` | `#0C0F0A` | ANSI inverse | Teks di atas blok terisi, bila dipakai |

Laporan kontras: `contrast_check.py` dijalankan untuk semua pasangan teks di kedua mode; **semua pasangan lulus WCAG 2.2 AA (≥ 4.5:1)**. Pasangan terendah: `warning` di terang `#B54708` pada `#F5F7F2` = 5.03:1 dan `highlight` di terang `#9A5B00` pada `#F5F7F2` = 5.03:1. Pasangan utama: `foreground` di terang 16.93:1, di gelap 16.46:1; `primary` di terang 5.84:1, di gelap 14.50:1; `destructive` di terang 6.09:1, di gelap 6.93:1; `success` di terang 5.28:1, di gelap 9.52:1; `info` di terang 5.55:1, di gelap 8.34:1.

Aturan mode warna:
- Warna aktif hanya bila stdout adalah TTY, `NO_COLOR` tidak diset, dan `TERM` bukan `dumb`.
- Mode polos memakai teks yang sama tanpa escape ANSI; semua informasi tetap ada.
- Istilah `light` dan `dark` mengikuti tema terminal pengguna, bukan flag aplikasi.

## 4. Tipografi

CLI tidak dapat memuat font sendiri; gaya memilih monospace sistem. Urutan fallback: JetBrains Mono, Cascadia Mono, Consolas, DejaVu Sans Mono, monospace terminal.

| Peran | Font | Ukuran / line-height | Berat | Tracking | Penggunaan |
|---|---|---|---|---|---|
| body | monospace terminal | 1 sel / 1 baris | 400 | 0 | Bantuan, pesan, nilai tabel |
| label | monospace terminal | 1 sel / 1 baris | 500 | 0 | Nama field, header tabel |
| strong | monospace terminal | 1 sel / 1 baris | 700 | 0 | Alamat aktif, kode error |
| mono/data | monospace terminal | 1 sel / 1 baris | 400 | 0 | Alamat IPv6, prefix, route, PID, timestamp |

Aturan:
- Semua angka dalam tabel rata kanan; alamat IPv6 dan prefix rata kiri; nama field rata kiri.
- Lebar target bantuan dan error ≤ 100 kolom; tabel status ≤ 100 kolom. Pada terminal 80 kolom, tabel boleh membungkus per baris tanpa memotong alamat.
- Tidak ada perataan tengah; tidak ada heading dekoratif; tidak ada font display terpisah.

## 5. Ruang, Tata Letak & Bentuk

- Skala spasi: 1 baris kosong antar-blok; 2 spasi antar-kolom tabel; indentasi 2 spasi untuk detail di bawah event; setiap blok error diakhiri satu baris kosong agar tidak menempel pada prompt shell.
- Grid: satu kolom. Tidak ada panel samping, modal, atau overlay.
- Radius dan bayangan: 0 (tidak berlaku di terminal). Garis memakai karakter ASCII `-`, `+`, `|` agar lebar konsisten di Windows dan Linux.
- Urutan blok output standar: ringkasan → detail → langkah lanjut.
- Setiap event sesi adalah satu baris; detail multi-baris hanya untuk error atau ringkasan stop.
- Buruk: tabel dengan lebar tidak tetap, alamat IPv6 terpotong, atau warna tanpa label.

## 6. Shell Aplikasi & Navigasi

Bentuk aplikasi adalah pemanggilan perintah, bukan layar penuh. Pohon navigasi:

```
wgshift
+-- config set | show | use | profiles | route add | remove | list | block add | remove | list
+-- start | stop
+-- rotate
+-- status
+-- reset [--yes]
+-- version | about | help

Windows tanpa argumen (TTY):
wgshift.exe -> UAC -> prompt interaktif wgshift>
```

Navigasi keyboard: `Ctrl+C` hanya menghentikan proses lokal yang sedang menunggu (mis. `rotate`/`reset`); sesi background dihentikan dengan `wgshift stop`; `y`/`yes`/`n` hanya pada prompt `reset`; `exit`/`quit` dan EOF menutup prompt interaktif Windows; nomor memilih backup di `restore` dan Enter kosong membatalkan.

Kerangka output `start`/`stop` dan `status`:

```
$ wgshift status
Config
  profile           default
  prefix            2001:db8:abcd:1200::/60
  loopback prefix   /64
  pool size         16 subnets
  interface         wg0
  WireGuard         imported
  interval          10m0s
  token rotate      true
  token threshold   15m

Session
  state             running
  pid               4821
  active            2001:db8:abcd:1201:e65c:5c0b:6632:77e4/64
  pool used         2/16
  recovery          none

Routes
  dst     dev   via       metric  owner
  ::/0    wg0   fe80::1   100     session
```

Komponen UI khusus peramban (top loading bar, dialog konfirmasi peramban, Select/Combobox) tidak berlaku karena produk ini CLI native.

## 7. Ikonografi, Citra & Ilustrasi

- Tidak ada ikon grafis, citra, atau ilustrasi.
- Penanda status berupa teks: `OK`, `WARN`, `ERR`, `INFO`; panah alamat memakai `->`; pemisah memakai `-` atau `|`.
- Tidak ada emoji, logo ASCII, atau karakter box-drawing Unicode yang lebarnya berbeda antar-terminal.
- Tanda `$` hanya dipakai di contoh perintah pada bantuan, tidak dicetak di output nyata.

## 8. Gerak

| Interaksi | Durasi | Easing | Catatan |
|---|---|---|---|
| Semua output | 0 ms | tidak ada | Tidak ada animasi, spinner, atau efek ketik |
| Menunggu `rotate` | 0 ms | tidak ada | Satu baris statis `INFO waiting for rotate response (max 10s)` bila TTY |
| Prompt `reset` | 0 ms | tidak ada | Prompt langsung tampil dan menunggu input |
| Prompt interaktif Windows | 0 ms | tidak ada | Prompt `wgshift> ` langsung tampil dan menunggu baris perintah |

`prefers-reduced-motion` tidak relevan di CLI; tidak ada gerak yang perlu dikurangi.

## 9. Komponen CLI

### Blok Bantuan & Penggunaan
- Anatomi S-01 (API-10, T-127). Tampilkan ringkasan fungsi, Usage, perintah per kelompok, opsi global dan contoh navigasi. Maksimal 36 baris dan 80 kolom. Jangan tampilkan ID internal atau bagian exit code.
- Bantuan per topik memakai ringkasan, Usage, subperintah atau opsi dan contoh yang relevan. Bantuan config set menjelaskan profil default, impor, prefix dan rotasi. Bantuan settings mengelompokkan opsi menurut fungsi dan menjelaskan wildcard, TTL serta cara menonaktifkan opsi. Bantuan lengkap tersedia lewat `wgshift help all`.
- States: normal; tanpa argumen menampilkan bantuan yang sama dengan `help` (exit 0); flag hilang (`error[invalid_config]` atau `error[invalid_route]` + usage singkat, exit 2); perintah tidak dikenal (`error[unknown_command]: unknown command "..."`, exit 2).
- Aturan: lebar ≤ 100 kolom; contoh memakai nilai nyata seperti `2001:db8:abcd:1200::/60`, bukan penanda sudut; tidak ada warna di blok bantuan; seluruh teks bantuan berbahasa Inggris.

### Baris Event Sesi (`daemon.log`)
- Anatomi: `time=... level=... event=...` diikuti field relevan; satu baris per event.
- Contoh: `time=2026-12-29T10:15:30Z level=INFO event=rotation_succeeded reason=auto old=2001:db8:abcd:1200:70b5:8305:9ec4:1b6/64 new=2001:db8:abcd:1201:e65c:5c0b:6632:77e4/64 next_index=2 duration_ms=412`.
- States: INFO (default), WARN (`recovery_needed`, `pool_exhausted` berulang), ERR (`route_remove_failed`, `route_add_failed`, `addr_add_failed`, `host_block_failed`, `cleanup_failed`).
- Aturan: warna hanya pada kata level; field dan nilai tetap polos; event dan nama field berbahasa Inggris sesuai PRD §15.

### Ringkasan Status & Tabel
- Anatomi: judul bagian, baris `label` dua spasi `nilai`; tabel route memakai header `dst`, `dev`, `via`, `metric`, `owner`; tabel block hosts memakai header `HOST`.
- States: kosong (pesan + contoh perintah; `config block list` tetap mencetak header `HOST` bila daftar kosong), terisi, error (`config_missing`), tanpa izin (`permission_denied`), domain (`running`, `stopped`, `recovery_needed`).
- Aturan: alamat IPv6 tidak pernah dipotong; nilai kosong ditulis `-`; angka rata kanan; kolom `owner` bernilai `session` untuk route milik sesi aktif/basi dan `config` untuk route dari profil konfigurasi; daftar host ditulis satu hostname per baris.

### Ringkasan `about`
- Anatomi: judul `wgshift`, lalu baris ringkasan `version`, `author`, `license`, `description` (format yang sama dengan ringkasan status).
- Contoh:
```
wgshift
  version           1.0.0
  author            zen-wistaria
  license           MIT
  description       IPv6 prefix rotation for WireGuard
```
- States: normal (exit 0) · metadata dari build via `-ldflags -X wgshift/internal/cli.Version=...` dan `-X wgshift/internal/cli.Author=...`, default `Version=0.1.0`, `Author=zen-wistaria`, `License=MIT` · tanpa UAC, tanpa admin, tanpa menyentuh config/state/jaringan.
- Aturan: polos tanpa warna/emoji, ASCII, lebar ≤ 100 kolom; versi rilis diambil dari tag `v*` tanpa awalan `v`.

### Blok Error
- Anatomi: baris pertama `error[kode]: message` di stderr; baris kedua opsional `hint` dengan titik dua yang sejajar dengan titik dua `error[kode]:` diikuti langkah perbaikan; lalu satu baris kosong; exit code 0/1/2.
- Contoh:
```
error[pool_exhausted]: all pool subnets are already used
hint                 : stop the session with "wgshift stop" then run "wgshift reset"

```
- States: validasi (exit 2), operasional (exit 1), izin (exit 1), timeout (exit 1), konflik (`run_active`, `rotate_in_progress`; exit 1).
- Aturan: tanpa stack trace; kode error selalu sama dengan PRD §10; warna destructive hanya pada awalan `error`, bukan seluruh paragraf; teks pesan dan hint berbahasa Inggris; baris kosong akhir wajib ada.

### Prompt Konfirmasi `reset`
- Anatomi: pertanyaan yang menyebut jumlah terpakai dan akibatnya, lalu `[y/N]`; jawaban `y`/`yes` (tidak peka huruf besar) melanjutkan, jawaban lain atau Enter membatalkan.
- Contoh: `Reset pool 3/16 used? All usage marks will be cleared. [y/N]`
- States: menunggu jawaban · batal (`Reset cancelled; pool remains 3/16`) · lanjut (`Pool reset: 0/16 used, next_index=0`) · non-TTY tanpa `--yes` (`error[confirmation_required]`, exit 2).
- Aturan: tidak ada dialog grafis; prompt hanya di TTY; `--yes` mencetak ringkasan yang sama tanpa prompt.

### Baris Tunggu & Hasil `rotate`
- Anatomi: bila TTY, satu baris `INFO waiting for rotate response (max 10s)`; lalu hasil `Rotation complete: 2001:db8:abcd:1201:e65c:5c0b:6632:77e4/64 (used 2/16, next_index=2)` atau blok error.
- States: sukses · tidak ada sesi (`not_running`) · sibuk (`rotate_in_progress`) · pool habis · timeout · tanpa izin.
- Aturan: tidak ada spinner; output pipa tidak memuat baris tunggu, hanya hasil atau error.

### Prompt Interaktif Windows (S-06)
- Anatomi: prompt `wgshift> ` di stdout (token `primary` bila warna aktif), satu baris perintah dibaca sampai Enter, lalu perintah dijalankan berurutan di jendela yang sama; perintah boleh diawali `wgshift `.
- Contoh:
```
wgshift> status
...
wgshift> exit
```
- States: kosong (baris kosong diabaikan) · progres (`start` membuka sesi background lalu kembali ke prompt; `stop` menghentikannya) · error (blok error tercetak, prompt tetap terbuka) · tanpa izin (UAC dibatalkan sebelum prompt -> `error[permission_denied]` exit 1) · keluar (`exit`/`quit`/EOF -> exit 0).
- Aturan: hanya aktif di Windows TTY tanpa argumen; argumen dengan spasi memakai kutip ganda atau tunggal; tidak ada banner, emoji, atau warna di luar token semantik; `NO_COLOR` dan `TERM=dumb` menghasilkan prompt polos.

### Jendela Elevated Windows (FR-014)
- Anatomi: perintah Windows yang membutuhkan admin dari proses non-admin diluncurkan ulang lewat UAC ke konsol baru; perintah satu-kali mencetak `Press Enter to close...` di stderr dan menunggu Enter sebelum jendela ditutup; proses asli mengembalikan exit code proses elevated.
- States: sukses · error validasi/operasional (jendela tetap menampilkan output sampai Enter) · UAC dibatalkan/gagal (pemanggil: `error[permission_denied]: administrator elevation was cancelled` atau `administrator elevation failed: ...`, exit 1) · sudah elevated (tanpa relaunch) · `help`/`version`/`about`/non-TTY tanpa argumen (tanpa UAC).
- Aturan: tanpa shell (`ShellExecuteExW` verb `runas`); output perintah elevated tetap di jendela baru dan tidak mengikuti redirection stdout/stderr pemanggil non-admin; prompt interaktif Windows tidak memakai hold perintah satu-kali karena jendelanya sudah persisten.

### Pemilih / Combobox
- Tidak berlaku: CLI tidak memiliki elemen pemilih; semua masukan lewat flag dan argumen. Nilai interface berasal dari nama file `--wg-config` atau flag persiapan `--interface` dan divalidasi terhadap daftar interface OS saat `start`; semua route memakai interface tersebut sehingga `config route add/remove` tidak memakai `--dev`.

## 10. Spesifikasi Permukaan CLI

Perubahan 0.25 (FR-020). S-04 menampilkan status interface WireGuard, jumlah peer, endpoint, handshake UTC, keepalive dan penghitung byte bila sesi aktif dapat dibaca. Tampilkan tanda hubung untuk handshake yang belum terjadi. Jangan tampilkan kunci.

Perubahan 0.24 (FR-012/019). S-01 mempertahankan config block dan menambah `config map add --host app.example --ip 2001:db8::1`, `config map remove --host app.example [--ip 2001:db8::1]` dan `config map list` (tabel HOST dan IP, header saja saat kosong). S-02 mengaktifkan proxy DNS lokal hanya untuk profil dengan aturan. Blok IPv4 mengembalikan NODATA. Alamat IPv4 dan IPv6 dapat dipetakan terpisah. Kegagalan aktivasi memakai host_block_failed. Sesi baru tidak menulis hosts.

Perubahan 2026-12-30 (FR-018). S-01 menampilkan `WireGuard` dengan nilai `imported` atau `not imported`, tanpa path sumber atau isi. Gunakan `config set --wg-config <file.conf>` untuk impor atau mengganti interface. S-02 menolak profil tanpa impor dengan petunjuk impor. Sesi menunggu tunnel dan interface aktif sebelum konfigurasi IPv6. Stop menunggu pembersihan sesi lalu pemutusan tunnel. Kegagalan memakai blok error standar.

Di Windows, permukaan S-01 sampai S-05 yang membutuhkan admin diminta elevasi UAC lebih dulu sesuai FR-014; surface S-06 adalah prompt interaktif setelah double-click.

### S-01 Konfigurasi — `config set|show|use|profiles|route add|remove|list|block add|remove|list`
- **Tujuan / aksi utama:** operator memilih/mengisi profil, route persisten, daftar block hosts IPv4, dan pemicu rotasi token OpenCode; `config show` menampilkan nilai tersimpan. `config set --profile <name>` membuat atau memperbarui profil tersebut sekaligus menjadikannya profil default terpilih; `config use <name>` memilih profil yang sudah ada sebagai default dan `config use` tanpa nama menampilkan default (`Default profile: <name>` atau `Default profile: none`). `config profiles list` menampilkan tabel `PROFILE`/`DEFAULT`/`CONFIG` berisi profil lama dan profil kosong dengan default ditandai `yes`; tidak membutuhkan profil terpilih. Semua perintah tanpa `--profile` memakai profil default terpilih; `--profile` hanya diterima `config set`. Profil `default` memakai akar direktori data, profil bernama memakai `<data-dir>/profiles/<name>`. Setiap keluaran config menampilkan `Profile: <nama>` (ringkasan config juga menampilkan `Config: <path>`). Route mengikuti nama interface dari file impor. `config route add` dan `config block add` mensyaratkan config sudah ada; `--dst` dan `--host` menerima daftar dipisah koma (spasi di sekitar koma diabaikan), seluruh daftar ditolak tanpa perubahan bila satu entri tidak valid atau duplikat; `config route add` memakai `Routes added:` saat lebih dari satu route dan `config block add` memakai `Hosts blocked: a, b` saat lebih dari satu host. Block hosts memfilter DNS selama sesi aktif (lihat S-02). Flag token: `--auto-rotate-tokens[=true|false]` dan `--token-threshold <N>m` (bilangan bulat positif dalam juta token; `15m` = 15.000.000, `1000m` = 1.000.000.000). `--interval` opsional dengan default `0` (rotasi berbasis waktu nonaktif) agar tidak bentrok dengan pemicu token; `--prefix` adalah blok IPv6 yang di-route ke host yang subnet-subnetnya menjadi pool rotasi.
- **Tata letak:**
```
$ wgshift config set --profile work --prefix 2001:db8:abcd:1200::/60 \
    --loopback-prefix 64 --wg-config wg0.conf
Saving config...
Profile: work
Config: /var/lib/wgshift/profiles/work/config.json

  prefix            2001:db8:abcd:1200::/60
  loopback prefix   /64
  pool size         16 subnets
  interface         wg0
  WireGuard         imported
  interval          10m0s
  token rotate      true
  token threshold   15m
  routes            1
  blocked hosts     1

$ wgshift config show
Profile: work
Config: /var/lib/wgshift/profiles/work/config.json

  prefix            2001:db8:abcd:1200::/60
  ...

$ wgshift config use default
Default profile: default
$ wgshift config use
Default profile: default

$ wgshift config profiles list
PROFILE  DEFAULT  CONFIG
default  yes      saved
work     no       pending

$ wgshift config route list
Profile: work

DST              DEV   VIA         METRIC  OWNER
::/0             wg0   fe80::1     100     config

$ wgshift config block add --host fb.com
Profile: work
Host blocked: fb.com
$ wgshift config block add --host fb.com,abc.com
Profile: work
Hosts blocked: fb.com, abc.com
$ wgshift config route add --dst 2001:db8::/48,2001:db8:1::/48
Profile: work
Routes added:
  dst               2001:db8::/48
  dev               wg0
  via               -
  metric            -

  dst               2001:db8:1::/48
  dev               wg0
  via               -
  metric            -
$ wgshift config block list
Profile: work

HOST
fb.com
$ wgshift config block remove --host fb.com
Profile: work
Host unblocked: fb.com
```
- **Hierarki:** 1) profil terpilih dan ringkasan config, 2) tabel route atau daftar host, 3) pesan error dan baris `hint:`.
- **Komponen:** ringkasan status, tabel route, tabel block hosts dan pemetaan DNS, blok error, bantuan flag.
- **Konten realistis:** profil `work`, prefix `2001:db8:abcd:1200::/60` (16 subnet `/64`), interface `wg0`, route `::/0 dev wg0 via fe80::1 metric 100`, host `fb.com`.
- **States:** kosong (tanpa profil terpilih: `profile_required` + contoh `config set --profile <name>`; profil ada tanpa config: `config_missing`; `config route add` dan `config block add` juga menolak sebelum config ada; `config block list` kosong tetap mencetak header `HOST`) · loading (baris `Saving config...` lalu hasil) · error (`profile_required`, `invalid_config`, `invalid_route`, `route_exists`, `route_not_found`, `route_limit`, `pool_in_use`, `invalid_host`, `host_exists`, `host_not_found`, `host_limit`, `config_missing`) · no-permission (`permission_denied`) · domain (config valid, 64 route, 64 host, nama profil maksimal 32 karakter).
- **Responsif:** pada 80 kolom tabel route membungkus per baris; pada 120 kolom tetap satu baris per route; hostname tidak dipotong.
- **FRs:** FR-001, FR-002, FR-006, FR-012, FR-013, FR-014, FR-017.
- **Catatan `config profiles`:** direktori data kosong hanya mencetak header `PROFILE  DEFAULT  CONFIG`. Direktori tanpa `config.json` maupun penanda atau nama tidak valid tidak ditampilkan; urutan abjad.

### S-02 Sesi background — `start` / `stop`
- **Tujuan / aksi utama:** `start` (tanpa `--profile`) menjalankan sesi background untuk profil default terpilih yang menghapus route default `::/0`, `::/1`, dan `8000::/1` yang sudah ada di interface WireGuard, memasang route dari config (termasuk `::/0` bila dikonfigurasi) dan alamat, mengaktifkan aturan DNS lokal, merotasi sesuai interval dan ambang token OpenCode (`opencode stats --days 1 --json` tiap 30 detik saat `token rotate true`; `token_tier` tersimpan di `PoolState` sehingga saat `start` kelipatan ambang yang terlewati selama sesi tidak aktif dikejar dengan rotasi), dan mencatat semua event ke `daemon.log` di direktori profil; `stop` menghentikan sesi profil default terpilih lewat kanal kontrol dan menunggu cleanup. Saat stop, wgshift melepas aturan DNS, alamat dan route milik sesi sebelum menghentikan tunnel. Setiap profil memiliki config, state, session, lock, kanal kontrol, dan log sendiri; `--profile` ditolak pada `start` dan `stop`.
- **Tata letak:**
```
$ sudo wgshift start
Session started in background
Profile: work
Log: /var/lib/wgshift/profiles/work/daemon.log
$ sudo wgshift stop
Session stopped
```
Isi `daemon.log` mengikuti format baris event sesi:
```
time=2026-12-29T10:00:00Z level=INFO event=session_started pid=4821 prefix=2001:db8:abcd:1200::/60
time=2026-12-29T10:00:00Z level=INFO event=session_ready active=2001:db8:abcd:1200:70b5:8305:9ec4:1b6/64 prefix_len=64 used=1/16
time=2026-12-29T10:10:00Z level=INFO event=rotation_succeeded reason=auto old=2001:db8:abcd:1200:70b5:8305:9ec4:1b6/64 new=2001:db8:abcd:1201:e65c:5c0b:6632:77e4/64 next_index=2 duration_ms=388
time=2026-12-29T10:15:00Z level=INFO event=rotation_succeeded reason=token old=2001:db8:abcd:1201:e65c:5c0b:6632:77e4/64 new=2001:db8:abcd:1202:2a1b:9c3d:4e5f:6a7b/64 next_index=3 duration_ms=401
time=2026-12-29T10:16:00Z level=WARN event=token_stats_failed error_code=token_stats_failed message="opencode stats: executable file not found in %PATH%"
time=2026-12-29T10:18:00Z level=INFO event=cleanup_completed removed_address=2001:db8:abcd:1202:2a1b:9c3d:4e5f:6a7b/64 removed_routes=1 removed_hosts=1 remaining_routes=0
```
- **Hierarki:** 1) hasil `start`/`stop` atau kode error, 2) baris event di `daemon.log`, 3) ringkasan cleanup.
- **Komponen:** pesan started/stopped, path log, baris event di `daemon.log`, blok error.
- **Konten realistis:** prefix `/60` berisi 16 subnet `/64`, interval `10m0s`, alamat aktif `2001:db8:abcd:1201:e65c:5c0b:6632:77e4/64`. Stop→start memakai ulang alamat aktif yang sama tanpa menaikkan `next_index`; rotasi berikutnya memakai alamat berikutnya.
- **States:** kosong (`profile_required`, `config_missing`) · loading/progres (handshake `start` ≤ 30 detik, `stop` ≤ 15 detik; event `session_started`, `rotating`, `stopping`) · error (`profile_required`, `invalid_config` bila `--profile`, `route_remove_failed`, `route_add_failed`, `addr_add_failed`, `host_block_failed`, `run_active`, `state_mismatch`, `cleanup_failed`, `start_failed`, `not_running`, `timeout`) · no-permission (`permission_denied`) · domain (`recovery_needed`, `pool_exhausted`).
- **Responsif:** baris event di `daemon.log` tetap satu record `key=value`; output `start`/`stop` singkat dan tidak membungkus; tidak ada progress bar.
- **FRs:** FR-003, FR-004, FR-005, FR-006, FR-007, FR-008, FR-011, FR-012, FR-013, FR-014, FR-015, FR-017.

### S-03 Rotasi Manual — `rotate`
- **Tujuan / aksi utama:** meminta satu rotasi ke sesi aktif dan menampilkan hasil akhir.
- **Tata letak:**
```
$ wgshift rotate
INFO waiting for rotate response (max 10s)
Rotation complete: 2001:db8:abcd:1201:e65c:5c0b:6632:77e4/64 (used 2/16, next_index=2)
```
- **Hierarki:** 1) hasil alamat baru atau kode error, 2) baris tunggu bila TTY, 3) baris `hint:` perbaikan.
- **Komponen:** baris tunggu, output hasil, blok error.
- **Konten realistis:** sukses `2001:db8:abcd:1201:e65c:5c0b:6632:77e4/64`; gagal `error[not_running]: no active session`.
- **States:** kosong (tidak ada sesi, `not_running`) · loading/progres (baris tunggu ≤ 10 detik) · error (`pool_exhausted`, `timeout`, `shutting_down`) · no-permission (`permission_denied`) · domain (`rotate_in_progress`).
- **Responsif:** baris tunggu hanya untuk TTY; output pipa hanya berisi hasil atau error.
- **FRs:** FR-005, FR-006, FR-008, FR-014, FR-017.

### S-04 Status — `status`
- **Tujuan / aksi utama:** melihat ringkasan read-only profil default terpilih, config, sesi, pool, dan route.
- **Tata letak:**
```
$ wgshift status
Config
  profile           default
  prefix            2001:db8:abcd:1200::/60
  loopback prefix   /64
  pool size         16 subnets
  interface         wg0
  WireGuard         imported
  interval          10m0s
  token rotate      true
  token threshold   15m

Session
  state             running
  pid               4821
  active            2001:db8:abcd:1201:e65c:5c0b:6632:77e4/64
  pool used         2/16
  recovery          none

Routes
  dst     dev   via       metric  owner
  ::/0    wg0   fe80::1   100     session
```
- **Hierarki:** 1) status sesi dan alamat aktif, 2) pemakaian pool, 3) tabel route.
- **Komponen:** ringkasan status, tabel route, blok error.
- **Konten realistis:** status `running`, `stopped`, atau `recovery_needed`; alamat aktif `-` saat stop di tabel status (meski `active_address` disimpan di state untuk dipakai ulang); pool `2/16`.
- **States:** kosong (`profile_required`, `config_missing`) · loading/progres (tidak ada; read-only) · error (`profile_required`, `config_missing`, `permission_denied`) · no-permission (`permission_denied`) · domain (`running`, `stopped`, `recovery_needed`).
- **Responsif:** tabel route membungkus di 80 kolom; alamat IPv6 tidak dipotong.
- **FRs:** FR-006, FR-009, FR-011, FR-013, FR-014, FR-017.

### S-05 Reset — `reset`
- **Tujuan / aksi utama:** mengosongkan tanda pool setelah konfirmasi dan pembersihan sisa sesi basi (termasuk entri block hosts milik sesi).
- **Tata letak:**
```
$ wgshift reset
Reset pool 3/16 used? All usage marks will be cleared. [y/N] y
Pool reset: 0/16 used, next_index=0
```
- **Hierarki:** 1) pertanyaan konfirmasi dengan jumlah terpakai, 2) hasil reset, 3) error dan baris `hint:`.
- **Komponen:** prompt konfirmasi, ringkasan hasil, blok error.
- **Konten realistis:** sebelum `3/16`, sesudah `0/16`; bila sesi aktif: `error[run_active]: a session is still active`.
- **States:** kosong (`0/16`, tetap minta konfirmasi kecuali `--yes`) · loading/progres (menunggu input; membersihkan sisa sesi) · error (`confirmation_required`, `cleanup_failed`) · no-permission (`permission_denied`) · domain (`run_active`, sukses, batal).
- **Responsif:** prompt hanya di TTY; `--yes` di mode non-interaktif tidak mencetak prompt; output batal tetap satu baris.
- **FRs:** FR-006, FR-010, FR-011, FR-014, FR-017.

### S-06 Prompt Interaktif Windows — `wgshift.exe` tanpa argumen
- **Tujuan / aksi utama:** menjalankan perintah CLI berulang kali di jendela elevated yang dibuka lewat double-click atau pemanggilan tanpa argumen di TTY Windows.
- **Tata letak:**
```
$ wgshift.exe
wgshift> status
...
wgshift> exit
```
- **Gulir:** Batasi bagian bawah buffer konsol khusus pada prompt terakhir selama menunggu input. Gulir ke atas tetap menampilkan riwayat.
- **Hierarki:** 1) prompt `wgshift> `, 2) output perintah (ringkasan, event, atau blok error), 3) prompt berikutnya sampai `exit`/`quit`/EOF.
- **Komponen:** prompt interaktif Windows, blok bantuan, ringkasan status, blok error, pesan `start`/`stop`, event `daemon.log`.
- **Konten realistis:** prompt `wgshift> `; perintah `version`, `about`, `help`, `status`, `config show`, `start`, `stop`, `rotate`, `reset`, `exit`.
- **States:** kosong (baris kosong diabaikan) · progres (`start` membuka sesi background lalu kembali ke prompt; `stop` menghentikannya) · error (blok error tercetak dan prompt tetap terbuka) · no-permission (UAC dibatalkan sebelum prompt -> `permission_denied` exit 1) · domain (`exit`/`quit`/EOF keluar 0).
- **Responsif:** prompt pada Windows TTY tanpa argumen atau melalui shell di TTY Windows dan Linux; input berbaris, mendukung kutip untuk argumen berspasi; output memakai aturan lebar dan pembungkusan yang sama dengan perintah biasa.
- **FRs:** FR-006, FR-014.

## 11. Konten & Gaya Bahasa

- Suara: ringkas, faktual, operator-ke-operator. Sapa pengguna dengan "Anda" hanya di pesan yang butuh sapaan; instruksi ditulis imperatif.
- Perintah dan flag: verb-first (`config set`, `config route add`, `config block add`, `reset --yes`).
- Seluruh output CLI, pesan error, hint, dan teks bantuan memakai bahasa Inggris; dokumen (PRD/DESIGN/TASKS) dan komentar kode tetap Bahasa Indonesia.
- Error: apa yang terjadi + langkah berikutnya, dalam format `error[kode]: message` lalu baris `hint` yang titik duanya sejajar dengan titik dua `error[kode]:`, diakhiri satu baris kosong. Contoh: `error[run_active]: a session is still active` lalu `hint             : stop the session with "wgshift stop" then retry this command` dan satu baris kosong.
- Empty state: jelaskan isi yang kosong + satu perintah contoh yang dapat disalin dalam bahasa Inggris. Contoh untuk route kosong: `No routes yet. Add one: wgshift config route add --dst ::/0` (dev mengikuti interface config). Block hosts memakai hostname DNS huruf kecil persis (tanpa wildcard subdomain) dan hanya memblokir IPv4 selama sesi aktif.
- Istilah mengikuti glosarium PRD §22: `prefix routed`, `pool`, `alamat aktif`, `next_index`, `sesi aktif`, `reset`, `rekonstruksi` tidak dipakai; gunakan `rekonsiliasi`.
- Nilai status dan event memakai nama Inggris dari PRD (`running`, `stopped`, `recovery_needed`, `rotation_succeeded`, `pool_exhausted`); seluruh kalimat penjelas juga berbahasa Inggris.
- Tidak ada tanda seru, emoji, atau bahasa pemasaran.

## 12. Daftar Periksa Aksesibilitas

- [x] Semua pasangan teks yang dikirim ke terminal ≥ 4.5:1 di mode terang dan gelap (lihat §3).
- [x] Status tidak pernah disampaikan hanya dengan warna; selalu ada label teks.
- [x] Mode `NO_COLOR` dan non-TTY menghasilkan teks polos tanpa escape ANSI; semua informasi tetap ada.
- [x] Output biasa linear dan dapat dibaca pembaca layar. Watch mendukung --once untuk pembaca layar.
- [x] Prompt `reset` memakai default aman `N`; jawaban kosong membatalkan; prompt hanya di TTY.
- [x] Prompt interaktif Windows tidak memiliki batas waktu input; `exit`/`quit` dan EOF selalu tersedia; output tanpa warna tetap terbaca; error tidak menutup prompt.
- [x] Pesan UAC dibatalkan memakai format `error[permission_denied]` dan exit code 1 yang sama dengan error izin lain.
- [x] Semua perintah dapat dijalankan hanya dengan keyboard; tidak ada batas waktu input.
- [x] Kode error dan exit code konsisten dengan PRD §10; kesalahan dapat disalin apa adanya.
- [ ] Fokus visual, target sentuh 24/44 px, dan pembaca layar peramban: N/A untuk CLI native.
- [ ] Mode gerak dikurangi: N/A karena tidak ada animasi.

## 13. Catatan Implementasi

- **Token warna:** [tokens-terminal.json](tokens-terminal.json) dihasilkan dari `python scripts/styles.py export terminal --format json`; pemetaan ANSI dan aturan TTY/`NO_COLOR` diimplementasikan di `internal/cli/style.go`.
- **Pemetaan komponen:** fungsi render internal di `internal/cli/render.go` (event log, blok error, ringkasan, tabel, prompt) tanpa library UI pihak ketiga; `log/slog` untuk event sesi; editor file hosts OS di `internal/runner/hosts.go` diakses lewat interface `Runner.BlockHost`/`UnblockHost`; elevasi Windows dan prompt interaktif di `internal/cli/entry_windows.go`, `internal/cli/interactive.go`, `internal/cli/entry_other.go`.
- **Aturan warna:** jangan memakai nilai hex langsung di kode tampilan; gunakan token semantik di atas. Jangan menambah warna atau emoji tanpa memperbarui DESIGN.md dan menjalankan ulang `contrast_check.py`.
- **Output polos:** deteksi TTY memakai `os.File.Stat` (`ModeCharDevice`); jalur non-TTY tidak boleh menulis byte escape. `x/term` tidak ditambahkan.
- **Elevasi Windows:** `ShellExecuteExW` dipanggil lewat lazy proc `shell32.dll` (`x/sys/windows`, tanpa dependensi baru) dengan verb `runas`; argumen di-escape `windows.EscapeArg`; tanpa shell. `help`/`version`/`about` dan pemanggilan non-TTY tanpa argumen melewati elevasi.
- **Jendela konsol Windows:** proses background memakai `DETACHED_PROCESS|CREATE_NEW_PROCESS_GROUP` + `HideWindow`; child process `netsh` (`internal/runner/netsh_windows.go`) dan `opencode stats` (`internal/daemon/hide_window_windows.go`) memakai `CREATE_NO_WINDOW` + `HideWindow` agar tidak memunculkan jendela konsol saat `start` atau polling token.
- **Metadata build & rilis:** `Version`, `Author`, dan `License` ada di `internal/cli/cli.go`; build mengisi `Version`/`Author` lewat `-ldflags -X`; workflow `.github/workflows/release.yml` terpicu tag `v*`, mengambil versi dari tag tanpa awalan `v` dan author dari variabel repository `AUTHOR` (fallback `zen-wistaria`), lalu menerbitkan GitHub Release dengan tiga binary target dan `SHA256SUMS`. Lisensi proyek MIT di `LICENSE`.
- **Pratinjau:** tidak ada `style-preview.html`; pratinjau adalah menjalankan perintah CLI di terminal nyata.
- **CLI visual QA** (setelah kode tampilan berubah):
  - [ ] Jalankan semua perintah di Windows Terminal, `cmd`, PowerShell, dan terminal Linux pada lebar 80 dan 120 kolom; tidak ada alamat IPv6 terpotong atau tabel rusak.
  - [ ] Jalankan dengan `NO_COLOR=1` dan pipa (`wgshift status | cat`); 0 byte escape ANSI di output.
  - [ ] Periksa setiap kode error di PRD §10: format `error[kode]:`, titik dua baris `hint` sejajar titik dua `error[kode]:`, baris kosong di akhir blok, dan exit code sesuai.
  - [ ] Periksa event sesi dapat dibaca sebagai pasangan `key=value` dan cocok dengan nama event PRD §15.
  - [ ] Periksa kontras warna di tema terminal terang dan gelap terhadap laporan §3.
  - [ ] Periksa `reset` interaktif: `n`, Enter, `y`, dan `yes` berperilaku benar; `--yes` tidak menampilkan prompt.
  - [ ] Periksa output `rotate` saat sesi tidak aktif, sukses, dan timeout; tidak ada spinner atau baris tunggu di output pipa.
  - [ ] Di Windows non-admin: `wgshift.exe status` meminta UAC, jendela elevated menampilkan output lalu `Press Enter to close...`; batalkan UAC -> `error[permission_denied]` exit 1; `wgshift.exe help`/`version`/`about` tanpa UAC.
  - [ ] Double-click `wgshift.exe`: UAC lalu prompt `wgshift> `; uji `help`, `about`, `status`, error perintah, `reset` (y/n), `start` + `stop`, `exit`.
- **UI-1 (top loading bar), UI-2 (dialog konfirmasi peramban), dan Select/Combobox:** tidak berlaku untuk CLI native; navigasi halaman dan elemen peramban tidak ada di produk ini.


## v1.3.0
S-01 mencakup help untuk doctor, config, pool, history, autostart, tray, backup, restore dan update. S-02 menampilkan alamat rotasi acak tanpa opsi tambahan. S-04 mencantumkan jumlah subnet terpakai, riwayat terbaru lebih dulu dan hasil diagnosis OK/WARN/ERR. Menu tray Windows memakai label ASCII dan perintah CLI yang sama.

FR-024. Bantuan `backup [directory|file]` menjelaskan Documents, nama otomatis dan risiko kunci tanpa enkripsi. Setelah berhasil, tampilkan `Private backup created: <path absolut>` tanpa isi file.

FR-025. S-01 menampilkan contoh daftar domain persis dan wildcard di bantuan config set. S-04 menampilkan rute /128 dinamis dari sesi. Jangan mencetak nama kueri DNS dalam log pembaruan.

FR-026. S-01 mengarahkan pengguna ke config set, show, unset dan perintah daftar. Tampilkan nama perintah untuk melihat daftar lengkap jika ringkasan hanya menampilkan jumlah. Bantuan memuat contoh pelepasan opsi dan penghapusan satu aturan maupun seluruh daftar.

FR-025 AC5. S-02 tetap menampilkan sesi berhasil dimulai saat AAAA belum tersedia. Bantuan start dan config domain menjelaskan percobaan ulang otomatis. Catat WARN `domain_pending` dengan `domain_lookup_failed` atau `domain_no_aaaa` saat masalah muncul dan INFO `domain_ready` saat pulih, tanpa nama DNS. S-04 menampilkan rute setelah terpasang.

FR-029. Bantuan menyebut empat daftar yang bisa diubah saat sesi aktif. S-01 mengonfirmasi perubahan setelah daemon menerapkannya dan memberi kode error bila gagal.

FR-024 (T-137). S-01 menampilkan nama file bernomor, lalu meminta nomor dan nama profil bila belum diberikan. Jangan tampilkan isi backup.

FR-026 (T-138). Tampilkan hanya jalur config untuk konfigurasi. Bantuan pool status mengarahkan perubahan pengecualian ke config blacklist.

FR-021 (T-139). Config show memisahkan waktu rotasi dan reset dalam waktu lokal. Bantuan memberi contoh cara mengatur dan menonaktifkan keduanya.

FR-022 (T-140). Config show dan bantuan perintah menandai kedua jadwal sebagai waktu lokal.

FR-017 (T-141). Daftar profil menunjukkan pending sebelum config set pertama dan saved setelahnya. Add menampilkan arahan untuk menyelesaikan konfigurasi.

FR-030 (T-142). S-04 mengizinkan pembaruan di tempat khusus watch pada terminal VT. Mode polos tetap linear.

FR-031 (T-143). route list mengelompokkan IP menurut domain, terurut, termasuk keadaan kosong.

FR-032 (T-144). S-04 memisahkan sumber, jenis record, status dan alamat. Beri tahu pengguna bahwa lookup juga meminta nama terblokir ke upstream.

FR-033 (T-145). S-04 laporan per IP membedakan hasil pemeriksaan rute dan uji TCP opsional.

FR-034 (T-146). Tampilkan nama sumber dan tujuan tanpa kunci. Ingatkan agar tidak mengaktifkan salinan secara bersamaan.

FR-035 (T-147). Bantuan menjelaskan batasan direktori akar default dan sintaks rename.

FR-036 (T-148). Tampilkan nilai lama dan baru dengan tanda minus dan plus. Nilai sensitif hanya diberi label changed (hidden).

FR-037 (T-149). S-06 memperbolehkan penyuntingan baris aktif dengan keyboard. Tab ambigu menampilkan pilihan. Prompt memakai token primary saat pertama tampil dan setiap kali baris digambar ulang, termasuk setelah Tab dan navigasi riwayat. Teks perintah memakai warna terminal. Perintah history tetap untuk alokasi IPv6.

FR-038 (T-150). Di S-06, clear atau cls membersihkan layar dan mengembalikan prompt ke kiri atas. Editor menjalankan clear dan cls sebelum ukuran buffer konsol Windows dipulihkan. Panah atas tetap memanggil perintah sebelumnya. Ctrl+L mempertahankan draf dan kursor. TTY polos menggulir satu layar penuh dengan baris kosong. Pipa tidak mendapat karakter kontrol.

FR-024 (T-151). S-01 menjelaskan update --apply. Tampilkan versi terpasang dan terbaru, jenis instalasi, verifikasi dan hasil. Saat paket tidak dikenali, jelaskan cara memperbarui secara manual. Prompt ditutup hanya setelah upgrade berhasil.

FR-017 (T-153). Jika profil terpilih sedang aktif, perpindahan menghasilkan error[run_active] dengan saran menjalankan wgshift stop. Help config use, profiles add dan set menjelaskan prasyarat ini.

FR-035 (T-154). Help rename menjelaskan pemakaian kembali nama lama serta penyimpanan log yang tertinggal. Tolak tujuan yang berisi profil atau berkas lain.
