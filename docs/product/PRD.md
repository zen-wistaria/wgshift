# wgshift — Product Requirements Document

| Field | Nilai |
|---|---|
| Versi | 1.3.0 |
| Status | Dalam review |
| Pemilik | Pemilik proyek (operator jaringan) |
| Reviewer | Pemilik proyek, agen implementasi |
| Terakhir diperbarui | 2026-12-31 |
| Target rilis | v1.3.0 |
| Bahasa dokumen | Bahasa Indonesia (ID teknis, nama file, dan output/error CLI dalam bahasa Inggris) |

## 1. Ringkasan

- **Apa:** CLI Go untuk memakai prefix IPv6 yang di-route WireGuard sebagai pool alamat, memasang satu alamat aktif di interface WireGuard (`E-01.interface`), dan merotasinya secara terjadwal atau manual.
- **Untuk siapa:** Operator mesin Windows/Linux yang memiliki konfigurasi WireGuard dan menerima route IPv6 (contoh `/60`).
- **Masalah:** Mengganti alamat IPv6 keluar dari prefix routed dan mencatat mana yang sudah dipakai dilakukan manual, sehingga rawan memakai ulang alamat dan lupa membersihkan route. Kebutuhan operator: cukup menyebut prefix utama (mis. `/60`) dan panjang prefix loopback (mis. `/64`), lalu setiap rotasi berpindah ke subnet berikutnya di dalam blok tersebut.
- **Hasil yang diharapkan:** Rotasi manual selesai ≤ 3 detik p95 (M-1), ≥ 99% rotasi terjadwal berhasil tanpa intervensi selama pilot (M-2), dan 0 alamat/route/aturan DNS milik aplikasi tertinggal setelah penghentian normal (M-3).
- **Lingkup Fase 1:** Profil persisten dengan profil bernama dan profil default tersimpan, route persisten dan block hosts IPv4 yang ditambahkan saat `start` dan dilepas saat berhenti, pool subnet acak, rotasi otomatis berbasis interval dan ambang token OpenCode, rotasi manual, `status`, `reset`, rekonsiliasi sesi basi, serta elevasi UAC otomatis dan prompt interaktif Windows untuk double-click.

## 2. Masalah & Bukti

| | |
|---|---|
| Siapa yang mengalami | Operator yang mengelola koneksi keluar IPv6 di mesin Windows/Linux dengan prefix routed dari server WireGuard |
| Cara saat ini | Menjalankan perintah `ip` atau `netsh` manual untuk memasang alamat di interface WireGuard, menambah route, dan mencatat alamat terpakai di catatan terpisah |
| Biaya masalah | Estimasi 3–5 menit per rotasi manual dan risiko alamat terpakai ulang tanpa disadari (estimasi, A-1) |
| Bukti | Brief pemilik proyek 2026-12-29; belum ada pengukuran lapangan atau wawancara tambahan |
| Kenapa sekarang | Prefix routed (mis. `/60` berisi 16 subnet `/64`) menyediakan banyak subnet, tetapi memilih, memasang, dan menandai pemakaian secara manual tidak dapat diulang dengan konsisten di Windows dan Linux |

## 3. Pengguna, Peran & Pekerjaan

| ID | Peran / persona | Konteks | Pekerjaan utama | Masalah sekarang | Bukti |
|---|---|---|---|---|---|
| P-1 | Operator (admin/root) | Terminal Windows 10/11 atau Linux di mesin yang sudah dipasangi WireGuard; menjalankan CLI saat perlu mengubah egress IPv6 | Mengatur prefix, route, dan interval; menjalankan sesi; memicu rotasi; memeriksa status; mereset pool | Langkah manual berulang dan tidak ada catatan terpakai yang dapat dipercaya | Brief 2026-12-29; proto-persona |
| P-2 | Pengguna lokal non-admin | Akun terminal biasa di mesin yang sama | Melihat versi/bantuan; membaca `status` bila file state dapat dibaca | Tidak boleh mengubah konfigurasi jaringan | Proto-persona (asumsi) |

## 4. Tujuan, Non-tujuan & Metrik Keberhasilan

### Tujuan
| ID | Tujuan |
|---|---|
| G-1 | Satu alamat IPv6 dari prefix routed terpasang di interface WireGuard (`E-01.interface`) dan dipakai untuk koneksi keluar tanpa langkah manual per rotasi |
| G-2 | Setiap subnet pool dipakai paling banyak sekali di antara dua `reset`, dan pemakaiannya bertahan lintas restart |
| G-3 | Route yang dikonfigurasi ditambahkan saat `start` dan dilepas kembali saat sesi berhenti, tanpa mengganggu route lain |
| G-4 | Perilaku yang sama dapat dipakai di Windows dan Linux dengan kode error dan exit code yang konsisten |
| G-5 | Host dalam `blocked_hosts` gagal di-resolve untuk IPv4 selama sesi aktif dan aturan DNS milik wgshift dilepas otomatis saat stop, rollback, rekonsiliasi, atau reset |
| G-6 | Rotasi otomatis juga dipicu saat total token OpenCode harian mencapai kelipatan ambang yang dikonfigurasi (mis. 15m, 30m, 45m) sampai pool habis |

### Non-tujuan
| ID | Tidak dikerjakan | Alasan / target fase |
|---|---|---|
| NG-1 | Mengelola server, membuat kunci atau memasang software WireGuard | FR-018 memakai satu konfigurasi klien yang sudah disediakan operator |
| NG-2 | Proxy trafik aplikasi, TUN, SOCKS, atau binding socket per aplikasi | Fase 1 mengandalkan source address selection OS dengan alamat aktif terpasang di interface WireGuard; dievaluasi ulang bila Q-2 menunjukkan perlu |
| NG-3 | Rotasi berdasarkan kuota byte jaringan | FR-022 menyediakan pemantauan dan pemulihan opsional |
| NG-4 | Multi-pengguna, API multi-pengguna, atau orkestrasi beberapa sesi sekaligus | Profil bernama didukung lokal untuk beberapa akun WireGuard dengan satu profil default aktif; evaluasi orkestrasi Fase 2 |
| NG-5 | GUI penuh dan dukungan macOS/BSD | FR-024 menambahkan tray Windows dan layanan Windows/Linux |
| NG-6 | Pemakaian ulang tanpa persetujuan | Recycle harus diaktifkan secara eksplisit atau operator menjalankan reset |
| NG-7 | Pemblokiran DNS IPv6 | FR-023 memfilter A untuk nama persis dan wildcard. AAAA tetap tersedia |

### Metrik keberhasilan
| ID | Metrik | Jenis | Baseline | Target | Cara ukur |
|---|---|---|---|---|---|
| M-1 | Waktu dari permintaan rotasi manual sampai alamat baru terpasang | Utama | 3–5 menit manual (estimasi, A-1) | ≤ 3 detik p95 | Selisih timestamp penerimaan permintaan dan konfirmasi di 50 rotasi uji |
| M-2 | Rotasi terjadwal berhasil tanpa intervensi manual selama pilot 7 hari | Utama | 0% (belum ada otomatisasi) | ≥ 99% dari rotasi terjadwal | Hitung event `rotation_succeeded` dibagi `rotation_succeeded` + `rotation_failed` beralasan `auto` |
| M-3 | Alamat, route, atau aturan DNS milik aplikasi tersisa setelah penghentian normal | Guardrail | Tidak diketahui | 0 dalam 20 siklus start-stop | Inspeksi tabel alamat/route OS dan file hosts setelah tiap siklus |

## 5. Lingkup & Rencana Rilis

| Fase | Tujuan fase | FR yang termasuk | Kriteria selesai |
|---|---|---|---|
| Fase 0 — Walking skeleton | Membuktikan operasi alamat/route di Windows dan Linux lalu menjalankan alur inti `config` → `start` → `stop` | FR-001, FR-002, FR-003, FR-004, FR-005, FR-006 | Spike Windows/Linux lulus untuk `/62` dan `/64`; `start` menambah route + alamat pertama di mesin uji dengan WireGuard nyata; Ctrl+C membersihkan keduanya; CI unit lulus di Windows dan Linux |
| Fase 1 — MVP | Melengkapi rotasi otomatis/manual, pemicu token OpenCode, status, reset, pemulihan sesi basi, block hosts IPv4, UAC otomatis dan prompt interaktif Windows, serta profil bernama dengan default tersimpan | FR-007, FR-008, FR-009, FR-010, FR-011, FR-012, FR-013, FR-014, FR-017 | Pilot 7 hari di Windows dan Linux; `rotate` dari terminal lain bekerja; `reset`, rekonsiliasi, block hosts, pemicu token, double-click/UAC Windows, dan pemilihan profil teruji; metrik M-1 sampai M-3 terpenuhi |

MoSCoW: Must 15 · Should 2 · Could 0 · Won't (rilis ini) 7.

## 6. Perjalanan Pengguna

### J-1 Menyiapkan profil dan menjalankan sesi
```mermaid
flowchart LR
  A[config set] --> B[config route add]
  B --> B2[config block add]
  B2 --> C[run]
  C --> D{Preflight dan lock}
  D -- gagal --> E[Rollback dan error]
  D -- ok --> F[Aktifkan tunnel, route, alamat lalu DNS]
  F --> G[Sesi aktif, rotasi berjalan]
  G --> H[wgshift stop / SIGTERM]
  H --> I[Lepas DNS, alamat, route, tunnel dan lock]
```
1. Operator memilih profil dengan `config set --profile <name>` (atau memakai profil default lama) lalu mengisi prefix routed utama (sekaligus blok pool, mis. `/60`), panjang prefix loopback (mis. `/64`), dan file WireGuard (FR-018); interval rotasi berbasis waktu opsional dengan default 0 (nonaktif) — FR-001, FR-017. Profil terpilih menjadi default dan ditampilkan di layar.
2. Operator menambah route persisten yang diperlukan — FR-002 — dan host yang ingin diblokir untuk IPv4 — FR-012; keduanya memakai profil default terpilih.
3. `start` tanpa `--profile` memakai profil default terpilih, memeriksa hak admin, lock dan konfigurasi, menjalankan tunnel dan menunggu interface aktif (FR-018), lalu menambah route, memasang alamat pertama dan mengaktifkan DNS lokal — FR-004, FR-003, FR-012, FR-017.
4. Saat `wgshift stop` dijalankan (atau SIGTERM diterima), aturan DNS, alamat, dan route milik sesi dilepas dari OS; tanda terpakai dan `active_address` tetap disimpan sehingga `start` berikutnya memakai ulang alamat aktif yang sama sampai `rotate` atau `reset` — FR-005, FR-012.

Di Windows, langkah-langkah di atas dapat dijalankan dari PowerShell/cmd biasa atau dari prompt interaktif `wgshift>` setelah double-click `wgshift.exe`; UAC diminta otomatis untuk perintah yang memerlukan admin — FR-014.

### J-2 Rotasi otomatis dan manual
```mermaid
flowchart LR
  A[Sesi run aktif] --> B{Pemicu rotasi}
  B -- interval --> C[Rotasi otomatis]
  B -- token --> T[Rotasi otomatis token]
  B -- perintah rotate --> D[Kirim request ke sesi]
  D --> E[Rotasi manual]
  C --> F{Pool tersisa dan OS berhasil?}
  T --> F
  E --> F
  F -- ya --> G[Lepas alamat lama, pasang alamat baru, tandai terpakai, reset timer]
  F -- tidak --> H[Alamat lama tetap, error dicatat]
```
1. Timer berbunyi setiap interval bila interval lebih dari 0 — FR-007.
2. Bila `auto_rotate_tokens` true, `start` memeriksa `opencode stats --days 1 --json` setiap 30 detik dan memicu rotasi saat total token harian mencapai kelipatan `token_threshold_millions` (mis. 15m, 30m, 45m) sampai pool habis — FR-013.
3. Operator dapat menjalankan `rotate` dari terminal lain selama sesi aktif — FR-008.
4. Rotasi yang berhasil memakai subnet belum terpakai berikutnya dan menjadwalkan ulang timer — FR-003, FR-007.
5. Kegagalan tidak mengubah alamat aktif; pool habis menghasilkan `error[pool_exhausted]` — FR-003, FR-008.

### J-3 Pool habis lalu reset
```mermaid
flowchart LR
  A[Semua subnet terpakai] --> B[rotate gagal pool_exhausted]
  B --> C[Operator hentikan run]
  C --> D[reset]
  D --> E{run aktif?}
  E -- ya --> F[error run_active]
  E -- tidak --> G{Konfirmasi atau --yes}
  G -- batal --> H[Pool tetap]
  G -- ya --> I[Bersihkan sisa sesi, next_index = 0]
```
1. Rotasi berikutnya gagal dengan `error[pool_exhausted]` tanpa mengubah alamat aktif — FR-003, FR-008.
2. Operator menghentikan `start`, lalu menjalankan `reset` — FR-005, FR-010.
3. Setelah konfirmasi, tanda terpakai dan `active_address` dikosongkan; `start` berikutnya memilih subnet secara acak — FR-010.

## 7. Kebutuhan Fungsional

### Modul: Konfigurasi

**FR-001 — Profil konfigurasi persisten** · Must · Fase 0
Ketika operator menjalankan `wgshift config set` dengan prefix routed utama (blok pool), panjang prefix loopback, dan interface WireGuard yang valid, sistem harus menyimpan profil secara atomik dan menampilkan ringkasannya; `--interval` opsional dengan default 0 (rotasi berbasis waktu nonaktif) agar tidak bertabrakan dengan pemicu rotasi token OpenCode.
- AC1 Diberikan profil dipilih dan belum ada config, ketika operator menjalankan `config set --profile default --prefix 2001:db8:abcd:1200::/60 --loopback-prefix 64 --interface wg0` tanpa `--interval`, maka `config.json` tersimpan dengan `interval_seconds: 0` dan tanpa field `pool_prefix_len`, dan `config show` menampilkan `Profile: default`, prefix `/60`, loopback prefix `/64`, pool size `16 subnets`, interval `0s`, `token rotate false`, serta `token threshold 0m`; bila `--interval 10m` diberikan, nilainya tersimpan `600`. Profil dan aturan pemilihan profil mengikuti FR-017.
- AC2 Diberikan `--prefix 2001:db8:abcd:1200::/60 --loopback-prefix 60`, ketika `config set` dijalankan, maka sistem menolak dengan `error[invalid_config]`, exit code 2, dan config lama tidak berubah karena `loopback_prefix_len` harus lebih panjang dari prefix.
- AC3 Diberikan `next_index` bernilai 3 di `state.json`, ketika operator mengubah `--prefix` atau `--loopback-prefix`, maka sistem menolak dengan `error[pool_in_use]` dan meminta `reset` lebih dulu; mengubah `--interval`, `--interface`, pengaturan token, route, atau block hosts tetap diizinkan tanpa `reset` dan tidak mengubah `config_fingerprint`.
- AC4 Diberikan `--interval 0` atau `--interval` tidak diberikan saat `config set` pertama, ketika `config set` dijalankan, maka rotasi berbasis waktu tersimpan nonaktif; nilai negatif atau di bawah 1 detik ditolak dengan `error[invalid_config]`; pada pemanggilan berikutnya tanpa `--interval`, nilai interval lama dipertahankan.
- AC5 Diberikan `config set --auto-rotate-tokens --token-threshold 15m`, maka `config.json` menyimpan `auto_rotate_tokens: true` dan `token_threshold_millions: 15` serta `config show` menampilkan `token rotate true` dan `token threshold 15m`; `--token-threshold 1000m` disimpan sebagai `1000` (1.000.000.000 token). Nilai bukan bilangan bulat positif diikuti `m`, atau `auto_rotate_tokens: true` tanpa `token_threshold_millions > 0`, ditolak dengan `error[invalid_config]` exit code 2 tanpa mengubah config.
- Layar: S-01 · Entitas: E-01 Config, E-02 RouteConfig, E-03 PoolState, E-06 ProfileSelection · Catatan: `config set` pertama wajib memilih profil (FR-017) serta mengisi field prefix, loopback prefix, dan file WireGuard atau interface persiapan; interval default 0, dan pemanggilan berikutnya boleh parsial, termasuk flag token, dengan tetap memakai profil default terpilih. Validasi: prefix routed harus unicast dan kanonik, `prefix_len < loopback_prefix_len ≤ 128`, dan `loopback_prefix_len - prefix_len ≤ 32`. Ukuran pool adalah `2^(loopback_prefix_len - prefix_len)` subnet, mis. `/60` dengan loopback `/64` menghasilkan 16 subnet. Config lama tanpa field token dimuat dengan `auto_rotate_tokens: false` dan `token_threshold_millions: 0`.

**FR-002 — Pengelolaan route persisten** · Must · Fase 0
Ketika operator menambah, melihat, atau menghapus route pada profil, sistem harus memvalidasi tujuan, gateway, dan metric lalu menyimpan perubahan secara atomik bersama config. Route selalu memakai interface dari profil (`E-01.interface`); `config route add` dan `config route remove` tidak menerima `--dev`.
- AC1 Diberikan config valid dengan interface `wg0`, ketika operator menjalankan `config route add --dst ::/0 --via fe80::1 --metric 100`, maka route muncul di `config route list` dengan dev `wg0` dan tersimpan di `config.json` tanpa field `dev`.
- AC2 Diberikan `--dst 2001:db8::/129` atau `--via 192.0.2.1`, ketika `config route add` dijalankan, maka sistem menolak dengan `error[invalid_route]`, exit code 2, dan config tidak berubah.
- AC3 Diberikan route `::/0` sudah ada, ketika route yang sama ditambahkan lagi, maka sistem menolak dengan `error[route_exists]`; ketika `config route remove --dst 2001:db8:ffff::/48` dijalankan untuk route yang tidak ada, maka sistem keluar dengan `error[route_not_found]` dan exit code 1.
- AC4 Diberikan profil berisi 64 route, ketika operator menambah route ke-65, maka sistem menolak dengan `error[route_limit]` dan tidak ada perubahan parsial.
- AC5 Diberikan config belum ada, ketika `config route add` dijalankan, maka sistem menolak dengan `error[config_missing]` dan hint `config set` yang menyertakan `--wg-config`; route tidak bisa ditambahkan sebelum interface di-set.
- AC6 Diberikan config dengan route dan interface `wg0`, ketika operator mengimpor `--wg-config wg1.conf`, maka `config route list`, `status`, dan `start` berikutnya memakai dev `wg1` untuk semua route; route yang sedang aktif di sesi lama tetap dibersihkan dari dev yang tercatat di `RunSession`.
- AC7 Diberikan `--dst` berisi daftar prefix IPv6 dipisah koma (mis. `--dst 2001:db8:aaaa::/48, 2001:db8:bbbb::/48`), ketika `config route add` dijalankan, maka semua route ditambahkan dengan `--via` dan `--metric` yang sama dan stdout memakai `Routes added:`; bila salah satu entri tidak valid, duplikat (termasuk duplikat dalam daftar), atau melebihi `route_limit`, seluruh daftar ditolak dengan kode error yang sesuai dan config tidak berubah.
- Layar: S-01 · Entitas: E-01 Config, E-02 RouteConfig · Catatan: identitas route adalah `dst`; `--dst` menerima satu prefix IPv6 atau daftar dipisah koma (spasi di sekitar koma diabaikan) yang berbagi `--via` dan `--metric`; prefix IPv4 ditolak; `via` dan `metric` opsional; `metric` 1–9999; dev tidak disimpan di E-02 dan selalu mengikuti `E-01.interface`; nama interface divalidasi terhadap daftar interface OS saat `start`.

