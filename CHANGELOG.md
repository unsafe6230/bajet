# Changelog

Format mengikuti [Keep a Changelog](https://keepachangelog.com/id/1.1.0/) dan
[Semantic Versioning](https://semver.org/lang/id/).

## [Unreleased]

### Diubah

- Register transaksi desktop (`TransactionsView`) dan tabel anggaran desktop
  (`BudgetView`) kini memakai `DataGrid`; `UTable` tetap dipakai untuk tabel
  ringkas lain dan kartu mobile tidak berubah.
- Tabel anggaran desktop memakai baris bersarang `DataGrid`
  (`getSubRows`/`expanded`), kontrol buka/tutup + handle drag sendiri
  (`showDefaultExpander=false`), `rowClass`, dan klik baris untuk memilih pos;
  drag-and-drop, klik kanan edit, edit nominal inline, panel detail, serta
  kartu mobile tetap.
- Tema disamakan dengan dokumen Nuxt UI (Sky/Mist, Figtree, Material Symbols,
  radius 0.25rem, default `MD, Soft`): `vite.config.ts` memuat mapping ikon dan
  default varian soft untuk tombol/badge/input, `global.css` memakai variabel
  tema ekspor Nuxt UI, dan semua warna kustom Bajet (sidebar navy, pill, RTA,
  baris terpilih) diganti token semantik Nuxt UI (`bg-default`, `bg-elevated`,
  `text-error`, `bg-primary/10`, `UBadge`, dst.).
- Font Geist diganti `@fontsource-variable/figtree` (font `Figtree Variable`,
  line-height 1.6); dependensi Geist dihapus.
- Aset build SPA (`internal/web/public/*`) tidak lagi di-commit; hanya
  `.gitkeep` yang dilacak, aset dihasilkan `just assets`/Vite dan tetap
  di-embed saat build. Riwayat git lama sudah dipruning dari aset build.
- Router Go disederhanakan setelah hash router: hanya `/` yang menyajikan
  `index.html`, path lain hanya menyajikan file embedded yang ada, dan path
  klien lama (`/login`, `/budget/...`) mengembalikan `404 not_found` tanpa
  fallback SPA.

### Ditambahkan

- Komponen `DataGrid` komposit beserta util `lib/data-grid/*`: tata letak kolom
  (resize, pin, urut, sembunyi, tersimpan per `gridId`), seleksi sel/baris/
  rentang + salin tempel TSV, edit inline dengan validasi, menu konteks, baris
  bersarang + urut ulang, header grup/footer lengket, kartu mobile, virtualisasi
  tinggi baris tetap, dan mode manual untuk paginasi server.

- Login pihak ketiga dengan `github.com/markbates/goth`: OIDC, Google, dan
  Apple. Admin dapat mengatur provider dan membuka/menutup registrasi publik di
  **Administrasi → Pengaturan situs**; secret tidak pernah dikirim balik ke
  browser. Endpoint baru `GET/PUT /api/v1/admin/site`,
  `GET /api/v1/auth/providers`, `POST /api/v1/auth/register`, serta
  `GET /api/v1/auth/oauth/{provider}` + callback `GET/POST` dengan state cookie
  session. Registrasi publik juga menambah halaman `/register` dan tautan dari
  halaman masuk.

- Pengingat umum per anggaran dengan tanggal jatuh tempo, catatan, perkiraan
  biaya, pos terkait, dan pengulangan harian/mingguan/bulanan/tahunan (termasuk
  interval seperti 6 bulan). Menyelesaikan pengingat berulang memajukan tanggal
  berikutnya; pengingat sekali selesai menjadi nonaktif. CRUD dan selesai masuk
  undo tree.
- Halaman **Kalender** (`/:budgetId/calendar`) dengan tampilan minggu, bulan,
  dan tahun tanpa tampilan hari: agenda menggabungkan pengingat dan transaksi
  terjadwal, panel detail menampilkan status pos/target terkait, modal buat/ubah
  pengingat, tandai selesai/hapus, navigasi keyboard (`t`, `m`, `w`, `y`, panah,
  `n`), serta API `GET /api/v1/budgets/{id}/calendar?from=&to=` dan
  `GET/POST/PATCH/DELETE /api/v1/budgets/{id}/reminders`.
- Notifikasi email/Telegram/WhatsApp/FCM dan rutinitas harian/mingguan/bulanan
  ditahan untuk fase berikutnya.
- Pos kini bisa dipindah antar kelompok lewat drag-and-drop: drop ke baris pos
  lain menyisipkan sebelum/sesudahnya, drop ke baris kelompok menaruhnya di
  awal/akhir kelompok. Grup pembayaran kartu tetap terkunci sehingga pos tidak
  bisa dipindah masuk/keluar grup tersebut.
- Drag-and-drop urutan kelompok dan pos di halaman anggaran (desktop dan kartu
  mobile) dengan handle drag, indikator drop, optimistic update, dan fallback
  menu naik/turun. Grup pembayaran kartu yang dibuat otomatis ditandai
  `is_locked`, tidak bisa dipindah/dihapus/diisi pos baru, dan slotnya tetap
  dipertahankan saat kelompok lain diurutkan.
- API urutan baru `PUT /api/v1/budgets/{id}/category-groups/order` dan
  `PUT /api/v1/budgets/{id}/categories/order` (atomik, satu langkah undo,
  menolak perubahan pada grup terkunci dengan `409 locked`); response kelompok
  dan month view kini memuat `is_locked`.

- PWA installable dengan `vite-plugin-pwa`: manifest Bajet + ikon 192/512/
  maskable, service worker precache aset/font, cache offline app shell, dan
  `NetworkOnly` untuk API. Update memakai strategi prompt seperti Puspita:
  pengguna mendapat kartu "Versi baru tersedia" dan aset baru baru aktif setelah
  menekan `Muat ulang` (tidak otomatis update).
- Vue Router memakai hash history (`#/...`) untuk web, executable tertanam,
  desktop, dan host statis.

### Diubah

- SPA hasil build kini di-embed ke binary Go (`internal/web/public` via
  `//go:embed`), sehingga `go build ./cmd/bajet` menghasilkan satu executable
  yang menyajikan UI dan API tanpa folder `public/` eksternal; image Docker
  runtime tidak lagi menyalin aset terpisah.

### Diperbaiki

- Respons transfer kini memakai skema `TransferResult` (`{items}` tanpa
  `page`), sama dengan backend/OpenAPI; ditambah tes kontrak untuk reorder
  kelompok/pos dan transfer serta tes skema frontend agar ketidakcocokan
  bentuk respons tertangkap lebih awal.
- Reorder kelompok kini memakai skema `CategoryGroupList` (bukan `CategoryList`)
  sehingga drag kelompok tidak lagi gagal validasi `group_public_id`/`groups`;
  target drop dibatasi sesuai jenis baris (kelompok hanya ke kelompok, pos hanya
  ke pos dalam kelompok yang sama) dan indikator garis biru memakai sel baris
  tabel agar sejajar dengan baris yang dituju.

- Checkout undo tree ke cabang dengan LCA non-null kini hanya menerapkan patch
  dari anak LCA sampai target (tidak lagi menerapkan ulang leluhur di atas LCA
  atau melewatkan target).
- Pruning batas 500 node mengomposisikan patch induk ke anak sebelum reparent,
  sehingga checkout ke node lama maupun `Kondisi awal` tetap konsisten setelah
  cabang lama dipangkas; patch tidak valid ditolak saat decode dan `depth`
  respons dihitung ulang dari parent.
- Ditambahkan tes properti acak, tes tekanan pohon 500 node bercabang, dan fuzz
  test untuk patch serta respons pohon undo.

### Ditambahkan

- Riwayat undo/redo bercabang per anggaran (dipakai bersama anggota): API pohon
  undo (`GET/POST /api/v1/budgets/{id}/undo`, `/redo`, `/checkout`), patch baris
  JSON per langkah, batas 500 node, `409 undo_conflict`, dan pengecualian impor.
- UI **Riwayat perubahan** berupa slideover pohon bercabang dengan node aktif dan
  checkout klik; tombol Batalkan/Ulangi/Riwayat di header dan user menu, shortcut
  `Cmd/Ctrl+Z` / `Shift+Cmd/Ctrl+Z` (tidak mengganggu input), serta toast dengan
  aksi `Ulangi`/`Batalkan`.

- Pohon **Riwayat perubahan** kini satu jalur untuk riwayat aktif, dengan
  tombol chevron bulat primary di baris node induk untuk membuka cabang (tanpa
  baris chip dan tanpa teks jumlah langkah), edge SVG halus dari titik node
  induk ke node anak, tanpa card pembungkus dan latar baris hanya saat hover.
- Menu **Administrasi** khusus admin (`/admin`) untuk mencari, menambah, mengubah
  profil, mengganti kata sandi, menjadikan/mencabut admin, dan mengaktifkan/
  menonaktifkan pengguna; API `POST /api/v1/users/{public_id}/admin` ditambahkan.
- Satu pengguna dapat memiliki banyak anggaran: halaman `/budgets` menampilkan
  daftar anggaran yang bisa dicari (bukan tabel), tombol buat anggaran baru,
  pemilihan anggaran aktif tersimpan di perangkat, dan header `X-Budget-Id`
  untuk rute impor/lampiran/ekspor. Setelah login/passkey/setup/pairing pengguna
  diarahkan ke `/budgets`, bukan langsung ke halaman anggaran.
- Halaman daftar anggaran tidak lagi memakai sidebar dan menyediakan pilihan
  tampilan **kisi (default)**, **daftar**, atau **tabel** yang tersimpan di
  perangkat.
- Header sidebar anggaran memiliki selector anggaran di sebelah tombol ciut
  (dropdown semua anggaran + `Daftar anggaran`, tetap tersedia saat sidebar
  diciutkan sebagai tombol ikon).

- Layout pasca-login tanpa sidebar (`PostLoginLayout`) dipakai daftar anggaran
  dan halaman admin; menu **Administrasi** dipindah ke layout ini (tidak lagi
  muncul di layout anggaran).
- Menu Administrasi kini membuka hub `/admin` berisi daftar halaman admin
  (`Pengguna` di `/admin/users`, `Pengaturan situs` di `/admin/site`) dengan
  pencarian dan pilihan tampilan kisi (default)/daftar/tabel.
- Selector anggaran sidebar mengikuti pola `TeamsMenu` template dashboard Nuxt
  UI (dropdown di header sidebar, ikon chevrons, lebar mengikuti trigger).

- Rute anggaran kini menyertakan ID anggaran di path
  (`/budgets/:budgetId/budget/:month`, `/transactions`, `/reflect`, `/accounts`,
  `/import`, `/settings/:tab`); selector anggaran mengganti parameter path dan
  rute lama diarahkan ke anggaran aktif.

- Daftar anggaran kini berada langsung di root `/` (tanpa redirect ke
  `/budgets`); rute `/budgets` lama dialihkan ke `/`.

- Prefiks `/budgets/` dihapus dari path anggaran; path menjadi
  `/:budgetId/budget/:month`, `/:budgetId/transactions`, dan seterusnya, dengan
  daftar anggaran tetap di `/`.

- Dari dalam anggaran, kembali ke daftar anggaran hanya lewat item `Beranda` di
  user menu; item `Daftar anggaran` dihapus dari selector anggaran, user menu,
  command palette, dan topbar mobile.

- Kontrol Batalkan/Ulangi/Riwayat dipindah dari user menu dropdown ke kontrol
  header halaman anggaran (`UndoButtons` + composable `useUndo`); shortcut
  `Cmd/Ctrl+Z` / `Shift+Cmd/Ctrl+Z` tetap berfungsi. Halaman Refleksi, Akun,
  Impor, dan Pengaturan tidak menampilkan kontrol undo; mutasi akun tidak lagi
  dicatat ke undo tree.

- Tampilan riwayat undo kini datar untuk riwayat linear; indentasi pohon hanya
  muncul pada cabang yang terbentuk setelah undo lalu melanjutkan perubahan.

### Diubah

- Tampilan web dan desktop mengikuti tata letak register anggaran: sidebar gelap
  berisi daftar rekening dan saldonya, header anggaran dengan kartu "Belum
  dialokasikan" + tombol Alokasikan, baris pos dengan petunjuk target dan pill
  sisa berwarna, panel detail pos yang lebih lengkap, serta register transaksi
  dengan kolom Uang keluar/Uang masuk dan status cocok yang bisa diklik.
- Label pengaturan target memakai istilah sehari-hari ("Jadwal", "Saat ganti
  bulan"); menu dan modal tetap Bahasa Indonesia.
- Lembar panduan UI (`docs/UI.md`) diperbarui dengan pola tata letak baru.
- Klik kanan baris anggaran membuka editor cepat (ubah nama, sembunyikan,
  hapus) untuk kelompok maupun pos; tambah kelompok lewat tombol header, tambah
  pos lewat `+` di baris kelompok. Klik kanan baris transaksi membuka menu
  ubah/duplikat/tandai cocok/hapus. Baris tersembunyi tampil redup dengan badge
  "Tersembunyi" dan bisa ditampilkan kembali.
- Data `MonthGroup` API kini menyertakan `is_hidden`.
- Halaman bisa di-scroll kembali tanpa menggeser header: header halaman pindah
  ke slot `#toolbar` `AppLayout`, konten ke slot `#body` `UDashboardPanel`
  (`overflow-y-auto`); sidebar, header, dan toolbar tetap diam.
- Konten dibuat full-bleed seperti register YNAB: `#body` panel memakai
  `p-0 sm:p-0` (menghapus sisa default `sm:p-6`), pembungkus halaman tanpa
  padding samping sehingga tabel/kartu menempel ke sidebar dan tepi kanan;
  padding hanya di dalam sel (`px-2 py-1.5`). Ruang napas ditambahkan di
  bagian lain: header halaman `px-4 py-3 sm:px-5`, filter transaksi `px-4 py-3`,
  panel kanan `p-4` dengan header/footer `px-4 py-3`, sidebar lebih lega, dan
  kartu mobile `px-3 py-3`.
- Tambah kelompok dan pos langsung inline (input di header dan baris bawah
  kelompok) tanpa modal; kelompok kosong tetap tampil agar bisa diisi.
- Atur target pindah dari modal ke panel detail pos dengan form berbeda per
  jadwal seperti video: tab `UTabs` 4 pilihan (mingguan, bulanan, tahunan,
  khusus; `by_date` lama tidak tampil); mingguan pilih hari, bulanan pilih hari
  terakhir/tanggal, tahunan pilih tanggal via `UInputDate`, khusus pilih tanggal
  + `USwitch` Ulangi + `UInputNumber` interval bulan. API `MonthTarget` kini
  mengembalikan `due_day`, `due_month`, `due_date`, `repeat_months`,
  `start_month`, `end_month`; target mingguan menghitung jumlah hari tertentu
  dalam bulan.
- Tombol Alokasikan menjadi dropdown auto-assign (isi yang kurang, salinan
  bulan lalu, pengeluaran bulan lalu, rata-rata 3 bulan, nolkan sisa/alokasi).
- Istilah UI `Rekening` diganti `Akun` (`Kelola akun`, `Tambah akun`, `Daftar
  akun`, tab bawah `Akun`, transfer antar akun, rekonsiliasi akun).
- Daftar akun disatukan dalam satu list (bukan dua kartu terpisah) dengan
  subjudul `Akun anggaran` dan `Akun pelacak` beserta keterangan singkat;
  `Luar anggaran` dihapus.
- Footer sidebar menampilkan avatar DiceBear Jonna pada user menu dropdown
  (`UUser` + `:avatar`), dan ikon roda gigi pengaturan terpisah dihapus.
- Sidebar bisa diciutkan lewat `UDashboardSidebarCollapse` menjadi rail ikon
  64px; saat terciut, ikon Akun menampilkan `UPopover` hover berisi daftar akun,
  saldo, dan tombol `Kelola akun`, avatar footer sejajar tengah, dan tombol
  `Kelola akun` di sidebar dihapus (klik header `Akun` membuka `/accounts`).
  Status ciut disimpan di `localStorage` sehingga bertahan saat pindah halaman
  dan reload. Saat belum ada akun, halaman akun
  dan sidebar menampilkan aksi `Tambah akun pertama`.
- Halaman Pengaturan > `Kategori` dan `Target` dihapus beserta komponennya;
  `/settings` diarahkan ke `/settings/preferences` dan tautan pengaturan
  memakai preferences. Rute lama `/settings/categories` dan `/settings/targets`
  menjadi 404. Jenis akun `E-wallet` (`e_wallet`) ditambahkan ke grup Akun
  anggaran lewat migrasi `202601010019`.
- `Tambah akun` langsung membuka modal form tunggal akun manual (unlinked)
  tanpa langkah linked dan tanpa modal/tombol kembali: isi nama, pilih jenis
  akun lewat `USelectMenu` searchable dengan 3 label grup (Akun anggaran: Giro,
  Tabungan, Tunai, E-wallet, Kartu kredit, Limit kredit; KPR dan utang: KPR, Kredit
  kendaraan, Kredit pendidikan, Kredit pribadi, Utang medis, Utang lain; Akun
  pelacak: Aset, Kewajiban), lalu isi saldo saat ini. Petunjuk grup dan tanda
  saldo utang tampil di bawah field; error validasi baru muncul setelah Simpan
  dan hilang saat diperbaiki. Utang dimasukkan positif dan disimpan negatif; akun anggaran
  otomatis on-budget, KPR/utang/pelacak di luar anggaran. Enum jenis akun di
  backend/OpenAPI/kontrak diperluas dan migrasi `202601010018` + `202601010019` memperbarui CHECK
  `accounts.kind` (termasuk `e_wallet`) tanpa menyentuh data.
- Web mobile memakai bottom navigation tetap enam tab (Anggaran, Transaksi,
  Refleksi, Akun, Impor, Pengaturan); sidebar gelap dan hamburger disembunyikan
  di bawah `lg`, topbar mobile menampilkan merek anggaran + cari, dan area konten
  diberi ruang bawah `pb-20` agar baris terakhir tidak tertutup navigasi.
- Semua tabel di web mobile berubah menjadi list kartu dengan komponen
  `SwipeRow`: geser kanan/kiri membuka aksi baris (transaksi: cocok/batalkan &
  hapus; pos anggaran: detail & sembunyikan/tampilkan; impor: buka/hapus dan
  setujui/lewati; pengaturan: ubah/hapus, putar/cabut perangkat, unduh/hapus
  cadangan, hapus lampiran). Tabel desktop tetap `UTable`; modal ubah transaksi
  terbuka dengan tap kartu.
- Register transaksi diedit dengan double-click sel: tanggal, penerima, pos,
  rekening, catatan, nominal, uang keluar/masuk (Enter/blur/select simpan, Esc
  batal); sel kosong tetap bisa diisi. Penerima bisa diketik nama baru (opsi
  `Tambah "..."`/Enter membuat payee lalu memakainya). Modal tinggal untuk
  tambah transaksi dan ubah lengkap (split/transfer).

### Ditambahkan

- Menu **Refleksi** (`/reflect`) di sidebar, bottom nav mobile, dan command
  palette dengan chart donut Nuxt UI (`UChart` + `@tanstack/charts`) untuk
  rincian pengeluaran bulan terpilih; sakelar `Kelompok`/`Kategori`, navigasi
  bulan, total pengeluaran di tengah chart, daftar nominal/bar/persentase di
  kanan, kartu statistik (`Pemasukan`, `Pengeluaran`, `Arus kas bersih`,
  `Tingkat menabung`), daftar rincian tinggi tetap dengan scroll internal,
  chart batang **Arus kas bulanan** 12 bulan terakhir
  (bulan kosong tetap tampil di sumbu; sumbu Y disingkat dua desimal
  `Rp8,00 jt`/`Rp500,00 rb` dengan suffix satuan dari i18n `money.short*`),
  serta `UEmpty` saat bulan kosong.
  Pemilih bulan (dropdown 12 bulan + tahun + `Bulan ini`, tombol
  sebelumnya/berikutnya, `?month=`) mengikuti perilaku halaman Anggaran.

## [1.0.1] - 2026-12-13

Rilis tampilan: tema baru dan logo tinta, tanpa perubahan data atau API.

### Diubah

- Tema Nuxt UI mengikuti dokumen tema bersama: primary `sky`, neutral `mist`,
  panel soft, font `Geist` dan `Geist Mono`, plus penyesuaian token latar/teks.
- Logo "tinta" dari berkas SVG kini dipakai di sidebar, halaman masuk, dan
  layar hubungkan perangkat. Warnanya mengikuti `text-primary`, jadi berganti
  otomatis bila warna tema berubah, dan sudah diberi padding.
- Favicon baru (SVG adaptif terang/gelap, ICO, dan apple-touch-icon) beserta
  `theme-color` untuk mode terang dan gelap.

## [1.0.0] - 2026-12-13

Rilis pertama yang dipakai sehari-hari oleh dua orang dalam satu rumah.

### Ditambahkan

- Anggaran bulanan zero-based: setiap rupiah diberi tugas, sisa yang belum
  dialokasikan terlihat jelas, dan kategori bisa punya target bulanan, mingguan,
  atau tanggal tertentu.
- Dua orang berbagi satu anggaran. Pemilik mengelola anggota; anggota mencatat
  transaksi dan mengubah alokasi tanpa bisa mengundang orang lain.
- Pencatatan transaksi cepat: pengeluaran, pemasukan, transfer antar rekening,
  split ke beberapa kategori, transaksi terjadwal, dan rekonsiliasi saldo.
- Impor e-statement dari 12 bank: unggah PDF, deteksi bank otomatis, review
  baris, tandai duplikat, lalu commit sebagai transaksi. PDF asli disimpan dan
  bisa dihapus kapan saja.
- Kartu kredit sebagai rekening dengan pos pembayaran sendiri, sehingga
  pembayaran kartu tidak terhitung dua kali.
- Aplikasi desktop (Tauri 2) dan Android (Expo) memakai server dan data yang
  sama dengan web. Perangkat dipasangkan lewat kode enam digit, tanpa mengetik
  password berulang.
- Cadangan satu berkas: snapshot database, lampiran, dan manifest berisi sha256.
  Restore memverifikasi isi arsip sebelum mengganti data.
- Ekspor CSV dan JSON untuk arsip pribadi.
- Antarmuka Bahasa Indonesia dengan istilah sehari-hari, mode terang/gelap,
  angka rata kanan, dan edit langsung di tabel.

### Keamanan

- Self-hosted: tidak ada layanan pihak ketiga, tidak ada telemetri keluar.
- Sesi cookie HttpOnly + CSRF; perangkat memakai token yang bisa dicabut dan
  dirotasi.
- Passkey didukung sebagai cara masuk tambahan.
- Rate limit login: 10 percobaan salah per 15 menit untuk satu pasangan
  pengguna dan alamat.
- Image berjalan sebagai pengguna non-root, filesystem read-only, dan hanya
  volume data yang bisa ditulis.

### Catatan upgrade

Belum ada rilis sebelumnya. Database baru dibuat otomatis saat container
pertama kali dijalankan. Mulai versi ini `db/migrations/checksums.tsv` bersifat
append-only; lihat [`docs/UPGRADE.md`](docs/UPGRADE.md).