**FR-003 — Alokasi alamat IPv6 dan penandaan terpakai** · Must · Fase 0
Ketika sistem membutuhkan alamat IPv6 baru, sistem harus memilih secara acak satu subnet pool yang belum terpakai dan tidak masuk blacklist, membentuk alamat dengan host identifier penuh (seluruh bit setelah prefix length loopback) yang diturunkan deterministik dari prefix, `loopback_prefix_len`, dan indeks subnet sehingga tiap subnet memakai variasi alamat penuh yang tidak flat (`subnet::1`), lalu menandai subnet terpakai hanya setelah alamat berhasil terpasang di interface WireGuard (`E-01.interface`).
- AC1 Dua alokasi memilih subnet berbeda secara acak, next_index menjadi 2. Tidak ada flag --random.
- AC2 Pool /60 ke /62 menyediakan empat subnet. Dua alokasi berturut-turut menghasilkan alamat dari dua subnet berbeda tanpa urutan tetap.
- AC3 Jika recycle nonaktif dan `next_index` sama dengan ukuran pool (16 untuk `/60` ke `/64`), ketika alokasi diminta, maka sistem mengembalikan `error[pool_exhausted]` dan tidak mengubah alamat aktif maupun `next_index`.
- AC4 Diberikan pemasangan alamat baru ke OS gagal, ketika alokasi dijalankan, maka `next_index` tidak bertambah dan alamat lama tetap aktif.
- AC5 Diberikan `PoolState` lama berisi `next_index=1` dan `active_address=2001:db8:abcd:1200::1/64`, ketika `start` dijalankan, maka alamat lama itu tetap dipakai ulang tanpa `state_mismatch`. Rotasi memilih indeks acak yang belum dipakai.
- Layar: S-02 · Entitas: E-01 Config, E-03 PoolState · Catatan: `next_index` adalah jumlah subnet terpakai. Alamat per indeks deterministik dan stop/start melanjutkan alamat aktif. FR-021 menggantikan ketentuan urutan lama.

**FR-004 — Sesi aktif: penerapan route dan alamat** · Must · Fase 0
Ketika operator menjalankan `wgshift start` sebagai administrator/root dengan konfigurasi valid, sistem harus mengambil lock sesi, menghapus route default yang sudah ada di interface WireGuard (`::/0`, dan `::/1` serta `8000::/1` yang dipakai WireGuard Windows untuk mengoverride default route fisik) agar hanya route terkonfigurasi yang memakai tunnel, menambahkan route terkonfigurasi, mengaktifkan alamat dari pool di interface WireGuard, menyimpan state secara atomik, lalu tetap berjalan sampai menerima sinyal penghentian.
- AC1 Diberikan config valid dengan 1 route dan state awal kosong, ketika `start` dijalankan, maka route tersebut ada di tabel route OS, alamat `2001:db8:abcd:1200:70b5:8305:9ec4:1b6/64` ada di interface `wg0`, `RunSession` berstatus `running`, dan `status` menampilkan `1/16` terpakai.
- AC2 Diberikan route kedua gagal ditambahkan, ketika `start` dijalankan, maka route pertama yang sudah ditambahkan dihapus kembali, alamat di interface WireGuard tidak berubah, `next_index` tidak bertambah, dan proses keluar dengan exit code 1 serta `error[route_add_failed]`.
- AC3 Diberikan sesi aktif lain masih aktif, ketika `start` dijalankan lagi, maka sistem menolak dengan `error[run_active]` sebelum mengubah route atau alamat.
- AC4 Diberikan config belum ada, ketika `start` dijalankan, maka sistem keluar dengan `error[config_missing]` dan menampilkan contoh `config set`; tidak ada perubahan pada OS.
- AC5 Diberikan `PoolState` berisi `next_index=1` dan `active_address=2001:db8:abcd:1200:70b5:8305:9ec4:1b6/64` setelah stop bersih, ketika `start` dijalankan lagi, maka alamat yang sama dipasang kembali di interface WireGuard, `next_index` tetap 1. Rotasi memilih indeks acak yang belum dipakai.
- AC6 Diberikan interface WireGuard sudah memiliki route default `::/0` atau split default WireGuard Windows (`::/1` dan `8000::/1`, mis. dari `AllowedIPs ::/0`) dan config hanya berisi route `2001:db8:ffff::/48`, ketika `start` dijalankan, maka route `::/0`, `::/1`, dan `8000::/1` di interface itu dihapus sebelum route config ditambahkan, `owned_routes` hanya berisi route config, dan route default tidak dipulihkan saat stop; bila config memuat `::/0`, route itu ditambahkan dan dicatat sebagai milik sesi sehingga semua trafik IPv6 memakai tunnel dan dilepas saat stop; bila salah satu penghapusan gagal, sesi berhenti dengan `error[route_remove_failed]` sebelum perubahan lain.
- Layar: S-02 · Entitas: E-01 Config, E-02 RouteConfig, E-03 PoolState, E-04 RunSession · Catatan: setiap route yang akan ditambahkan dicatat lebih dulu di `RunSession` (write-ahead) agar dapat di-rollback atau direkonsiliasi. Route yang sudah ada sebelumnya menyebabkan penambahan gagal dan seluruh sesi di-rollback. Route default `::/0`, `::/1`, dan `8000::/1` yang sudah ada di `E-01.interface` hanya dihapus pada interface itu; route di interface lain tidak disentuh. Penghapusan route WireGuard tidak memblokir default route fisik (mis. Wi-Fi); pembatasan trafik ke luar route config di luar WireGuard dibahas di Q-6.

**FR-005 — Penghentian bersih dan pelepasan sumber daya** · Must · Fase 0
Ketika sesi background menerima permintaan `wgshift stop` atau SIGTERM, sistem harus menghentikan timer, melepas alamat aktif dari interface WireGuard, menghapus hanya route yang ditambahkan sesi, melepas aturan DNS dan tunnel milik sesi, melepas lock, dan mempertahankan tanda pool terpakai beserta `active_address` agar dapat dipakai ulang.
- AC1 Diberikan sesi aktif dengan 1 alamat, 1 route, dan 1 aturan DNS milik sesi, ketika `wgshift stop` atau SIGTERM diterima, maka alamat, route, dan aturan DNS tidak ada lagi di OS, `RunSession` dihapus, `next_index` dan `active_address` di `PoolState` tetap, perintah `stop` mencetak `Session stopped` dengan exit code 0, dan proses background keluar dalam ≤ 5 detik. `start` berikutnya memasang kembali `active_address` tanpa menaikkan `next_index`.
- AC2 Diberikan penghapusan salah satu route atau aturan DNS gagal, ketika sesi berhenti, maka alamat tetap dilepas, item yang gagal dicatat di `RunSession` dengan status `cleanup_failed`, proses keluar dengan exit code 1 dan `error[cleanup_failed]`.
- AC3 Diberikan permintaan `rotate` masuk saat sesi sedang berhenti, ketika `rotate` dijalankan, maka permintaan ditolak dengan `error[not_running]` atau `error[shutting_down]` dan tidak ada rotasi.
- AC4 Diberikan route lain yang tidak tercatat sebagai milik sesi ada di tabel OS, ketika sesi berhenti, maka route tersebut tidak disentuh.
- AC5 Diberikan interface WireGuard sudah diputus sehingga alamat/route milik sesi sudah tidak ada di OS, ketika sesi dihentikan, maka item yang sudah tidak ada dianggap bersih, sesi dihapus tanpa `error[cleanup_failed]`, dan `start` berikutnya setelah interface tersambung kembali tidak meminta pembersihan manual.
- Layar: S-02, S-03 · Entitas: E-03 PoolState, E-04 RunSession · Catatan: item atau interface yang sudah tidak ada (termasuk karena WireGuard diputus) dianggap bersih; hanya kegagalan penghapusan nyata atau item tersisa yang memicu `cleanup_failed`.

**FR-006 — Penegakan hak administrator/root** · Must · Fase 0
Jika perintah `config`, `start`, `stop`, `rotate`, atau `reset` dijalankan tanpa hak administrator/root, maka sistem harus menolak sebelum membaca atau menulis state dan sebelum menjalankan perintah jaringan, dengan `error[permission_denied]` dan exit code 1. Di Windows, perintah yang memerlukan admin termasuk `status` lebih dulu meminta elevasi UAC sesuai FR-014; bila elevasi disetujui perintah berjalan elevated, bila dibatalkan atau gagal berlaku `permission_denied`.
- AC1 Diberikan akun non-admin (di Linux, atau di Windows dengan UAC dibatalkan), ketika `start` dijalankan, maka tidak ada route, alamat, atau state yang berubah dan proses keluar dengan `error[permission_denied]`.
- AC2 Diberikan akun non-admin (di Linux, atau di Windows dengan UAC dibatalkan), ketika `config set`, `rotate`, atau `reset --yes` dijalankan, maka semuanya ditolak dengan `error[permission_denied]` tanpa membuat file request atau mengubah config/state.
- AC3 Diberikan akun non-admin dan file state dapat dibaca, ketika `status` dijalankan, maka perintah menampilkan ringkasan tanpa melakukan perubahan; bila file tidak dapat dibaca, proses keluar dengan `error[permission_denied]`. Di Windows, `status` non-admin lebih dulu meminta elevasi UAC sesuai FR-014.
- Layar: S-01, S-02, S-03, S-04, S-05 · Entitas: E-01 Config, E-03 PoolState, E-04 RunSession, E-05 ControlMessage

### Modul: Rotasi & Siklus Hidup

**FR-007 — Rotasi otomatis berbasis interval** · Must · Fase 1
Ketika sesi aktif dan interval lebih dari 0, sistem harus memicu rotasi otomatis setiap interval; jika interval 0, sistem tidak boleh memicu rotasi otomatis, dan setiap rotasi sukses (otomatis atau manual) harus menjadwalkan ulang timer dari waktu rotasi sukses tersebut.
- AC1 Diberikan interval 5 detik dan pool 4 subnet, ketika sesi berjalan 12 detik tanpa rotasi manual, maka terjadi 2 rotasi otomatis pada detik ke-5 dan ke-10 sehingga alamat aktif memakai indeks 2.
- AC2 Diberikan interval 0, ketika sesi berjalan melewati 3 kali interval uji dan operator menjalankan `rotate`, maka tidak ada rotasi otomatis dan rotasi manual tetap berhasil.
- AC3 Diberikan interval 10 detik, ketika rotasi manual berhasil pada detik ke-4, maka rotasi otomatis berikutnya terjadi pada detik ke-14, bukan detik ke-10.
- AC4 Diberikan pool habis saat rotasi otomatis, ketika timer berbunyi, maka alamat lama tetap aktif, sesi tetap `running`, log mencatat `rotation_failed` dengan `pool_exhausted`, dan timer berikutnya tetap memakai interval.
- Layar: S-02 · Entitas: E-01 Config, E-03 PoolState, E-04 RunSession · Catatan: timer memakai `time.Timer` yang di-reset setelah rotasi sukses; kegagalan tidak mengubah jadwal. Pengujian memakai clock/timer yang dapat diinjeksi, bukan `time.Sleep` panjang.

**FR-008 — Rotasi manual lewat perintah `rotate`** · Must · Fase 1
Ketika operator menjalankan `wgshift rotate` saat sesi aktif, sistem harus mengirim permintaan rotasi ke sesi aktif, menunggu hasil maksimum 10 detik, lalu menampilkan alamat baru atau error.
- AC1 Diberikan sesi aktif dengan pool tersisa, ketika `rotate` dijalankan, maka dalam ≤ 3 detik (p95) alamat baru terpasang, alamat lama dilepas, `next_index` bertambah 1, dan output menampilkan alamat baru.
- AC2 Diberikan tidak ada sesi aktif, ketika `rotate` dijalankan, maka sistem keluar dengan `error[not_running]` dan tidak mengubah `next_index`.
- AC3 Diberikan pool habis, ketika `rotate` dijalankan, maka alamat aktif tetap, `next_index` tidak berubah, dan sistem keluar dengan `error[pool_exhausted]`.
- AC4 Diberikan permintaan `rotate` lain masih diproses, ketika `rotate` kedua dijalankan, maka permintaan kedua ditolak dengan `error[rotate_in_progress]`; bila sesi tidak menjawab dalam 10 detik, perintah keluar dengan `error[timeout]`.
- Layar: S-03, S-02 · Entitas: E-03 PoolState, E-04 RunSession, E-05 ControlMessage · Catatan: kanal kontrol berupa file `control/request.json` dan `control/response.json` di direktori data; sesi aktif mem-poll setiap 250 ms.

**FR-009 — Status sesi dan pool** · Should · Fase 1
Sistem harus menyediakan perintah `wgshift status` yang menampilkan konfigurasi ringkas, status sesi, alamat aktif, jumlah subnet terpakai dari total, interval, daftar route, dan status rekonsiliasi tanpa mengubah state.
- AC1 Diberikan sesi aktif dengan 2 subnet terpakai dari 16, ketika `status` dijalankan, maka output menampilkan status `running`, PID, alamat aktif, `2/16`, interval, dan route milik sesi.
- AC2 Diberikan sesi berhenti bersih setelah 2 rotasi, ketika `status` dijalankan, maka output menampilkan status `stopped`, alamat aktif `-`, dan `2/16`.
- AC3 Diberikan `RunSession` basi ditemukan saat lock bebas, ketika `status` dijalankan, maka output menampilkan `recovery_needed` beserta alamat/route sisa dan exit code 0.
- AC4 Diberikan config belum ada, ketika `status` dijalankan, maka sistem keluar dengan `error[config_missing]` dan hint menjalankan `config set`.
- Layar: S-04 · Entitas: E-01 Config, E-03 PoolState, E-04 RunSession

**FR-010 — Reset pool terpakai** · Must · Fase 1
Ketika operator menjalankan `wgshift reset` dan sesi aktif tidak aktif, sistem harus meminta konfirmasi kecuali `--yes` diberikan, membersihkan sisa alamat/route/aturan DNS milik sesi basi, lalu mengosongkan tanda terpakai dan `active_address` sehingga alokasi berikutnya memilih subnet secara acak.
- AC1 Diberikan sesi aktif masih aktif, ketika `reset --yes` dijalankan, maka sistem menolak dengan `error[run_active]`, exit code 1, dan pool tidak berubah.
- AC2 Diberikan terminal interaktif dan 3 subnet terpakai, ketika `reset` dijalankan lalu operator menjawab `n`, maka pool tetap 3/16; jawaban `y`/`yes` melanjutkan; ketika dijalankan lagi tanpa `--yes` di mode non-interaktif, maka proses keluar dengan `error[confirmation_required]` dan exit code 2.
- AC3 Setelah reset terkonfirmasi, next_index kembali 0 dan active_address kosong. Start berikutnya memilih subnet acak yang diizinkan dan status menunjukkan 1/16 untuk /60 ke /64.
- AC4 Diberikan `RunSession` basi dengan alamat/route/aturan DNS sisa, ketika `reset --yes` dijalankan dan pembersihan sisa gagal, maka sistem keluar dengan `error[cleanup_failed]`, pool tidak dikosongkan, dan sisa sesi tetap tercatat.
- Layar: S-05 · Entitas: E-03 PoolState, E-04 RunSession · Catatan: `reset` tidak memerlukan sesi aktif, tetapi menolak bila lock sesi sedang dipegang.

**FR-011 — Rekonsiliasi sesi basi** · Must · Fase 1
Jika sesi sebelumnya berakhir tidak normal sehingga lock bebas tetapi `RunSession` masih mencatat alamat, route, atau aturan DNS, maka `start` atau `reset` berikutnya harus membersihkan alamat, route, dan aturan DNS milik sesi itu terlebih dahulu sebelum melanjutkan.
- AC1 Diberikan proses sesi dihentikan paksa saat sesi aktif, ketika `start` dijalankan lagi, maka alamat, route, dan aturan DNS sisa dihapus lebih dulu, lalu sesi memakai ulang `active_address` yang tercatat di `PoolState` tanpa menaikkan `next_index`; `rotate` berikutnya memakai indeks setelahnya.
- AC2 Diberikan proses dihentikan paksa di tengah rotasi sebelum state terbarui, ketika `start` dijalankan lagi, maka alamat baru yang sempat tercatat di sesi dibersihkan, sesi dimulai dengan `active_address` sebelumnya, dan indeks yang belum tercatat dapat dialokasikan ulang saat `rotate` berikutnya tanpa alamat ganda.
- AC3 Diberikan tidak ada `RunSession` basi, ketika `start` dijalankan, maka langkah rekonsiliasi tidak menjalankan perintah jaringan apa pun dan sesi langsung masuk tahap preflight.
- AC4 Diberikan pembersihan sisa gagal saat rekonsiliasi, ketika `start` dijalankan, maka sesi berhenti dengan `error[cleanup_failed]` sebelum menambah route atau alamat baru.
- AC5 Diberikan sesi basi mencatat alamat/route pada interface WireGuard yang sudah dihapus (mis. tunnel diputus), ketika `start` atau `reset` dijalankan, maka item itu dianggap bersih, sesi basi dihapus, dan operasi lanjut tanpa `error[cleanup_failed]`.
- Layar: S-02, S-04, S-05 · Entitas: E-03 PoolState, E-04 RunSession


**FR-012 — Block hosts IPv4 selama sesi aktif** · Must · Fase 1
Proxy DNS internal menggantikan penulisan hosts. Berlaku untuk semua profil, termasuk konfigurasi lama.
- AC1 Saat sesi aktif, pertanyaan A (IPv4) untuk nama persis di `blocked_hosts` menghasilkan NOERROR tanpa jawaban (NODATA). AAAA, subdomain tak terdaftar dan nama lain mengikuti DNS asli, kecuali pemetaan eksplisit FR-019. Pencocokan mengabaikan kapitalisasi dan titik akhir.
- AC2 Jika daftar blok dan peta kosong, sesi berjalan tanpa proxy. Bila salah satu terisi, listener hanya di 127.0.0.85 port 53 UDP dan TCP. DNS upstream memakai alamat IP dari file WireGuard. Bila tidak ada, gunakan resolver sistem yang bisa diteruskan tanpa loop. Di Windows, abaikan tiga alamat DNS bawaan `fec0:0:0:ffff::1` hingga `::3` dari adapter dan deduplikasi resolver sistem sesuai urutan kemunculan (T-131). Pertahankan DNS eksplisit profil. Tanpa upstream aman, tolak start. Jangan menulis log kueri atau kunci. Periksa port sebelum menyalakan tunnel. Untuk Windows dengan satu peer, route /0, DNS IP dan Table selain off, sertakan loopback proxy pada DNS salinan runtime agar diizinkan firewall WireGuard. Linux mengatur DNS lewat pengelola resolver dan menghilangkan direktif DNS dari salinan runtime. Untuk proxy dengan systemd-resolved, kueri yang terikat pada interface WireGuard harus tetap mencapai loopback. Setelah mencatat owned_dns, pasang rute lokal 127.0.0.85/32 dengan protokol wgshift dan metrik dari ID aturan DNS. Hapus hanya rute sesi itu bersama aturan DNS saat penggantian, rollback, stop atau pemulihan (T-152).
- AC3 Setelah interface, route dan IPv6 siap, aktifkan aturan DNS dengan niat tercatat di E-04 sebelum perubahan OS. Kegagalan listener atau aturan DNS menghasilkan host_block_failed dan rollback tanpa konsumsi pool. Saat stop, SIGTERM, rollback dan rekonsiliasi, lepas aturan DNS milik sesi dan hentikan proxy. Kegagalan cleanup menyimpan sisa kepemilikan untuk dicoba ulang. Satu listener lokal per mesin.
- AC4 Diberikan `RunSession` basi dengan `owned_hosts: ["fb.com"]`, ketika `start` atau `reset --yes` dijalankan, maka baris `0.0.0.0 fb.com # wgshift-block` dihapus lebih dulu; bila entri atau file hosts sudah tidak ada, itu dianggap bersih; bila penghapusan gagal, keluar dengan `error[cleanup_failed]` dan sisa hosts tetap tercatat di sesi.
- AC5 Diberikan input host tidak valid (mis. `FB.com`, `localhost`, `a..b`, `127.0.0.1`), ketika `config block add --host` dijalankan, maka ditolak dengan `error[invalid_host]` exit code 2; host duplikat menghasilkan `error[host_exists]`, host ke-65 menghasilkan `error[host_limit]`, dan remove host yang tidak ada menghasilkan `error[host_not_found]`; config tidak berubah saat error.
- AC6 Diberikan `--host` berisi daftar hostname dipisah koma (mis. `--host fb.com, abc.com`), ketika `config block add` dijalankan, maka semua host ditambahkan dan stdout memakai `Hosts blocked: fb.com, abc.com`; bila salah satu entri tidak valid, duplikat (termasuk duplikat dalam daftar), atau melebihi `host_limit`, seluruh daftar ditolak dengan kode error yang sesuai dan config tidak berubah.
- S-01, S-02, API-11..13. Aturan baru berlaku saat start berikut. Filter hanya berlaku untuk kueri DNS melalui resolver ini. DoH mandiri, cache, alamat literal dan hint HTTPS berada di luar jaminan.

**FR-013 — Rotasi otomatis berbasis ambang token OpenCode** · Should · Fase 1
Saat `auto_rotate_tokens` true, sesi aktif harus membaca total token harian OpenCode lewat `opencode stats --days 1 --json` setiap 30 detik dan memicu satu rotasi untuk setiap kelipatan `token_threshold_millions` juta token yang terlewati (mis. 15m, 30m, 45m) sampai pool habis, dengan hitungan exact dari counter JSON dan bukan angka tampilan yang disingkat.
- AC1 Diberikan `auto_rotate_tokens: true` dan `token_threshold_millions: 15`, ketika total token exact mencapai `15.000.000`, `30.000.000`, dan `45.000.000` pada polling berikutnya, maka terjadi rotasi berurutan dengan `reason=token` dan `next_index` naik satu per rotasi; total `14.999.999` (termasuk tampilan `12.2m`) tidak memicu rotasi; `1000m` berarti tepat `1.000.000.000` token.
- AC2 Diberikan JSON `opencode stats --days 1 --json`, ketika total dihitung, maka nilainya adalah jumlah exact counter `tokens.input`, `tokens.output`, `tokens.reasoning`, `tokens.cache.read`, dan `tokens.cache.write` sebagai integer; total di atas 1 miliar tetap exact; counter negatif, overflow `uint64`, atau JSON rusak dianggap kegagalan stats.
- AC3 Diberikan belum ada `token_tier` tersimpan di `PoolState`, ketika polling pertama berhasil, maka `floor(total/threshold)` saat itu menjadi baseline yang disimpan di `token_tier` dan tidak memicu rotasi; bila polling pertama gagal, polling sukses berikutnya menjadi baseline. Diberikan `token_tier` tersimpan dari sesi sebelumnya, ketika `start` kembali dan total sudah melewati kelipatan ambang selama sesi tidak aktif, maka setiap kelipatan yang terlewat dikejar dengan rotasi berurutan (`reason=token`) sampai `token_tier` sama dengan `floor(total/threshold)` sehingga alamat aktif tidak melewati ambang; bila tanggal polling berubah (hari berganti) atau `floor(total/threshold)` lebih kecil dari `token_tier`, tier direset ke 0 lalu dikejar sampai tier saat ini; `reset` mengosongkan `token_tier` dan `token_day`.
- AC4 Diberikan `opencode` tidak ditemukan, gagal, atau melebihi timeout 5 detik, ketika polling dijalankan, maka sesi tetap `running`, log mencatat WARN `token_stats_failed` dengan `error_code=token_stats_failed`, dan polling 30 detik berikutnya mencoba lagi; kegagalan rotasi selain `pool_exhausted` tidak menaikkan tier dan dicoba lagi pada polling berikutnya; setiap tier yang berhasil dicapai langsung disimpan ke `PoolState` agar tetap diingat setelah stop/start.
- AC5 Diberikan pool habis saat rotasi dipicu token, ketika rotasi gagal `pool_exhausted`, maka alamat aktif tidak berubah, sesi tetap `running`, event `rotation_failed` tercatat, dan polling token berhenti; bila pool sudah habis saat sesi dimulai, polling token tidak diaktifkan.
- Layar: S-01, S-02, S-04 · Entitas: E-01 Config, E-03 PoolState, E-04 RunSession · Catatan: provider dipanggil lewat `exec.CommandContext` tanpa shell dengan timeout 5 detik dan di Windows memakai `CREATE_NO_WINDOW` + `HideWindow` agar tidak memunculkan jendela konsol; polling memakai timer 30 detik yang dapat diinjeksi; `config set` menerima `--auto-rotate-tokens` dan `--token-threshold <N>m` (bilangan bulat positif dalam juta token); `config show` dan `status` menampilkan `token rotate` dan `token threshold`; config lama dimuat dengan `false`/`0`; `auto_rotate_tokens: true` dengan threshold 0 ditolak `invalid_config`.

**FR-014 — Elevasi UAC otomatis dan mode interaktif Windows** · Must · Fase 1
Pada Windows, ketika `wgshift.exe` dijalankan tanpa hak administrator untuk perintah yang memerlukan admin (`config`, `start`, `stop`, `rotate`, `status`, `reset`) atau di-double-click tanpa argumen di TTY konsol, sistem harus meminta elevasi UAC dan menjalankan ulang perintah di proses elevated; bila disetujui, perintah satu-kali berjalan di jendela elevated dan menahan jendela sampai Enter agar output terlihat, lalu proses asli mengembalikan exit code-nya. Pada Windows TTY tanpa argumen, proses elevated membuka prompt interaktif `wgshift>`; `help`, `version`, `about`, dan pemanggilan non-TTY tanpa argumen tidak meminta UAC.
- AC1 Diberikan Windows non-admin, ketika `wgshift.exe status` atau `start` dijalankan, maka UAC muncul; bila disetujui, perintah dieksekusi sebagai admin di jendela elevated, jendela perintah satu-kali menampilkan `Press Enter to close...` dan menunggu Enter, dan exit code proses elevated dikembalikan ke pemanggil.
- AC2 Diberikan Windows non-admin, ketika UAC dibatalkan atau gagal, maka tidak ada perubahan state, route, alamat, atau file kontrol dan pemanggil keluar dengan `error[permission_denied]` exit code 1.
- AC3 Diberikan Windows, ketika `wgshift.exe help`, `version`, atau `about` dijalankan non-admin, atau `wgshift.exe` tanpa argumen dengan stdin/stdout bukan TTY, maka tidak ada UAC dan perilaku bantuan/usage biasa berlaku.
- AC4 Diberikan `wgshift.exe` di-double-click (tanpa argumen, TTY konsol), ketika UAC disetujui, maka muncul prompt `wgshift> `; perintah `version`, `about`, `help`, `status`, `config ...`, `start`, `stop`, `rotate`, `reset` dapat dijalankan berurutan, error tidak menutup prompt, baris kosong diabaikan, `wgshift ` di depan perintah opsional, dan `exit`/`quit`/EOF keluar dengan exit code 0.
- AC5 Diberikan proses sudah elevated, ketika perintah dijalankan, maka tidak ada relaunch UAC; di Linux/OS lain perilaku `error[permission_denied]` FR-006 tetap tanpa elevasi otomatis.
- AC6 (T-135) Di konsol Windows klasik khusus wgshift, batasi gulir vertikal sampai prompt terakhir selama menunggu input. Riwayat yang lebih lama tetap bisa dilihat dengan gulir ke atas. Jangan ubah pengaturan global, konsol bersama atau keluaran pipa.
- Layar: S-06 · Entitas: E-01 Config, E-03 PoolState, E-04 RunSession, E-05 ControlMessage · Catatan: Windows tidak mengizinkan proses menaikkan haknya sendiri; relaunch memakai `ShellExecuteExW` verb `runas` tanpa shell; output perintah elevated tidak mengikuti redirection stdout/stderr pemanggil non-admin; prompt interaktif hanya di Windows TTY tanpa argumen; `start` langsung kembali ke prompt dan sesi berjalan background; `stop` menghentikan sesi; prompt memakai token warna semantik dan polos pada `NO_COLOR`/non-TTY.

**FR-015 — Sesi background: `start`, `stop`, log, dan ikon Windows** · Must · Fase 1
Ketika operator menjalankan `wgshift start` sebagai administrator/root dengan konfigurasi valid, sistem harus menjalankan sesi sebagai proses background terpisah, menunggu handshake kesiapan atau kegagalan awal, lalu kembali ke terminal dengan pesan singkat dan path log; `wgshift stop` harus menghentikan sesi background lewat kanal kontrol dan menunggu cleanup selesai. Proses background menulis event log ke `daemon.log` di direktori data, dan binary Windows menyematkan ikon `icon.png`.
- AC1 Diberikan profil default terpilih, config valid dengan impor WireGuard, dan interface dapat dibuat, ketika `start` dijalankan tanpa `--profile`, maka proses background memakai direktori profil terpilih, melakukan preflight, menerapkan route/alamat, menulis `start.result`, lalu `start` mencetak `Session started in background`, `Profile: <nama>`, dan `Log: <profile-dir>/daemon.log` dengan exit code 0 tanpa menahan terminal.
- AC2 Diberikan kegagalan preflight di proses background (mis. `route_add_failed`), ketika `start` dijalankan, maka `start` menampilkan `error[kode]` yang sama dengan exit code 1 dan `start.result` tidak meninggalkan sesi/lock aktif.
- AC3 Diberikan proses background gagal dijalankan atau tidak menulis handshake dalam batas waktu, ketika `start` dijalankan, maka sistem keluar dengan `error[start_failed]` atau `error[timeout]` dan exit code 1.
- AC4 Diberikan sesi background aktif, ketika `stop` dijalankan, maka permintaan `action: "stop"` dikirim lewat `control/request.json`, sesi melakukan cleanup dan menulis response, `stop` mencetak `Session stopped` dengan exit code 0, dan lock bebas; bila tidak ada sesi aktif keluar dengan `error[not_running]`.
- AC5 Diberikan binary Windows hasil build, maka explorer menampilkan ikon dari `icon.png`; pada Linux tidak ada resource ikon yang ditautkan.
- Layar: S-02, S-06 · Entitas: E-01 Config, E-03 PoolState, E-04 RunSession, E-05 ControlMessage, E-06 ProfileSelection · Catatan: proses background dijalankan ulang dari executable yang sama dengan argumen internal `--wgshift-daemon` dan `--data-dir` yang sudah di-resolve ke direktori profil terpilih (FR-017); di Windows proses background memakai `DETACHED_PROCESS|CREATE_NEW_PROCESS_GROUP` + `HideWindow` dan setiap child process (`netsh`, `opencode stats`) memakai `CREATE_NO_WINDOW` + `HideWindow` sehingga tidak ada jendela konsol yang berkedip, di Linux `Setsid`; stdout/stderr ditambahkan ke `daemon.log`; handshake memakai file atomik `start.result` yang dihapus setelah dibaca; timeout `start` 30 detik dan `stop` 15 detik.

**FR-016 — `about`, metadata build, dan lisensi MIT** · Must · Fase 1
Sistem harus menyediakan perintah `wgshift about` yang menampilkan nama proyek, versi, author, lisensi (`MIT`), dan deskripsi singkat; versi dan author dapat diisi saat build lewat `-ldflags -X wgshift/internal/cli.Version=...` dan `-X wgshift/internal/cli.Author=...`, dengan default author `zen-wistaria`. Repositori menyertakan berkas `LICENSE` MIT dan workflow rilis yang terpicu oleh tag `v*`.
- AC1 Diberikan binary hasil build, ketika `wgshift about` dijalankan, maka stdout menampilkan `wgshift` dengan baris `version`, `author`, `license` = `MIT`, dan `description`, exit code 0, tanpa warna/ANSI dan tanpa admin.
- AC2 Diberikan build dengan `-ldflags "-X wgshift/internal/cli.Version=1.0.0 -X wgshift/internal/cli.Author=zen-wistaria"`, ketika `wgshift version` dan `wgshift about` dijalankan, maka keduanya melaporkan `1.0.0` dan `about` melaporkan author tersebut; tanpa ldflags author default `zen-wistaria`.
- AC3 Diberikan push tag `v1.0.0`, ketika workflow `.github/workflows/release.yml` berjalan, maka tiga binary target (`windows/amd64`, `linux/amd64`, `linux/arm64`) dibangun dengan versi `1.0.0` (tag tanpa awalan `v`) dan author dari variabel repository `AUTHOR` atau fallback `zen-wistaria`, lalu diunggah ke GitHub Release beserta `SHA256SUMS`.
- AC4 Diberikan Windows non-admin, ketika `wgshift.exe about` dijalankan, maka tidak ada UAC dan output tampil biasa; `about` juga dapat dijalankan dari prompt interaktif `wgshift> `.
- Layar: S-01 (bantuan) · Catatan: metadata berada di `internal/cli/cli.go` (`Version`, `Author`, `License`); `about` dan `version` tidak menyentuh config/state/jaringan.

**FR-017 — Profil bernama dan profil default tersimpan** · Must · Fase 1
Sistem harus mendukung beberapa profil lokal dengan nama default `default`; profil `default` memakai direktori data root, sedangkan profil bernama `<name>` memakai `<data-dir>/profiles/<name>`. Pemilihan profil default disimpan atomik di `<data-dir>/profile.json`. `config set --profile <name>` membuat atau memperbarui profil tersebut sekaligus menjadikannya profil default terpilih; semua perintah berikutnya tanpa `--profile` (config set/show/route/block, start, stop, rotate, status, reset) memakai profil default terpilih, sehingga perubahan config tidak menimpa profil lain. `config use <name>` memilih profil yang sudah ada sebagai default dan `config use` menampilkan profil default. `config profiles list` menampilkan daftar profil yang ada (memiliki `config.json` atau penanda profil) dan menandai profil default terpilih; perintah ini tidak membutuhkan profil terpilih dan tidak menulis file. `--profile` hanya diterima oleh `config set`; `start --profile <name>` dan pemakaian `--profile` pada perintah lain ditolak. Perintah config menampilkan `Profile: <nama>` di layar; `status` menampilkan baris `profile` dan `start` menampilkan `Profile: <nama>`. Setiap profil memiliki config, state, session, lock, kanal kontrol, dan log background sendiri.
- AC1 Diberikan direktori data kosong tanpa profil terpilih, ketika `config set` dijalankan tanpa `--profile`, maka sistem menolak dengan `error[profile_required]` exit code 2 tanpa membuat file; ketika `config set --profile work --prefix 2001:db8:ef00::/60 --loopback-prefix 64 --interface wg1` dijalankan, maka config tersimpan di `<data-dir>/profiles/work/config.json`, `profile.json` berisi `{"version":1,"name":"work"}`, stdout memuat `Profile: work`, dan config root `default` tidak dibuat.
- AC2 Diberikan profil `work` sudah dipilih lewat `config set --profile work`, ketika operator menjalankan `config set --interval 20m`, `config route add`, atau `config block add` tanpa `--profile`, maka perubahan masuk ke profil `work`, stdout tetap memuat `Profile: work`, dan config root `default` tidak dibuat atau diubah.
- AC3 Diberikan profil `default` dan `work` ada, ketika `config use default` dijalankan, maka `profile.json` menunjuk `default`, `config show` berikutnya menampilkan `Profile: default` beserta config root, dan `config use` tanpa nama mencetak `Default profile: default`; `config use` untuk profil yang belum punya config gagal `error[config_missing]` exit code 1 tanpa mengubah pilihan.
- AC4 Diberikan profil `work` terpilih, ketika `start` dijalankan tanpa `--profile`, maka sesi memakai `profiles/work`, stdout memuat `Profile: work` dan log di `profiles/work/daemon.log`, serta proses background menerima `--data-dir <data-dir>/profiles/work`; ketika `start --profile work`, `stop --profile work`, `status --profile work`, `rotate --profile work`, `reset --profile work`, atau perintah `config` selain `config set` memakai `--profile`, sistem menolak dengan `error[invalid_config]` exit code 2 tanpa spawn/cleanup/perubahan file.
- AC5 Diberikan nama profil tidak valid (kosong, huruf besar, berisi `/`, `\`, `.`, spasi, tanda `-`/`_` di awal, lebih dari 32 karakter, atau nama perangkat Windows seperti `con`, `nul`, `com1`, `lpt1`), ketika `config set --profile <name>` dijalankan, maka sistem menolak dengan `error[invalid_config]` exit code 2 tanpa menyentuh direktori data.
- AC6 Diberikan instalasi lama dengan `config.json` di root dan belum ada `profile.json`, ketika `config show`, `config use`, atau `config set` dijalankan tanpa `--profile`, maka profil `default` root tetap dipakai dan ditampilkan sebagai `Profile: default`; `config set` menyimpan `profile.json` menunjuk `default` tanpa memindahkan atau menghapus config lama.
- AC7 (T-153) Selama lock sesi profil terpilih dipegang, tolak perpindahan lewat `config use`, `config profiles add` dan `config set --profile` dengan `error[run_active]` sebelum profil tujuan atau pilihan berubah. Berlaku juga untuk default lama di root. Pembacaan pilihan dan perubahan aturan langsung di profil yang sama tetap diizinkan. Sesudah stop, perpindahan boleh dilakukan. Tiap profil tetap memakai lock, session, control, state dan log sendiri.
- AC8 Diberikan profil `alpha`, `default`, dan `work` ada dengan `work` terpilih, ketika `config profiles` dijalankan, maka stdout menampilkan tabel `PROFILE`, `DEFAULT` dan `CONFIG` terurut abjad dengan `work` bertanda `yes` dan baris lain `no`; pada direktori data kosong perintah hanya mencetak header tabel dengan exit code 0 tanpa membuat file, dan direktori tanpa `config.json` maupun penanda tidak ditampilkan.
- Layar: S-01, S-02, S-04 · Entitas: E-01 Config, E-03 PoolState, E-04 RunSession, E-05 ControlMessage, E-06 ProfileSelection · Catatan: nama profil memenuhi `^[a-z0-9][a-z0-9_-]{0,31}$` dan bukan nama perangkat Windows yang dicadangkan; `profile.json` ditulis atomik dengan `version: 1`; `config use` dan `config profiles` membutuhkan hak admin/root; `start` tidak menerima `--profile` agar profil yang dikonfigurasi dan dijalankan selalu sama.

### FR-018 — Impor dan siklus hidup WireGuard per profil (Must, T-119)
- AC1 `config set --profile work --prefix 2001:db8:abcd:1200::/60 --loopback-prefix 64 --wg-config wg0.conf` mengimpor tepat satu konfigurasi dengan interface `wg0`. Impor ulang pada profil berhenti mengganti isi dan interface bersama-sama, tanpa mengubah pool. Opsi lama `--interface` hanya dapat menyiapkan profil sebelum impor. Profil lama tetap bisa dilihat, diubah dan dibersihkan. Semua profil tanpa impor ditolak oleh `start` dengan `invalid_config` (exit 2).
- AC2 Validasi nama dan struktur file, tolak hook perintah dan SaveConfig, validasi ulang saat load. Kegagalan impor mempertahankan profil. Rahasia hanya di config profil dan salinan runtime privat selama diperlukan, tidak di log, output, argumen, atau session.
- AC3 Setelah lock dan rekonsiliasi, catat niat tunnel di E-04, tolak konflik interface/service, jalankan WireGuard, tunggu interface UP dan verifikasi lewat API native dengan timeout. Baru jalankan FR-004. Gagal memulai atau timeout tidak mengonsumsi pool. Handshake peer tidak dipersyaratkan.
- AC4 Stop, SIGTERM, rollback, dan rekonsiliasi melepas aturan DNS, alamat dan route dahulu, lalu memutus hanya tunnel sesi dan menghapus salinan runtime. Kegagalan cleanup menyimpan E-04 untuk percobaan ulang. Jangan mengambil alih tunnel eksternal.
- Integrasi API-01/06/14, S-01/02. FR-018 menggantikan asumsi interface manual pada FR-001/002/004/005/015/017 untuk profil yang diimpor.

**FR-019 — Pemetaan DNS per profil** · Must · Fase 1
- AC1 `config map add --host app.example --ip 2001:db8::1` menyimpan pasangan nama dan alamat IPv6. IPv4 juga diterima. Tambahkan beberapa alamat dengan perintah berulang. List menampilkan HOST dan IP. Remove dengan --host menghapus semua pemetaan nama itu, --ip opsional membatasi satu alamat.
- AC2 Gunakan aturan nama FR-012, validasi alamat literal tanpa zona, tolak duplikat, tulis atomik. Host yang sama boleh diblokir dan dipetakan. Blok A selalu menang. Pemetaan hanya mengganti jawaban keluarga IP yang dipetakan.
- AC3 API-18 memerlukan admin/root dan profil terpilih. Perubahan berlaku pada start berikutnya. Sesi tidak mengubah file hosts OS. Dukungan cleanup file lama tetap ada.
- Perubahan 0.24 menggantikan semua rujukan penulisan hosts pada FR-004/005/011/018. Di Windows gunakan NRPT untuk nama yang terdaftar, di Linux pengelola resolver sistem. Gunakan library Go miekg/dns v1.1.72 untuk paket DNS, UDP/TCP dan fallback TCP serta go-ole v1.3.0 untuk WMI NRPT tanpa shell. Keduanya masuk binary tanpa CGO.

### FR-020 — Tunnel mandiri dan paket instalasi (T-121)
- AC1 Satu executable per target tanpa aplikasi WireGuard, wg, wg-quick atau ip. Windows amd64 menjalankan service dari EXE yang sama, dengan modul Go resmi wireguard/windows dan resource WireGuardNT resmi yang diverifikasi. Linux amd64/arm64 memakai wgctrl untuk API kernel dan Netlink untuk interface, alamat dan route. Tanpa CGO. Hak admin/root dan pengelola resolver Linux saat memakai DNS tetap diperlukan.
- AC2 Pertahankan FR-018 dan FR-012/019 termasuk rollback. Tolak konflik dan konfigurasi yang tidak didukung. Jangan menghapus tunnel milik pihak lain. Di Linux route IPv6 default mengikuti daftar route profil. Pertahankan jalur keluar ke endpoint. Status sesi menampilkan kondisi interface, statistik peer dan handshake terakhir secara terpisah jika tersedia tanpa kunci.
- AC3 Tag v* menghasilkan tiga binary portable, installer Inno Setup Windows, DEB dan RPM Linux untuk dua arsitektur, pemberitahuan lisensi dan SHA256SUMS. Installer menambah PATH dan menjaga profil pada upgrade. Uninstall mempertahankan data secara default. Hentikan sesi sebelum upgrade atau uninstall. Jangan ubah aplikasi WireGuard lain.
- AC4 Uji build bersih, tunnel lokal tanpa endpoint eksternal, penolakan konfigurasi berbahaya, stop, pemulihan, format paket dan checksum.

### v1.3.0 — T-122 sampai T-128
Ketentuan ini menggantikan ketentuan sebelumnya jika menyangkut urutan indeks, aturan DNS, fitur otomatis dan ruang lingkup.
- FR-021 (T-122) E-03 menyimpan jumlah terpakai, indeks acak berurutan sesuai waktu alokasi dan riwayat waktu UTC, alamat serta alasan. Indeks lama 0 sampai next_index lama dikurangi satu tetap terpakai tanpa enumerasi. Semua pemicu memilih seragam dari subnet tersisa, tidak mengulang sampai reset atau recycle eksplisit ketika habis. Recycle tidak memilih alamat aktif dan mendukung jeda opsional sejak alokasi terakhir. Blacklist IP atau subnet melarang alokasi subnet yang dicakup. Stop/start melanjutkan alamat aktif. Kegagalan rotasi mempertahankan state. Riwayat dibatasi 1000 entri.
- FR-022 (T-123) E-01 menambah opsi profil untuk jadwal lokal harian, pemantauan berkala, verifikasi egress IPv6 via HTTPS, reconnect dan rotasi setelah gagal berulang, dengan batas percobaan. Doctor melaporkan kondisi lokal dan opsional uji DNS dan IP publik. Fitur tambahan nonaktif secara default.
- FR-023 (T-124) Wildcard *.domain hanya memblokir A subdomain, dengan apex tetap mengikuti aturan biasa. Proxy mendukung cache TTL terbatas dan DoH HTTPS tanpa fallback plaintext. Route domain IPv6 menggunakan AAAA dan kepemilikan sesi sesuai FR-025. Kill switch membatasi tujuan IPv6 pilihan ke tunnel selama sesi. Tidak ada fitur blok DNS IPv6.
- FR-024 (T-125) Autostart profil melalui layanan sistem, tray native Windows, pemeriksaan dan pemasangan pembaruan terverifikasi untuk portable, installer Windows, DEB dan RPM, backup privat dan restore ke profil baru tanpa menimpa state. Seluruhnya memakai executable yang sama. Tidak ada pengaktifan otomatis saat upgrade.

E-01 features memuat recycle, recycle_after, blacklist, schedule, reset_schedule, health_seconds, reconnect, rotate_failure, probe, cache, doh, domains dan protect. E-03 draws menyimpan indeks pilihan acak. Panjang bagian sekuensial lama adalah next_index dikurangi banyaknya draws. E-03 history menampung 1000 hasil terakhir. E-04 guard_id dan protected dicatat sebelum aturan OS. Pemicu tambahan schedule dan failure memakai mekanisme rotasi yang sama. Perintah dan batas operasional di README bagian Panduan v1.3.0.

### FR-025 — Pembaruan rute domain dinamis (T-126)

- AC1 `config set --domains abc.com,*.abc.com` menyimpan nama persis dan pola satu wildcard paling kiri per profil. Pola mencakup subdomain bertingkat, tidak mencakup nama induk. Daftar kosong menonaktifkan fitur.
- AC2 Daftar aktif mengaktifkan proxy DNS dan kebijakan resolver sesi. Pasang pemetaan IPv6 lokal saat start. Untuk nama persis lainnya, mulai pencarian AAAA di latar belakang setelah sesi aktif. Wildcard mempelajari nama konkret dari kueri AAAA yang cocok, tanpa kueri literal ke wildcard. Jawaban positif menunggu pemasangan rute /128 sebelum dikirim. Pemetaan lokal menetap selama sesi.
- AC3 Perbarui nama aktif saat TTL DNS berakhir melalui upstream proxy yang sama, tanpa memakai cache sistem atau restart. TTL rantai CNAME membatasi TTL AAAA. TTL nol dijadwalkan ulang setelah minimal satu detik. Jawaban negatif menghapus rute yang kedaluwarsa. Gangguan sementara dicoba ulang secara terbatas frekuensinya.
- AC4 Tambahkan rute baru sebelum membuang yang lama. Pertahankan rute yang masih dipakai nama lain, rute statis, rute milik pihak lain dan alamat rotasi. Patuhi batas gabungan 64 rute, catat kepemilikan sebelum operasi OS, pulihkan kegagalan parsial, dan batalkan pembaruan saat stop, reconnect, atau rollback. Simpan hanya rute milik sesi di E-04, tanpa menyimpan riwayat nama DNS.
- AC5 (T-130, menggantikan T-129) Start, domain lain dan rotasi tetap berjalan ketika pencarian AAAA gagal. Coba lagi melalui resolver profil setiap 5 detik setelah kegagalan dan setiap 30 detik untuk nama persis tanpa AAAA sampai berhasil atau sesi berakhir. Saat berhasil, pasang rute dan lanjutkan sesuai TTL. Catat perubahan status tanpa nama kueri. Untuk DNS IPv6 yang dicakup rute statis atau proteksi profil, gunakan alamat sumber IPv6 aktif dan ikuti rotasi. Biarkan OS memilih sumber untuk DNS lain.

### FR-026 — Satu jalur konfigurasi profil (T-128)

- AC1 Gunakan `config set` untuk opsi profil, DNS, rotasi, dan pemantauan, termasuk saat membuat profil baru. Validasi seluruh perubahan sebelum penyimpanan atomik. `config show` menampilkan pengaturan dan jumlah aturan tanpa kunci atau URL privat.
- AC2 `config domain` memakai `--host`, `config protect` memakai `--dst` dan `config blacklist` memakai `--ip`. Setiap daftar mendukung add, remove, list, clear. Add dan remove menerima satu atau beberapa entri dipisahkan koma. Tolak perubahan parsial, duplikat atau penghapusan entri yang tidak ada. Clear hanya mengosongkan daftar yang disebut, termasuk route, block dan map.
- AC3 `config unset <nama> ...` mengembalikan opsi tambahan ke default. Mematikan health turut mematikan reconnect dan rotate-failure. Menghapus probe mematikan rotate-failure. Menghapus ambang token menonaktifkan pemicunya. Pertahankan profil, impor, pool dan opsi lain. Kecuali aturan FR-029, perubahan opsi tambahan dan daftar baru memerlukan sesi berhenti, daftar dapat dibaca saat aktif.
- AC4 Bantuan menyebut efek tambah, ganti, hapus satu, dan hapus semua. Format E-01 tetap sama tanpa migrasi. Semantik ini melengkapi FR-021 sampai FR-025.

### FR-027 — Alamat sumber IPv6 aktif (T-132)

- AC1 Saat membuat tunnel, pertahankan IPv6 global impor di interface milik sesi dan hindari pemilihannya secara otomatis (SkipAsSource di Windows, preferred lifetime nol di Linux). Jangan ubah IPv4, ULA, link-local atau interface lain.
- AC2 Untuk koneksi IPv6 global baru tanpa binding aplikasi melalui rute statis maupun domain, sumber mengikuti alamat pool setelah start dan rotasi. Asumsikan prefix diteruskan server tanpa NAT66. Alamat tetap dan propertinya hilang bersama interface milik sesi.

### FR-028 — Rute DNS IPv6 saat impor (T-133)

- AC1 Tambahkan rute /128 untuk setiap server DNS IPv6 unicast global atau ULA di konfigurasi WireGuard saat impor. Lewati entri non-IP, IPv4, loopback, link-local, multicast dan alamat dengan zona. Jangan timpa rute yang sudah tersimpan atau hapus rute lama. Tolak seluruh impor jika batas 64 terlampaui.
- AC2 Gunakan kembali rute /128 resolver yang telah disediakan WireGuard pada interface tersebut tanpa mengambil kepemilikan. Rute baru dapat dihapus melalui perintah rute biasa. Profil lama tidak berubah sampai diimpor ulang.

### FR-029 — Pengubahan aturan saat sesi aktif (T-134)

- AC1 Untuk profil terpilih yang aktif, terapkan add, remove dan clear pada block, map, route dan domain serta penggantian daftar domains tanpa menghentikan tunnel, merotasi alamat atau mengubah timer. Impor dan opsi lain tetap memakai kebijakan sebelumnya.
- AC2 Gunakan aksi kontrol `rules` dan calon konfigurasi terpisah di direktori admin per ID tanpa kunci WireGuard. Daemon memvalidasi dan hanya mengambil empat daftar tersebut. Simpan konfigurasi secara atomik setelah penerapan berhasil. Pulihkan aturan lama jika penerapan gagal, pertahankan catatan kepemilikan jika pemulihan gagal.
- AC3 Pertahankan lease dan rute tujuan yang masih dibutuhkan nama lain, jangan hapus rute asing. Perbarui proxy lokal dan kebijakan DNS sesuai aturan aktif, termasuk aturan pertama dan terakhir. Di Windows dengan satu peer /0 dan DNS eksplisit, siapkan izin proxy di salinan runtime sejak awal meskipun daftar kosong. Perubahan berlaku untuk permintaan baru, cache aplikasi dapat bertahan sampai TTL habis.

### FR-024 — Lokasi dan pemilik backup profil (T-136)

- AC1 `backup` menyimpan profil yang berhenti dan state pool ke Documents pengguna. `backup <folder>` memakai direktori yang sudah ada. Keduanya membuat nama unik berisi nama profil dan waktu UTC. `backup <file>` tetap menerima nama file khusus. Tampilkan path hasil dan jangan timpa file lama.
- AC2 Batasi akses ke pemilik file dan SYSTEM di Windows. Gunakan SID akun pengguna yang menjalankan wgshift, termasuk saat elevasi UAC dengan akun yang sama. Di Linux gunakan pemilik asal sudo dan mode 0600. Tanpa sudo gunakan akun proses. Aturan privat untuk data internal dan format restore tetap berlaku.

### FR-024 - Pemilihan backup untuk restore (T-137)

- AC1 Di TTY, `restore` menampilkan backup JSON valid di Documents, terbaru dahulu. Pilih nomor lalu masukkan nama profil baru. Enter kosong atau EOF membatalkan tanpa mengubah profil. Abaikan symlink dan JSON lain.
- AC2 Terima path file atau direktori lain dan `--as <nama>`. Tanpa TTY wajib memberi file dan nama. Pertahankan profil terpilih dan jangan menimpa profil lama.

### FR-026 - Hapus perintah konfigurasi ganda (T-138)

- AC5 Hapus `settings` dan `pool blacklist` dari CLI dan bantuan. Gunakan `config set/show/unset` serta `config blacklist`. Tetap sediakan `pool status` dan `history`. Tidak ada perubahan format profil.

### FR-021 - Reset pool harian per profil (T-139)

- AC1 `config set --reset-schedule HH:MM` menyimpan `features.reset_schedule` dalam waktu lokal, nonaktif secara default. Gunakan `config unset reset-schedule` untuk mematikan. Validasi format dua digit. Perubahan dilakukan saat sesi berhenti.
- AC2 Saat jatuh tempo, pertahankan subnet aktif sebagai satu-satunya tanda pemakaian, riwayat, progres token dan blacklist. Simpan secara atomik tanpa mengubah tunnel. Bila jadwal rotasi juga jatuh pada menit yang sama, lakukan reset sebelum rotasi. Lanjutkan polling token jika pool sebelumnya habis.
- AC3 Jika jadwal terlewat saat sesi berhenti sejak konfigurasi terakhir, terapkan satu kali pada start berikutnya. Jangan reset dua kali pada hari yang sama karena restart. Reset manual tetap mengikuti FR-010.

### FR-022 - Jadwal rotasi dan reset mengikuti waktu lokal (T-140)

- AC1 `--schedule` dan `--reset-schedule` memakai jam lokal sistem dalam format HH:MM. Baca angka yang sudah tersimpan sebagai jam lokal tanpa konversi. Timestamp log dan state tetap UTC.
- AC2 Gunakan hari kalender lokal untuk jadwal berikutnya dan reset yang terlewat. Saat jam maju, gunakan menit pertama yang tersedia setelah lompatan. Saat jam diulang jalankan satu kali.

### FR-017 - Tambah, pilih, daftar dan hapus profil (T-141)

- AC9 `config profiles add <nama>` membuat penanda kosong `.wgshift-profile`, langsung memilih profil dan tidak membuat config atau state. `config use` dapat memilih profil kosong. `config set` tetap memerlukan semua opsi awal. `config set --profile <nama>` tetap membuat dan memilih profil langsung.
- AC10 `config profiles list` dan `config profiles` menampilkan kolom CONFIG berisi pending atau saved. Abaikan direktori tanpa config maupun penanda.
- AC11 `config profiles remove <nama>` hanya menghapus file milik profil. Tolak sesi aktif, sesi yang perlu pemulihan dan autostart terpasang. Hapus pilihan jika nama terpilih dihapus. Aturan fallback root default tetap berlaku. Pertahankan backup dan profil lain, termasuk ketika menghapus default.

### FR-030 - Dashboard watch (T-142)

- AC1 watch membaca profil, sesi, IP pool, handshake terakhir, total byte, laju dan jadwal lokal setiap dua detik atau --interval. Ctrl+C hanya menghentikan watch. --once dan pipa mencetak satu snapshot.

### FR-031 - Daftar rute dinamis aktif (T-143)

- AC1 route list meminta snapshot E-05 action routes dari daemon di bawah kunci sesi. Kirim hanya lease saat ini melalui direktori sementara privat per ID, bersihkan setelah dibaca. Jangan rekam nama di log. Tampilkan IP, TTL tersisa, waktu refresh lokal dan status termasuk pending atau mapped.

### FR-032 - Bandingkan DNS asli dan hasil proxy (T-144)

- AC1 dns lookup <domain> membandingkan A dan AAAA dari upstream sesi termasuk DoH dengan jawaban proxy. Kirim nama hanya untuk pemeriksaan eksplisit, melalui direktori sementara privat E-05 lookup. Tanpa proxy tampilkan hasil resolver sistem.

### FR-033 - Pemeriksaan rute IPv6 per domain (T-145)

- AC1 route check <domain> membaca AAAA pada sistem, rute kernel, pilihan sumber dan lease termasuk TTL. OK hanya jika sumber dan interface cocok dengan profil aktif. --probe memeriksa TCP 443 melalui jalur yang cocok.

### FR-034 - Salin profil privat (T-146)

- AC1 config profiles clone <sumber> <tujuan> menyalin config lengkap dan state pool yang berhenti ke profil baru. Jangan salin layanan, log, lock atau mengubah pilihan.

### FR-035 - Ganti nama profil (T-147)

- AC1 config profiles rename <lama> <baru> mengganti nama profil bernama yang berhenti, mempertahankan data dan pilihan. Tolak default, benturan nama, autostart dan sesi belum dibersihkan.

- AC2 (T-154) Pindahkan isi direktori profil bernama yang berhenti termasuk log di tunnel, hapus direktori lama setelah lock dilepas. Nama lama dapat langsung dipakai kembali. Terima tujuan kosong atau sisa runtime versi lama (control kosong, tunnel kosong atau berisi log.bin saja). Simpan log lama terpisah di dalam profil tujuan. Tolak konflik profil, tautan atau data tujuan lain tanpa menimpanya.

### FR-036 - Bandingkan konfigurasi dua profil (T-148)

- AC1 config diff <a> <b> hanya membaca profil terkonfigurasi dan membandingkan opsi serta daftar. Abaikan timestamp dan state. Redaksi isi WireGuard, URL DoH dan probe.

### FR-037 - Pelengkapan Tab dan riwayat prompt (T-149)

- AC1 wgshift shell membuka prompt TTY pada Windows dan Linux. Prompt lama Windows tetap bekerja. Tab melengkapi perintah, flag dan profil. Panah menelusuri 100 perintah sesi tanpa menyimpan ke disk. Pulihkan mode terminal sesudah membaca, pertahankan mode non-TTY.

### FR-038 - Bersihkan layar shell (T-150)

- AC1 Perintah `clear` dan `cls` di prompt membersihkan layar tanpa mengubah sesi, riwayat, atau konfigurasi. Tab menawarkan keduanya.
- AC2 Ctrl+L membersihkan layar dan menggambar ulang baris yang sedang diketik pada posisi kursor yang sama. Mode polos tetap bebas ANSI.

### FR-024 - Pembaruan sesuai jenis instalasi (T-151)

- AC1 `update` memeriksa versi stabil, menjelaskan metode yang terdeteksi dan tidak mengunduh paket. `update --apply` memilih aset untuk OS, arsitektur dan metode tersebut. Instalasi Windows memakai setup di Program Files, Linux memakai dpkg atau rpm bila paket wgshift terdeteksi sebagai pemilik /usr/bin/wgshift. Tolak pemilik paket yang tidak pasti. Pertahankan dukungan portable.
- AC2 Periksa ukuran dan SHA-256 metadata GitHub sebelum menjalankan installer atau mengganti file. Tolak sesi aktif atau belum bersih. Pertahankan konfigurasi dan jangan memulai ulang tunnel. Pulihkan EXE Windows sebelumnya bila setup gagal.
- AC3 Tampilkan kegagalan melalui update_failed. Setelah berhasil, keluar dari prompt agar pengguna menjalankan versi baru. Help menjelaskan metode, izin dan prasyarat.

## 8. Peran & Izin

| Aksi \ Peran | P-1 Operator (admin/root) | P-2 Pengguna lokal non-admin |
|---|---|---|
| `config set`, `config use`, `config route add`, `config route remove`, `config block add`, `config block remove` | ✓ | ✗ |
| `config show`, `config route list`, `config block list` | ✓ | ✗ (direktori data hanya untuk admin) |
| `start` | ✓ | ✗ |
| `rotate` | ✓ | ✗ |
| `status` | ✓ | Baca saja bila file state dapat dibaca (AC3 FR-006) |
| `reset` | ✓ | ✗ |
| `version`, `about`, `help` | ✓ | ✓ |

Di Windows, P-2 yang menjalankan perintah admin (termasuk `status`) akan diminta elevasi UAC sesuai FR-014; bila dibatalkan atau gagal berlaku `permission_denied`. Di Linux tidak ada elevasi otomatis.

Model isolasi: satu penyewa lokal (satu mesin), beberapa profil lokal terisolasi dengan satu profil default tersimpan untuk perintah berikutnya, dan satu sesi aktif per profil; tidak ada multi-tenancy atau autentikasi jaringan.

## 9. Model Data

```mermaid
erDiagram
  PROFILE_SELECTION ||--|| CONFIG : memilih_profil_default
  CONFIG ||--o{ ROUTE_CONFIG : berisi
  CONFIG ||--|| POOL_STATE : dipetakan_fingerprint
  POOL_STATE ||--o{ RUN_SESSION : dipakai_saat
  RUN_SESSION ||--o{ CONTROL_MESSAGE : memproses
```

Semua file berada di direktori data sistem: Linux `/var/lib/wgshift` untuk config dan state; Windows `%ProgramData%\wgshift` untuk keduanya. Flag global `--data-dir` mengganti lokasi akar untuk pengujian. Profil `default` berada langsung di akar direktori data (kompatibel dengan instalasi lama); profil bernama `<name>` berada di `<data-dir>/profiles/<name>` dan memiliki `config.json`, `state.json`, `session.json`, `run.lock`, direktori `control/`, `daemon.log`, serta `start.result` sendiri. Pemilihan profil default disimpan di `<data-dir>/profile.json` (E-06). Semua waktu disimpan UTC dalam format RFC 3339. File hosts OS hanya diakses untuk membersihkan peninggalan sesi lama.

### E-01 Config
| Field | Type | Required | Constraints / default | PII | Notes |
|---|---|---|---|---|---|
| version | integer | ya | `1` | tidak | versi skema |
| prefix | string | ya | CIDR IPv6 kanonik, unicast; prefix routed sekaligus blok pool, panjang `prefix_len` | tidak | contoh `2001:db8:abcd:1200::/60` |
| loopback_prefix_len | integer | ya | `prefix_len < nilai ≤ 128`; `nilai - prefix_len ≤ 32` | tidak | contoh `64` atau `62`; ukuran pool `2^(loopback_prefix_len - prefix_len)`; nama field dipertahankan untuk kompatibilitas |
| wireguard_config | string | wajib untuk start | isi satu .conf, maks. 1 MiB | ya | kunci privat dan konfigurasi klien |
| interface | string | ya | 1–255 karakter, tanpa karakter kontrol; harus ada di OS saat `start` | tidak | nama interface WireGuard, mis. `wg0`; berlaku untuk semua E-02 |
| interval_seconds | integer | ya | `0` atau `≥ 1` | tidak | `0` = rotasi otomatis nonaktif |
| routes | array E-02 | ya | 0–64 elemen; unik per `dst` | tidak | |
| host_maps | array {host,ip} | tidak | nama persis dan alamat IP unik per pasangan | tidak | jawaban lokal A/AAAA FR-019 |
| blocked_hosts | array string | tidak (default `[]`; selalu ditulis saat save) | 0–64 elemen; unik; hostname DNS kanonik huruf kecil, minimal dua label, tiap label 1–63 karakter `a-z0-9-` tanpa `-` di awal/akhir, bukan alamat IP | tidak | contoh `fb.com`, `www.example.com`; aturan DNS berlaku selama sesi aktif |
| updated_at | string | ya | RFC 3339 UTC | tidak | |

Index: tidak berlaku (file JSON tunggal). Soft delete: tidak. Retensi: sampai diubah operator. Rahasia: wireguard_config bila diimpor.

### E-02 RouteConfig
| Field | Type | Required | Constraints / default | PII | Notes |
|---|---|---|---|---|---|
| dst | string | ya | CIDR IPv6 kanonik | tidak | contoh `::/0` atau `2001:db8:ffff::/48`; identitas route |
| via | string | tidak | alamat IPv6 unicast valid | tidak | gateway opsional; boleh link-local |
| metric | integer | tidak | 1–9999 | tidak | kosong = default OS |

Dev route tidak disimpan; saat dipakai, dev selalu `E-01.interface`. Soft delete: tidak; penghapusan dilakukan lewat `config route remove` dengan identitas `dst`. Retensi: mengikuti E-01.

### E-03 PoolState
| Field | Type | Required | Constraints / default | PII | Notes |
|---|---|---|---|---|---|
| version | integer | ya | `1` | tidak | versi skema |
| config_fingerprint | string | ya | SHA-256 hex dari `prefix|loopback_prefix_len` kanonik | tidak | mendeteksi perubahan ruang alamat |
| next_index | integer | ya | `0..pool_size`; `pool_size = 2^(loopback_prefix_len - prefix_len)` | tidak | jumlah subnet terpakai = `next_index`; tidak naik saat `start` memakai ulang alamat |
| active_address | string | tidak | CIDR IPv6, atau null | tidak | alamat yang terakhir berhasil diterapkan; dipertahankan setelah stop untuk dipakai ulang `start` berikutnya; dikosongkan oleh `reset` |
| token_day | string | tidak | `YYYY-MM-DD` tanggal lokal polling token terakhir | tidak | penanda hari untuk `token_tier`; bila berbeda saat polling berikutnya, `token_tier` direset ke 0 lalu dikejar ke tier hari baru; disimpan bersama `token_tier`, dikosongkan oleh `reset` |
| token_tier | integer | tidak | `>= 0`; absen = baseline belum ada | tidak | jumlah kelipatan threshold token OpenCode yang sudah dicapai dan ditangani untuk jendela statistik harian aktif; disimpan setiap tier berhasil dicapai, dipertahankan antar stop/start, dikosongkan oleh `reset`; dipakai `start` untuk mengejar rotasi yang terlewat selama sesi tidak aktif |
| updated_at | string | ya | RFC 3339 UTC | tidak | |

Aturan: `config_fingerprint` hanya diturunkan dari `prefix` dan `loopback_prefix_len`, sehingga perubahan field config lain tidak memicu `state_mismatch`. Jika fingerprint tidak cocok dan `next_index > 0`, `start` gagal dengan `error[state_mismatch]` dan meminta `reset`; jika `next_index == 0`, `start` mengadopsi fingerprint config saat ini sebelum menaikkan `next_index`. Penulisan atomik: tulis file sementara di direktori yang sama, `fsync`, lalu rename.

### E-04 RunSession
| Field | Type | Required | Constraints / default | PII | Notes |
|---|---|---|---|---|---|
| pid | integer | ya | PID proses `start` | tidak | |
| started_at | string | ya | RFC 3339 UTC | tidak | |
| state | enum | ya | `starting`, `running`, `stopping`, `cleanup_failed` | tidak | |
| active_address | string | tidak | CIDR IPv6, atau null | tidak | alamat yang dipasang atau akan dipasang di interface `E-01.interface` |
| active_address_dev | string | tidak | 1–255 karakter, nama interface valid; kosong = sesi lama di loopback | tidak | interface tempat alamat aktif dipasang; ditulis sebelum perintah tambah dijalankan dan dipakai untuk cleanup |
| owned_tunnel | string | tidak | nama dari file .conf | tidak | niat menjalankan dan identitas untuk cleanup FR-018 |
| owned_routes | array route runtime | ya | 0–64 route yang ditambahkan sesi (field E-02 + `dev`) | tidak | `dev` = `E-01.interface` saat route ditambahkan; ditulis sebelum perintah tambah dijalankan dan dipakai untuk cleanup |
| owned_dns | string | tidak | ID aturan DNS milik sesi | tidak | rollback dan rekonsiliasi |
| owned_hosts | array string | ya | 0–64 hostname valid dan unik | tidak | penanda baris milik sesi versi lama untuk pemulihan |
| last_rotation_at | string | tidak | RFC 3339 UTC | tidak | |
| last_rotation_reason | enum | tidak | `startup`, `auto`, `manual` | tidak | |
| last_error | string | tidak | kode error terakhir | tidak | |

File dihapus setelah penghentian bersih; dipertahankan bila `cleanup_failed` atau proses mati mendadak. Lock sesi memakai file `run.lock`; keberadaan lock yang dipegang, bukan isi file, yang menentukan sesi aktif.

### E-05 ControlMessage
| Field | Type | Required | Constraints / default | PII | Notes |
|---|---|---|---|---|---|
| id | string | ya | 32 karakter heksadesimal acak | tidak | mencocokkan request dan response |
| action | string | ya | `rotate`, `stop`, `rules` | tidak | |
| created_at | string | ya | RFC 3339 UTC | tidak | |
| ok | boolean | response | `true` atau `false` | tidak | hanya di response |
| error_code | string | response | kosong bila `ok=true` | tidak | hanya di response |
| active_address | string | response | CIDR IPv6 bila rotasi sukses | tidak | hanya di response |
| completed_at | string | response | RFC 3339 UTC | tidak | hanya di response |

File request/response dibatasi maksimum 4 KiB; pesan dengan ukuran lebih besar atau JSON tidak valid ditolak dan dihapus oleh `start`.

### E-06 ProfileSelection
| Field | Type | Required | Constraints / default | PII | Notes |
|---|---|---|---|---|---|
| version | integer | ya | `1` | tidak | versi skema |
| name | string | ya | `^[a-z0-9][a-z0-9_-]{0,31}$`; bukan `con`, `prn`, `aux`, `nul`, `com1`–`com9`, `lpt1`–`lpt9` | tidak | nama profil default terpilih, mis. `default` atau `work` |

File `profile.json` berada di akar direktori data dan ditulis atomik (temp + `fsync` + rename). Jika file tidak ada, instalasi dengan `config.json` di akar memakai profil `default`; instalasi kosong harus memilih profil lewat `config set --profile <name>` sebelum perintah lain yang membutuhkan profil. Nama profil yang tidak valid ditolak tanpa menyentuh disk.

## 10. Kontrak API & Integrasi

Style: CLI lokal, bukan HTTP. Semua output CLI, kode error, dan teks `hint` berbahasa Inggris; dokumen dan komentar kode memakai Bahasa Indonesia. Output data ke stdout; error ke stderr dengan format `error[kode]: message`, baris `hint` opsional yang titik duanya sejajar dengan titik dua `error[kode]:`, dan satu baris kosong di akhir blok error. Exit code: `0` sukses, `1` error operasional, `2` error penggunaan/validasi. Tidak ada warna wajib; output tetap terbaca tanpa TTY.

| ID | Aksi | Tujuan | Peran | Request | Response | Error | FR |
|---|---|---|---|---|---|---|---|
| API-01 | `config set` | Membuat atau mengubah profil dan menjadikannya default | P-1 | `--profile <name>` untuk memilih/membuat profil (wajib bila belum ada pilihan); flag `--prefix`, `--loopback-prefix`, `--wg-config <file.conf>` (atau `--interface` untuk persiapan), `--interval` opsional (default 0 = nonaktif) | ringkasan config dengan `Profile: <name>`, exit 0 | `invalid_config`, `profile_required`, `pool_in_use`, `permission_denied` | FR-001, FR-006, FR-017 |
| API-02 | `config show` | Menampilkan profil default tersimpan | P-1 | tidak ada | tabel config dengan `Profile: <name>`, exit 0 | `profile_required`, `config_missing`, `permission_denied` | FR-001, FR-017 |
| API-03 | `config route add` | Menambah route persisten pada profil default | P-1 | `--dst <ipv6/prefix[,...]>` (daftar dipisah koma), `--via` opsional, `--metric` opsional; dev dari `E-01.interface` | `Profile: <name>` + ringkasan route (`Route added:` atau `Routes added:`), exit 0 | `profile_required`, `config_missing`, `invalid_route`, `route_exists`, `route_limit`, `permission_denied` | FR-002, FR-006, FR-017 |
| API-04 | `config route remove` | Menghapus route persisten pada profil default | P-1 | `--dst` | `Profile: <name>` + konfirmasi, exit 0 | `profile_required`, `route_not_found`, `permission_denied` | FR-002, FR-006, FR-017 |
| API-05 | `config route list` | Menampilkan daftar route profil default | P-1 | tidak ada | `Profile: <name>` + tabel route, exit 0 | `profile_required`, `permission_denied` | FR-002, FR-017 |
| API-06 | `start` | Menjalankan sesi background profil default | P-1 | tidak ada (tanpa `--profile`) | `Session started in background`, `Profile: <name>` + path log, exit 0 | `profile_required`, `invalid_config` (bila `--profile`), `config_missing`, `permission_denied`, `run_active`, `state_mismatch`, `interface_missing`, `route_remove_failed`, `route_add_failed`, `addr_add_failed`, `host_block_failed`, `cleanup_failed`, `start_failed`, `timeout` | FR-003, FR-004, FR-005, FR-006, FR-007, FR-011, FR-012, FR-015, FR-017 |
| API-07 | `rotate` | Meminta rotasi manual ke sesi aktif profil default | P-1 | tidak ada | alamat baru, exit 0 | `profile_required`, `permission_denied`, `not_running`, `shutting_down`, `rotate_in_progress`, `pool_exhausted`, `timeout` | FR-006, FR-008, FR-017 |
| API-08 | `status` | Menampilkan status read-only profil default | P-1, P-2 bila terbaca | tidak ada | ringkasan config (termasuk `profile` dan status token), sesi, pool, route, exit 0 | `profile_required`, `config_missing`, `permission_denied` | FR-006, FR-009, FR-013, FR-017 |
| API-09 | `reset` | Mengosongkan tanda terpakai profil default | P-1 | `--yes` opsional; konfirmasi interaktif bila tidak ada | ringkasan pool setelah reset, exit 0 | `profile_required`, `permission_denied`, `run_active`, `confirmation_required`, `cleanup_failed` | FR-006, FR-010, FR-011, FR-017 |
| API-10 | `version`, `help [perintah...\|all]` | Ringkasan tanpa argumen, referensi lengkap atau bantuan perintah dan subperintah. Mendukung akhiran `help`, `-h` dan `--help`. Tanpa UAC, pembacaan profil atau eksekusi perintah. | P-1, P-2 | topik opsional | teks ASCII, exit 0 | topik tidak dikenal menghasilkan `unknown_command`, exit 2 | FR-014 |
| API-11 | `config block add` | Menambah host ke daftar block IPv4 profil default | P-1 | `--host <domain[,...]>` (daftar dipisah koma) | `Profile: <name>` + `Host blocked: <host>` atau `Hosts blocked: <host1>, <host2>`, exit 0 | `profile_required`, `config_missing`, `invalid_host`, `host_exists`, `host_limit`, `permission_denied` | FR-012, FR-006, FR-017 |
| API-12 | `config block remove` | Menghapus host dari daftar block profil default | P-1 | `--host <domain>` | `Profile: <name>` + `Host unblocked: <host>`, exit 0 | `profile_required`, `config_missing`, `host_not_found`, `permission_denied` | FR-012, FR-006, FR-017 |
| API-13 | `config block list` | Menampilkan daftar host yang diblokir pada profil default | P-1 | tidak ada | `Profile: <name>` + tabel `HOST`, exit 0 | `profile_required`, `config_missing`, `permission_denied` | FR-012, FR-017 |
| API-14 | `stop` | Menghentikan sesi background profil default | P-1 | tidak ada | `Session stopped`, exit 0 | `profile_required`, `permission_denied`, `not_running`, `shutting_down`, `cleanup_failed`, `timeout` | FR-006, FR-015, FR-017 |
| API-15 | `about` | Menampilkan nama proyek, versi, author, dan lisensi | P-1, P-2 | tidak ada | ringkasan `version`, `author`, `license` (MIT), `description`, exit 0 | tidak ada | FR-016 |
| API-16 | `config use` | Memilih profil yang ada sebagai default atau menampilkan default | P-1 | `<name>` opsional | `Default profile: <name>` (atau `none`), exit 0 | `invalid_config`, `config_missing`, `permission_denied` | FR-017 |
| API-17 | `config profiles [add/remove/list]` | Tambah, hapus atau lihat profil | P-1 | nama untuk add dan remove | konfirmasi atau tabel `PROFILE`, `DEFAULT`, `CONFIG` | `invalid_config`, `permission_denied`, `run_active` | FR-017 |
| API-18 | `config map add/remove/list` | Pemetaan lokal | P-1 | --host, --ip sesuai FR-019 | Profil dan hasil | invalid_host, invalid_config, host_exists, host_not_found, permission_denied | FR-019 |

Daftar kode error: `invalid_config`, `invalid_route`, `route_exists`, `route_not_found`, `route_limit`, `pool_in_use`, `config_missing`, `profile_required`, `permission_denied`, `run_active`, `not_running`, `shutting_down`, `rotate_in_progress`, `pool_exhausted`, `state_mismatch`, `confirmation_required`, `interface_missing`, `route_remove_failed`, `route_add_failed`, `addr_add_failed`, `host_block_failed`, `cleanup_failed`, `start_failed`, `timeout`, `unknown_command`, `invalid_host`, `host_exists`, `host_not_found`, `host_limit`.

Integrasi:
| Sistem | Tujuan | Arah | Metode | Penanganan kegagalan |
|---|---|---|---|---|
| Interface WireGuard | Interface tujuan route dan sumber prefix routed | keluar | Windows memakai service wgshift dengan WireGuardNT tertanam. Linux memakai kernel WireGuard, wgctrl dan Netlink | start_failed bila konflik/dependensi gagal, interface_missing bila belum siap, cleanup_failed bila gagal berhenti |
| Stack jaringan OS | Tambah/lepas alamat aktif di `E-01.interface` dan route | keluar | Linux memakai Netlink; Windows: `netsh interface ipv6` dengan `store=active` | Perintah dijalankan tanpa shell; kegagalan memicu rollback; output diverifikasi dengan exit code perintah, bukan parsing teks terlokalisasi |
| Direktori data | Config, state, lock, request/response | lokal | File JSON atomik dan advisory file lock | File sementara dibersihkan saat start berikutnya; lock bebas + `RunSession` sisa memicu rekonsiliasi |
| Resolver OS | Filter A dan pemetaan A/AAAA | lokal | NRPT Windows atau resolvectl/openresolv Linux | host_block_failed memicu rollback, cleanup_failed menyimpan sisa aturan |

## 11. Inventaris Layar & Permukaan CLI

| ID | Permukaan | Perintah | Peran | Tujuan / aksi utama | Komponen utama | State yang dicakup | FR |
|---|---|---|---|---|---|---|---|
| S-01 | Konfigurasi | `config set`, `config show`, `config route add/remove/list`, `config block add/remove/list`, `config map add/remove/list` | P-1 | Mengisi profil, route persisten, dan daftar block hosts IPv4 | ringkasan tabel, pesan validasi | kosong (config belum ada) · progres (menyimpan) · error (`invalid_config`, `invalid_route`, `route_exists`, `route_not_found`, `route_limit`, `pool_in_use`, `invalid_host`, `host_exists`, `host_not_found`, `host_limit`) · tanpa izin (`permission_denied`) · domain (config terbaca, 64 route, 64 host) | FR-001, FR-002, FR-006, FR-012 |
| S-02 | Sesi background | `start`, `stop` | P-1 | Menjalankan sesi background dan menghentikannya lewat kanal kontrol | pesan started/stopped, path log, event di `daemon.log` | kosong (config belum ada) · progres (`starting`, `rotating`, `stopping`) · error (`route_add_failed`, `addr_add_failed`, `host_block_failed`, `cleanup_failed`, `run_active`, `state_mismatch`, `start_failed`, `not_running`, `timeout`) · tanpa izin (`permission_denied`) · domain (`recovery_needed`, `pool_exhausted`) | FR-003, FR-004, FR-005, FR-006, FR-007, FR-008, FR-011, FR-012, FR-015 |
| S-03 | Rotasi manual | `rotate` | P-1 | Meminta satu rotasi ke sesi aktif dan menunggu hasil | pesan hasil alamat baru atau error | kosong (tidak ada sesi) · progres (menunggu response ≤ 10 detik) · error (`not_running`, `shutting_down`, `pool_exhausted`, `timeout`) · tanpa izin (`permission_denied`) · domain (`rotate_in_progress`) | FR-005, FR-006, FR-008 |
| S-04 | Status | `status` | P-1, P-2 bila file terbaca | Melihat ringkasan config (termasuk status token), sesi, pool, dan route | tabel status | kosong (config belum ada) · progres (tidak ada; read-only) · error (`config_missing`, `permission_denied`) · tanpa izin (`permission_denied`) · domain (`running`, `stopped`, `recovery_needed`) | FR-006, FR-009, FR-011, FR-013 |
| S-05 | Reset | `reset` | P-1 | Mengosongkan tanda pool setelah konfirmasi | prompt konfirmasi, ringkasan hasil | kosong (0 terpakai) · progres (menunggu konfirmasi, membersihkan sisa) · error (`confirmation_required`, `cleanup_failed`) · tanpa izin (`permission_denied`) · domain (`run_active`, sukses) | FR-006, FR-010, FR-011 |
| S-06 | Prompt interaktif Windows | `wgshift.exe` tanpa argumen (TTY) | P-1 | Menjalankan perintah berulang di jendela elevated setelah double-click | prompt `wgshift> `, output perintah, blok error | kosong (baris kosong diabaikan) · progres (`start`/`stop`) · error (tidak menutup prompt) · tanpa izin (UAC dibatalkan -> `permission_denied` exit 1) · domain (`exit`/`quit`/EOF keluar 0) | FR-006, FR-014, FR-015 |

Di Windows, perintah pada S-01 sampai S-05 yang memerlukan admin diminta elevasi UAC lebih dulu via FR-014. Tidak ada antarmuka grafis. Setiap permukaan CLI wajib menangani empat state dasar (kosong, progres, error, tanpa izin) dan state domain yang tercantum.

## 12. Kebutuhan Non-fungsional

| ID | Kategori | Kebutuhan (dengan angka atau standar) | Cara verifikasi |
|---|---|---|---|
| NFR-001 | Performa | `rotate` manual selesai ≤ 3 detik p95 dan ≤ 10 detik maksimum; `start` siap (route + alamat terpasang) ≤ 5 detik p95 pada mesin referensi 4 vCPU, SSD, WireGuard aktif | 50 eksekusi benchmark di integration test Windows dan Linux |
| NFR-002 | Keandalan | Config dan state ditulis atomik (temp + `fsync` + rename); 0 file JSON rusak setelah 100 siklus kill paksa pada titik acak selama penulisan | Tes crash-injection di 100 iterasi |
| NFR-003 | Pemulihan | Rekonsiliasi sesi basi selesai ≤ 5 detik p95; 0 alamat/route/aturan DNS milik aplikasi tersisa setelah 20 siklus kill lalu mulai ulang | Integration test `TestRecovery_*` |
| NFR-004 | Keamanan hak akses | 100% perintah mutasi menolak akun non-admin sebelum perubahan; direktori data hanya dapat ditulis root/Administrators/SYSTEM; di Linux direktori mode `0700` dan file mode `0600`; 0 percobaan tulis dari akun non-admin berhasil | Tes akun non-admin dan pemeriksaan mode/ACL di CI |
| NFR-005 | Keamanan input | 100% input divalidasi sebelum mencapai OS; 0 perintah shell; 0 dari 20 payload injeksi (mis. nama interface `wg0; rm -rf /`, gateway berisi spasi dan `;`, host berisi baris baru atau `;`) lolos validasi | Unit test adversarial dan tinjauan pemakaian `exec.CommandContext` tanpa shell |
| NFR-006 | Kompatibilitas | Binary untuk `windows/amd64`, `linux/amd64`, `linux/arm64`; dukungan resmi Windows 10/11 22H2+ dan Linux dengan kernel WireGuard (Q-3); CI matrix lulus 100% di `windows-latest` dan `ubuntu-latest` | Build matrix dan integration test CI |
| NFR-007 | Observabilitas | 100% perubahan route/alamat dan rotasi menghasilkan 1 baris log UTC RFC 3339 berisi event, reason, alamat lama/baru, hasil, dan kode error; log rotasi tertulis ≤ 100 ms setelah operasi selesai | Pemeriksaan log di integration test dan skema field |
| NFR-008 | CLI & exit code | 100% error menampilkan kode error dan langkah lanjut dalam bahasa Inggris dengan titik dua baris `hint` sejajar titik dua `error[kode]:` dan baris kosong di akhir blok; exit code `0` sukses, `1` error operasional, `2` error penggunaan/validasi; output tetap terbaca tanpa warna dan tanpa TTY; 20 kasus output golden test lulus | Golden tests dan tes exit code |
| NFR-009 | Privasi & jaringan | Tanpa telemetri. Proxy DNS lokal hanya meneruskan kueri ke resolver sesuai FR-012. WireGuard menghubungi peer sesuai config operator. Kunci disimpan lokal sesuai FR-018 dan tidak masuk output | Tinjauan dependensi dan audit kode |
| NFR-010 | Skalabilitas | Mendukung 64 route dan 64 blocked hosts per profil serta ruang pool hingga 2^32 subnet (selisih panjang prefix routed dan pool ≤ 32); tanpa enumerasi ruang pool, waktu O(k log k) terhadap jumlah alokasi dan aturan k | Unit test prefix `/32` + pool `/64` (4.294.967.296 subnet), 64 route, dan 64 blocked hosts |

Ketentuan UI peramban (progress bar navigasi dan dialog konfirmasi) tidak berlaku: produk ini CLI native, bukan aplikasi peramban.

## 13. Arsitektur Teknis & Stack

Bentuk arsitektur: CLI monolitik satu binary, tanpa server dan tanpa database. Alasan: satu operator di satu mesin, semua state berupa file lokal, dan operasi jaringan dijalankan lewat perintah OS yang sudah ada.

| Layer | Pilihan | Versi (terverifikasi 2026-12-29) | Alasan untuk proyek ini | Alternatif yang ditolak & alasan |
|---|---|---|---|---|
| Bahasa / runtime | Go | 1.27.5 (terverifikasi 2026-12-29) | Binary statis, cross-compile Windows/Linux tanpa runtime tambahan, `net/netip` matang | Rust (kurva belajar lebih tinggi untuk operator yang memilih Go), Python (butuh runtime) |
| Parser CLI | `flag` + dispatcher internal (stdlib) | Go 1.27.5 stdlib | Hanya 10 aksi dengan flag sederhana; menghindari dependensi | Cobra (dependensi tambahan untuk pohon perintah kecil), urfave/cli (sama) |
| Aritmetika prefix IPv6 | `net/netip` (stdlib) | Go 1.27.5 stdlib | Tipe `Prefix`/`Addr` dan parsing kanonik tanpa library luar | Aritmetika byte manual (rawan salah), library IP pihak ketiga (tidak perlu) |
| Config & state | JSON via `encoding/json`, tulis atomik | Go 1.27.5 stdlib | Format terbaca manusia, skema kecil, mudah diuji | SQLite (butuh CGO atau driver), YAML/TOML (dependensi tambahan) |
| Adapter jaringan OS & statistik lokal | Netlink di Linux, `os/exec` ke `netsh`, dan `opencode stats --days 1 --json`; DNS mengikuti FR-012/019 | wgctrl-go + vishvananda/netlink, `netsh` (Windows 10/11 22H2+), `opencode` di PATH untuk FR-013 | Perilaku sama dengan yang dipakai operator; mudah diuji dengan fake runner/provider; tanpa CGO | `vishvananda/netlink` + Win32 IP Helper API (dua implementasi native, lebih banyak kode), membaca langsung DB OpenCode (skema tidak stabil) |
| Cek hak admin & elevasi | `os.Geteuid` (Linux) + `golang.org/x/sys/windows` + `ShellExecuteExW` verb `runas` | `x/sys` v0.51.0 (terverifikasi 2026-12-29) | Pemeriksaan token admin yang andal di Windows dan relaunch UAC tanpa shell (FR-014); modul resmi Go | Parsing `whoami /groups` atau `net session` (bergantung bahasa OS dan rapuh), `powershell Start-Process` (butuh shell) |
| Lock sesi | `github.com/gofrs/flock` | v0.13.2 (terverifikasi 2026-12-29) | Advisory lock lintas platform (`flock`/`LockFileEx`), tanpa CGO | File PID saja (race dan PID basi), `x/sys` langsung (lebih banyak kode platform) |
| Kanal kontrol lokal | File `control/request.json` + `control/response.json` | Go 1.27.5 stdlib | Tanpa listener jaringan; mewarisi proteksi direktori admin-only; poll 250 ms | Unix socket/named pipe (butuh `go-winio` dan pengaturan ACL), TCP localhost (listener dan token tambahan) |
| Logging | `log/slog` (stdlib) + file `daemon.log` | Go 1.27.5 stdlib | Event sesi background ditulis sebagai baris `key=value` ke `daemon.log` tanpa dependensi | Library log pihak ketiga (tidak perlu) |
| Testing | `testing` + fake runner + integration build tag | Go 1.27.5 stdlib | Tabel test, tanpa dependensi; integration di OS nyata | testify (tidak perlu), testcontainers (tidak relevan) |
| CI & rilis | GitHub Actions matrix + `go build` cross-compile | Toolchain Go 1.27.5 (terverifikasi 2026-12-29) | Tiga target build dari satu runner; tanpa tool rilis tambahan | GoReleaser (ditunda sampai kebutuhan paket rilis bertambah) |

Tidak berlaku untuk proyek ini: database, ORM, autentikasi pengguna, background job server, object storage, email, hosting server, dan frontend. Rahasia lokal mengikuti FR-018.

```mermaid
flowchart LR
  Op[Operator] --> CLI[wgshift CLI]
  CLI --> Cfg[(config.json)]
  CLI --> State[(state.json)]
  CLI --> Ctrl[(run.lock + control/)]
  CLI --> Adapter[Adapter OS: ip / netsh]
  Adapter --> IF[Interface WireGuard: alamat aktif]
  Adapter --> RT[Route milik sesi]
  Adapter --> DNS[Proxy DNS lokal dan aturan resolver]
  Run[Proses run] --> Ctrl
  Run --> Adapter
  Run --> Pool[PoolState]
  Rotate[Perintah rotate] --> Ctrl
```

Repository layout:
```
cmd/wgshift/        # composition root dan dispatch perintah
internal/cli/             # definisi perintah, flag, output, exit code
internal/config/          # skema config, validasi route, load/save atomik
internal/pool/            # aritmetika prefix IPv6 dan alokasi indeks
internal/state/           # state, session, lock, request/response, rekonsiliasi
internal/dnsproxy/        # proxy DNS UDP/TCP
internal/runner/          # adapter OS, tunnel, resolver, pemulihan hosts lama
internal/daemon/          # loop run, timer, rotasi, rollback, cleanup
```
Setiap paket memiliki test sendiri; `internal/runner` diuji dengan fake runner dan integration test bertag `integration`.

Environment: local (mesin operator dengan Go 1.27.5) · CI (`windows-latest`, `ubuntu-latest`) · production (binary di mesin operator, dijalankan sebagai admin/root). Tidak ada staging server. CI gates: `gofmt -l`, `go vet ./...`, `go test ./...`, tes integrasi runner (Windows dengan resource WireGuardNT dan hak admin, Linux dengan root di namespace terisolasi), cross-compile tiga target, `govulncheck ./...`, dan pemeriksaan tidak ada secret.

### 13.1 Alur kerja & tooling agen

Rekomendasi agar agen pemrogram menjaga konteks PRD → TASKS → kode dan tetap disiplin (detail: `references/agent-tooling.md`):

| Tool | Keputusan | Setup | Alasan untuk proyek ini |
|---|---|---|---|
| Graphify (graf pengetahuan repo, PyPI `graphifyy`) | Adopt (dipilih pengguna 2026-12-29) | `uv tool install graphifyy`; `graphify install --platform opencode`; `/graphify .` setelah dokumen selesai; `/graphify . --update` setelah dokumen berubah; `graphify hook install` setelah ada kode | Menghubungkan FR, entitas, dan task ke paket Go tanpa membaca ulang semua file |
| karpathy-guidelines (skill) | Adopt (dipilih pengguna 2026-12-29) | Skill sudah tersedia di lingkungan agen; aturan juga ditulis di `AGENTS.md` | Mencegah kode spekulatif, perubahan di luar task, dan klaim selesai tanpa verifikasi |

Konvensi yang membuat graf berguna: ID stabil (`FR-`, `E-`, `API-`, `NFR-`, `T-`) ditulis di komentar kode, nama test, dan pesan commit; matriks ketertelusuran §21 diperbarui saat requirement berubah.

### 13.2 Praktik terbaik & konvensi stack

- **Pola idiomatik yang diikuti:** parse dan mask prefix dengan `net/netip` sebelum operasi apa pun; semua perintah OS lewat `exec.CommandContext` dengan argumen terpisah tanpa shell; resolusi nama interface dari `net.Interfaces()` sebelum dipakai; tulis file state dengan pola temp + `fsync` + rename; lock dipegang selama sesi aktif; timer rotasi memakai `time.Timer` yang di-reset, bukan `time.After` di dalam loop; error domain dikembalikan sebagai tipe error berkode dan dipetakan ke exit code di satu tempat; test tabel dengan fake `Runner` untuk logika rotasi dan rollback; file khusus OS memakai build tag (`_linux.go`, `_windows.go`).
- **Anti-pola yang dihindari:** merangkai perintah shell dari string; mem-parsing output `netsh`/`ip` yang terlokalisasi; menyimpan daftar penuh 2^32 subnet di memori (simpan hanya alokasi dan panjang rentang lama); lock berbasis file PID tanpa advisory lock; `cgo` (menghambat cross-compile); mengabaikan error `Close`/`Sync` saat menulis state; memakai `time.Sleep` panjang di test timer.
- **Serah terima ke playbook:** arsitektur dan keamanan mengikuti `arch-studio/stacks/go.md`; CI, packaging, dan operasi mengikuti `devops-studio` saat tim siap menambah rilis otomatis.

## 14. Keamanan & Privasi

| Ancaman (STRIDE) | Lokasi | Mitigasi |
|---|---|---|
| Spoofing | Kanal kontrol `rotate` | Direktori data hanya dapat ditulis admin/root; permintaan membawa `id` acak 32 hex dan response harus cocok; perintah `rotate` memeriksa hak admin sebelum menulis request |
| Tampering | `config.json`, `state.json`, dan file hosts OS | Direktori data admin-only (Linux `0700`, Windows ACL Administrators/SYSTEM); validasi ulang seluruh field saat load; `config_fingerprint` mendeteksi perubahan ruang alamat; file hosts hanya diubah pada baris bertanda `# wgshift-block` milik sesi, hostname divalidasi ketat, penulisan atomik mempertahankan baris/mode pengguna dan mengikuti symlink |
| Repudiation | Aksi operator | Setiap perubahan route/alamat, rotasi, start, stop, dan reset dicatat ke log stdout dengan timestamp UTC, event, reason, dan hasil; operator dapat mengalihkan ke journald atau file log |
| Information disclosure | Config, state, log | File berisi kunci hanya untuk admin/root dan SYSTEM, log hanya memuat prefix, alamat, nama interface, route, dan kode error |
| Denial of service | Request `rotate` berulang | Hanya satu request aktif; ukuran file request/response ≤ 4 KiB; lock sesi mencegah dua `start`; listener DNS hanya loopback |
| Elevation of privilege | Eksekusi perintah OS dan file hosts | Cek admin/root sebelum mutasi; tidak ada shell; argumen IPv6 divalidasi `net/netip`; nama interface harus ada di daftar interface OS; `metric` dibatasi 1–9999; hostname divalidasi sebagai DNS huruf kecil tanpa baris baru |

Inventaris PII: tidak ada. Secret: config WireGuard dalam teks biasa di config.json dan salinan runtime privat. Backup: tidak ada backup otomatis; config dan state dapat dibuat ulang dengan `config` dan `reset`.

## 15. Analitik & Observabilitas

| Event | Pemicu | Properti | Dipakai untuk metrik |
|---|---|---|---|
| `config_updated` | `config set` atau perubahan route berhasil | prefix, loopback_prefix_len, interval_seconds, route_count | — |
| `session_started` | `start` memperoleh lock dan lolos preflight | pid, prefix | — |
| `reconciliation_completed` | Sesi basi berhasil dibersihkan | removed_address, removed_routes, removed_hosts | M-3 |
| `session_ready` | Route dan alamat awal terpasang | active_address, prefix_len, used_count, pool_size | M-1 |
| `rotation_succeeded` | Rotasi otomatis atau manual berhasil | reason (`auto`/`manual`/`token`), old_address, new_address, next_index, duration_ms | M-1, M-2 |
| `rotation_failed` | Rotasi gagal | reason (`auto`/`manual`/`token`), error_code, active_address, next_index, duration_ms | M-2, M-3 |
| `token_stats_failed` | `opencode stats --days 1 --json` gagal dibaca | error_code, message | — |
| `cleanup_completed` | Stop normal selesai | removed_address, removed_routes, removed_hosts, remaining_routes | M-3 |
| `cleanup_failed` | Stop atau rekonsiliasi gagal | error_code, remaining_items | M-3 |
| `reset_completed` | `reset` berhasil | previous_next_index, pool_size | — |

Log: `log/slog` teks ke stdout untuk `start` (satu baris per event, timestamp UTC RFC 3339), error ke stderr. Traces dan metrik jaringan tidak berlaku untuk CLI lokal. Tidak ada pengiriman telemetri ke luar. Peringatan untuk operator: exit code bukan 0, `cleanup_failed`, atau `pool_exhausted` di log.

## 16. Strategi Pengujian & Definition of Done

| Level | Cakupan | Tool | Gate |
|---|---|---|---|
| Unit | Aritmetika prefix dan indeks, validasi config/route/host, state/fingerprint, editor file hosts (baris pengguna, marker, permission, symlink), penjadwalan timer dengan fake clock, parsing request/response, pemetaan error ke exit code | `go test ./...` | CI wajib, Windows dan Linux |
| Integration | Adapter OS nyata: tambah/lepas alamat `/62` dan `/64` di interface WireGuard, tambah/lepas route, rollback, crash-injection, rekonsiliasi, kanal kontrol `rotate` | Prosedur integrasi di README (admin/root) | CI wajib di `windows-latest` dan `ubuntu-latest` |
| End-to-end manual | WireGuard nyata di Windows 10/11 dan Linux: `start` memasang alamat dan route, koneksi keluar `curl -6` memakai alamat aktif, `rotate` mengganti alamat, stop membersihkan | Checklist pilot | Gate Fase 0 dan pilot Fase 1 |
| Adversarial | Nama interface, gateway, prefix, metric, hostname, dan file request berisi input tidak valid atau berbahaya | Unit test + tinjauan kode | Sebelum rilis |

Definition of Done (per FR): semua AC otomatis atau diverifikasi manual dan dicatat · unit test dan integration test relevan lulus · error path dan state sesuai §11 · dokumen dan changelog diperbarui bila perilaku berubah · `gofmt`, `go vet`, `go test` bersih · tidak ada dependensi baru tanpa alasan · verifikasi task di TASKS.md lulus.

## 17. Rilis, Migrasi & Operasi

- **Rilis:** Fase 0 dibangun dan diuji di Windows + Linux sampai gate spike lulus; Fase 1 diuji di mesin operator selama 7 hari sebelum dianggap stabil. Tidak ada feature flag; binary baru menggantikan binary lama.
- **Migrasi data:** skema file memakai field `version`; jika versi tidak dikenal, perintah gagal dengan pesan yang meminta upgrade, bukan menimpa file. Perubahan skema 0.4 menghapus `pool_prefix_len`/`--pool-prefix`: config lama tidak dimigrasikan otomatis; operator harus menghentikan `start`, menjalankan `reset --yes` untuk menyelaraskan state/fingerprint, lalu `config set` ulang dengan `--prefix` sebagai blok pool utama (mis. `/60`) dan `--loopback-prefix` (mis. `64`). Perubahan skema 0.5 menghapus field `dev` pada route dan flag `--dev`: field lama diabaikan saat load dan hilang saat config ditulis ulang; operasi route cukup memakai `--dst`. Perubahan skema 0.6 memindahkan alamat aktif dari loopback ke `E-01.interface` dan menambah field `active_address_dev` di `RunSession`; sesi basi tanpa field itu tetap dibersihkan dari loopback. Perubahan skema 0.9 menambah field opsional `blocked_hosts` di `Config` dan `owned_hosts` di `RunSession`; file lama tanpa kedua field dimuat dengan array kosong, dan versi 0.24 hanya membersihkan entri lama yang tersisa.
- **Pelatihan / onboarding:** README berisi urutan `config set` → `config route add` → `start` → `rotate` → `reset`, contoh untuk Windows (`wg0` diganti nama interface WireGuard sebenarnya) dan Linux, serta cara menjalankan sebagai admin/root; di Windows, UAC diminta otomatis dan double-click `wgshift.exe` membuka prompt interaktif `wgshift>` (FR-014).
- **Dukungan:** operator adalah pemilik mesin; tidak ada on-call. Log `daemon.log` dan kode error menjadi bahan diagnosis.
- **Rollback:** hentikan sesi dengan `wgshift stop` agar alamat dan route dilepas; hapus binary dan direktori data bila ingin bersih total. Konfigurasi WireGuard tidak disentuh aplikasi.
- **Operasi:** `start` menjalankan sesi sebagai proses background dan `stop` menghentikannya. Jika operator ingin menjalankan otomatis saat boot, itu di luar Fase 1 (NG-5); pengelolaan proses diserahkan ke mekanisme OS pilihan operator.

## 18. Risiko & Mitigasi

| ID | Risiko | Likelihood | Impact | Mitigasi | Owner |
|---|---|---|---|---|---|
| R-1 | Windows atau Linux menolak alamat global IPv6 dengan prefix `/62` di interface WireGuard, atau alamat tidak dipakai untuk koneksi keluar | M | H | Spike Fase 0 di Windows 10/11 dan Linux dengan WireGuard nyata untuk `/62` dan `/64` sebelum FR-003/FR-004 dibangun; Q-1 harus terjawab sebelum Fase 1 | Operator + Eng |
| R-2 | Source address selection memilih alamat ULA tunnel (mis. `fdab::3`) alih-alih alamat prefix aktif, atau server melakukan NAT66, sehingga exit IP tidak sama dengan alamat aktif | M | H | Alamat aktif dipasang di interface WireGuard yang sama dengan route keluar sehingga source selection OS memilih alamat dari prefix untuk tujuan global; verifikasi dengan `ping -6 -S <alamat-aktif>` dan layanan echo IPv6 (Q-2, Q-5); prasyarat server me-route prefix pool kembali ke klien, mengizinkan prefix di `AllowedIPs` peer klien, dan tidak NAT66; bila gagal, evaluasi policy routing atau NG-2 untuk Fase 2 | Operator + Eng |
| R-3 | Perbedaan sintaks atau nama interface `netsh` antar versi/bahasa Windows | M | M | Gunakan `netsh interface ipv6` dengan argumen terpisah dan `store=active`; deteksi interface loopback untuk pembersihan sesi lama lewat flag `net.Interfaces()`, bukan nama; integration test di Windows runner dan mesin uji | Eng |
| R-4 | Penghapusan route salah sasaran saat stop atau rollback | L | H | Hanya route yang tercatat di `owned_routes` yang dihapus; tulis catatan sebelum menambah route; bila route/interface sudah tidak ada (mis. WireGuard diputus), anggap bersih; route lain tidak disentuh; satu-satunya route non-milik yang dihapus adalah route default `::/0`, `::/1`, dan `8000::/1` yang sudah ada di `E-01.interface` saat `start` dijalankan, sebelum route config ditambahkan | Eng |
| R-5 | Proses mati mendadak meninggalkan alamat/route atau state tidak sinkron | M | M | `RunSession` write-ahead, lock advisory, rekonsiliasi saat `start`/`reset`, penulisan atomik, tes crash-injection 100 iterasi | Eng |
| R-6 | Perubahan prefix saat pool sudah terisi menyebabkan pemakaian ulang atau state salah | L | M | `config_fingerprint` dan penolakan perubahan field alamat saat `next_index > 0` (`pool_in_use`), plus `state_mismatch` saat load | Eng |
| R-7 | Akun non-admin memodifikasi config/state untuk memengaruhi proses admin | L | H | Direktori data admin-only; validasi ulang semua field; nama interface dicocokkan dengan daftar OS; tanpa shell; argumen IPv6 dari `net/netip` | Eng |
| R-8 | Penyuntingan file hosts OS merusak baris pengguna, salah menghapus entri, atau meninggalkan blok IPv4 setelah stop | L | M | Hanya baris bertanda `# wgshift-block` milik `owned_hosts` yang ditulis/dihapus; entri dicatat write-ahead di `RunSession`; penulisan atomik mempertahankan mode dan mengikuti symlink; entri/file yang sudah tidak ada dianggap bersih; stop, rollback, rekonsiliasi, dan `reset` membersihkan entri; aplikasi dengan cache DNS sendiri dapat menyimpan hasil lama sampai cache kedaluwarsa | Eng |

## 19. Asumsi

| ID | Asumsi | Cara validasi | Kapan |
|---|---|---|---|
| A-1 | Rotasi manual saat ini membutuhkan 3–5 menit dan dicatat terpisah | Ukur waktu 3 rotasi manual oleh operator | Awal Fase 0 |
| A-2 | Driver WireGuard tersedia lewat binary Windows atau kernel Linux dan server sudah me-route prefix utama (mis. `/60`, sekaligus blok pool) kembali ke mesin klien sebelum CLI dijalankan | Konfirmasi operator dan cek interface saat `start` | Awal Fase 0 |
| A-3 | Alamat aktif dipasang di interface WireGuard sehingga source selection OS memilih alamat dari prefix untuk tujuan global, sementara alamat tunnel (mis. `fdab::3`) tetap dipakai untuk tujuan di subnet tunnel; server meneruskan prefix pool tanpa NAT66 ke alamat lain | Uji `ping -6 -S <alamat-aktif>` dan layanan echo IPv6 dengan WireGuard nyata; lihat Q-2 dan Q-5 | Gate Fase 0 |
| A-4 | Target resmi: Windows 10/11 22H2+ (amd64) dan Linux dengan kernel WireGuard (amd64/arm64) | Konfirmasi operator; CI matrix dan pilot di mesin nyata | Sebelum Fase 1 |
| A-5 | Satu operator admin, beberapa profil lokal dengan satu profil default terpilih, dan satu sesi aktif per profil di satu mesin | Tinjauan kebutuhan dan penggunaan pilot | Sebelum Fase 1 |
| A-6 | Prefix routed/blok pool dari penyedia tetap selama sesi; bila berubah, operator menghentikan `start`, `reset`, lalu memperbarui config | Prosedur di README dan uji perubahan prefix | Sebelum Fase 1 |
| A-7 | Program yang membuka koneksi keluar memakai source address selection OS tanpa binding manual, dan alamat aktif di interface WireGuard dipilih untuk tujuan global | Uji koneksi nyata di Fase 0; bila tidak, buka kembali NG-2 | Gate Fase 0 |
| A-8 | Operator memahami bahwa block hosts hanya memblokir hostname persis untuk IPv4 selama sesi aktif; subdomain harus ditambahkan terpisah dan IPv6 hanya lewat bila route tujuannya ada di config | Dokumentasi README dan uji manual `ping -4`/`ping -6` saat sesi aktif dan setelah stop | Sebelum rilis |

## 20. Pertanyaan Terbuka

| ID | Pertanyaan | Owner | Dibutuhkan | Blocks |
|---|---|---|---|---|
| Q-1 | Apakah Windows 10/11 dan Linux menerima alamat global IPv6 `/62` dan `/64` di interface WireGuard dan memakai alamat itu untuk koneksi keluar? Jika `/62` ditolak, apa fallback yang dipilih operator? | Operator + Eng | Sebelum Fase 1 (gate Fase 0) | FR-003, FR-004 |
| Q-2 | Alamat apa saja yang ada di interface WireGuard target (hanya link-local, atau ada ULA/global), dan apakah dengan memasang alamat aktif di interface WireGuard source selection OS memilih alamat dari prefix (bukan alamat ULA tunnel) untuk tujuan global tanpa policy routing tambahan? | Operator | Sebelum Fase 1 (gate Fase 0) | FR-004, FR-007 |
| Q-5 | Apakah server WireGuard sudah me-route prefix pool kembali ke klien, mengizinkan prefix tersebut di `AllowedIPs` peer klien, dan meneruskan paket tanpa NAT66 sehingga exit IP sama dengan alamat aktif hasil rotasi? Bagaimana hasil `ping -6 -S <alamat-aktif>` dan layanan echo IPv6? | Operator | Sebelum Fase 1 (gate Fase 0) | FR-004, FR-007, G-1 |
| Q-3 | Apakah dukungan resmi cukup Windows 10/11 22H2+ dan Linux dengan kernel WireGuard (amd64/arm64), atau ada versi/distro lain yang wajib diuji? | Operator | Awal Fase 1 | NFR-006 |
| Q-4 | Layanan systemd dan Windows Service didukung mulai v1.3.0 | Operator | Terjawab | FR-024 |
| Q-6 | Setelah route default WireGuard dihapus saat `start`, apakah trafik IPv6 yang tidak ada di daftar route harus diblokir total di OS (termasuk lewat interface fisik/Wi-Fi, mis. dengan firewall atau blackhole route), atau cukup tidak lewat interface WireGuard? | Operator + Eng | Sebelum implementasi | FR-004 |
| Q-7 | Dijawab 2026-12-29: block hosts ditulis ke file hosts OS sebagai entri IPv4 `0.0.0.0 <host> # wgshift-block` (bukan firewall), hanya berlaku selama sesi aktif aktif, dan dibersihkan otomatis saat stop/rekonsiliasi/reset; hanya hostname persis (bukan wildcard subdomain) dan IPv6 tidak diubah | Operator + Eng | Sudah dijawab | FR-012 |
| Q-8 | Apakah route IPv6 untuk host seperti `fb.com` ditulis sebagai CIDR `--dst` biasa atau sebagai hostname (mis. `--host fb.com`) yang di-resolve AAAA saat `start`/`rotate`? Bila hostname, bagaimana menangani banyak alamat/CDN dan perubahan DNS? | Operator + Eng | Sebelum implementasi | FR-002, FR baru |

## 21. Matriks Ketertelusuran

| FR | Prioritas | Fase | Layar | Entitas | API | Tes |
|---|---|---|---|---|---|---|
| FR-001 | Must | 0 | S-01 | E-01, E-02, E-03 | API-01, API-02 | `TestConfigSet_Valid`, `TestConfigSet_RejectAddressChangeWhenPoolUsed` |
| FR-002 | Must | 0 | S-01 | E-01, E-02 | API-03, API-04, API-05 | `TestRoute_AddListRemove`, `TestRoute_Validation` |
| FR-003 | Must | 0 | S-02 | E-03, E-04 | API-06 | `TestRun_StartAndApply`, `TestRun_LegacyActiveAddressReused`, `TestRun_AdoptsFingerprintWhenNextIndexZero` |
| FR-004 | Must | 0 | S-02 | E-03, E-04 | API-06 | `TestRun_StartAndApply`, `TestRun_RollbackOnRouteFailure`, `TestRun_AddrAddFailedRollback` |
| FR-005 | Must | 0 | S-02, S-03 | E-03, E-04 | API-06 | `TestRun_CleanShutdown`, `TestRun_CleanupFailure` |
| FR-006 | Must | 0 | S-01, S-02, S-03, S-04, S-05 | E-01, E-03, E-04, E-05 | API-01, API-03, API-06, API-07, API-09 | `TestPrivilege_NonAdminDenied` |
| FR-007 | Must | 1 | S-02 | E-01, E-03, E-04 | API-06 | `TestRun_AutoRotate_IntervalRotatesOnSchedule`, `TestRun_AutoRotate_ZeroIntervalDisabled`, `TestRun_AutoRotate_ManualSuccessResetsTimer`, `TestRun_AutoRotate_PoolExhaustedKeepsRunning` |
| FR-008 | Must | 1 | S-02, S-03 | E-03, E-04, E-05 | API-07 | `TestRotate_ManualSuccess`, `TestRotate_NoSessionAndTimeout` |
| FR-009 | Should | 1 | S-04 | E-01, E-03, E-04 | API-08 | `TestStatus_RunningStoppedStale` |
| FR-010 | Must | 1 | S-05 | E-03, E-04 | API-09 | `TestReset_ConfirmAndClear`, `TestReset_RefusedWhileRunning` |
| FR-011 | Must | 1 | S-02, S-04, S-05 | E-03, E-04 | API-06, API-08, API-09 | `TestRecovery_StaleSessionCleaned`, `TestRecovery_KillDuringRotation` |
| FR-012 | Must | 1 | S-01, S-02 | E-01, E-04 | API-06, API-11, API-12, API-13 | `TestBlockHost_AddListRemove_FR012`, `TestLegacyHostsCleanup_FR012`, `TestDNSLifecycle_FR012`, `TestDNSRollback_FR012`, `TestRecovery_RemovesStaleOwnedHosts_FR012` |
| FR-013 | Should | 1 | S-01, S-02, S-04 | E-01, E-03, E-04 | API-01, API-02, API-06, API-08 | `TestParseOpenCodeTokenUsage_FR013`, `TestRun_TokenRotate_Thresholds`, `TestRun_TokenRotate_StartupBaselineAndDayRollover`, `TestRun_TokenRotate_CatchUpAfterRestart_FR013`, `TestRun_TokenRotate_RestartBeforeThresholdAndDayReset_FR013`, `TestRun_TokenRotate_StatsFailureRetries`, `TestRun_TokenRotate_StopsWhenPoolExhausted`, `TestRun_TokenRotate_RetriesAfterNonPoolFailure` |
| FR-015 | Must | 1 | S-02, S-06 | E-01, E-03, E-04, E-05 | API-06, API-14 | `TestStart_LaunchesBackgroundAndReportsSuccess`, `TestBackgroundSession_SuccessEventsAndCleanStop`, `TestStop_ControlSuccess`, `TestControl_FR015_StopRequest` |
| FR-014 | Must | 1 | S-06 | — | API-06 | `TestRunEntry_ElevatesAdminCommand_FR014`, `TestRunEntry_ElevationCancelled_FR014`, `TestRunInteractive_FR014`, `TestCommandNeedsElevation_FR014` |
| FR-016 | Must | 1 | — | — | API-15 | `TestAbout_ShowsVersionAuthorLicense`, `TestRunEntry_NoElevationForHelpVersion_FR014` |
| FR-017 | Must | 1 | S-01, S-02, S-04 | E-01, E-03, E-04, E-05, E-06 | API-01, API-02, API-06, API-16, API-17 | `TestProfile_DefaultAndNamedDirs_FR017`, `TestProfile_StickySelection_FR017`, `TestProfile_UseSwitchesDefault_FR017`, `TestProfile_LegacyRootConfig_FR017`, `TestProfile_RequiredBeforeConfig_FR017`, `TestProfile_FlagOnlyForConfigSet_FR017`, `TestProfile_InvalidNames_FR017`, `TestStart_SelectedProfileUsesProfileDir_FR017`, `TestProfile_IndependentLock_FR017`, `TestProfile_ListProfiles_FR017`, `TestListProfiles_FR017`, `TestValidProfileName_FR017`, `TestProfileDataDir_FR017`, `TestSelectedProfileRoundTrip_FR017` |
| FR-018 | Must | 1 | S-01, S-02 | E-01, E-04 | API-01, API-06, API-14 | `TestImport_FR018`, `TestTunnelLifecycle_FR018`, `TestIntegrationTunnel_FR018` |
| FR-019 | Must | 1 | S-01, S-02 | E-01, E-04 | API-18 | TestMap_FR019, TestRules_FR012_FR019 |
| FR-021 | Must | 1.3 | S-02, S-04 | E-03 | rotate, pool, history | TestRandomRestart_FR021, TestLargePool_FR021 |
| FR-022 | Must | 1.3 | S-04 | E-01, E-04 | doctor, config set | TestMonitor_FR022, TestReconnect_FR022 |
| FR-023 | Must | 1.3 | S-01, S-02 | E-01, E-04 | config set, config block | TestWildcard_FR023, TestDoHCache_FR023, TestIntegrationGuard_FR023 |
| FR-026 | Must | 1.3 | S-01 | E-01 | config | TestProfileOptions_FR026, TestConfigLists_FR026 |
| FR-025 | Must | 1.3 | S-01, S-04 | E-01, E-04 | config domain, status | TestDomainTTL_FR025, TestRouteAnswers_FR025 |
| FR-024 | Must | 1.3 | S-01 | E-01, E-03 | autostart, tray, backup, restore, update | TestDigest_FR024, TestRoadmap_FR021_FR024 |
| FR-020 | Must | 1 | S-04 | E-04 | API-08 | TestInterfaceStatus_FR020, TestPeerStatus_FR020, TestMaintenance_FR020, TestEmbeddedDriver_FR020, TestIntegrationLocalPeers_FR020 |

## 22. Glosarium & Change Log

| Istilah | Makna (dipakai konsisten di UI dan kode) |
|---|---|
| Prefix routed | Prefix IPv6 unicast yang di-route server WireGuard ke mesin klien; disimpan sebagai field `prefix` dan sekaligus menjadi blok pool utama, mis. `2001:db8:abcd:1200::/60` |
| Prefix length loopback | Panjang prefix alamat aktif yang dipasang di interface WireGuard (field `loopback_prefix_len`, mis. `/64` atau `/62`); harus lebih panjang dari prefix dan selisihnya ≤ 32; nama field/flag dipertahankan untuk kompatibilitas |
| Subnet pool | Satu blok `/loopback_prefix_len` di dalam `prefix`, diidentifikasi indeks `0..pool_size-1`; ukuran pool `2^(loopback_prefix_len - prefix_len)` (mis. `/60` ke `/64` = 16 subnet) |
| Alamat aktif | Alamat pada subnet pool terpilih dengan host identifier penuh deterministik per indeks dan prefix length loopback yang sedang terpasang di interface WireGuard (`E-01.interface`); alamat lama `subnet::1` tetap diterima saat dipakai ulang |
| `next_index` | Jumlah subnet pool yang sudah terpakai; penghitung siklus aktif; `0` setelah `reset`; tidak naik saat `start` memakai ulang `active_address` |
| Sesi aktif | Satu proses `wgshift start` yang memegang lock, mengelola tunnel dan aturan DNS, route yang ditambahkan, dan alamat aktif |
| Block hosts | Nama persis di `blocked_hosts` menerima NODATA untuk kueri A selama sesi. IPv6 tetap mengikuti DNS atau pemetaan AAAA |
| Entri hosts milik sesi lama | Baris `0.0.0.0 <host> # wgshift-block` yang dicatat di `owned_hosts`; hanya baris ini yang dilepas saat stop, rollback, rekonsiliasi, atau reset |
| Route milik sesi | Route yang berhasil ditambahkan oleh sesi aktif dan dicatat di `owned_routes`; hanya route ini yang dilepas saat stop |
| Rotasi | Mengganti alamat aktif dengan alamat dari subnet berikutnya yang belum terpakai dan menaikkan `next_index`; `start` baru setelah stop memakai ulang alamat aktif sampai `rotate` berikutnya |
| Reset | Membersihkan sisa sesi basi lalu mengosongkan `next_index` dan `active_address` sehingga alokasi memilih subnet acak kembali |
| Sesi basi | `RunSession` yang masih ada padahal lock sudah bebas, biasanya akibat proses mati mendadak |
| Rekonsiliasi | Pembersihan alamat, route, dan aturan DNS milik sesi basi sebelum `start` atau `reset` melanjutkan |
| `pool_exhausted` | Kondisi `next_index` sama dengan ukuran pool sehingga tidak ada subnet baru untuk dialokasikan |
| Profil | Kumpulan config, state, session, lock, kanal kontrol, dan log dalam satu direktori data; profil `default` berada di akar direktori data, profil bernama di `<data-dir>/profiles/<name>`; satu profil dipilih sebagai default di `profile.json` |
| Profil default | Profil yang dipakai semua perintah tanpa `--profile`; dipilih lewat `config set --profile <name>` atau `config use <name>` |

| Tanggal | Versi | Perubahan | Oleh |
|---|---|---|---|
| 2026-12-29 | 0.1 | Draf awal dari brief operator dan keputusan wawancara | Agen (prd-studio) |
| 2026-12-29 | 0.2 | Melengkapi daftar kode error dengan `pool_in_use`, `interface_missing`, dan `unknown_command` yang sudah dirujuk di PRD/DESIGN | Agen |
| 2026-12-29 | 0.3 | Ganti nama produk dan modul menjadi `wgshift`, path data mengikuti nama baru, dan `wgshift` tanpa argumen menampilkan bantuan | Agen |
| 2026-12-29 | 0.4 | Sederhanakan config menjadi `prefix` (blok pool, mis. `/60`) + `loopback_prefix_len` (mis. `/64`); alamat aktif dipakai ulang setelah stop sampai `rotate`/`reset`; rotasi berurutan per subnet loopback; output CLI berbahasa Inggris dengan titik dua baris `hint` sejajar titik dua `error[kode]:` dan baris kosong di akhir blok error; tambah prasyarat verifikasi egress/NAT66 | Agen |
| 2026-12-29 | 0.5 | Route memakai interface tunggal dari config (`config route add/remove` tanpa `--dev`); route tidak menyimpan dev dan otomatis mengikuti perubahan `--interface`; route add mensyaratkan config/interface sudah ada | Agen |
| 2026-12-29 | 0.6 | Alamat aktif dipasang di interface WireGuard (`E-01.interface`), bukan loopback, agar source address selection OS memilih alamat prefix untuk koneksi keluar; `RunSession` mencatat `active_address_dev` dan sesi lama tanpa field itu tetap dibersihkan dari loopback | Agen |
| 2026-12-29 | 0.7 | `start` menghapus route default `::/0` yang sudah ada di interface WireGuard sebelum menambah route config (ditambah dan dimiliki sesi hanya bila `::/0` ada di config), dengan kode error `route_remove_failed`; cleanup/rekonsiliasi menganggap item atau interface yang sudah tidak ada sebagai bersih | Agen |
| 2026-12-29 | 0.8 | `start` juga menghapus split default WireGuard Windows (`::/1`, `8000::/1`) di interface WireGuard; tambah pertanyaan terbuka Q-6 sampai Q-8 untuk pembatasan IPv6 total dan fitur block hosts | Agen |
| 2026-12-29 | 0.10 | Alamat aktif FR-003 memakai variasi host bits penuh deterministik per subnet (bukan `subnet::1` flat); alamat lama `subnet::1` di `PoolState` tetap diterima saat `start` memakai ulang | Agen |
| 2026-12-29 | 0.9 | Tambah FR-012 block hosts IPv4: `blocked_hosts` di Config, `owned_hosts` di RunSession, `config block add/remove/list`, entri `0.0.0.0 <host> # wgshift-block` di file hosts OS selama sesi aktif aktif dan dilepas otomatis saat stop/rollback/rekonsiliasi/reset; kode error `invalid_host`, `host_exists`, `host_not_found`, `host_limit`, `host_block_failed`; Q-7 dijawab | Agen |
| 2026-12-29 | 0.11 | Tambah FR-013 rotasi otomatis berbasis token OpenCode: provider `opencode stats --days 1 --json` tiap 30 detik (timeout 5 detik), hitungan exact seluruh counter token, config `auto_rotate_tokens`/`token_threshold_millions`, flag `--auto-rotate-tokens`/`--token-threshold <N>m`, rotasi `reason=token` tiap kelipatan ambang, baseline saat start/perubahan hari, WARN `token_stats_failed`; baris `token rotate`/`token threshold` di `config show` dan `status` | Agen |
| 2026-12-29 | 0.12 | Tambah FR-014 elevasi UAC otomatis Windows (`ShellExecuteExW` verb `runas` untuk `config`/`run`/`rotate`/`status`/`reset` non-admin, `help`/`version` tanpa UAC) dan prompt interaktif `wgshift>` untuk double-click `wgshift.exe` di TTY tanpa argumen; jendela perintah elevated satu-kali menahan output sampai Enter | Agen |
| 2026-12-31 | 1.3.0 | Ulangi kegagalan DNS sementara saat start dan bedakan domain tanpa AAAA (T-129) | Agen |
| 2026-12-31 | 1.3.0 | Jalankan pencarian AAAA di latar belakang dan ikuti rotasi IPv6 untuk DNS melalui tunnel (T-130) | Agen |
| 2026-12-31 | 1.3.0 | Lewati alamat DNS bawaan Windows yang menghabiskan waktu tunggu proxy (T-131) | Agen |
| 2026-12-31 | 1.3.0 | Utamakan IPv6 pool untuk koneksi baru melalui tunnel (T-132) | Agen |
| 2026-12-31 | 1.3.0 | Impor rute DNS IPv6 dari WireGuard (T-133) | Agen |
| 2026-12-31 | 1.3.0 | Ubah aturan DNS dan rute selama sesi aktif (T-134) | Agen |
| 2026-12-31 | 1.3.0 | Batasi gulir di prompt interaktif Windows (T-135) | Agen |
| 2027-01-01 | 1.3.0 | Backup privat milik pengguna di Documents atau lokasi pilihan (T-136) | Agen |
| 2027-01-01 | 1.3.0 | Pemilihan backup untuk restore (T-137) | Agen |
| 2027-01-01 | 1.3.0 | Hapus perintah konfigurasi ganda (T-138) | Agen |
| 2027-01-01 | 1.3.0 | Reset pool harian per profil (T-139) | Agen |
| 2027-01-01 | 1.3.0 | Jadwal rotasi dan reset mengikuti waktu lokal (T-140) | Agen |
| 2027-01-01 | 1.3.0 | Tambah, pilih, daftar dan hapus profil (T-141) | Agen |
| 2027-01-01 | 1.4.0 | Dashboard watch (T-142) | Agen |
| 2027-01-01 | 1.4.0 | Daftar rute dinamis aktif (T-143) | Agen |
| 2027-01-01 | 1.4.0 | Bandingkan DNS asli dan hasil proxy (T-144) | Agen |
| 2027-01-01 | 1.4.0 | Pemeriksaan rute IPv6 per domain (T-145) | Agen |
| 2027-01-01 | 1.4.0 | Salin profil privat (T-146) | Agen |
| 2027-01-01 | 1.4.0 | Ganti nama profil (T-147) | Agen |
| 2027-01-01 | 1.4.0 | Bandingkan konfigurasi dua profil (T-148) | Agen |
| 2027-01-01 | 1.4.0 | Pelengkapan Tab dan riwayat prompt (T-149) | Agen |
| 2027-01-01 | 1.4.0 | Pertahankan warna prompt dan bersihkan layar shell sebelum pemulihan buffer Windows (T-149, T-150) | Agen |
| 2027-01-01 | Berikutnya | Update otomatis portable, setup Windows, DEB dan RPM (T-151) | Agen |
| 2027-01-01 | Berikutnya | Kirim DNS per-link systemd-resolved ke proxy lokal (T-152) | Agen |
| 2027-01-02 | Berikutnya | Kunci pilihan profil selama sesi aktif (T-153) | Agen |
| 2027-01-02 | Berikutnya | Rename bolak-balik dengan log WireGuard lama (T-154) | Agen |
| 2026-12-31 | 1.3.0 | Satukan opsi profil di config dan tambahkan penghapusan per entri (T-128) | Agen |
| 2026-12-31 | 1.3.0 | Bantuan CLI per topik dan referensi lengkap tanpa elevasi (T-127) | Agen |
| 2026-12-31 | 1.3.0 | Rute AAAA dinamis mengikuti TTL dan mendukung wildcard | Agen |
| 2026-12-31 | 1.3.0 | Rotasi acak, pemantauan, DNS, distribusi dan otomasi | Agen |
| 2026-12-30 | 0.25 | FR-020 tunnel mandiri, status peer, installer dan paket rilis | Agen |
| 2026-12-30 | 0.24 | Proxy DNS lokal menggantikan block hosts. Pemetaan A dan AAAA per profil melalui config map. | Agen |
| 2026-12-30 | 0.23 | Impor satu .conf per profil, start dan stop WireGuard otomatis, migrasi wajib sebelum start (FR-018) | Agen |
| 2026-12-30 | 0.22 | FR-013 dan E-03: simpan `token_tier` dan `token_day` di `PoolState` agar progres ambang token OpenCode diingat antar stop/start; `start` mengejar rotasi untuk kelipatan yang terlewat selama sesi tidak aktif dan mereset tier saat hari berganti sehingga alamat aktif tidak melewati batas token | Agen |
| 2026-12-30 | 0.21 | `config route add --dst` dan `config block add --host` menerima daftar dipisah koma (semua-atau-tidak-sama-sekali, IPv4 tetap ditolak untuk route); child process Windows (`netsh`, `opencode stats`) berjalan tanpa jendela konsol (`CREATE_NO_WINDOW`) | Agen |
| 2026-12-30 | 0.20 | Tambah `config profiles` (API-17) untuk menampilkan daftar profil yang ada dan menandai profil default terpilih; dokumentasikan `--profile` di bantuan `config set` | Agen |
| 2026-12-30 | 0.19 | Tambah FR-017 profil bernama dan profil default tersimpan (`profile.json`, E-06): `config set --profile <name>` membuat/memperbarui profil sekaligus memilihnya sebagai default, `config use <name>` mengganti default, semua perintah berikutnya termasuk `start` memakai profil default terpilih, `--profile` hanya diterima `config set`, setiap profil terisolasi di direktori datanya sendiri, dan semua keluaran config/start/status menampilkan profil aktif | Agen |
| 2026-12-30 | 0.18 | Perbaiki fingerprint state yang basi: `start` mengadopsi fingerprint pool saat `next_index == 0` sebelum menaikkan `next_index`, sehingga perubahan config selain `prefix`/`loopback_prefix_len` (termasuk block hosts, route, interface, interval, token) tidak memicu `state_mismatch` atau meminta `reset` | Agen |
| 2026-12-30 | 0.17 | Tambah perintah `about` (versi, author, lisensi MIT, deskripsi), metadata build via `-ldflags -X` dengan default author `zen-wistaria`, berkas `LICENSE` MIT, dan workflow rilis GitHub Actions yang terpicu tag `v*` dengan author dari variabel `AUTHOR` (fallback `zen-wistaria`) | Agen |
| 2026-12-30 | 0.16 | Memperjelas bantuan `config route add` bahwa `--via` opsional; tanpa `--via` route langsung lewat interface WireGuard | Agen |
| 2026-12-30 | 0.15 | Mengembalikan format `error[unknown_command]`; bantuan `help` menampilkan opsi/command `config route` dan `config block` lengkap; subcommand `config set|show|route|block` menerima `help`, `-h`, atau `--help` untuk bantuan spesifik tanpa elevasi | Agen |
| 2026-12-30 | 0.14 | `config set --interval` menjadi opsional dengan default 0 (rotasi berbasis waktu nonaktif) agar tidak bentrok dengan pemicu token OpenCode; bantuan `help` diperluas dengan penjelasan opsi `config set` (`--prefix`, `--loopback-prefix`, `--interface`, `--interval`, `--auto-rotate-tokens`, `--token-threshold`) dan contoh | Agen |
| 2026-12-30 | 0.13 | Ganti perintah `run` menjadi `start` yang menjalankan sesi sebagai proses background dengan handshake `start.result` dan log `daemon.log`; tambah perintah `stop` lewat kanal kontrol (aksi `stop`), kode error `start_failed`, serta ikon Windows dari `icon.png`; bantuan tanpa bagian exit code; perbaiki TTY Windows dan aktifkan VT processing agar warna ANSI tidak tercetak mentah | Agen |
