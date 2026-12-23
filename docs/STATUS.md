# Status — Bajet

Tanggal: 2026-12-23. Fase terakhir: **P33 (DataGrid komposit dan migrasi Transaksi + Anggaran)**. Rilis terakhir: **v1.0.1** (tema `sky`/`mist` + logo
"tinta"; tanpa perubahan data atau API). P0–P9 selesai dan ter-commit
(`2e357a4` P9, `fb8c01e` rilis 1.0.0, `a5f8b10` rilis 1.0.1).

## Rilis 1.0.1 — bukti (2026-12-21)

| Langkah | Hasil |
| --- | --- |
| Versi tersinkron | `VERSION`, `package.json`, `desktop/src-tauri/tauri.conf.json`, `mobile/app.json`, `Dockerfile` = `1.0.1` |
| Tag | `v1.0.1` annotated di `a5f8b10`, sudah di-push ke `origin` dan `github` |
| `just verify` | exit 0 (frontend, Go, hygiene, `desktop-check` 11 test, `mobile-check` 25 test) |
| Publikasi image | workflow `Release image` pada push tag `v1.0.1` → success (`gh run list`) |
| Deploy | container `bajet` di VM di-recreate ke `ghcr.io/unsafe6230/bajet:1.0.1` (`a5f8b103…`, 2026-12-13T11:22:41Z); `/health` → `{"status":"ok","version":"1.0.1"}`, `/ready` → database+sessions `ok`, status `healthy` |

## P33 — DataGrid komposit dan migrasi Transaksi + Anggaran (2026-12-23)

### Selesai

- Fondasi `DataGrid` (`components/ui/data-grid/DataGrid.vue`, `lib/data-grid/*`):
  `useDataGrid` untuk kolom, urutan, sort, densitas, layout tersimpan di
  localStorage per `gridId` (`bajet:data-grid:v1:<gridId>`), seleksi sel/baris/
  rentang + salin tempel TSV, edit inline (commit/validasi/batal), menu konteks,
  resize/pin/urut/sembunyi kolom, header grup + footer lengket, dan slot kartu
  mobile.
- Baris bersarang lewat `getSubRows` + `expanded` terkontrol (`v-model:expanded`,
  `getRowId`) dengan batas kedalaman/anti-siklus; urut ulang baris menjaga slot
  baris terkunci; `showDefaultExpander=false` memungkinkan kontrol buka/tutup,
  handle drag, dan indentasi sendiri. Virtualisasi tinggi baris tetap dan mode
  manual (`manualSorting`, `totalRows`) untuk paginasi server.
- Register transaksi desktop (`TransactionsView`) bermigrasi ke `DataGrid`
  (`gridId="transactions"`, `selection-mode="range"`): edit inline tanggal,
  penerima, pos, akun, catatan, dan nominal; salin TSV; menu konteks; modal dan
  paginasi server tetap. Kartu mobile tidak berubah.
- Tabel anggaran desktop (`BudgetView`) bermigrasi ke `DataGrid`
  (`gridId="budget"`, `show-default-expander=false`): baris grup/pos lewat
  `getSubRows` + `expanded`, tombol buka/tutup grup, `ReorderHandle` dan drag
  kelompok/pos, `rowClass` (grup, tersembunyi, terpilih, indikator drag),
  `@row-click` memilih pos, klik kanan popover edit lewat `[data-row-id]`,
  edit nominal inline, `AvailablePill`, menu baris, shortcut, dan panel detail
  tetap. Kartu mobile dan seluruh perilakunya tidak berubah.
- Tes: `bun test resources/js` 163 lulus (21 file, termasuk suite
  `lib/data-grid/*`), `bun x vue-tsc --build`, `just check-ui`,
  `just check-icons`, `just format-check`, dan `just verify` hijau.

### Catatan

- `UTable` tetap dipakai untuk tabel ringkas lain; hanya register transaksi dan
  tabel anggaran desktop yang pindah ke `DataGrid`.
- Virtualisasi `DataGrid` mengasumsikan tinggi baris tetap (`rowHeight`);
  paginasi server sepenuhnya milik pemanggil lewat `manualSorting`/`totalRows`.
- Layout kolom disimpan per `gridId`; `BudgetView` memakai `gridId="budget"`
  bersama semua anggaran, `TransactionsView` memakai `gridId="transactions"`.

## P32b — login OIDC/Google/Apple dan registrasi publik (2026-12-22)

### Selesai

- Dependensi `github.com/markbates/goth` ditambahkan untuk provider Google, Apple,
  dan OpenID Connect. Migrasi `202601010022_create_auth_providers_and_identities.sql`
  (sudah di-seal) membuat `site_settings`, `auth_providers`, dan `auth_identities`;
  query lewat sqlc.
- Halaman **Administrasi → Pengaturan situs** bisa membuka/menutup registrasi
  publik dan mengatur OIDC (issuer, client ID, secret, scope), Google, serta
  Apple (client ID, team ID, key ID, private key `.p8`). Secret dan private key
  tidak pernah dikembalikan API; nilai kosong mempertahankan yang tersimpan.
  Callback URL tiap provider ditampilkan.
- API admin `GET/PUT /api/v1/admin/site` (khusus admin, sesi web); API publik
  `GET /api/v1/auth/providers`; registrasi `POST /api/v1/auth/register` yang
  ditolak `403 registration_closed` saat ditutup; login OAuth lewat
  `GET /api/v1/auth/oauth/{provider}` dan callback `GET/POST` (mendukung
  `form_post` Apple) dengan state di cookie session. Akun OAuth baru hanya
  dibuat saat registrasi publik dibuka; identitas lama tetap bisa masuk.
- UI login menampilkan tombol provider yang aktif dan tautan daftar bila
  registrasi publik dibuka; halaman `/register` ditambahkan. Aktivitas
  `auth.register` masuk filter audit.
- Tes: validasi/merge pengaturan situs, registrasi publik dan OAuth di service,
  alur HTTP admin/publik/registrasi/OAuth begin+callback, serta type-check dan
  tes frontend hijau.

## P32a — pengingat umum dan kalender (2026-12-22)

### Selesai

- Slice `reminders`: CRUD pengingat per anggaran dengan `title`, `notes`,
  `due_on`, `recurrence` (`none|daily|weekly|monthly|yearly`), `repeat_every`,
  `lead_days`, `amount_minor`, `category_id` opsional, `is_active`,
  `last_done_on`, dan `completed_at`. Migrasi
  `202601010021_create_reminders.sql` sudah di-seal; query lewat sqlc.
- API `GET/POST /api/v1/budgets/{id}/reminders`,
  `PATCH/DELETE /api/v1/budgets/{id}/reminders/{reminder_id}`,
  `POST /api/v1/budgets/{id}/reminders/{reminder_id}/complete`, dan
  `GET /api/v1/budgets/{id}/calendar?from=&to=`. Kalender mengembalikan
  occurrence pengingat + jadwal transaksi dalam rentang maksimal 400 hari;
  recurrence mendukung akhir bulan dan tahun kabisat, dan tanggal selesai
  mengikuti timezone budget.
- Mutasi pengingat tercatat di undo tree (`reminder.create/update/delete/complete`)
  dan snapshot undo memuat tabel `reminders`.
- UI kalender `/:budgetId/calendar` dengan tampilan minggu, bulan (grid 6
  minggu), dan tahun (12 mini-bulan); panel detail menampilkan pos dan status
  target/funding dari month view; modal buat/ubah, tandai selesai, hapus, toast,
  optimistic invalidation, shortcut `t/m/w/y`, panah, `n`, dan `Esc`. Menu
  kalender ditambahkan di sidebar, navigasi mobile, dan command palette.
- Tes: service recurrence/complete/calendar, kontrak OpenAPI, util kalender
  frontend (termasuk validasi tanggal kabisat dan grid 6 minggu), serta skema
  kontrak pengingat/kalender. Notifikasi (email/Telegram/WhatsApp/FCM) dan
  rutinitas habit ditahan sesuai keputusan pengguna.

## P31 — tema Nuxt UI Sky/Mist tanpa warna kustom (2026-12-22)

### Selesai

- Konfigurasi tema disamakan dengan dokumen tema Nuxt UI: `primary: sky`,
  `neutral: mist`, font Figtree (`@fontsource-variable/figtree`, line-height
  1.6), ikon Material Symbols untuk seluruh komponen Nuxt UI, radius default
  0.25rem, serta default varian `soft` untuk tombol/badge/input/select.
- `resources/css/global.css` hanya berisi variabel tema hasil ekspor Nuxt UI
  plus utility layout/reorder berbasis token semantik; seluruh warna kustom
  `--bajet-*` (sidebar navy, pill, RTA, baris terpilih) dihapus dan diganti
  kelas/token Nuxt UI (`bg-default`, `bg-elevated`, `text-error`,
  `bg-primary/10`, `UBadge`).
- Dependensi font Geist diganti Figtree.

## P30 — drag-and-drop urutan kelompok/pos dengan grup kredit terkunci (2026-12-22)

### Selesai

- Pos kini juga bisa dipindah antar kelompok lewat drag-and-drop (drop ke pos
  lain menyisipkan sebelum/sesudah; drop ke baris kelompok menaruh di awal/
  akhir), dengan optimistic update cache bulan/pos; backend menerima
  `items: [{id, group_id}]`, menolak perpindahan masuk/keluar grup terkunci, dan
  tetap menjaga urutan kategori di grup terkunci.
- Kelompok dan pos di tabel anggaran kini bisa diurutkan dengan drag-and-drop
  (pointer events, handle `drag-indicator`), termasuk di daftar kartu mobile;
  menu naik/turun tetap tersedia sebagai fallback aksesibilitas.
- Grup pembayaran kartu (`Pembayaran Kartu`, dideteksi dari
  `accounts.payment_category_id`) ditandai `is_locked` di response kelompok dan
  month view. Grup ini tidak punya handle drag, tidak bisa dijadikan target
  drop, dan slot absolutnya dipertahankan saat grup lain diurutkan — tidak
  dipaksa ke bawah, sesuai perilaku YNAB.
- API baru `PUT /api/v1/budgets/{id}/category-groups/order` dan
  `PUT /api/v1/budgets/{id}/categories/order` menerima daftar ID lengkap,
  memvalidasi permutasi + batas 500, menolak perubahan urutan grup/pos terkunci
  dengan `409 locked`, dan mencatat satu node undo (`group.reorder` /
  `category.reorder`).
- Backend menolak hapus/ubah urutan grup terkunci, menambah pos ke grup
  terkunci, serta mengubah urutan atau memindahkan pos dari/ke grup terkunci.
- Aset build SPA tidak lagi dilacak git (`internal/web/public/*` diabaikan,
  hanya `.gitkeep` yang dilacak) dan riwayat lama sudah dipruning; Vite menulis
  ulang `.gitkeep` setelah build.
  Reorder berjalan dalam satu transaksi SQL; cache bulan/pos dioptimistic update
  dengan rollback saat gagal.
- Tes: service kategori (anchor terkunci, tolak reorder/delete/update terkunci),
  month view (`is_locked`), bootstrap end-to-end (grup kredit dibuat otomatis,
  reorder ditolak/diterima), dan util reorder frontend. Diverifikasi Playwright
  pada binary hasil embed: handle drag muncul untuk kelompok/pos biasa, tidak ada
  untuk `Pembayaran Kartu`, dan drag pos mengubah urutan lalu tersimpan.

## P29 — router Go disederhanakan untuk hash router (2026-12-22)

### Selesai

- Karena rute klien berada setelah `#/`, server Go tidak lagi punya fallback
  SPA untuk path sembarang. `app.Get("/", a.index)` hanya menyajikan
  `index.html`; `app.Get("/*", a.asset)` hanya menyajikan file yang benar-benar
  ada di `embed.FS` dan menolak path lain dengan `404 not_found`.
- `resolveStatic` dan fallback `index.html` untuk path tanpa ekstensi dihapus.
  Path dinormalisasi `path.Clean`, wajib `fs.ValidPath`, dan dotfile ditolak;
  `/api/*` yang tidak dikenal tetap 404 JSON. `/index.html` tetap bisa diakses
  sebagai file statis.
- Tes `TestEmbeddedSPAServesIndexAndHashedAssets` diperbarui: `/` dan
  `/index.html` 200, aset ter-hash + manifest 200, `/some/client/route`,
  `/login`, `/budget/2026-12` semuanya 404, aset hilang 404, API tak dikenal
  404 JSON.

## P28 — PWA installable dan hash router (2026-12-22)

### Selesai

- Vue Router kini selalu memakai `createWebHashHistory("/")`: semua rute klien
  berada setelah `#/` (mis. `/#/login`, `/#/<budgetId>/budget/2026-12`) di web,
  executable tertanam, desktop, dan host statis; server tidak butuh fallback
  path khusus untuk navigasi klien.
- `vite-plugin-pwa@2.0.0` ditambahkan dengan manifest `Bajet` (`standalone`,
  ikon 192/512/maskable 512 di `resources/public/icons/`, theme sky, start URL
  `/`), precache Workbox untuk seluruh aset build + font, `cleanupOutdatedCaches`,
  dan `NetworkOnly` untuk `/api/`, `/health`, `/ready`. `index.html` mendapat
  meta PWA/iOS dan link manifest yang disuntik plugin.
- Strategi update mengikuti Puspita: `registerType` default **prompt**, bukan
  auto-update; komponen `PwaReloadPrompt.vue` memakai `useRegisterSW` dan
  menampilkan kartu "Versi baru tersedia" dengan tombol `Muat ulang`/`Tutup`
  (serta pesan siap offline), dan mengecek update tiap jam lewat satu
  registrasi SW. Aset lama tetap dipakai sampai pengguna memilih memuat ulang.
- Tes `TestEmbeddedSPAServesIndexAndHashedAssets` diperluas: manifest tersaji
  `application/manifest+json` berisi ikon, dan `index.html` memuat link
  manifest. Verifikasi Playwright pada binary hasil embed: `/` redirect ke
  `#/setup` (hash router), manifest 200, service worker aktif di `/sw.js`,
  cache `workbox-precache-v2` terisi, 0 error konsol.
- Build ulang aset menghasilkan `internal/web/public/sw.js`,
  `workbox-*.js`, `manifest.webmanifest`, dan ikon PWA yang ikut ter-embed ke
  executable.

## P27 — SPA di-embed ke executable tunggal (2026-12-22)

### Selesai

- Build Vite dipindah ke `internal/web/public/` dan di-commit bersama repo;
  package `internal/web` memakai `//go:embed all:public` sehingga
  `go build ./cmd/bajet` menghasilkan satu executable yang sudah berisi SPA
  tanpa folder `public/` eksternal.
- `internal/bootstrap/static.go` menyajikan aset dari `embed.FS`: fallback
  `index.html` untuk rute klien, `Cache-Control` immutable untuk `assets/*`,
  `no-cache` untuk `index.html`, `404` untuk aset/API yang hilang, dan dukungan
  `HEAD`. Field `publicDir` dihapus.
- `Dockerfile` tidak lagi menyalin `public/` ke stage runtime; stage frontend
  tetap membangun aset terbaru lalu menimpa `internal/web/public/` sebelum Go
  build. `vite.config.ts`, `desktop/src-tauri/tauri.conf.json`, `.dockerignore`,
  README, dan dokumen build diperbarui.
- Tes `TestEmbeddedSPAServesIndexAndHashedAssets` memverifikasi `/` menyajikan
  `index.html`, aset JS ter-hash tersaji dengan MIME `javascript` dan cache
  immutable, rute klien fallback ke index, aset hilang 404, dan API tak dikenal
  tetap 404 JSON.
- Bukti standalone: binary `/tmp/bajet-single` dijalankan dari direktori `/tmp`
  tanpa `public/`; `GET /` 200 berisi `<div id="app">`, aset `/assets/index-*.js`
  200 `text/javascript`, rute `/budget/2026-12` 200, `/api/v1/setup` 200.

## P26 — uji akurasi undo tree bercabang dan batas 500 node (2026-12-22)

### Selesai

- Tes properti acak `TestUndoTreeRandomizedCheckoutConsistency` (3 seed, 90
  langkah per seed) menjalankan campuran mutasi multi-tabel (pihak, transaksi,
  split, alokasi, snooze, jadwal, saldo akun), undo, redo, dan checkout acak;
  setiap langkah membandingkan snapshot penuh anggaran dengan state node yang
  diharapkan serta memeriksa bentuk pohon, `active`, `on_head_path`, `depth`,
  dan `redo`.
- Tes tekanan `TestUndoTreePruneKeepsComplexTreeAccurate` membangun 500 node
  dengan banyak cabang (minimal 10 node fork), lalu 60 mutasi tambahan untuk
  memicu pruning; tes memastikan node tersisa tepat 500, minimal 10 fork masih
  hidup, ada node tersisa yang di-reparent di bawah leluhur yang dipangkas,
  sampel checkout ke 12 node bertahan akurat, checkout ke `Kondisi awal`
  mengembalikan state awal setelah patch lama dikomposisikan, dan checkout ke
  node terbaru akurat.
- Fuzz test `FuzzDecodePatch` (validasi tabel/op/key/row patch) dan
  `FuzzTreeResponse` (bentuk pohon dan flag aktif/jalur) ditambahkan; dijalankan
  5 detik masing-masing tanpa kegagalan.
- Dua bug akurasi ditemukan dan diperbaiki:
  - `replayTo` saat checkout ke cabang dengan LCA non-null sebelumnya
    menerapkan patch leluhur di atas LCA dan melewatkan anak menuju target;
    sekarang hanya menerapkan rantai dari anak LCA sampai target.
  - Pruning node lama yang punya anak kini mengomposisikan `forward_patch` dan
    `inverse_patch` induk ke setiap anak sebelum reparent, sehingga checkout
    melewati node yang sudah dipangkas tetap konsisten sampai `Kondisi awal`.
  - `decodePatch` menolak op/tabel/key/row tidak valid alih-alih
    mengabaikannya diam-diam; `depth` respons pohon dihitung ulang dari parent
    agar tidak basi setelah reparent.

### Bukti

| Perintah | Hasil |
| --- | --- |
| `go test -count=1 ./internal/features/undo` | lulus (termasuk tes acak, tes prune 500 node, dan seed fuzz) |
| `go test ./internal/features/undo -run '^$' -fuzz=FuzzDecodePatch -fuzztime=5s` | PASS (~156 ribu eksekusi) |
| `go test ./internal/features/undo -run '^$' -fuzz=FuzzTreeResponse -fuzztime=5s` | PASS (~133 ribu eksekusi) |
| `just verify` | exit 0 |

## P25 — pohon undo satu jalur dengan cabang lipat inline (2026-12-22)

### Selesai

- `lib/undoTree.ts` memisahkan logika pohon: jalur aktif dari `head_id` ke akar
  selalu tampil satu kolom (termasuk `Kondisi awal`), sedangkan cabang
  non-aktif menjadi tombol chevron bulat di **baris node induk** tempat cabang
  dimulai (tanpa baris chip terpisah dan tanpa teks jumlah langkah); klik
  chevron membuka/menutup subtree secara lokal (state `expanded` di
  `UndoTree.vue`), anak utama ditampilkan rantai inline, anak tambahan memiliki
  chevron sendiri di baris node-nya. Checkout mengosongkan state lipat dan
  jalur aktif dihitung ulang.
- Garis penghubung digambar sebagai edge SVG dari titik node induk ke titik
  node anak (garis lurus untuk jalur aktif, kurva Bézier halus untuk anak
  cabang yang diindentasi), diukur dari posisi DOM node dan dihitung ulang saat ukuran
  berubah. Chip cabang duduk di kolom yang sama sehingga teksnya sejajar dengan
  node. Tampilan tanpa card pembungkus; baris memakai `variant="ghost"` sehingga
  latar abu-abu hanya muncul saat hover, bukan permanen di sepanjang jalur aktif.
  Node aktif tetap ditandai ring + badge `Saat ini`.
- Tes Bun `resources/js/lib/undoTree.test.ts` (5 tes) mencakup urutan chip di
  titik cabang, ekspansi subtree, cabang redo di bawah HEAD, kondisi root saja,
  dan pengurutan/anak subtree.

### Bukti

| Skenario Playwright | Hasil |
| --- | --- |
| Cabang `Cabang Uji` di antara riwayat | chevron bulat muncul di baris `Alokasi anggaran diubah`; klik chevron membuka baris cabang `Kelompok ditambahkan` yang tersambung kurva dari titik node induk |
| Klik node di cabang | checkout berhasil, `head_id` pindah ke node cabang, jalur lama menjadi chip; toast `Kembali ke: …`; 0 request gagal |
| Hover | baris jalur aktif transparan; latar hover hanya saat pointer di atas baris |
| Gate | `bun test` 30 tes lulus, `bun run type-check`, `just check-ui`, dan `just verify` exit 0 |

## P24 — riwayat linear datar, bercabang hanya setelah undo lalu lanjut (2026-12-22)

### Selesai

- `UndoTree` meratakan rantai node yang hanya punya satu anak pada kedalaman yang
  sama; indentasi hanya muncul pada titik bercabang (parent punya lebih dari satu
  anak), yaitu setelah undo lalu melakukan perubahan baru.
- Baris `Kondisi awal` dan riwayat linear tampil sejajar; tidak ada lagi nested
  semua saat riwayat belum bercabang.

### Bukti

| Skenario Playwright | Hasil |
| --- | --- |
| Riwayat 7 node linear | semua baris (termasuk `Kondisi awal`) `padding-left: 0px`; tidak ada indentasi bertingkat |

## P23 — kontrol undo/redo/riwayat di header halaman (2026-12-22)

### Selesai

- Logika undo dipindah ke composable `useUndo` dan tombol `UndoButtons`
  (`components/undo/UndoButtons.vue`) berisi Batalkan, Ulangi, dan Riwayat.
- Item undo/redo/riwayat dihapus dari user menu dropdown; `UndoButtons` hanya
  tampil di header `BudgetView` dan `TransactionsView` (desktop) serta
  navbar/topbar `AppLayout` pada halaman tersebut. Halaman `ReflectView`,
  `AccountsView`, `ImportView`, `ImportDetailView`, `SettingsView`, dan halaman
  non-undo memakai `hideUndo` sehingga tidak menampilkan kontrol maupun shortcut
  undo. Mutasi akun juga dikeluarkan dari perekaman undo tree backend.

### Bukti

| Skenario Playwright | Hasil |
| --- | --- |
| Halaman anggaran desktop | tombol `Batalkan`, `Ulangi`, `Riwayat` ada di header halaman; klik `Riwayat` membuka slideover `Riwayat perubahan` |
| User menu | hanya `Beranda`, `Pengaturan`, `Perangkat`, `Keluar` (tanpa undo/redo/riwayat) |
| Halaman tanpa undo | `/reflect`, `/accounts`, `/import`, `/settings/preferences`: 0 tombol Batalkan/Ulangi/Riwayat; `/budget/...` dan `/transactions`: masing-masing 1 |

## P22 — kembali ke daftar anggaran hanya lewat user menu (2026-12-22)

### Selesai

- Item `Daftar anggaran` dihapus dari dropdown selector anggaran, user menu, command
  palette, dan tombol topbar mobile pada layout anggaran.
- User menu layout anggaran kini punya item `Beranda` (ikon rumah) yang
  mengarah ke `/`; hanya jalur ini yang kembali ke daftar anggaran dari dalam
  anggaran.

### Bukti

| Skenario Playwright | Hasil |
| --- | --- |
| Dropdown selector anggaran | hanya berisi `Rumah Demo` (tanpa `Daftar anggaran`) |
| User menu | berisi `Beranda`, `Pengaturan`, `Perangkat`, `Riwayat`, `Batalkan`, `Ulangi`, `Keluar`; klik `Beranda` membuka `/` |

## P21 — hapus prefiks `/budgets/` dari path anggaran (2026-12-22)

### Selesai

- Path anggaran menjadi `/:budgetId/budget/:month`, `/:budgetId/transactions`,
  `/:budgetId/reflect`, `/:budgetId/accounts`, `/:budgetId/import`,
  `/:budgetId/import/:id`, dan `/:budgetId/settings/:tab(...)`; tidak ada lagi
  prefiks `/budgets/`. Semua pembangun tautan, selector anggaran, shortcut, dan
  redirect rute lama memakai bentuk baru; daftar anggaran tetap di `/`.

### Bukti

| Skenario Playwright | Hasil |
| --- | --- |
| Klik `Rumah Demo` di `/` | `/ycuqdnfkumsha4334ngqsp8l/budget/2026-12` |
| Klik `Transaksi` | `/ycuqdnfkumsha4334ngqsp8l/transactions` |
| Klik `Anggaran` | kembali ke `/ycuqdnfkumsha4334ngqsp8l/budget/2026-12`, data `Sewa` tampil; 0 error konsol |

## P20 — daftar anggaran di root `/` (2026-12-22)

### Selesai

- Root `/` sekarang langsung merender `BudgetsView` (daftar anggaran), tanpa
  redirect ke `/budgets`; `/budgets` lama diarahkan ke `/`.
- Semua tautan daftar anggaran (login, setup, pairing, navigasi pasca-login,
  user menu, selector anggaran, tombol kembali 404, fallback redirect rute
  lama) memakai `/`.

### Bukti

| Skenario Playwright | Hasil |
| --- | --- |
| Buka `/` | URL tetap `/`, daftar anggaran `Rumah Demo` tampil; tanpa error konsol |
| Buka `/budgets` | redirect ke `/` |
| Link `Daftar anggaran` | `href="/"` |

## P19 — rute anggaran berbasis path (2026-12-22)

### Selesai

- Semua halaman anggaran kini memakai `budgetId` di path, bukan hanya
  `localStorage`: `/budgets/:budgetId/budget/:month`,
  `/budgets/:budgetId/transactions`, `/budgets/:budgetId/reflect`,
  `/budgets/:budgetId/accounts`, `/budgets/:budgetId/import`,
  `/budgets/:budgetId/import/:id`, dan
  `/budgets/:budgetId/settings/:tab(...)`. Halaman membaca budget dari
  `useRouteBudgetId()`; `bajet.activeBudget` hanya menyimpan pilihan terakhir.
- Semua tautan/navigasi (sidebar, bottom nav, palette, selector anggaran,
  shortcut, tombol kembali impor, tab pengaturan, tautan admin) membangun path
  dengan `budgetId`; selector anggaran mengganti `params.budgetId` pada rute
  yang sama sehingga tetap di halaman/bulan yang sedang dibuka.
- Rute lama (`/budget/:month`, `/transactions`, `/reflect`, `/accounts`,
  `/import`, `/settings/:tab`) diarahkan ke path anggaran aktif bila ada, atau
  `/budgets` bila belum ada pilihan.

### Bukti

| Skenario Playwright | Hasil |
| --- | --- |
| Buat anggaran baru | diarahkan ke `/budgets/<id>/budget/2026-12` |
| Navigasi sidebar | klik `Transaksi` → `/budgets/<id>/transactions`; klik `Anggaran` kembali ke `/budgets/<id>/budget/2026-12` |
| Ganti anggaran lewat selector | path berubah ke `/budgets/<id-Rumah-Demo>/budget/2026-12` dan data `Sewa` tampil |
| Rute lama `/settings/preferences` | redirect ke `/budgets/<id-aktif>/settings/preferences`; 0 error konsol |

## P18 — layout pasca-login dan hub administrasi (2026-12-22)

### Selesai

- Layout pasca-login `PostLoginLayout` (tanpa sidebar) dipakai halaman
  `/budgets`, `/admin`, `/admin/users`, `/admin/site`: header berisi brand,
  navigasi `Daftar anggaran` + `Administrasi` (hanya admin), dan user menu.
  Menu Administrasi dihapus dari `AppLayout` (layout anggaran) sehingga tidak
  muncul di sidebar, user menu, maupun command palette halaman anggaran.
- Menu `Administrasi` sekarang membuka **hub** `/admin` berisi daftar halaman
  admin (`Pengguna`, `Pengaturan situs`) yang bisa dicari dan diubah tampilannya
  antara **kisi (default) / daftar / tabel** (`UTable`), tersimpan di
  `localStorage` `bajet.adminLayout`. Halaman `Pengguna` pindah ke
  `/admin/users`, `Pengaturan situs` di `/admin/site` (info aplikasi + tautan
  pemeliharaan), keduanya punya tombol kembali ke hub.
- Selector anggaran sidebar diselaraskan dengan pola `TeamsMenu` template
  dashboard Nuxt UI: `UDropdownMenu` `align: center`, `collisionPadding: 12`,
  lebar konten mengikuti trigger, tombol `data-[state=open]:bg-elevated`,
  ikon `chevrons-up-down`, dan versi ikon saat sidebar diciutkan.

### Bukti

| Skenario Playwright | Hasil |
| --- | --- |
| `/budgets` dan `/admin` | `sidebarCount=0`; header berisi `Daftar anggaran` + `Administrasi` |
| `/admin` | default kisi (`aria-pressed=true`), berisi `Pengguna` + `Pengaturan situs`; ganti tabel memunculkan `table`, ganti daftar memunculkan `ul` |
| Navigasi admin | klik `Pengguna` → `/admin/users`, tombol kembali → `/admin`, klik `Pengaturan situs` → `/admin/site` menampilkan versi `dev` dan tautan pemeliharaan; 0 error konsol |
| Layout anggaran | `Administrasi` tidak ada di halaman `/budget/2026-12`; selector anggaran tetap di sebelah tombol ciut sidebar |

## P17 — admin CRUD, multi-anggaran, dan daftar anggaran setelah login (2026-12-22)

### Selesai

- **Menu Administrasi khusus admin** di sidebar, command palette, dan user menu;
  rute `/admin` (dijaga guard frontend dan `access.Require(Admin)` backend).
  Halaman `AdminView` berisi daftar pengguna yang bisa dicari, tambah pengguna
  (username, nama tampilan, kata sandi min 12, bahasa, admin), ubah profil,
  ganti kata sandi, jadikan/cabut admin, serta aktifkan/nonaktifkan akun.
  Backend menambah `POST /api/v1/users/{public_id}/admin` (`SetAdmin` dengan
  penjagaan admin aktif terakhir) dan test `TestSetAdminKeepsOneActiveAdmin`.
- **Satu user bisa punya banyak anggaran**: daftar anggaran memakai semua
  membership (`GET /api/v1/budgets`), anggaran baru dibuat lewat
  `POST /api/v1/budgets` (owner otomatis), anggaran aktif dipilih di
  `localStorage` (`bajet.activeBudget`) dan dikirim sebagai header `X-Budget-Id`
  untuk rute non-`:id` (impor, lampiran, ekspor) melalui `defaultScope`; semua
  halaman memakai `useActiveBudgetId` / `useActiveBudgetSummary` sehingga query
  dan nama anggaran ikut berganti. Logout menghapus pilihan aktif.
- **Setelah login tidak langsung ke halaman anggaran**: `/` dan redirect
  login/passkey/setup/pairing diarahkan ke `/budgets`. Halaman `BudgetsView`
  menampilkan daftar anggaran **bukan tabel** (`ul` + `UButton` baris), pencarian
  langsung (`Cari anggaran`), badge `Aktif`, modal `Anggaran baru` (nama +
  bulan pertama), dan klik baris memilih anggaran lalu membuka
  `/budget/<bulan>`.
- Halaman `/budgets` kini **tanpa sidebar** (header tipis berisi logo, user menu,
  dan logout) serta punya pemilih tampilan **kisi (default) / daftar / tabel**
  yang tersimpan di `localStorage` `bajet.budgetsLayout`; tampilan tabel memakai
  `UTable`, kisi memakai grid kartu, daftar memakai baris `UButton`.
- Di halaman anggaran, header sidebar menampilkan **selector anggaran** di
  sebelah tombol ciut sidebar (pola pemilih tim Nuxt UI Dashboard): tombol
  menampilkan nama anggaran aktif + chevron, dropdown berisi semua anggaran
  dengan tanda centang pada yang aktif dan item `Daftar anggaran`; saat sidebar
  diciutkan selector tetap tersedia sebagai tombol ikon. Memilih anggaran
  mengganti anggaran aktif dan membuka bulan yang sama.

### Bukti

| Skenario Playwright | Hasil |
| --- | --- |
| Login demo | diarahkan ke `/budgets`; daftar berisi `Rumah Demo` dengan pencarian dan tombol `Anggaran baru` |
| Cari anggaran | isi `zzz` menampilkan `Tidak ada yang cocok`; isi `Uji` menyaring daftar |
| Buat anggaran | buat `Uji Multi` → otomatis aktif → `/budget/2026-12`; kembali ke `/budgets` tampil dua anggaran; klik `Rumah Demo` mengembalikan data `Sewa` |
| Admin CRUD | buat `ujiadm`, ganti kata sandi, ubah nama, jadikan admin, nonaktifkan; 0 error konsol |
| Layout daftar anggaran | default kisi (`aria-pressed=true`), tanpa sidebar (`sidebarCount=0`), ganti ke tabel memunculkan `table`, ganti ke daftar memunculkan `ul`, pilihan bertahan setelah reload |
| Selector anggaran sidebar | dropdown di header sidebar berisi `Rumah Demo`, `Uji Selector`, `Daftar anggaran`; memilih `Rumah Demo` mengganti anggaran aktif dan menampilkan data `Sewa` tanpa error konsol |
| Data uji | user dan anggaran uji dihapus lagi dari DB demo |

## P16 — undo tree bercabang per anggaran (2026-12-22)

### Selesai

- Riwayat undo/redo disimpan di server per anggaran (dipakai bersama semua
  anggota) pada tabel `undo_nodes` dan `undo_heads`
  (`202601010020_create_undo_tree.sql`): node menyimpan `parent_id`,
  `action`, `label_key`, `label_params`, `target`, `inverse_patch`,
  `forward_patch`, `schema_version`, `depth`, `created_at`; setiap patch berupa
  JSON baris `upsert`/`delete` dengan nominal tetap integer minor. Maksimal
  **500 node** per anggaran; node tertua dipangkas dengan reparent anak agar
  pohon tetap utuh.
- Pencatatan otomatis lewat middleware `trackUndo` untuk mutasi data anggaran:
  alokasi/pindah/snooze/target, akun CRUD + rekonsiliasi, kelompok/pos CRUD,
  pihak CRUD, transaksi CRUD + transfer + split, dan jadwal CRUD + posting.
  **Impor e-statement, lampiran, backup, auth, perangkat, dan anggota tidak
  masuk pohon undo.** Snapshot sebelum/sesudah memakai transaksi SQLite dengan
  `defer_foreign_keys`.
- API: `GET /api/v1/budgets/{id}/undo` (pohon), `POST .../undo` (batalkan satu
  langkah), `POST .../undo/redo` (ulangi), `POST .../undo/checkout` dengan
  `node_id` atau `null` untuk kondisi awal; perpindahan cabang lewat LCA
  (undo ke LCA lalu forward ke target) dalam satu transaksi; konflik mengembalikan
  `409 undo_conflict`.
- UI: tombol Batalkan/Ulangi/Riwayat di navbar desktop (halaman ber-header
  sendiri) dan topbar mobile, item Riwayat/Batalkan/Ulangi di user menu,
  slideover **Riwayat perubahan** berisi pohon bercabang (node aktif bertanda
  `Saat ini`, node jalur aktif disorot, klik node untuk checkout), toast dengan
  aksi `Ulangi`/`Batalkan`, dan shortcut `Cmd/Ctrl+Z` (undo) serta
  `Shift+Cmd/Ctrl+Z` (redo) yang tidak aktif saat fokus di input/textarea/select
  atau contenteditable. Semua query anggaran, transaksi, akun, kategori, target,
  impor, lampiran, dan audit di-invalidate setelah undo/redo/checkout.

### Bukti

| Skenario | Hasil |
| --- | --- |
| API buat kelompok → undo → redo | kelompok hilang saat undo, kembali saat redo; `head_id` dan `redo_id` berpindah sesuai pohon |
| API buat transaksi → undo → redo | transaksi hilang/kembali; checkout `null` mengembalikan kondisi awal |
| API hapus transaksi → undo | transaksi terhapus kembali muncul dari patch `upsert` |
| Checkout cabang | checkout node transaksi memulihkan kelompok+transaksi; checkout node kelompok menghapus transaksi; checkout `null` menghapus keduanya |
| Playwright desktop | user menu → Riwayat membuka slideover pohon; klik `Transaksi ditambahkan` memindahkan node aktif; `Ctrl+Z` dua kali memundurkan ke awal; toast `Dibatalkan: …` dengan aksi `Ulangi`; 0 error konsol |
| Gate | `just verify` exit 0 (termasuk `check-api`, `check-sqlc`, `check-migrations-sealed`, `check-complexity`, `check-ui`) |

## P15 — menu Refleksi dengan chart pengeluaran (2026-12-22)

### Selesai

- Menu **Refleksi** ditambahkan di sidebar, bottom nav mobile (enam tab), dan
  command palette; rute `/reflect` memakai `ReflectView`. Referensi YNAB
  Reflect (Spending Breakdown) dari screenshot pengguna, bukan dari video.
- `ReflectView` memakai `UChart` Nuxt UI (peer dependency `@tanstack/charts`):
  kartu statistik `Pemasukan`, `Pengeluaran`, `Arus kas bersih`, `Tingkat
  menabung`; chart `donut` rincian pengeluaran bulan terpilih dengan total di
  tengah, sakelar `UTabs` `Kelompok`/`Kategori`, dan daftar rincian di kanan
  (nama, nominal, bar proporsional, persentase) di kartu tinggi tetap 456px
  dengan daftar `overflow-y-auto`; serta chart `bar` **Arus kas
  bulanan** dengan sumbu 12 bulan terakhir (bulan tanpa data tetap nol,
  `Pemasukan` vs `Pengeluaran`), sumbu Y disingkat dua desimal (`formatMinorShort`:
  `Rp8,00 jt`, `Rp500,00 rb`; suffix satuan dari i18n `money.short*`; tooltip
  tetap nominal lengkap) beserta rata-rata pengeluaran
  per bulan.
- Pemilih bulan memakai pola halaman Anggaran: tombol sebelumnya/berikutnya,
  `UDropdownMenu` berisi 12 bulan + tahun sebelumnya/berikutnya + `Bulan ini`,
  dan query `?month=YYYY-MM`; bulan default `currentMonth()` seperti Anggaran.
  Bulan sebelum `first_month` tidak di-fetch (tetap nol di sumbu chart).
- Logika rincian dipindahkan ke `lib/reflect.ts` (`spendingByGroup`,
  `spendingByCategory`, `totalSpending`, `sortBreakdown`) dengan tes Bun:
  belanja = `max(0, -activity_minor)`, kelompok/pos tersembunyi dan pos
  pembayaran kartu dilewati, refund positif tidak mengurangi; data arus kas
  diambil `useReflectTrendQuery` dari `fetchMonthView` tiap bulan.
- Navigasi bulan memakai daftar bulan anggaran (`previous`/`next`); bulan
  kosong menampilkan `UEmpty`. Palet memakai `--ui-chart-1..6` sehingga cocok
  dengan warna chart Nuxt UI.
- Label baru di `id.ts` (`nav.reflect`, `reflect.*`), ikon `reflect` di
  `icons.ts`, dan dependency `@tanstack/charts@1.5.1` ditambahkan ke
  `package.json`/lockfile.

### Bukti

| Skenario Playwright | Hasil |
| --- | --- |
| Buka `/reflect?month=2026-01` desktop | halaman `Refleksi`, bulan `Januari 2026`; kartu Pemasukan `Rp6.200.000`, Pengeluaran `Rp5.605.000`, Arus kas bersih `Rp595.000`, Tingkat menabung `10%`; chart donat tampil; daftar kelompok Rumah 58%, Makan 19%, Tabungan 13%, Transport 5%, Pribadi 4% |
| Chart arus kas | `Arus kas bulanan` menampilkan sumbu 12 bulan `Feb 25`–`Jan 26`; bulan kosong tetap tampil di sumbu; bar hanya di `Des 25` dan `Jan 26`; sumbu Y singkat `Rp0`, `Rp2,00 jt`, `Rp4,00 jt`, `Rp6,00 jt`, `Rp8,00 jt` (tanpa `Rp8.000.000`); `Rata-rata pengeluaran Rp5.462.500/bulan` |
| Pemilih bulan | tombol `Pilih bulan` membuka dropdown 12 bulan + `2025`, `2027`, `Bulan ini`; klik bulan/tahun/`Bulan ini` mengubah `?month=` |
| Scroll daftar kanan | tinggi kartu tetap 456px; mode `Kelompok` 5 baris, mode `Kategori` 11 baris dengan `scrollHeight` 622 > `clientHeight` 376 dan `overflow-y: auto`; tinggi kartu tidak berubah |
| Klik tab `Kategori` | chart dan daftar berubah ke pos: Sewa 45%, Belanja dapur 16%, dst.; total tetap `Rp5.605.000` |
| Mobile 390px | kartu statistik 2 kolom, bottom nav enam tab tidak terpotong, halaman Refleksi + chart responsif tanpa error konsol |
| Tes unit | `reflect.test.ts` 3 lulus: kelompok, kategori, total/sort; `just verify` hijau |

Screenshot: `docs/screenshots/reflect-desktop.png`,
`docs/screenshots/reflect-categories.png`,
`docs/screenshots/reflect-month-menu.png`,
`docs/screenshots/reflect-mobile.png`.

## P14 — akun manual (unlinked) dan istilah akun (2026-12-22)

### Selesai

- Istilah UI `Rekening` diganti `Akun`: tab bawah/sidebar `Akun`, `Kelola akun`,
  judul `Akun`, `Tambah akun`, `Ubah akun`, `Tutup akun`, `Rekonsiliasi akun`,
  `Pindah dana antar akun`, `Daftar akun`, pesan validasi, dan kolom/filter
  transaksi. Kata rekening tersisa hanya untuk konteks mutasi bank.
- `Tambah akun` langsung membuka modal form tunggal `AddAccountModal` (tanpa
  langkah linked/unlinked, tanpa modal bertumpuk, tanpa tombol kembali):
  `Nama akun`, `Jenis akun` berupa `USelectMenu` searchable berlabel grup + 14
  opsi, dan `Saldo akun saat ini`. Petunjuk grup dan peringatan tanda saldo
  utang tampil redup di bawah field; error validasi hanya muncul setelah `Simpan`
  dan langsung hilang saat diperbaiki. Batal/Simpan tersedia.
- 14 jenis unlinked dalam tiga grup: **Akun anggaran** (Giro, Tabungan, Tunai,
  E-wallet, Kartu kredit, Limit kredit), **KPR dan utang** (KPR, Kredit kendaraan, Kredit
  pendidikan, Kredit pribadi, Utang medis, Utang lain), **Akun pelacak** (Aset
  (mis. investasi), Kewajiban). Nilai lama `loan`/`tracking` dipertahankan agar
  data lama tetap terbaca.
- Daftar akun disatukan menjadi satu list penuh (`border-y`, tanpa dua kartu
  terpisah) dengan subjudul di dalam list: `Akun anggaran` (dipakai
  sehari-hari dan ikut amplop anggaran) dan `Akun pelacak` (KPR/utang, aset,
  kewajiban; tidak ikut amplop anggaran). Judul lama `Luar anggaran` dihapus.
- Jenis liabilitas (`credit_card`, `line_of_credit`, KPR/utang, kewajiban)
  menerima saldo positif lalu menyimpannya negatif; akun anggaran otomatis
  `is_on_budget=true`, KPR/utang/pelacak `false`. Backend memakai default yang
  sama saat `is_on_budget` tidak dikirim.
- Backend `kinds` diperluas di `accounts.go`, enum OpenAPI dan kontrak zod
  diperbarui, label jenis dipusatkan di `resources/js/lib/accounts.ts` dan
  dipakai `AccountsView`/`TransactionsView`/`AddAccountModal`. Tes
  `TestCreateAcceptsYnabKindsAndBudgetDefaults` ditambahkan.
- **E-wallet**: jenis `e_wallet` (label `E-wallet`) ditambahkan ke grup **Akun
  anggaran**; migrasi `202601010019_add_ewallet_account_kind.sql` memperluas
  CHECK `accounts.kind`, backend/OpenAPI/kontrak zod/helper ikut diperbarui.
  Akun E-wallet tersimpan on-budget dan bukan liabilitas.
- **User menu sidebar** memakai avatar DiceBear Jonna
  (`https://api.dicebear.com/11.x/jonna/svg?seed=<username>`) pada `UUser`
  `:avatar`, dan ikon gigi pengaturan terpisah di footer sidebar dihapus karena
  `Pengaturan`/`Perangkat` sudah ada di dropdown user menu. Saat sidebar
  terciut, avatar tampil sendiri di tengah rail. Status ciut disimpan di
  `localStorage` lewat `UDashboardGroup storage="local"` + id sidebar
  tetap, jadi bertahan saat pindah halaman dan reload.
- **Sidebar ciut** memakai `UDashboardSidebarCollapse` dan state collapsed Nuxt
  UI: rail 64px hanya ikon, `UNavigationMenu` tooltip, ikon Akun membuka
  `UPopover` hover daftar akun + saldo + tombol `Kelola akun`; tombol `Kelola akun` di sidebar dihapus dan klik
  header `Akun` membuka `/accounts`. Akun kosong menampilkan `UEmpty` dengan
  aksi `Tambah akun pertama` (sidebar juga punya aksi setara).
- **Pengaturan** > `Kategori` (`/settings/categories`) dan `Target`
  (`/settings/targets`) dihapus beserta komponen `CategoriesSection.vue` dan
  `TargetsSection.vue`; tab tersisa Anggota, Perangkat, Lampiran, Aktivitas,
  Cadangan, Preferensi. `/settings` redirect ke `/settings/preferences`, tautan
  sidebar/palette/bottom nav memakai preferences, rute lama jatuh ke 404.
- Migrasi `202601010018_expand_account_kinds.sql` memperbarui CHECK `accounts.kind`
  lewat `writable_schema` + `schema_version` tanpa membongkar baris/foreign key,
  lalu `202601010019_add_ewallet_account_kind.sql` menambah `e_wallet`; kedua
  migrasi sealed dan `db/schema.sql` + sqlc digenerate ulang.

### Bukti

| Skenario Playwright | Hasil |
| --- | --- |
| Klik `Tambah akun` | langsung modal form tunggal: `Tambah akun manual`, `Nama akun`, `Jenis akun`, `Saldo akun saat ini`, Batal/Simpan; tanpa langkah linked/unlinked atau tombol Kembali |
| Pilih jenis akun | `USelectMenu` muncul dengan 3 label grup (`Akun anggaran`, `KPR dan utang`, `Akun pelacak`) dan 14 opsi: Giro, Tabungan, Tunai, E-wallet, Kartu kredit, Limit kredit, KPR, Kredit kendaraan, Kredit pendidikan, Kredit pribadi, Utang medis, Utang lain, Aset (mis. investasi), Kewajiban; pilihan KPR menampilkan petunjuk grup + peringatan saldo utang di bawah field |
| Validasi form | Simpan kosong menampilkan 3 error; setelah field diisi error hilang tanpa menutup modal; Simpan valid menutup modal |
| Simpan `Tes KPR 4` (KPR, 4850) | DB `kind=mortgage`, `opening_balance_minor=-485000`, `is_on_budget=0`; baris tes dihapus kembali |
| Simpan `Tes E-wallet` jenis E-wallet saldo `250000` | DB `kind=e_wallet`, `opening_balance_minor=25000000`, `is_on_budget=1`; baris tes dihapus kembali |
| User menu sidebar | avatar Jonna termuat dari DiceBear (seed username); ikon gigi terpisah tidak ada; dropdown berisi Pengaturan, Perangkat, Keluar |
| Sidebar ciut dan popover akun | klik `Sembunyikan sidebar`: lebar 216→64 px, hanya ikon + tooltip, avatar sejajar tengah (`cx` 31.5 sama dengan ikon); hover ikon Akun menampilkan popover Akun + total + BCA/Dompet/Kartu BCA beserta saldo + tombol `Kelola akun` yang membuka `/accounts`; klik ikon Akun membuka `/accounts`; `Tampilkan sidebar` mengembalikan lebar 216 px; state tersimpan di `localStorage` (`bajet-dashboard-sidebar-sidebar`) dan bertahan saat pindah ke `/budget/2026-01`, `/transactions`, serta reload |
| Akun kosong | respons daftar kosong: halaman menampilkan `Belum ada akun` + tombol `Tambah akun pertama` (membuka modal tambah akun), sidebar menampilkan aksi `Tambah akun`, tombol header disembunyikan; `/accounts?add=1` membuka modal lalu membersihkan query |
| Hapus halaman pengaturan | `/settings` → `/settings/preferences`; `/settings/categories` dan `/settings/targets` → `/404`; tab Pengaturan tinggal Anggota, Perangkat, Lampiran, Aktivitas, Cadangan, Preferensi |
| Simpan `Tes KPR` jenis KPR saldo `4850` | modal tertutup; DB `kind=mortgage`, `opening_balance_minor=-485000`, `is_on_budget=0`; daftar menampilkan `KPR` dan `-Rp4.850`; baris tes dihapus kembali |
| Istilah akun | header sidebar `Akun` membuka `/accounts` (tanpa tombol `Kelola akun`), tab bawah `Akun`, tombol `Tambah akun`, judul `Akun`; `just verify` hijau |
| Migrasi pada salinan DB | `202601010018_expand_account_kinds.sql` OK, `status` versi terbaru; migrasi live saat backend restart OK |

Screenshot: `docs/screenshots/accounts-desktop.png`,
`docs/screenshots/user-menu.png`,
`docs/screenshots/sidebar-collapsed.png`,
`docs/screenshots/accounts-empty.png`,
`docs/screenshots/accounts-add-type.png`,
`docs/screenshots/accounts-add-form.png`.


## P13 — tambah inline, target di panel, auto-assign, edit register double-click (2026-12-21)

### Selesai

- `BudgetView`: tombol `Tambah kelompok` membuka input inline di header
  (`Nama kelompok baru`, Enter/Simpan atau Esc/Batal); `+` pada baris kelompok
  menyisipkan baris input inline (`Nama pos baru`) tepat di bawah kelompok dan
  fokus otomatis ke input. Modal tambah kelompok/pos dihapus. Kelompok kosong
  tetap tampil di filter `Semua` agar bisa langsung diisi pos.
- `CategoryPanel`: form Atur target pindah dari modal ke panel kanan (desktop)
  dan slideover (mobile), dengan field berbeda per jadwal seperti video:
  tab `UTabs` empat pilihan (mingguan, bulanan, tahunan, khusus; `by_date`
  lama tidak tampil); mingguan pilih hari Senin–Minggu via `USelect`, bulanan
  pilih hari terakhir/tanggal 1–31 via `USelect`, tahunan pilih tanggal via
  `UInputDate`, khusus pilih tanggal `UInputDate` + `USwitch` Ulangi +
  `UInputNumber` interval bulan; perilaku memakai `USelect`. Menu baris `Atur
  target` memilih pos lalu langsung membuka form.
- Backend/API: `MonthTarget` menyertakan `due_day`, `due_month`, `due_date`,
  `repeat_months`, `start_month`, `end_month` di `month.go`, `dto.go`,
  `api/openapi.yaml`, kontrak zod, dan tipe mobile. `useTargetMutation` mengirim
  semua field itu dan meng-invalidasi seluruh query `["budget", budgetId]`.
  Target mingguan menghitung jumlah hari tertentu dalam bulan bila `due_day`
  1–7.
- Tombol `Alokasikan` menjadi dropdown Auto-Assign: `Isi yang kurang`, `Sama
  seperti bulan lalu`, `Seperti pengeluaran bulan lalu`, `Rata-rata
  dialokasikan`, `Rata-rata terpakai` (3 bulan sebelumnya), `Nolkan sisa`, dan
  `Nolkan alokasi`. Modal batch alokasi dihapus; opsi riwayat membaca bulan
  sebelumnya lewat `fetchMonthView`, opsi reset memakai endpoint bulk yang sama.
- `TransactionsView`: sel tanggal, penerima, pos, rekening, catatan, nominal,
  uang keluar, dan uang masuk memakai `InlineTextCell`/`InlineSelectCell` dengan
  **double-click** (keyboard Enter tetap membuka). Sel kosong (penerima/pos)
  tetap bisa diklik; `Enter`/blur/select menutup dan menyimpan, `Esc` batal.
  Uang keluar/masuk mengisi nominal dengan tanda sesuai kolom; split dan
  transfer tetap read-only inline. Penerima bisa dipilih dari daftar atau
  diketik nama baru (opsi `Tambah "..."`/Enter membuat penerima lalu langsung
  memakainya di transaksi).
- Scroll halaman diperbaiki: `AppLayout` memakai slot `#header` dan `#body`
  `UDashboardPanel`; header halaman (anggaran/transaksi/rekening/impor) pindah
  ke slot `#toolbar`, sehingga header + sidebar tetap diam dan hanya area konten
  yang di-scroll (body `overflow-y-auto`, bukan slot default).
- Padding luar dihapus agar konten full-bleed seperti register YNAB: slot
  `#body` `UDashboardPanel` memakai `p-0 sm:p-0` (mengalahkan default `sm:p-6`
  yang sebelumnya diam-diam menyisakan 24px kiri/kanan), pembungkus halaman
  Budget/Transactions/Accounts/Import/ImportDetail/Settings hanya `py-2` tanpa
  `px-*`, dan sel/panel tetap nyaman: sel tabel `px-2 py-1.5`, panel detail
  `p-3`, header halaman `px-3 py-2 sm:px-4`.
- Bukti Playwright 1440×900: `tableLeft 216 = sidebarRight 216` dan
  `panelRight 1440` di anggaran; transaksi `wrapper 216..1440`; body utama tetap
  satu-satunya area scroll (`overflow-y-auto`).
- Ruang napas ditambahkan di luar tepi konten: header halaman `px-4 py-3
  sm:px-5` (sebelumnya `px-3 py-2 sm:px-4`), toolbar filter transaksi `px-4
  py-3`, panel kanan `p-4` + header/footer `px-4 py-3` + baris `py-2.5`,
  sidebar `gap-5 py-3` dan akun `px-2.5 py-2`, kartu mobile `px-3 py-3`; tabel
  tetap full-bleed (`tableLeft 216 = sidebarRight 216`, `wrapperRight 1440`).
  Mobile 390×844: `scrollWidth 390` tidak melebar; screenshot budget-desktop,
  budget-target, transactions-desktop, budget-mobile diperbarui.
- Tidak ada `UCard` di dalam `UCard`; kartu-dalam-kartu visual dihapus: section
  target di `CategoryPanel` kini `USeparator` + section polos, dan `UEmpty` di
  dalam `UCard` (`CategoryPanel`, `AccountsView`, `MembersSection`) memakai
  `variant="naked"`. Sumber komponen Nuxt UI dicatat di `docs/UI.md` termasuk
  `https://ui.nuxt.com/llms.txt`.
- Web mobile memakai bottom navigation tetap lima tab (`Anggaran`, `Transaksi`,
  `Rekening`, `Impor`, `Pengaturan`) di `AppLayout`: ikon + label, state aktif
  `aria-current="page"`, safe-area bawah, konten `#body` diberi
  `pb-20 lg:pb-0`. Sidebar gelap dan hamburger tidak tampil di bawah `lg`;
  topbar mobile menampilkan merek anggaran + tombol cari, termasuk di
  Pengaturan (UDashboardNavbar desktop `hidden lg:flex`).
- Semua `UTable` di bawah `lg` diganti list kartu dengan komponen baru
  `SwipeRow` (aksi kiri/kanan 112px, `touch-pan-y`, drag mouse/pointer, klik
  setelah geser diredam, aksi menutup baris): `BudgetView` (kanan `Detail`, kiri
  `Sembunyikan`/`Tampilkan`), `TransactionsView` (kanan `Cocok`/`Batalkan`,
  kiri `Hapus`, tap kartu membuka modal ubah), `ImportView` (`Buka`/`Hapus`),
  `ImportDetailView` (`Setujui`/`Lewati`), serta pengaturan
  (`CategoriesSection`, `TargetsSection`, `DevicesSection`,
  `AttachmentsSection`, `BackupSection`, `ActivitySection`). Tabel desktop
  tetap `hidden lg:block`; tidak ada tabel terlihat di mobile.

### Bukti

| Skenario Playwright | Hasil |
| --- | --- |
| Tambah kelompok `Tes Inline 2` via input inline Enter | kelompok muncul, input tertutup; hapus via popover klik kanan |
| Tambah pos `Pos Inline` via `+` kelompok | baris input inline fokus, Enter membuat pos, lalu dihapus via popover |
| Dropdown `Alokasikan` | 7 opsi auto-assign terlihat |
| Edit target `Dana darurat` di panel, pilih `Tanggal 19`, simpan | form tertutup, DB `due_day=19`; dikembalikan ke tanpa tanggal dan DB `due_day` NULL |
| Klik sekali sel catatan transaksi | tidak masuk mode edit |
| Double-click catatan `Kopi` → `Kopi tes` → Enter | label sel berubah, hapus/restore ke `Kopi` |
| Double-click uang keluar `Rp110.000` → `111000` | label berubah `Rp111.000`, dikembalikan |
| Double-click pos `Hiburan` → pilih `Makan di luar` | tersimpan, lalu dikembalikan ke `Hiburan` |
| Double-click penerima → ketik `Warung Tes Inline` → Enter | penerima baru dibuat dan transaksi memakai `Warung Tes Inline`; lalu dikembalikan ke `Kopi Kenangan` dan data tes dihapus |
| Form target per tab | 4 tab tampil; field berubah: mingguan `Setiap hari`, bulanan `Tanggal jatuh tempo`, tahunan `UInputDate`, khusus `Jatuh tempo` + `Ulangi` + input interval |
| Simpan target mingguan Kamis | DB `cadence=weekly due_day=4` |
| Simpan target tahunan 19/12/2026 | DB `cadence=yearly due_month=12 due_date=2026-12-19` |
| Simpan target khusus 19/12/2026 + Ulangi 3 bulan | DB `cadence=custom due_date=2026-12-19 repeat_months=3 start_month=2026-12 end_month=NULL` |
| Kembalikan target ke bulanan | DB `cadence=monthly due_day=NULL due_month=NULL due_date=NULL repeat_months=NULL start_month=NULL end_month=NULL` |
| Bottom nav mobile 390×844 | 5 item tampil di `y=787..844`, klik tiap tab mengubah route + `aria-current`, `scrollWidth 390`; konten `padding-bottom 80px` |
| Tabel mobile → list | `/transactions` tidak punya `<table>` terlihat; audit `/settings/{categories,targets,activity,devices,attachments,backup}` + `/import`: `visibleTables 0`, `bottomNav true`, tanpa overflow |
| Swipe list transaksi | tarik kiri membuka `Hapus` (`translateX(-112px)`); tarik kanan membuka `Batalkan` (`translateX(112px)`); klik kartu `Kopi Kenangan` membuka modal `Ubah transaksi` |
| Swipe list anggaran | tarik kiri `Listrik` → `Sembunyikan` menyembunyikan (badge `Tersembunyi`), lalu `Tampilkan` mengembalikan; DB `is_hidden=false` |
| Swipe list pengaturan | `CategoriesSection` mobile menampilkan list kelompok/pos; `Ubah`/`Hapus` tersedia lewat geser; topbar mobile merek + cari tanpa hamburger |
| Console | 0 errors |

Screenshot: `docs/screenshots/budget-inline-add.png`,
`docs/screenshots/budget-target.png`,
`docs/screenshots/budget-target-weekly.png`,
`docs/screenshots/budget-target-yearly.png`,
`docs/screenshots/budget-target-custom.png`,
`docs/screenshots/budget-assign-menu.png`,
`docs/screenshots/transactions-inline.png`,
`docs/screenshots/transactions-payee-new.png`,
`docs/screenshots/budget-mobile.png`,
`docs/screenshots/budget-mobile-swipe.png`,
`docs/screenshots/transactions-mobile.png`,
`docs/screenshots/transactions-mobile-swipe.png`,
`docs/screenshots/settings-mobile.png`.

## P12 — edit transaksi inline di sel register (2026-12-21)

### Selesai

- Komponen `InlineTextCell` dan `InlineSelectCell` dipakai di register
  transaksi: tanggal (input date), penerima/pos/rekening (select search),
  catatan, dan uang keluar/masuk/nominal (input desimal; tanda uang mengikuti
  posisi keluar/masuk).
- `Enter`/blur menyimpan perubahan, `Esc` membatalkan, nilai tidak berubah
  tidak mengirim PATCH. Sel split (pos/nominal) dan transfer
  (penerima/pos/rekening) read-only inline; tetap bisa lewat `Ubah lengkap`
  (modal).
- Perubahan tanggal ke bulan lain meng-invalidasi bulan lama dan bulan baru.

### Bukti

| Skenario Playwright | Hasil |
| --- | --- |
| Ubah catatan baris pertama via sel, Enter | PATCH tersimpan, label sel berubah, lalu dikembalikan ke nilai semula |
| Klik sel tanggal | `input[type=date]` muncul; Esc menutup tanpa perubahan |
| Klik sel penerima | listbox `USelectMenu` terbuka; Esc menutup tanpa perubahan |
| Console | 0 errors, 0 warnings |

Screenshot: `docs/screenshots/transactions-inline.png`.

## P11 — context menu anggaran & transaksi (2026-12-21)

### Selesai

- Video tutorial diperiksa ulang (diunduh via `pipe-viewer` ke `artifacts/`
  yang gitignored): pada menit 12:57 coach klik kanan grup "Bills" lalu muncul
  popover inline berisi input nama + `Hide`, `Delete`, `Cancel`, `OK`.
- `BudgetView`: klik kanan baris kelompok/pos membuka popover edit di posisi
  pointer (input nama, `Sembunyikan`/`Tampilkan`, `Hapus`, `Batal`, `Simpan`);
  tombol `Tambah kelompok` di header; tombol `+` di baris kelompok untuk tambah
  pos; menu `⋯` kini juga tersedia untuk kelompok dan memuat tambah/ubah/
  sembunyikan/urutkan/hapus; baris tersembunyi redup + badge `Tersembunyi`;
  modal tambah kelompok/pos baru.
- `TransactionsView`: klik kanan baris membuka `UContextMenu` (`Ubah`,
  `Duplikat`, `Tandai cocok/belum cocok`, `Hapus`).
- Backend/API: `MonthGroup` menyertakan `is_hidden` (`month.go`, `dto.go`,
  `api/openapi.yaml`, kontrak zod); mutasi kelompok/pos meng-invalidasi cache
  bulan aktif sehingga perubahan langsung terlihat tanpa reload.
- Screenshot: `docs/screenshots/budget-desktop.png` diperbarui,
  `docs/screenshots/budget-context.png` baru.

### Bukti

| Perintah / skenario | Hasil |
| --- | --- |
| `just verify` | exit 0 |
| Playwright klik kanan pos `Listrik` | popover muncul dengan input `Listrik` + tombol `Sembunyikan/Hapus/Batal/Simpan`; 0 error console |
| Playwright `Sembunyikan` pos | baris redup + badge `Tersembunyi`; `Tampilkan` mengembalikan |
| Playwright klik kanan grup `Rumah` | input bernilai `Rumah`; hide/unhide grup berhasil |
| Playwright `Tambah kelompok` | modal tambah kelompok terbuka; batal menutup |
| Playwright klik kanan baris transaksi | menu `Ubah/Duplikat/Tandai belum cocok/Hapus` muncul |

## P10 — UI/UX register anggaran (2026-12-21)

### Selesai

- Shell `AppLayout`: sidebar navy, header anggaran + nama
  anggaran, navigasi Anggaran/Transaksi/Impor, daftar rekening on-budget dengan
  total saldo dan pill merah untuk saldo negatif, klik rekening membuka
  register `/transactions?account=<id>`, footer pengguna + ikon pengaturan.
  Navbar disembunyikan di desktop untuk halaman yang sudah punya header sendiri
  dan diganti bar mobile (toggle sidebar + cari).
- `BudgetView`: header bulan + kartu RTA hijau/merah + tombol Alokasikan +
  tab filter; tabel register dengan baris kelompok berlatar tipis, petunjuk
  target di bawah nama pos, progress `UProgress`, sel Dialokasikan inline,
  `AvailablePill` semantik (hijau/kuning/merah, teks biasa untuk tanpa target),
  baris terpilih terhighlight; kartu mobile per kelompok.
- `CategoryPanel` baru: pill Sisa, status "Lewat/Kurang", rincian bulan
  lalu/dialokasikan (inline edit)/terpakai, kartu Target dengan progress,
  aksi pindah/lewati/atur target, transaksi terakhir.
- `TransactionsView` jadi register: header rekening + saldo, kolom Uang
  keluar/Uang masuk terpisah (mobile: Nominal), kolom Catatan, ikon status
  cocok/belum/kunci yang bisa diklik untuk toggle status, filter tersinkron ke
  query `?account=`.
- `AccountsView` dan `ImportView` memakai header halaman baru + daftar/tabel
  yang selaras; `ImportView` tombol unggah di header.
- Token visual di `resources/css/global.css` (sidebar, pill, RTA, baris
  terpilih); i18n label baru (`nav.accountsSection`, `budget.targetLine`,
  `transaction.outflowColumn`/`inflowColumn`/`memoColumn`, dll) dan label target
  yang lebih mudah dipahami ("Jadwal", "Saat ganti bulan").
- Screenshot diperbarui/ditambah: `docs/screenshots/budget-desktop.png`,
  `budget-mobile.png`, `budget-target.png`, `transactions-desktop.png`,
  `settings-perangkat.png`.

### Bukti

| Perintah | Hasil |
| --- | --- |
| `just check-ui` | `ui markup matches docs/UI.md` |
| `just type-check` | exit 0 |
| `just verify` | exit 0 (frontend, Go, hygiene, desktop-check, mobile-check) |
| Playwright 1440×900 | Anggaran: sidebar + header RTA + tabel + panel pos (target Dana darurat: kuning, progress, "Kurang Rp250.000"); Transaksi: register dengan kolom Uang keluar/masuk |
| Playwright 390×844 | Anggaran: kartu per kelompok + pill Sisa; Transaksi: kolom Tanggal/Penerima/Nominal terbaca tanpa scroll horizontal |

Belum disentuh: aplikasi Expo Android masih memakai layout lama (pass terpisah).

## P7 — desktop Tauri 2 (shell tipis SPA yang sama, selesai)

### Selesai

- `desktop/src-tauri`: bin `bajet-desktop`, identifier `id.prodak.bajet`,
  `frontendDist: ../../public`, `devUrl: http://localhost:5173`,
  `withGlobalTauri`, target Linux `appimage` + `deb`, kategori `Finance`.
  Plugin: single-instance, deep-link, dialog, opener, updater (opsional saat
  build). Tidak ada SQLite, parser PDF, atau logika uang di Rust.
- Command: `bajet_auth_store/load/clear` (keyring service `id.prodak.bajet`,
  akun `session` + `server`, fallback berkas `0600`, balikan
  `backend: keychain|file`), `bajet_pick_pdf` (filter PDF, batas 16 MB, kode
  `file_too_large`), `bajet_open_external`, `bajet_version`,
  `bajet_check_update`, `bajet_take_pair_link`. Semua error `{code,message}`.
- Deep link `bajet://pair?server=...&code=......` dipancarkan sebagai event
  `bajet://pair`; URL yang datang sebelum webview siap disimpan di state dan
  diambil PairView. Instance kedua meneruskan argv ke instance pertama.
- SPA: `lib/platform.ts` (deteksi Tauri, adapter `invoke` aman di browser,
  token, PDF, event), satu provider auth di `lib/http.ts` (web cookie + CSRF,
  desktop bearer tanpa CSRF + base URL dari keychain), `createWebHashHistory`
  hanya di desktop, rute `/pair` (UCard/UForm/UFormField/UInput/UButton/UAlert/
  UStepper, auto-submit bila `code` ada, pesan 401/410/429), Import memakai
  `bajet_pick_pdf` di desktop dan `<input>` web tetap, kartu “Aplikasi desktop”
  di Preferensi (versi, backend, server, Putuskan).
- Server: middleware CORS untuk tiga origin shell saja, tanpa credentials;
  cookie + CSRF web tidak berubah. Ini bug nyata yang ditemukan P7, bukan
  perubahan kontrak `/api/v1` (OpenAPI tidak berubah).
- Gate: `desktop-deps`, `desktop-dev`, `desktop-build`, `desktop-check`
  (`cargo fmt --check`, `clippy -D warnings`, `cargo test`); `desktop-check`
  masuk `verify` dan mencetak `cargo tidak ada, dilewati` lalu exit 0 di mesin
  tanpa Rust.
- Dokumen: `docs/DESKTOP.md` (build tiga OS, signing/updater, keychain per OS,
  batasan WebView/deep link/CORS), README bagian Desktop, catatan
  `deploy/compose.yml` bahwa desktop hanya butuh server + kode pairing.

### Perbaikan saat review (main agent)

- `/pair` menandai kolom “Alamat server” merah (`aria-invalid="true"`,
  `ring-error`) sejak halaman dibuka karena `UFormField :error=""` dianggap
  sebagai error oleh Nuxt UI 4. Diperbaiki dengan `:error="serverError ||
  undefined"` (idem kolom kode); `input[inputmode=url].aria-invalid` kini
  `"false"` sebelum submit dan tetap `"true"` setelah submit dengan alamat
  tidak valid. Screenshot: `artifacts/ui/p7-pair-web-fixed.png`.

### Bukti

| Perintah | Hasil |
| --- | --- |
| `just desktop-check` | `cargo fmt --check` bersih, clippy `-D warnings` bersih, 11 test Rust lulus |
| `just build && just desktop-build` | AppImage 104,87 MiB + deb 6,62 MiB; exit 0 |
| `ls -la .../bundle/{appimage,deb}/` | `Bajet_0.1.0_amd64.AppImage`, `Bajet_0.1.0_amd64.deb` |
| `bajet-desktop` di Xorg :0 | jendela “Bajet” menampilkan `/pair`, lalu `/budget/2026-12` setelah deep link |
| pairing nyata | `POST /device-pairings` → kode 307221 → deep link → token 47 byte di keyring; `GET /budgets` bearer 200 |
| web tidak rusak | `GET /budgets` dengan cookie sesi 200; preflight `tauri://localhost` 204 dengan ACAO |
| browser `/pair` | hanya 404 `favicon.ico`; submit tanpa Tauri menampilkan “Hubungkan perangkat hanya bisa dari aplikasi desktop.”, bukan error invoke |
| `just verify` | exit 0 (frontend, Go, hygiene, desktop-check) |
| verifikasi ulang | bundle di-build ulang dari `public/` terbaru; pairing kode 106092 → keychain, deep link langsung ke `/budget/2026-12`; tanpa DBus kode 720420 → `session.json` mode 600 (dir 700); bearer `GET /budgets` 200 dan cookie 200 |

The desktop layout lives in `desktop/README.md`; build detail in
`docs/DESKTOP.md`.

Screenshot: `artifacts/ui/p7-pair-desktop.png`, `p7-pair-mobile.png`,
`p7-settings-desktop.png`, `p7-settings-mobile.png`,
`p7-desktop-after-pair.png` (anggaran setelah pairing), `p7-pair-web-1280.png`
dan `p7-pair-web-390.png` (browser tanpa Tauri).

Deviation: CORS shell desktop.
Reason: WebView memuat SPA dari `tauri://localhost`; request bearer ke server
adalah cross-origin, dan tanpa CORS WebKit memblokir seluruh `/api/v1`.
Exit: hapus middleware bila shell kelak memakai origin yang sama dengan server.

## P9 — mobile Expo (Android rilis, iOS ditahan)

### Selesai

- `mobile/`: Expo SDK 58.1.3, React Native 0.88.2, React 19.3.0, expo-router
  58.1.0, TanStack Query 5.108.7, expo-secure-store, expo-document-picker,
  expo-device, expo-file-system, expo-build-properties. Satu paket kode untuk
  Android/iOS; iOS belum dibangun karena tooling/akun Apple.
- Rute: `/pair`, `/(tabs)/budget`, `/(tabs)/transactions`,
  `/transaction/new`, `/(tabs)/import`, `/import/[id]`, `/(tabs)/settings`.
  Budget: bulan sebelumnya/berikutnya, RTA, Dialokasikan/Terpakai, grup dan pos
  dengan Sisa berwarna di kanan, rincian `Dialokasikan · Terpakai` di bawah nama,
  total Sisa per grup, alokasi lewat modal, pindah dana lewat `⋯`.
  Transaksi: 50 per halaman, filter bulan + pencarian server `q`, FAB, form
  rekening/tanggal/penerima/pos/nominal/catatan; split/transfer diarahkan ke web.
  Impor: PDF maks 16 MB, pilih rekening + kata sandi, status, polling 2 detik
  hanya saat `parsing` dan app aktif; review per baris dengan satu tombol toggle
  (`Terima`/`Lewati`) + `Pos`, terima semua, lewati duplikat, simpan, ulang bila
  gagal. Baris impor `committed` read-only dan header menampilkan ringkasan
  `Diterima X · Dilewati Y · Duplikat Z`.
- Auth: pairing kode enam digit → token + user + budget + scopes + `device`;
  token dan alamat server di `expo-secure-store`, tanpa fallback AsyncStorage.
  Bearer di setiap request. `401` menghapus sesi, `403 insufficient_scope` dan
  `429` punya pesan Indonesia. Alamat server divalidasi sebagai origin http(s).
- Uang: string-only di API/state; `formatMoney` menghasilkan `Rp1.043.912`,
  parser input Indonesia, tombol cepat memakai `BigInt`; test memindai
  `money.ts` agar tidak ada `Number()`, `parseFloat()`, `parseInt()`.
- Query: `staleTime` 30 detik, retry 1 untuk GET, 0 untuk mutasi,
  `RefreshControl` di setiap daftar.
- `just mobile-deps`, `mobile-check`, `mobile-build`, `mobile-apk`.
  `mobile-check` masuk `verify`; tanpa bun/node_modules mencetak alasan dan
  exit 0. Release memakai debug keystore bila env signing kosong;
  `BAJET_KEYSTORE_PATH` + `BAJET_KEYSTORE_PASSWORD` (alias/password kunci
  opsional) memakai `mobile/scripts/apply-signing.mjs`.
- Bug nyata server: `ClaimResponse` kini memuat `device` (public id) agar mobile
  bisa mencabut tokennya sendiri; `DELETE /api/v1/devices/:id` menerima bearer
  perangkat sendiri, sedangkan GET perangkat/audit/pairing tetap sesi web.
  OpenAPI dan contract test diperbarui.
- Bug nyata mobile (ditemukan saat verifikasi ulang): `expo-document-picker`
  menyalin PDF ke direktori cache, yang bisa di-purge Android sebelum tombol
  unggah ditekan (`FileSystemFile.bytes` → `ENOENT`). `stageUpload()` menyalin
  ke `Paths.document/imports` saat dipilih, `discardStaged()` menghapusnya
  setelah unggah atau saat modal ditutup. Nominal panjang di ringkasan budget
  dan header review impor memakai `numberOfLines` + `adjustsFontSizeToFit`.

### Perbaikan keterbacaan (review screenshot)

| Cacat | Sebelum | Sesudah | Bukti |
| --- | --- | --- | --- |
| A — baris pos | `Rp2.500.000 · Rp0` abu tanpa label, angka tebal tanpa label, legenda `Dialokasikan · Terpakai` tidak sejajar | `Sewa` kiri + `Sisa Rp2.500.000` tebal hijau kanan; baris kedua `Dialokasikan Rp2.500.000 · Terpakai Rp0` (Terpakai merah hanya bila negatif, `-Rp83.500`); header grup `RUMAH` menampilkan total Sisa `Rp3.340.000`; legenda dihapus | `artifacts/ui/p9-budget.png`, `p9-budget-360.png` |
| A — angka | tidak ada tabular-nums pada nominal rincian | `Money` menerima `signed` (hijau/merah/abu) dan `isZeroWire`; rincian `Dialokasikan · Terpakai` memakai `fontVariant: ['tabular-nums']`, tetap `formatMoney` dari string wire | `mobile/src/ui/lists.tsx`, `mobile/src/lib/money.ts`, `mobile/app/(tabs)/budget.tsx` |
| B — impor committed | tombol `Terima`/`Lewati`/`Pos` tetap dirender meski `committed`, bank `bjb` huruf kecil, label `Saldo` | baris read-only tanpa tombol aksi; header `BJB` uppercase, rekening `BCA` di baris kedua, `Saldo akhir`, chip `Selesai`, ringkasan `Diterima 84 · Dilewati 0 · Duplikat 0` | `artifacts/ui/p9-import-committed.png` + dump `uiautomator` |
| B — impor needs_review | tiga tombol kecil berdesakan, `Terima`/`Lewati` bisa keduanya disabled | satu tombol toggle `Terima` (pending/skipped) atau `Lewati` (accepted) + `Pos`, keduanya `minHeight: 44`, `flex: 1` | `artifacts/ui/p9-import-review.png` |

Bukti teks `adb shell uiautomator dump` untuk import `committed`
`u1mf9ytgh3mllpaltpaj6t9i`: node teks memuat `BJB`, `BCA`, `Selesai`,
`Diterima 84 · Dilewati 0 · Duplikat 0`, `Saldo akhir`; tidak ada node
`Terima`, `Lewati`, atau `Pos`.

### Bukti

| Perintah | Hasil |
| --- | --- |
| `just mobile-check` | `tsc --noEmit` bersih; 4 suite, 25 test lulus |
| `just verify` | exit 0 (frontend, Go race, hygiene, desktop-check, mobile-check) |
| build APK | `JAVA_HOME=/tmp/jdk21 just mobile-build` → `BUILD SUCCESSFUL in 8m 16s`; `app-release.apk` 93.800.180 byte, signed Android Debug |
| pasang APK | `adb install -r` sukses di emulator Pixel 7 API 33 (Android 13), sesi pairing lama tetap; `adb reverse tcp:8080 tcp:8080` |
| pairing | kode `850536` dari `POST /api/v1/device-pairings` (platform `mobile`) → layar Anggaran tanpa restart |
| transaksi mobile | layar `/transaction/new` membuat “TokoP9”, Makan di luar, 2026-12-13, `-38500.00`, id `2a77sbsonit9j4rwizqge7pj`; `GET .../transactions?month=2026-12` `total` 2 → 3 (JSON di `docs/MOBILE.md`) |
| impor mobile | `BJB Agustus 26.pdf` diunggah dari Downloads setelah menunggu 45 detik di modal (uji perbaikan cache); 84 baris `needs_review`; “Terima semua” + “Simpan” → `84 transaksi dibuat, 0 dilewati`; import `u1mf9ytgh3mllpaltpaj6t9i` `committed`; Agustus 2026 0 → 80 transaksi, Juli 31 → 4 |
| putuskan perangkat | tombol Putuskan perangkat → `GET /api/v1/devices` menunjukkan `revoked_at` terisi untuk device `2zh6ps4vr902iiz6kfasjwc4`, aplikasi kembali ke `/pair` |
| screenshot | `artifacts/ui/p9-pairing.png`, `p9-budget.png`, `p9-budget-360.png` (360 dp), `p9-transactions.png`, `p9-transaction-new.png`, `p9-import.png`, `p9-import-review.png`, `p9-import-committed.png`, `p9-settings.png` |

Deviation: `chassis/justfile` mendapat empat recipe mobile dan `mobile-check`
di akhir `verify`.
Reason: aplikasi mobile adalah tambahan application-specific pada salinan
chassis ini; tanpa bun/node_modules recipe harus tetap hijau.
Exit: pindahkan recipe ke justfile aplikasi bila chassis tidak lagi dipakai
bersama, atau hapus bila mobile dihentikan.

## Aturan migrasi

Selama rilis pertama belum ada (belum pernah di-deploy ke mesin siapa pun),
migrasi boleh ditulis ulang seluruhnya dan `checksums.tsv` boleh disegel ulang.
Setelah rilis pertama, aturan berubah menjadi **append-only**: migrasi yang sudah
tersegel tidak diedit, koreksi selalu migrasi baru. `db/migrations/validate.go`
menegakkan ini; `just migrations-seal` hanya menambah baris baru.

P1 memakai jendela itu: `202601010004_create_budget_assignments.sql` (tabel probe
sqlc) dihapus dan diganti `202601010004_create_budgets.sql` +
`202601010005_create_auth_passkeys.sql`, lalu `checksums.tsv` disegel ulang.

## P1 — identitas, otorisasi budget, setup

### Selesai

- Skema: `users` (lengkap dengan `locale`, `is_admin`, `is_active`, `deleted_at`),
  `budgets`, `budget_members(budget_id,user_id,role CHECK('owner','member'))`,
  `auth_passkeys(credential_id BLOB UNIQUE, credential_json, name, last_used_at)`.
  `device_tokens` dan `sessions` tetap dari P0.
- Probe `internal/platform/sqlcprobe` dan tabel `budget_assignments` dihapus;
  coverage sqlc pindah ke slice nyata (`users`, `auth`, `passkeys`, `budget`,
  `setup`). `check-money` tetap hijau tanpa probe (6 paket sqlc).
- `platform/password`: argon2id (salin kinstack, salt aplikasi), `DummyHash()`
  untuk timing konstan, batas kerja hash, plus kebijakan `MinLength=12` /
  `MaxLength=200` yang dipakai setup, CLI, dan endpoint admin.
- `platform/access`: `Principal` sekarang membawa `BudgetID`, `BudgetPublicID`,
  `BudgetRole`; `InBudget()` fail-closed bila middleware belum mengisi; tambah
  `Require(Authenticated|Admin)`.
- `platform/csrf`: double-submit (`bajet_csrf` cookie + `X-CSRF-Token`), wajib
  untuk non-GET yang membawa cookie, bearer dikecualikan.
- Slice `users`: list/get/create/update profile/set password/aktif-nonaktif,
  semua lewat sqlc; handler HTTP admin-only, `PATCH /me` dan `POST /me/password`
  untuk akun sendiri. Admin terakhir tidak bisa dinonaktifkan.
- Slice `auth`: `LoginFrom(ctx, username, password, client)`, lockout per
  (username, IP), sesi cookie `bajet_session` (httpOnly, SameSite Lax, Secure saat
  `APP_ENV=production`) dengan `Regenerate()` sebelum identitas disimpan, dan
  `POST /auth/logout` menghapus sesi di server (`session.Destroy()`).
  Error: `invalid_credentials` 401, `account_locked` 423, `account_inactive` 403,
  `invalid_input` 400. Login native (`platform != web`) menerbitkan device token.
- Slice `passkeys`: go-webauthn v0.18.2, RP ID + origin dari `APP_BASE_URL`
  (default development `http://localhost:5173`, origin Vite; production diisi
  origin situs), endpoint `register/begin|finish`, `login/begin|finish`,
  `GET|DELETE /me/passkeys`.
  Challenge disimpan di sesi (10 menit, clock diinjeksi); user verification wajib;
  `last_used_at` diisi clock. Test memakai credential fixture JSON plus
  `softwareAuthenticator` (ECDSA P-256, attestation `none`, assertion
  ditandatangani), jadi registrasi + login discoverable diuji end-to-end tanpa
  authenticator fisik.
- Slice `budget`: list/create/get/patch/members add/remove, semua query melewati
  `budget_members`, middleware `budgetScope` mengisi principal; non-member → 404.
  Owner-only untuk patch dan kelola anggota; owner terakhir tidak bisa dihapus.
- Slice `setup`: `GET /api/v1/setup` → `{required}`, `POST /api/v1/setup` membuat
  admin + budget + membership owner dalam satu transaksi (hitungan user dibaca di
  dalam transaksi, jadi dua request balapan tidak bisa dua-duanya sukses),
  `409 already_initialized`, lalu auto-login.
- CLI: `bajet user add --username X --display-name Y [--admin]`,
  `bajet user passwd --username X`, `bajet user list`. Kata sandi hanya dari
  prompt tanpa echo (terminal) atau `--password-stdin`; tidak pernah lewat argumen.
- SPA: `/setup` memakai TanStack Query mutation lalu redirect ke
  `/budget/<bulan berjalan>`; `/login` punya form kata sandi, tombol passkey bila
  `window.PublicKeyCredential` ada, dan error inline di bawah field. Router guard
  memanggil `/api/v1/setup` + `/api/v1/me`; `lib/http.ts` mengirim header CSRF
  dari cookie.
- `api/openapi.yaml` 0.2.0 memuat semua endpoint di atas; contract test
  `internal/platform/httpcontract` memvalidasi setup 201/409, login 401/200,
  `GET /me` 200, dan 404 untuk non-member di seluruh endpoint budget.

### Perintah dan hasil

| Perintah | Hasil |
| --- | --- |
| `just verify` | exit 0 (semua gate, termasuk frontend + race test) |
| `just check-api` | `openapi contract is valid` |
| `just check-money` | `money columns are integer and sqlc keeps money.Amount (6 packages)` |
| `just check-sqlite` | `sqlite DSN keeps WAL + busy_timeout; no time.Now in feature code` |
| `just check-feature-slices` | `feature slice checks passed` |
| `just check-chassis` | `chassis files match scripts/chassis.manifest (17 shared, 3 local)` |
| `go test ./internal/bootstrap/` | 9 test lulus: setup sekali + auto-login, sandi <12 ditolak, login salah 10x → 423, CSRF tanpa header 403 / dengan header 200, bearer tanpa CSRF, logout mematikan sesi server, 2 user berbagi 1 budget, user ketiga 404 di GET/PATCH/POST/DELETE budget, member tidak bisa kelola anggota, admin-only users, passkey butuh sesi |
| `go test ./internal/features/auth/` | 6 test lulus, termasuk lockout 15 menit dengan clock palsu (bukan `time.Sleep`) |
| `go test ./internal/features/passkeys/` | 6 test lulus: simpan/daftar/hapus + `last_used_at`, plus registrasi dan login discoverable end-to-end dengan fixture credential (assertion dari kunci lain ditolak) |
| `go test ./internal/features/budget/` | 4 test lulus: validasi, non-member tidak melihat apa pun, member read-only, owner terakhir |
| `go test ./internal/features/users/` | 4 test lulus: normalisasi + hash, duplikat/pendek, profil + ganti sandi, admin terakhir |
| `go test ./internal/features/setup/` | 2 test lulus: transaksi + 409, validasi input |
| `go test ./cmd/bajet/` | 2 test lulus: `user add` → `user list` → `user passwd` lewat binary hasil `go build`, dan sandi pendek/user tak dikenal ditolak |
| `go test ./internal/platform/httpcontract/` | 5 test lulus terhadap spec |
| `rg -n "sqlcprobe|budget_assignments" --glob '!docs/**'` | tidak ada hasil |
| `bun x vue-tsc --build` / `bun test resources/js` | bersih / 7 test lulus |

### Deviasi

Deviation: §4 Determinism / Reason: lockout login disimpan in-memory
(`sync.Mutex` + `map`, clock diinjeksi) alih-alih tabel `login_attempts`. Setiap
login gagal akan merebut satu-satunya penulis SQLite, dan hitungan yang hilang
saat restart dapat diterima untuk server rumah tangga satu container. / Exit:
pindahkan ke tabel `login_attempts` bila ada lebih dari satu instance atau butuh
audit percobaan login lintas restart.

Deviation: §5 Determinism / Reason: `scripts/check-sqlc.sh` (berkas chassis
bersama) diubah agar hanya memindai direktori `sqlc`, karena probe `sqlcprobe`
dihapus dan pola lamanya menyisakan referensi nama probe di seluruh tree. /
Exit: kembalikan varian `-name sqlc -o -name sqlcprobe` bila probe dipulihkan,
lalu `just chassis-refresh`.

Deviation: §4 Determinism / Reason: migrasi P1 ditulis ulang (berkas 0004 diganti,
0005 ditambah) dan `checksums.tsv` disegel ulang, karena belum ada rilis/deploy.
/ Exit: aturan append-only berlaku sejak rilis pertama; lihat bagian "Aturan
migrasi" di atas.

Deviation: PLAN §5 / Reason: `auth_passkeys.credential_json` disimpan sebagai
`TEXT` berisi JSON, bukan `jsonb` (SQLite tidak punya tipe itu); bentuk JSON-nya
sama dengan yang dipakai go-webauthn. / Exit: tidak perlu; `json_extract` tersedia
bila suatu saat butuh query ke dalam credential.

### Sisa lintas fase

- `internal/features/profile` belum berdiri sendiri; `PATCH /me` masih di slice
  `users`. Pisahkan bila profil tumbuh (avatar, preferensi bulan).
- `internal/features/audit` dan `system` belum ada; belum ada jejak audit untuk
  perubahan anggota/peran.
- Device token: belum ada UI `settings/devices`, pairing lewat browser, scopes per
  endpoint, atau rotasi. `POST /auth/login` sudah menerbitkan token untuk native.
- Passkey: belum ada UI pendaftaran passkey (endpoint siap), belum ada halaman
  `settings/passkeys`, dan belum ada kebijakan "wajib passkey untuk admin".
- Sesi: cookie belum memakai `__Host-` prefix, belum ada daftar sesi aktif
  (`user_sessions`) atau "keluar dari semua perangkat".
- OpenAPI: `securitySchemes` sudah ada, tetapi belum ada generasi klien TS/Rust
  otomatis di gate (`just api-generate`).
- PWA/service worker, i18n `id/en` runtime, Helmet/CSP, backup (`VACUUM INTO`),
  export CSV/JSON belum dikerjakan.

## P2 — buku besar (selesai)

### Selesai

- Migrasi `202601010006`–`013`: `category_groups`, `categories`, `payees`,
  `accounts`, `transactions`, `transaction_splits`, `reconciliations`,
  `schedules`. Uang `*_minor INTEGER`, tanggal `TEXT`, waktu RFC3339 UTC,
  `budget_id` di setiap tabel milik anggaran, semua FK `ON DELETE` eksplisit,
  dan index sesuai PLAN §5 plus index nama unik per anggaran.
- Invarian skema: `amount_minor <> 0`; transfer = dua baris dengan
  `transfer_group_id` sama, akun berbeda, jumlah 0, kategori NULL; split =
  induk (`parent_id NULL`) + anak di `transaction_splits`; anak wajib kategori,
  induk dengan anak tidak punya kategori.
- Slice `accounts`, `categories`, `payees`, `transactions`, `schedules` dengan
  bentuk kanonik (handler/service/repository/sql/mem/dto/errors/queries.sql).
  Semua query lewat sqlc dan semua query tenancy melewati `budget_members`
  (`budgetScope` mengisi principal, non-member 404).
- `accounts`: CRUD, enam jenis rekening, saldo = opening + Σ transaksi induk,
  tutup rekening bersaldo ≠ 0 ditolak 422 `account_has_balance`, hapus dengan
  transaksi ditolak 409 `account_in_use`.
- `categories`: kelompok + pos, urutan, hidden; hapus pos terpakai
  menyembunyikan (`is_deleted=1`) dan menjawab 409 `category_in_use`.
- `payees`: unik per anggaran case-insensitive (`lower(name)`), `last_category_id`
  diperbarui saat transaksi berkategori dibuat/diubah.
- `transactions`: filter `account_id`, `category_id`, `month`, `state`, `q`;
  `page`/`per_page` default 50 maks 200; respons memuat `balance_after` dari
  window function SQLite untuk akun yang difilter. Split membuat/mengganti
  seluruh anak dalam satu transaksi DB; transfer membuat/mengubah/menghapus
  kedua baris sekaligus dan menolak akun yang sama.
- Rekonsiliasi: `POST /accounts/:id/reconciliations` menandai baris tercakup
  `reconciled`, membuat transaksi `source='adjustment'` ke pos sistem
  "Penyesuaian" bila selisih ≠ 0, dan idempoten per (akun, tanggal, saldo).
- `schedules`: CRUD, `GET /schedules/due?until=`, `POST /schedules/:id/post`
  membuat transaksi nyata dan menyimpan `last_posted_on`/`posted_month`;
  posting kedua untuk periode yang sama 409 `already_posted`; tanpa worker.
- `api/openapi.yaml` 0.3.0 memuat seluruh endpoint dan skema P2 dengan nominal
  string; contract test mencakup list berpaginasi, 422 nominal 0, transfer 201
  dua baris, non-member 404, 422 `split_mismatch`, 422 nominal 3 desimal, dan
  409 `category_in_use`. E2E juga memastikan rekonsiliasi menandai baris
  tercakup `reconciled`.
- SPA: delapan komponen `.tsx` dimigrasikan ke `.vue` SFC
  `<script setup lang="ts">`; `@vitejs/plugin-vue-jsx` dihapus dari
  `package.json`, `vite.config.ts`, dan `bun.lock`.

### Perintah dan hasil

| Perintah | Hasil |
| --- | --- |
| `just verify` | exit 0 |
| `go test ./... -count=1` | semua paket lulus |
| `go test ./internal/features/transactions -run TestSimulationLedger -v` | 200 operasi, invariant per langkah; seed `20260801` tercetak dan `ReplayHint` mencetak perintah reproduksi |
| `go test ./internal/features/transactions -run TestProperty -count=1` | properti `balance == opening + Σ amount` dan `Σ anak == induk` lulus `testing/quick` (40 run) |
| `go test ./internal/features/transactions -run TestListTransactionsQueryPlan -v` | `EXPLAIN QUERY PLAN` memakai `transactions_budget_date`/`transactions_account_date` |
| `go test ./internal/bootstrap -run 'TestLedgerEndToEndBalances|TestNonMemberIsInvisible'` | akun → 3 transaksi → split → transfer → rekonsiliasi selisih; checking `590.00`, savings `200.00`; non-member 404 di 11 rute |
| `go test ./internal/platform/httpcontract` | 12 test lulus terhadap spec, termasuk 422 `split_mismatch`, 422 nominal 3 desimal, dan 409 `category_in_use` |
| `just check-money` | `money columns are integer and sqlc keeps money.Amount (11 packages)` |
| `rg -n "float64|float32" internal/features/{accounts,categories,payees,transactions,schedules}` | tidak ada hasil |
| `rg -n "\.tsx" resources/js` | tidak ada hasil (hanya deklarasi) |
| `bun x vue-tsc --build` / `bun test resources/js` | bersih / 7 test lulus |

### Deviasi

Deviation: PLAN §5 / Reason: blok skema PLAN tidak merinci kolom `schedules`,
jadi kolomnya ditetapkan sebagai `name, amount_minor, memo, frequency
('weekly','monthly','yearly'), due_on, is_active, last_posted_on,
posted_month` supaya CRUD, due, dan posting idempoten bisa diuji tanpa tabel
lain. / Exit: jika P5/P9 menambah kebutuhan (mis. akhir bulan, hari gajian),
tambahkan kolom lewat migrasi baru.

Deviation: PLAN §5 / Reason: `transactions.import_row_id` belum punya FK karena
`statement_rows` baru dibuat di P5; kolomnya sudah ada agar commit import nanti
tidak perlu mengubah tabel transaksi. / Exit: tambahkan FK ke `statement_rows`
di migrasi P5.

Deviation: PLAN §5 / Reason: pos penyesuaian rekonsiliasi dibuat otomatis
sebagai kelompok + pos "Penyesuaian" per anggaran; PLAN hanya menyebut "kategori
penyesuaian" tanpa tabel konfigurasi. / Exit: bila UI perlu memilih pos
penyesuaian sendiri, simpan pilihannya di `budgets` dan pakai itu lebih dulu.

### Sisa untuk P3

- Mesin bulan: `budget_assignments`, RTA, target semua cadence, snooze,
  rollover, kartu kredit. Tabel `category_targets`, `target_snoozes`, dan
  `budget_assignments` belum dibuat; semuanya milik P3.
- `transactions.category_id NULL` untuk inflow RTA belum dibedakan dari transfer
  di level query; aturan RTA masuk bersama P3.
- UI P4 belum memakai endpoint P2; slice P2 hanya kontrak HTTP + test.

## P3 — mesin anggaran bulanan (selesai)

### Selesai

- Migrasi `202601010014_create_budget_engine.sql`: `budget_assignments`
  (PK `budget_id, month, category_id`, CHECK `month`), `category_targets`
  (cadence/behavior/due/repeat/start/end, UNIQUE partial satu target aktif per
  pos), `target_snoozes`, index bulan/kategori, dan `accounts.payment_category_id`.
- Satu fungsi murni `budget.Month(MonthInput)` menghitung `assigned`, `activity`,
  `avail`, `carry`, `deficit`, RTA, underfunded target (semua cadence + behavior),
  snooze, dan pos pembayaran kartu. Repository hanya membaca baris mentah;
  handler tidak menghitung.
- Endpoint `/api/v1`: `GET /budgets/:id/months`,
  `GET /budgets/:id/months/:month`, `PUT .../assignments` (idempoten, 0 menghapus),
  `POST .../move`, `GET/PUT/DELETE /budgets/:id/targets...`, `POST/DELETE
  .../months/:month/snooze/:category_id`. Bulan divalidasi `first_month` …
  `first_month+36`; di luar itu 422 `month_out_of_range`.
- Transfer ke akun `credit_card` menerima `category_public_id`; baris keluar
  membawa pos, baris masuk tidak. Transfer ke akun non-kartu dengan pos ditolak
  422 `category_only_for_card_payment`.
- Kartu kredit baru otomatis mendapat kelompok + pos "Pembayaran Kartu" bernama
  sama dengan akun, sehingga `credit_accounts[].payment_category` selalu ada.
- `api/openapi.yaml` 0.4.0 memuat seluruh endpoint dan skema bulan/target;
  contract test menambah 10 kasus (bulan 200, assignment idempoten dua kali,
  assignment 0 menghapus baris, move 422 untuk 0 dan negatif, snooze 204
  idempoten, skenario task, non-member 404, bulan di luar rentang 422, transfer
  kartu berkategori, transfer non-kartu 422).

### Perintah dan hasil

| Perintah | Hasil |
| --- | --- |
| `just verify` | exit 0 |
| `go test ./... -count=1` | `bootstrap`, `budget`, `httpcontract`, dan seluruh paket lulus |
| `go test ./internal/features/budget -run 'TestProperty|TestSimulationMonth|TestGolden|TestCard|TestTarget|TestMonthViewPerformance|TestMonthEndpointPerformance' -count=1 -v` | 9 test lulus; properti `testing/quick` 80 run + RTA tidak diklamp; `dstsim seed: 20261212` dengan invariant setiap operasi; kedua uji performa < 200 ms |
| `go test ./internal/features/budget -run TestMonthViewPerformance -v` | `500 categories x 24 months: 16.34283ms, 500 categories` (< 200 ms) |
| `go test ./internal/features/budget -run TestMonthEndpointPerformance -v` | `GET /months/2027-12: 15.384212ms, 75740 bytes, 500 categories` lewat `fiber.App.Test` (handler + JSON, < 200 ms) |
| `go test ./internal/platform/httpcontract -count=1 -v` | 22 test lulus, termasuk 10 kasus P3; `move` diuji `0.00` dan `-1000.00` (422 `amount_must_be_positive`), bulan `2025-12` dan `2029-02` (422 `month_out_of_range`) |
| `go test ./internal/bootstrap -run 'TestBudgetMonthScenario'` | inflow 1.000.000 → assign 300.000 → belanja 350.000: Agustus RTA `700000.00`, pos `-50000.00`; September RTA `650000.00`, pos `0.00` |
| `rg -n "float64|float32" internal/features/budget internal/features/transactions` | tidak ada hasil |
| `just check-complexity` / `just check-money` / `just check-api` | lulus / `(11 packages)` / spec valid |

### Deviasi

Deviation: PLAN §2 / Reason: identitas `RTA + Σ avail == Σ balance + Σ deficit(m<M)`
menghitung deficit dua kali. Setelah overspending 50.000, bulan berikutnya RTA
sudah −50.000 sedangkan saldo juga −50.000, sehingga rumus itu menghasilkan
−50.000 == 0. Identitas yang diturunkan ulang dan diuji adalah
`RTA + Σ avail == Σ balance − Σ pembayaran kartu kumulatif`; untuk kas murni
tanpa kartu menjadi `RTA + Σ avail == Σ balance`. / Exit: PLAN §2 sudah memakai
identitas turunan ini; revisi berikutnya tidak perlu rumus `+ deficit`.

Deviation: §6 Verification / Reason: uji performa memakai build tag `!race`.
Deteksi race membuat pengambilan 12.000 baris assignment menjadi ~330 ms
(modernc SQLite + detector), sedangkan pengukuran normal 13 ms; angka 200 ms
adalah batas produk, bukan batas mode instrumentasi. `just verify` (race) tetap
menjalankan seluruh test lain; `go test ./... -count=1` menjalankan uji performa.
/ Exit: hapus tag setelah query assignment dipindahkan ke agregasi SQL atau
benchmark dijalankan di job non-race tersendiri.

Deviation: PLAN §5 / Reason: `activity` juga menghitung anak `transaction_splits`
saat induk punya split, karena induk split menyimpan `category_id NULL`. Tanpa
ini uang split menghilang dari kolom pos dan identitas saldo gagal. / Exit:
tidak perlu; bentuk ini konsisten dengan model split P2.

Deviation: PLAN §5 / Reason: `accounts.payment_category_id` ditambahkan lewat
migrasi 0014 dan pos pembayaran dibuat otomatis (kelompok "Pembayaran Kartu")
saat akun kartu dibuat; blok skema PLAN sudah diperbarui. / Exit: bila UI P4
ingin memilih pos pembayaran sendiri, tambahkan field di endpoint akun dan
pertahankan auto-create sebagai default.

## P4 — UI Nuxt UI, i18n, gate `check-ui`, demo (selesai)

### Selesai

- Mesin: `creditAccountsFor` menjumlahkan kartu hanya sampai akhir bulan
  terpilih (`occurred_on <= <month>-<lastDay>`); `groupsFor` mengurutkan
  kategori dengan `SortOrder` lalu `Name`.
- Gate baru `just check-ui` (`scripts/check-ui.sh`, allowlist
  `scripts/ui-allowlist.txt`), masuk `verify-frontend`; recipe ditambahkan di
  `chassis/justfile` dan `scripts/chassis.manifest` disegel ulang.
- Seluruh layar memakai Nuxt UI: `AppLayout` (`UDashboardGroup` +
  `UDashboardSidebar` + `UNavigationMenu` + `UDashboardPanel` +
  `UDashboardNavbar` + `UDashboardToolbar` + `UDropdownMenu`/`UUser` +
  `UCommandPalette`), `AuthLayout`/`LoginView`/`SetupView` (`UContainer` +
  `UCard` + `UForm`/`UFormField` + zod + `UAlert`), `BudgetView` (`UTable` dengan
  baris grup lewat `expanded` + `getSubRows`, `UTabs` filter, `UButtonGroup`
  navigator bulan, `InlineAmount` di sel, `USlideover` mobile / `UCard` desktop,
  `UModal` + `UForm` untuk Alokasikan/Pindah dana/Rencana), `CategoryPanel`
  (`UCard` + `UProgress`), `TransactionModal`/`TransferModal` (`UModal` + `UForm` +
  `UInput` nominal string + `USelectMenu` searchable + `USwitch` + split baris
  `UButton` + `UAlert` selisih), `TransactionsView` (`UTable` + `UPagination` +
  toolbar filter + `UDropdownMenu` aksi baris), `AccountsView` (`UCard` per
  kelompok + `UModal` rekonsiliasi menampilkan selisih + `UModal` tutup rekening),
  `SettingsView` (`UNavigationMenu orientation="vertical"`; kategori/pos
  `UTable` + `UModal` CRUD + tombol urutan; target `UTable` + `UModal`; anggota
  `UUser` + `USelectMenu`; perangkat `UTable` + `UModal` token sekali; cadangan;
  preferensi `USwitch`/`USelectMenu`/`UKbd`), `ImportView` (`UEmpty` + tombol
  nonaktif), `NotFoundView` (`UError`).
- `lib/money.ts` (formatter `Rp1.043.912`/`Rp1.043.912,50`, negatif
  `-Rp50.000`), `lib/dates.ts`, `lib/icons.ts` (kunci semantik), `lib/shortcuts.ts`
  (tabel shortcut + toggle Preferensi), `i18n/id.ts` (semua teks, istilah §13).
- Mutasi optimistis `queries/budget.ts` (`onMutate` + rollback `onError` + toast)
  dan invalidasi kunci di `queries/keys.ts`.
- `just demo-seed` → `scripts/demo-seed.sh` → `bajet demo seed|reset`: 1 user,
  1 anggaran, 5 grup/14 pos, 2 rekening + 1 kartu, 24 transaksi dua bulan,
  3 target; `seed` idempoten, `reset` idempoten.

### Perintah dan hasil

| Perintah | Hasil |
| --- | --- |
| `just verify` | exit 0 (termasuk `check-ui`, `type-check`, `test-frontend`, `lint-check`, `format-check`, `check-icons`, `check-chassis`, `check-complexity`) |
| `bun run test` | 19 test lulus (money 5, dates 4, query keys 3, contracts 7) |
| `just check-ui` | `ui markup matches docs/UI.md` |
| `rg -c '<(table\|thead\|tbody\|tr\|th\|td\|button\|input\|select\|textarea\|dialog)\b' resources/js --glob '*.vue'` | 0 file |
| `rg -n "Rp[0-9]" resources/js --glob '!*.test.ts' --glob '!i18n/**'` | kosong |
| `rg -n "\bany\b" resources/js --glob '!*.d.ts'` | kosong |
| `go test ./internal/features/budget/ -run 'TestCardBalanceStopsAtSelectedMonthEnd\|TestGroupsSortByOrderThenName'` | `ok` |
| revert `month.go` lalu test yang sama | `FAIL january card balance=-125000.00, want -100000` dan `categories=[Anggur Apel Zebra], want [Anggur Zebra Apel]`; fix dipulihkan → `ok` |
| `APP_DATA_DIR=/tmp/bajet-demo ./build/bajet demo seed` (dua kali) | seed pertama membuat data, kedua `demo: already seeded (user demo)` |
| `APP_DATA_DIR=/tmp/bajet-demo ./build/bajet demo reset` (dua kali) | `demo: database removed` keduanya |
| `GET /api/v1/budgets/:id/months/2026-01` | `rta_minor = "880000.00"` |
| `playwright-cli` `/budget/2026-01` | RTA di layar `Rp880.000` — sama dengan API |

### Temuan playwright dan perbaikan

- `UDashboardPanel` dengan default slot tidak merender `#header`; navbar dan
  toolbar dipindah ke dalam default slot panel.
- `UTable` merender satu `<tr>` detail kosong per baris yang di-expand; baris itu
  disembunyikan lewat `:ui="{ td: '... empty:hidden' }"` sehingga subtotal grup
  langsung diikuti pos anaknya tanpa celah.
- Sel `available` sempat memakai nilai yang sudah diformat lalu di-parse ulang
  (`invalid money: -Rp15.000`); baris tabel sekarang menyimpan wire amount dan
  format hanya terjadi di template.
- Toolbar (bulan + filter + RTA + Alokasikan) meluber di 390×844; toolbar diberi
  `flex-wrap` dan isi tiap sisi dibungkus `flex flex-wrap`. Kolom `Terpakai`
  (anggaran) dan `Rekening`/`Status` (transaksi) disembunyikan di layar sempit,
  tabel tetap bisa digeser mendatar.
- Teks RTA "Belum dialokasikanRp880.000" tanpa spasi di pohon aksesibilitas;
  paragraf RTA sekarang punya `aria-label` dari `budget.ariaTotal`.
- Nama grup diulang dua kali di pohon aksesibilitas karena `aria-label` tombol
  expand sama dengan nama grup; tombol memakai `Buka atau tutup {name}`.
- Tombol ikon tanpa nama di `AccountsView` diberi `UTooltip` + `aria-label`.
- String bawaan Nuxt UI berbahasa Inggris ("Close"); `UApp` memakai locale resmi
  `id` dari `@nuxt/ui/locale`.

### Perbaikan cacat review UI

| Cacat | Perbaikan |
| --- | --- |
| `/budget/:month` rusak di mobile | Satu pola per lebar layar: `UTable` hanya dirender pada `min-width: 768px`; di bawahnya daftar `UCard` per grup (subtotal grup rata kanan, nama pos, `Sisa` besar, `Dialokasikan`/`Terpakai` kecil, badge `Lewat`/`Kurang`). Tidak ada tabel yang digeser mendatar di mobile. |
| Teks "Tidak ada" salah konteks di `/transactions` | Penerima kosong `—`; pos kosong dengan `amount > 0` menampilkan `Siap dialokasikan` + badge `Uang masuk`; pos kosong pengeluaran `—`; badge status tetap. Panel detail pos dan `TransactionModal` memakai `—`/`Uang masuk` dan placeholder (`Pilih penerima`, `Siap dialokasikan`), bukan nilai bawaan. |
| Kolom `Aksi` di `/budget` | `header: ''` + `meta: { class: { th: 'w-10', td: 'w-10' } }`; `UDropdownMenu` + `UButton variant="ghost"` ikon yang selalu terlihat; `aria-label` `Aksi untuk {nama}`. `Enter` pada baris terfokus membuka menu (capture handler memanggil trigger baris; `UTable` sendiri memakai `@keydown.self` + `stopPropagation`). |
| Kontrol bulan tampak seperti input teks | `UDropdownMenu` bertrigger `UButton variant="ghost"` + `trailing-icon` chevron; isi: 12 bulan tahun berjalan (centang bulan aktif), navigasi tahun ±1, `Bulan ini`. `‹`/`›` tetap `UButton` di `UButtonGroup`. |

`meta.class` ditulis `{ th, td }` karena tipe `ColumnMeta` Nuxt UI 4.13.2 hanya
menerima objek per sel, bukan string.

Bukti (2026-12-13):

| Perintah | Hasil |
| --- | --- |
| `just verify` | exit 0 |
| `playwright-cli` `budget-360.png`, `budget-390.png`, `budget-768.png`, `budget-1440.png` | 360/390 memakai kartu, 768/1440 memakai tabel; `document.documentElement.scrollWidth == innerWidth`; 0 elemen dengan `right > innerWidth` |
| `playwright-cli eval` cek teks terpotong di `/budget/2026-01` 390 | `{ clipped: [], unnamed: 0, buttons: 42 }` |
| `playwright-cli find "Rp"` di `budget-390.png` | `Rp880.000`, `Rp40.000`, `Rp25.000`, `Rp15.000`, `-Rp15.000` — nominal penuh, bukan "Rp" saja |
| `playwright-cli` fokus `tr` baris `Sewa` + `Enter` | menu `Aksi untuk Sewa` terbuka (`aria-expanded=true`), tanpa slideover |
| `playwright-cli` klik trigger bulan | menu `Pilih bulan`: 12 bulan + `2025`/`2027` + `Bulan ini`; `Bulan ini` → `/budget/2026-12` |
| `playwright-cli` snapshot `/transactions` 390 | sel penerima `—`, sel pos `Siap dialokasikan Uang masuk`, badge status tetap; `{ clipped: [], unnamed: [] }` |
| `playwright-cli` modal transaksi | combobox `Pilih penerima` dan `Siap dialokasikan`; pos tidak lagi terisi otomatis |
| `bun run test` | 19 lulus (dates menambah assertion `monthName`) |

### Deviasi

Deviation: docs/UI.md §2 (UInputDate) / Reason: `UInputDate` di Nuxt UI 4.13.2
mengetik `modelValue` sebagai `DateFieldRootProps['modelValue']` yang hanya
menerima `ZonedDateTime`, sehingga `CalendarDate` dari `@internationalized/date`
ditolak `vue-tsc` (dua percobaan: model `CalendarDate` langsung dan lewat
state). Tanggal transaksi/pindah dana memakai `UInput type="date"` dengan model
`string` ISO, yang juga menghindari dependensi tambahan. / Exit: kembali ke
`UInputDate` setelah tipe model Nuxt UI menerima `CalendarDate`, atau setelah
`reka-ui` dan `@internationalized/date` dipin ke versi yang sama.

Deviation: docs/UI.md §3 (baris grup `expanded`) / Reason: `UTable` selalu
merender `<tr>` detail untuk baris yang di-expand, termasuk saat slot `expanded`
kosong; baris kosong itu ditutup lewat utility `empty:hidden` pada `ui.td` alih-alih
menambah komponen tabel sendiri. / Exit: hapus bila Nuxt UI berhenti merender baris
detail saat slot `expanded` tidak dipakai.

### Sisa P5

- Impor PDF/OCR: unggah, ekstraksi, pencocokan, antrean perbaikan; `ImportView`
  masih `UEmpty` + tombol nonaktif.
- `UFileUpload` + `UProgress`, `GET /imports`, dan skema `imports` di
  `api/openapi.yaml`.

## P5a — pembaca PDF, 12 parser bank, normalisasi uang (selesai)

Yang diport dari `dak/omniscan` tanpa mengubah logika parsing: `platform/pdfx`
(pdf_oxide + pdfcpu, 1.773 baris), `platform/pdfdoc`, `platform/scanpipe`
(dipangkas ke `Text`/`Input`/`Direct`/`Parser`/`Validator`/`Issue`),
`platform/stmt`, dan dua belas paket bank di
`internal/features/import/parsers/<bank>` beserta test paritasnya. Handler,
repository SQL, enrich, dan jalur LLM **tidak** diport.

Tambahan milik Bajet:

- `internal/features/import/normalize.go` (paket `estatement`): `Statement`,
  `Row`, konversi float→minor lewat teks desimal (`FormatFloat(v,'f',2,64)` →
  `money.Parse`), batas `|v| ≥ 1e13`/NaN/Inf ditolak, `SignedMinor`,
  `NetMinor`, `PostedAt`, `ParsePeriod`, dan `Validate` dengan toleransi nol.
- Satu `adapter.go` per bank memetakan statement warisan ke `estatement`.
  Baris bernominal nol dibuang (penanda `SALDO AWAL`). BCA `PEND` diletakkan
  pada hari pertama periode (bukan `time.Now()`); tanggal kosong menjadi
  `ErrDateMissing`, tanggal tak dikenal `ErrDateUnparsable`.
- `parsers/detect.go`: aturan teks halaman 1 berbobot, bukan nama berkas;
  `ErrUnknownBank`/`ErrAmbiguousBank` + confidence.
- `cmd/bajet statement parse <file> [--password=] [--bank=]`: JSON `Statement`
  (uang string lewat `money`), exit 2/3/4/5/6/7/8 untuk
  usage/password_required/password_incorrect/unknown_bank/ambiguous_bank/
  parse_failed/balance_mismatch.
- `just pdf-flags` menulis `internal/platform/pdfx/cgo_flags.go` (gitignored)
  dari installer pdf_oxide. Tanpa berkas itu `go build ./...` berhenti di
  `guard.go: undefined: pdfOxideFlagsMissingRunJustPdfFlags`, dan
  `go build -tags pdf_oxide_stub ./...` memakai stub yang menjawab
  `ErrNotInstalled` dengan teks "jalankan `just pdf-flags`".
- `Dockerfile` menjalankan installer di stage Go sebelum `go build`; tetap
  satu image (bun → golang cgo → distroless cc nonroot).

### Perintah dan hasil

| Perintah | Hasil |
| --- | --- |
| `just verify` | exit 0 (termasuk `go test -race ./...`, staticcheck, format, chassis) |
| `go test ./internal/features/import/... -run Corpus -v` | 12 bank, 41 fixture, 11.457 baris, 0 `FAIL` (4 xfail aritmetika, lihat bawah) |
| `go test ./internal/platform/pdfx/` | lulus, termasuk owner-password `1350672202Oct2026 GALERI.pdf` (10 halaman) dan `ErrPasswordRequired` vs `ErrPasswordIncorrect` |
| `go build ./...` tanpa `cgo_flags.go` | gagal: `guard.go: undefined: pdfOxideFlagsMissingRunJustPdfFlags` |
| `go build -tags pdf_oxide_stub ./...` + `go test -tags pdf_oxide_stub ./internal/platform/pdfx` | exit 0; `ExtractBytes` → `ErrNotInstalled` dengan teks "jalankan `just pdf-flags`" |
| `rg -n "float64" internal/features/import --glob '!**/parsers/**'` | hanya `normalize.go` |
| `docker build -f Dockerfile --platform linux/amd64 -t bajet:p5a .` | exit 0, 307 s cold; rebuild dari layer cache 1 m 10 s |
| `docker run --rm -v "$PWD/testdata/corpus:/testdata/corpus:ro" --entrypoint /app/bajet bajet:p5a statement parse '/testdata/corpus/bca/1350672202Oct2026 GALERI.pdf'` | `row_count` 104, exit 0 |
| `docker run ... mandiri/DOC-...WA0011.pdf --password=14081989` | `row_count` 117, opening `3607921.70`, closing `7882.70`, exit 0 |
| `docker run ... mandiri/Consolidated...pdf` tanpa password / salah | exit 3 `password_required` / exit 4 `password_incorrect` |
| `docker images bajet:p5a` | 154 MB; binary 67 MB |
| `ldd /tmp/bajet-p5a` | `linux-vdso`, `libm`, `libgcc_s`, `libc` saja — tidak ada `libpdf_oxide.so` |

Ringkasan corpus (`-run Corpus -v`): bca 5 file/4.375 baris, bjb 1/84,
bni 6/791, bpddiy 3/48, bri 5/3.046, cimb 2/1.679, danamon 2/83, kanti 1/48,
mandiri 8/1.011, maybank 3/188, ocbc 1/64, permata 4/40.

### Xfail eksplisit (aritmetika)

Empat fixture tidak memenuhi `opening + Σcredit − Σdebit == closing` karena
parser warisan tidak memuat satu baris yang tercetak di ringkasan. Adapter tetap
jujur (tidak "memperbaiki" saldo); `corpus_test.go` mencocokkan selisihnya persis
dan akan gagal bila selisih berubah atau hilang:

| Fixture | Selisih (minor) |
| --- | --- |
| `mandiri/ConsolidatedStatement_145-00-1531581-1_2026-06-01_2026-06-30.pdf` | 39.157.985 |
| `mandiri/DOC-20260519-WA0012..pdf` | 10.300.000 |
| `mandiri/DOC-20260519-WA0013..pdf` | 59.900.000 |
| `permata/PB_Transaction_History_Sep26.pdf` | -16.223.700 |

### Deviasi P5a

Deviation: §5 Boundaries (money) / Reason: `float64` hidup di dalam paket parser
warisan; satu titik konversi di `normalize.go` memakai teks desimal, bukan
`int64(v*100)`. Alasan lengkap dan exit ada di `docs/MONEY.md`.

Deviation: §8 Function Shape / Reason: 57 fungsi parser warisan melewati
cognitive complexity 15 dan 8 blok melewati nesting ceiling 8. Badan fungsi
adalah badan omniscan; menulis ulang berarti mengubah parsing. Semuanya dicatat
di `scripts/complexity-baseline.tsv` dan `scripts/nesting-baseline.tsv` (format
berkas + cuplikan + bobot, hanya boleh turun). / Exit: refactor fungsi tersebut
saat test paritas sudah tidak diperlukan, lalu hapus entri baseline.

Deviation: §4 Determinism / Reason: `check-complexity.sh` (berkas chassis)
ditambah dukungan `scripts/nesting-baseline.tsv` agar port parser tidak
menghapus gate nestif; entri baru tetap gagal, hanya entri tercatat yang boleh
bertahan. / Exit: kosongkan `nesting-baseline.tsv` setelah parser dirapikan,
lalu kembalikan skrip ke versi chassis hanya-ceiling.

Deviation: PLAN §11.2 / Reason: bukti image hanya `linux/amd64`; mesin ini tidak
punya binfmt/qemu-aarch64 sehingga build arm64 akan berhenti di `exec format
error` dan tidak membuktikan apa pun. Installer memilih arsip dari
`GOOS/GOARCH` builder. / Exit: jalankan `docker build --platform linux/arm64`
di runner arm64 dan catat ukuran image-nya.

Catatan perintah DoD: `rg --glob '!parsers/**'` tidak mengecualikan direktori
bersarang pada ripgrep (glob dicocokkan ke path lengkap), jadi perintah yang
benar adalah `--glob '!**/parsers/**'`; dengan glob itu hasilnya hanya
`normalize.go`.

Catatan perintah container: binary image ada di `/app/bajet` (entrypoint
default), bukan `/bajet`, dan corpus tidak di-`COPY` ke image produksi. Karena
itu bukti memakai `--entrypoint /app/bajet` + bind mount corpus read-only.

Deviation: PLAN §11 (build tag) / Reason: stub memakai tag opt-in
`pdf_oxide_stub`, bukan `!pdf_oxide_installed`. Implementasi asli harus menjadi
build default supaya `just compile` dan `go build ./...` memakai reader native
tanpa flag tambahan; guard `pdfOxideFlagsMissingRunJustPdfFlags` yang membuat
build default gagal dengan pesan jelas saat `cgo_flags.go` belum ada. Stub tetap
tersedia lewat `-tags pdf_oxide_stub` dan mengembalikan `ErrNotInstalled`. / Exit:
kembalikan ke penamaan `pdf_oxide_installed` bila build default kelak boleh
memakai stub.

## P5b — impor e-statement end-to-end (selesai)

Migrasi `202601010015_create_imports.sql` menambah `attachments`,
`statement_imports`, dan `statement_rows`, lalu di-seal. Slice baru
`internal/features/imports` memiliki file kanonik, query sqlc, worker, dan
handler; jalur lama `internal/features/import/parsers` tetap murni.

- Unggah: maksimal 16 MB, hanya PDF, sha256 → `DATA_DIR/attachments/<sha>.pdf`
  idempoten, satu lampiran per budget, kata sandi PDF diperiksa sebelum pekerjaan
  dibuat. Balasan `202 {id,status}`; pekerjaan berjalan di worker (2 default,
  `APP_IMPORT_WORKERS`).
- Baca: `pdfx.ExtractBytes` → deteksi bank atau bank pilihan → parser →
  adapter `estatement` → validasi aritmetika → simpan baris (baris nol dibuang)
  → dedupe → `needs_review`. Kode galat: `password_required`,
  `password_incorrect`, `unknown_bank`, `ambiguous_bank`, `parse_failed`,
  `balance_mismatch` (detail opening/closing/computed), `date_unparsable`,
  `interrupted`. Boot menandai `parsing` lama sebagai `failed/interrupted`.
- Dedupe: hash dalam satu impor; transaksi yang sudah ada (akun, nominal absolut,
  ±3 hari, Dice bigram ≥ 80 persen dengan aritmetika integer, tanpa `float64` di
  luar parser); baris impor committed lain lewat `transaction_id`.
- Commit: satu transaksi DB, hanya `accepted` (`pending` bila diminta), memakai
  `transactions.Service.CreateFromImport`, mengisi `statement_rows.transaction_id`,
  membuat payee baru bila perlu, dan mencatat saldo awal akun baru lewat
  `accounts.opening_balance_minor`. Commit kedua `409 already_committed`.
- Lampiran: daftar, hapus satu/beberapa/semua (berkas + baris, impor
  `attachment_id` menjadi null), unduh inline, berkas hilang atau baris lampiran
  yang sudah dihapus `410 file_gone`.
- UI: `/import` (tabel, unggah, polling 2 detik hanya saat parsing, ulangi,
  hapus), `/import/:id` (ringkasan, checkbox pilih baris, review per baris,
  pilih massal, setujui/lewati/lewati duplikat, tautan duplikat ke transaksi,
  commit, retry kata sandi/bank), dan Pengaturan → Lampiran (ukuran total pada
  halaman). Semua teks baru ada di `i18n/id.ts`.
- Konfigurasi: `APP_IMPORT_WORKERS=2`, `APP_IMPORT_MAX_BYTES=16777216` di
  `config`, `.env.example`, dan `deploy/compose.yml`; path dari `APP_DATA_DIR`.
- `computed_closing_minor` dihitung dari opening + Σ nominal baris, bukan
  menyalin closing; contoh respons 202/409/410 ada di OpenAPI. `tsconfig.json`
  memuat `paths` `@/*` agar `bun test` ikut meresolusi impor yang sama dengan Vite.

### Perintah dan hasil

| Perintah | Hasil |
| --- | --- |
| `just verify` | exit 0 (race, check-api, check-money, check-sqlite, check-ui, check-icons) |
| `go test ./internal/features/imports -race -v` | 8 test lulus: upload→review→commit BCA 104 baris, commit kedua 409, dedupe file sama, irisan committed, balance mismatch, kata sandi, recovery+retry, hapus lampiran, dua unggahan bersamaan |
| `go test ./internal/platform/httpcontract` | kontrak 202 unggah, 422 kata sandi, 409 commit ganda, 410 berkas hilang, 404 non-anggota, 413 terlalu besar |
| `bun test resources/js` | 21 test lulus, termasuk mapper status impor (`Sedang dibaca`, `Perlu dicek`, `Selesai`, `Gagal`) dan warna badge |
| `sqlite3` pada data demo | 4 impor `committed`; baris `accepted=103`, `pending=200`, `skipped=113`; `attachments=1` untuk empat unggahan sha256 sama |
| API transaksi demo | 24 → 27 setelah commit 3 baris; setelah impor penuh 104 baris total 127; unggahan berikutnya `pending=0`, `duplicates=104`, commit `imported=0`, transaksi tetap 127 |
| `playwright-cli` | `artifacts/ui/import-before-desktop.png` (0 impor), `import-review-desktop.png`, `import-review-mobile.png` (390×844); status berubah ke `Perlu dicek` tanpa reload |
| API manual (`curl`) | transaksi 24 → 27 setelah commit 3 baris; impor penuh 104 baris → 127; unggah ulang berkas sama `pending=0`, `duplicates=104`, commit `imported=0`, transaksi tetap 127 |

### Verifikasi ulang (pass 1)

Dijalankan ulang dari nol pada `APP_DATA_DIR` sementara (`/tmp/bajet-p5b`) +
`bajet demo seed`, server `build/bajet serve`, login `demo`, berkas nyata
`testdata/corpus/bca/1350672202Oct2026 GALERI.pdf` (bukan berkas palsu).

| Langkah | Hasil |
| --- | --- |
| `just verify` | exit 0 |
| `go test ./internal/features/imports -race -v` | 8/8 lulus (`TestUploadParseReviewCommit` … `TestConcurrentUploadsCreateTwoImports`) |
| `go test ./internal/platform/httpcontract -run 'Import\|Attachment'` | 4/4 lulus (202, 422, 409, 410, 404, 413) |
| `bun test resources/js` | 21/21 lulus termasuk `import status mapper` 2 test |
| `rg float64 internal/features/imports` | kosong |
| POST `/imports` | 202 `{id,status:parsing}` lalu `needs_review` (104 baris) tanpa menunggu parse |
| PATCH semua baris `pending` → `accepted` | `accepted=103`, `skipped=1` (kembar dalam berkas), `duplicates=0` |
| POST commit | `{imported:103,skipped:1,duplicates:0}`; transaksi `24 → 127` |
| POST commit kedua | 409 `already_committed` |
| Unggah ulang berkas sama | `pending=0`, `skipped=104`, `duplicates=104`; commit `imported=0`; transaksi tetap 127 |
| `sqlite3` | `statement_imports`: `committed=2`; `statement_rows`: `accepted=103`, `skipped=105`; `duplicate_of_transaction_id` terisi `104`; `attachments=1` |
| DELETE lampiran | 204; folder `attachments/` kosong; `GET /attachments/:id/file` 410 `file_gone`; `attachment_id` kedua impor NULL |
| Recovery saat boot | baris `parsing` buatan → `failed/interrupted`; `POST /retry` 202 → `needs_review` (duplikat 104) |
| Playwright | `artifacts/ui/import-before-desktop.png` (0 impor) → unggah lewat `UFileUpload` → `Perlu dicek` tanpa reload; `import-review-desktop.png`, `import-detail-{desktop,mobile}.png`, `import-review-mobile.png` (390×844) |
| UI kata sandi salah | `UAlert` di modal: “Kata sandi PDF salah. Periksa lalu coba lagi.” (bukan toast generik) |
| Pengaturan → Lampiran | tabel + `Total ukuran · 63.5 KB`; konfirmasi hapus semua menyebut “Hapus semua 1 lampiran (63.5 KB)?” |

### Test unit (nama + angka kunci)

| Test | Angka kunci |
| --- | --- |
| `TestUploadParseReviewCommit` | 104 baris; 3 diterima; 3 transaksi; 3 `statement_rows.transaction_id`; opening akun = opening statement |
| `TestDedupeSameStatementAllSkipped` | `duplicates=104`, `imported=0`, jumlah transaksi tidak berubah |
| `TestDedupeOnlyCommittedIntersection` | `duplicates=5`; sisanya tetap `pending` |
| `TestBalanceMismatchRejectsCommit` | `error_code=balance_mismatch`; commit `ErrNotReady` (409) |
| `TestPasswordRequiredIncorrectAndCorrect` | tanpa kata sandi `ErrPasswordRequired`; salah `ErrPasswordIncorrect`; benar `needs_review` |
| `TestRecoveryAndRetry` | `failed/interrupted` → `retry` → `needs_review` |
| `TestDeleteAttachmentLeavesFileGone` | berkas hilang dari disk; `FilePath` = `ErrAttachmentGone` (HTTP 410); `attachment_id` null |
| `TestConcurrentUploadsCreateTwoImports` | 2 impor `needs_review` × 104 baris; 1 baris `attachments` untuk sha256 sama; `-race` bersih |

### Temuan

- Skor kemiripan dedupe semula `float64` (Dice 0..1) di
  `internal/features/imports`, padahal batasan P5b melarang `float64` di luar
  `internal/features/import/parsers/**`. Diubah ke persen integer
  (`200*shared/total ≥ 80`) dengan perilaku ambang yang sama; `rg float64` di
  slice `imports` sekarang kosong dan `just check-money` tetap hijau.
- `just migrations-seal` (`go run ./cmd/seal`) hijau: “every migration is
  already sealed”; checksums.tsv memuat `202601010015_create_imports.sql`.
- Alur manual pada `APP_DATA_DIR` sementara: 4 impor `committed` (104 baris
  masing-masing), baris `accepted=103`, `pending=200`, `skipped=113`, duplikat
  `110`, `attachments=1` untuk empat unggahan sha256 sama, transaksi `127`.
  Hapus satu lampiran → 204, berkas hilang dari disk, `GET /file` 410, empat
  impor `attachment_id` NULL.

### Perbaikan keterbacaan baris review (pass 2)

Review visual `artifacts/ui/import-detail-desktop.png` menemukan lima cacat.
Perbaikan hanya menyentuh jalur baca/review, bukan parser bank P5a.

| Cacat | Perbaikan | Bukti |
| --- | --- | --- |
| Kolom `Keterangan` menampilkan dump parser (nomor kartu, nominal, enter) | `estatement.DerivePayee` membersihkan teks lalu `statement_rows.payee_text` diisi hasilnya; `description` tetap teks penuh. UI menampilkan payee satu baris + description kecil `text-muted`, dengan `UTooltip` teks penuh | `TestDerivePayee` 9 kasus; baris pertama `E-BANKING salary joni sept NI PUTU OKA PURWAS`; snapshot tidak lagi memuat nomor kartu di baris utama |
| `Saldo` `Rp0` untuk baris tanpa saldo berjalan | Parser yang tidak memberi saldo tersimpan sebagai `NULL` (bukan `0`); UI merender `—`. Kolom `Saldo` disembunyikan bila ≥80% baris tanpa saldo, total tetap di ringkasan header (`Saldo akhir`) dengan keterangan kecil | `sqlite3`: `balance_after_minor = 0` untuk statement BCA = `0`; 66/104 baris `NULL` dan tampil `—`. Salinan fixture yang seluruh barisnya `NULL` (`104/104`) menyembunyikan kolom `Saldo` dan menampilkan keterangan `Saldo per baris tidak dicetak bank…`: `artifacts/ui/import-detail-nobalance-desktop.png` |
| Header `BCA · BCA` | Migrasi `202601010016_add_import_account_number.sql` menyimpan `account_number`; header menampilkan nama rekening hanya bila berbeda dari bank, selain itu 4 digit terakhir nomor rekening | Header menjadi `BCA · 2202` |
| Kolom `Duplikat` tidak terlihat | Kolom selalu ada saat `duplicate_count > 0`: `UBadge` + tautan ke transaksi, tooltip menyebut tanggal dan nominal transaksi yang dicocokkan. Badge hanya dirender pada baris yang benar-benar punya `duplicate_of_transaction_id`, baris lain sel kosong. Row API membawa `duplicate_posted_at` dan `duplicate_amount` | Unggah ulang berkas BCA: `duplicates=104`, kolom `Duplikat` tampil, tooltip `Cocok dengan transaksi 01/10/2026 · -Rp3.100.000`; impor `committed` dengan `duplicates=0` tidak menampilkan kolom itu; `artifacts/ui/import-detail-duplicates-desktop.png` |
| Filter `Semua` ala `<select>` dan empat tombol massal | `USelectMenu` dengan `:search-input="false"`, `USwitch` `Hanya duplikat`, aksi massal dalam `UDropdownMenu` `Aksi`. Opsi `Semua` memakai nilai `all` (bukan `""`) karena `USelectMenu` tidak merender item bernilai string kosong, sehingga filter bisa dikembalikan ke semua status | Opsi terbaca `Semua/Menunggu/Disetujui/Dilewati`; memilih `Dilewati` menyisakan 100 baris `Dilewati`, memilih `Semua` mengembalikan seluruh baris; screenshot `artifacts/ui/import-detail-{desktop,mobile}.png` |

Contoh `sebelum → sesudah` pada fixture BCA yang sama:

| Bagian | Sebelum | Sesudah |
| --- | --- | --- |
| Keterangan | `TRSF E-BANKING DB 0110/FTSCY/WS95011 3100000.00 salary joni sept NI PUTU OKA PURWAS` | `E-BANKING salary joni sept NI PUTU OKA PURWAS` (+ teks penuh kecil di bawahnya) |
| Keterangan | `KARTU DEBIT FINNFIT & LANGIT M 5260512061054720` | `KARTU DEBIT FINNFIT & LANGIT M` |
| Saldo | `Rp0` | `—` |
| Header | `BCA · BCA` | `BCA · 2202` |

| Perintah | Hasil |
| --- | --- |
| `just verify` | exit 0 |
| `go test ./internal/features/import/... -race -count=1` | hijau; `TestDerivePayee` 9 kasus termasuk kedua contoh laporan |
| `go test ./internal/features/imports/... -race -count=1` | 8 test hijau; `TestUploadParseReviewCommit` menambah cek `payee_text` bersih, `description` penuh, `account_number` terisi, dan 0 baris `balance_after_minor = 0` |
| `sqlite3` statement BCA | `SELECT COUNT(*) ... WHERE balance_after_minor = 0` → `0` |
| `playwright-cli` | `artifacts/ui/import-detail-desktop.png`, `import-detail-mobile.png` (390×844), `import-detail-duplicates-desktop.png`, `import-detail-nobalance-desktop.png` |
| `just migrations-seal` | checksums memuat `202601010016_add_import_account_number.sql` |
| `just sqlc-generate` | query/generated SQL sinkron (`check-sqlc` hijau) |

### Deviasi

Deviation: Permintaan versi `api/openapi.yaml` 0.3.0 / Reason: berkas sudah
0.4.0 setelah P3, jadi versi dinaikkan ke 0.5.0 agar tidak mundur. / Exit:
tidak perlu.

Deviation: Uji irisan dua berkas BCA berbeda / Reason: korpus BCA yang tersedia
terbagi per bulan tanpa irisan transaksi. Uji memakai berkas BCA yang sama:
commit 5 baris lebih dulu, lalu impor ulang; hanya 5 baris itu yang ditandai
duplikat dan sisanya tetap pending. / Exit: tambahkan dua fixture BCA yang
periodenya beririsan, lalu ganti uji.

Deviation: `UFileUpload` disimpan sebagai satu `File` (bukan `File[]`) /
Reason: komponen Nuxt UI 4 mengetik `modelValue` sebagai `File | File[]`;
mode satu berkas adalah kasus produk. / Exit: ubah ke larik bila unggah banyak
berkas dibutuhkan.

Deviation: `DELETE /api/v1/imports/:id` menghapus baris review bersama impor /
Reason: “baris tetap” dibaca sebagai transaksi ledger hasil commit yang tidak
ikut terhapus; `statement_rows.import_id` NOT NULL sehingga baris review tidak
bisa hidup tanpa induknya, dan produk menyebut hal ini di dialog hapus. /
Exit: pindahkan impor ke soft delete bila baris review harus diarsipkan.

Deviation: saran kategori “aturan payees” / Reason: tabel `payees` di repo ini
hanya punya `last_category_id` (riwayat), tidak ada kolom kategori default
tersendiri; saran memakai kolom itu lalu jatuh ke null. / Exit: tambahkan kolom
default bila aturan berbeda dari riwayat dibutuhkan.

Deviation: saldo awal impor / Reason: repo tidak punya mekanisme
`starting_balance` transaksi; yang ada adalah `accounts.opening_balance_minor`.
Commit menulis kolom itu (hanya bila akun masih 0 dan belum punya transaksi)
di dalam transaksi DB yang sama. / Exit: tidak perlu.

## P6 — pairing perangkat, scopes, rotasi, audit (selesai)

### Skema dan boundary

- Migrasi `202601010017_create_device_pairings_and_audit.sql`: `device_tokens`
  dibangun ulang dengan `label`, `platform CHECK('web','desktop','mobile','cli')`
  (`android`/`ios` lama menjadi `mobile`), `last_ip`, `rotated_from_id`;
  `device_pairings` menyimpan `code_hash` (SHA-256, bukan kode), `expires_at`,
  `consumed_at`, `attempts`, satu kode aktif per `(user, platform)` lewat
  indeks parsial; `audit_events` dengan indeks `(budget_id, created_at)` dan
  `(actor_user_id, created_at)`. Migrasi disegel.
- `platform/access`: principal membawa `Method` dan `Scopes`. Sesi cookie
  membawa ketiga scope; bearer hanya scopes token. `ScopeGuard` memetakan
  GET → `budget:read`, tulis `/imports|/attachments` → `import:write`, tulis
  ledger → `budget:write`, dan menolak token di `/users|/audit|/devices|
  /device-pairings` dengan `session_required`. Kekurangan scope → 403
  `insufficient_scope` (bukan 401). `/auth/*` tetap boleh lewat token agar
  logout bearer tidak berubah menjadi 403.
- Pairing: `POST /api/v1/device-pairings` (sesi) menerbitkan kode 6 digit
  `crypto/rand`, hash, 5 menit, satu kode aktif; `POST
  /api/v1/device-pairings/claim` (tanpa sesi, rate limit in-memory 5/10 menit
  per IP memakai clock terinjeksi) menukar kode sekali menjadi token;
  `GET|DELETE /api/v1/device-pairings` untuk daftar/batalkan.
- Device: `GET /api/v1/devices`, `POST /api/v1/devices/:id/rotate` (token baru
  sekali, token lama `revoked_at`, `rotated_from_id`; 409 bila sudah dicabut),
  `DELETE /api/v1/devices/:id`. `last_used_at`/`last_ip` hanya ditulis bila
  sudah lewat 60 detik, lewat `UPDATE ... WHERE id=? AND (last_used_at IS NULL
  OR last_used_at < threshold)`.
- `internal/features/audit`: slice kanonik + `Record(ctx, Event)` best-effort
  (gagal tulis hanya log). Dipanggil dari `auth` (login/gagal), `apitoken`
  (paired/rotated/revoked), `imports` (committed/failed), `budget`
  (member_added/removed). `GET /api/v1/audit?page=&per_page=&action=` hanya
  sesi + pemilik anggaran. Tidak ada kata sandi/token/PDF/nominal di `detail`.
- UI: Pengaturan → Perangkat (tabel label/platform badge/scope/terakhir
  dipakai, `UDropdownMenu` putar token/cabut, modal kode 6 digit `font-mono
  text-3xl tracking-widest` + `UProgress` + salin + peringatan sekali pakai,
  modal rotasi token sekali, konfirmasi cabut menyebut nama perangkat).
  Pengaturan → Aktivitas (tabel waktu/aksi/pelaku/perangkat/IP, filter aksi
  `USelectMenu`, `UPagination`). Semua teks lewat `i18n/id.ts`.
- `api/openapi.yaml` 0.6.0 memuat pairing, claim, rotate, audit, dan enum
  platform baru; endpoint perangkat hanya mendeklarasikan `cookieAuth` karena
  bearer ditolak `session_required`. Catatan: permintaan menyebut 0.4.0, tetapi
  berkas sudah 0.5.0 setelah P5b sehingga versi dinaikkan, bukan dimundurkan.

### Bukti manual (server demo, data dir bersih)

| Langkah | Hasil |
| --- | --- |
| Login `demo` → Pengaturan → Perangkat | tabel kosong, tombol `Hubungkan perangkat` |
| Modal Hubungkan (Desktop, `Laptop uji playwright`) | kode **30 50 38** (disensor: `30••38`), hitung mundur `297s`, `UProgress` 99%, tombol salin |
| `POST /device-pairings/claim` | `200`; token `bjt_-gycJdsj…` (disensor), user `demo`, budget `Rumah Demo`, scopes `budget:read,budget:write,import:write` |
| Reload `/settings/devices` | 4 baris aktif (sesuai screenshot; token `Skrip gaji` sudah dicabut dan tidak tampil); `Laptop uji playwright · Desktop` muncul paling atas setelah reload, `Laptop verifikasi` = `1 menit lalu` |
| `sqlite3 code_hash` | `ebd67b67…68b5` = `SHA-256("pairing:" + "305038")`, ≠ kode `305038` |
| `sqlite3 audit_events` | `16` baris (`auth.login` ×4, `auth.login_failed` ×2, `device.paired` ×6, `device.rotated` ×2, `device.revoked` ×2); detail tanpa kata sandi/token |
| Screenshot | `artifacts/ui/settings-devices-desktop.png` (4 baris aktif), `artifacts/ui/settings-devices-pairing-modal.png` (kode besar + hitung mundur), `artifacts/ui/settings-devices-mobile.png` (390×844, kolom izin disembunyikan), `artifacts/ui/settings-activity-desktop.png` (tabel aktivitas) |
| Cabut perangkat yang sedang dipakai | sesi bearer yang sudah berjalan tetap dipakai sampai request berikutnya; request berikutnya 401 karena resolver membaca `revoked_at` dari DB setiap request |

### Test (tanpa `t.Skip`)

| Test | Bukti |
| --- | --- |
| `TestPairingClaimReturnsAWorkingTokenOnce` | kode → token bisa `Authenticate`; claim kedua `ErrInvalidCode` |
| `TestPairingExpiresAfterFiveMinutes` | clock maju 5m1s → `ErrPairingExpired` |
| `TestPairingLocksAfterFiveFailedAttempts` | 5 salah → `ErrInvalidCode`; ke-6 → `ErrPairingLocked` |
| `TestRotateAndRevoke` | token lama `ErrTokenRevoked`, token baru lolos, rotasi kedua `ErrAlreadyRevoked` |
| `TestPairingCodeIsStoredAsHash` | `code_hash = SHA-256("pairing:" + code)`, bukan kode |
| `TestTouchIsThrottledUnderConcurrentRequests` | 8 request paralel, `last_used_at` sekali, `-race` bersih |
| `TestLoginRecordsSuccessAndFailureWithoutSecrets` | `auth.login` + `auth.login_failed`; payload tidak memuat kata sandi |
| `TestRecordNeverFailsTheCallerAndKeepsDetailJSON` | detail JSON utuh; `created_at` diisi clock terinjeksi; repository gagal tidak mengembalikan error |
| Contract `TestPairingClaimCreatesAUsableToken` | claim 200, token `GET /budgets` 200, claim ulang 401 |
| Contract `TestPairingExpiredAndLockedResponses` | expired 410, percobaan ke-6 429 |
| Contract `TestScopesLimitTokenWrites` | read-only GET 200 + tulis 403 `insufficient_scope`; import token upload 202 + transaksi 403 |
| Contract `TestRotateRevokeAndAuditList` | rotate 200, token lama 401, rotate kedua 409, cabut 401, audit 200 |
| Contract `TestDeviceAndAuditEndpointsRejectBearerToken` | token valid di `/devices`, `/audit`, `/device-pairings` → 403 `session_required` |
| Contract `TestAuditRecordsLoginFailuresWithoutSecrets` | daftar memuat login/gagal; tidak ada `bjt_`, kata sandi |
| Contract P5b `TestImportUploadReviewCommitAndFileGone` | `audit_events` `import.committed` > 0 |

### Deviasi P6

Deviation: §6 Verification (audit `created_at`)
Reason: `created_at` sempat tersimpan `0001-01-01T00:00:00Z` karena `Service.now`
tidak dipakai; `Record` hanya mengisi `PublicID` dan `Detail`, sehingga kolom
Waktu di Pengaturan → Aktivitas tampil `—`.
Exit: `prepare` mengisi `CreatedAt` dari clock terinjeksi; test
`TestRecordNeverFailsTheCallerAndKeepsDetailJSON` mengunci `2026-02-03T04:05:06Z`.

Deviation: PLAN §6 (`/api/v1` route path)
Reason: `/api/v1/devices` dan `/api/v1/device-pairings` semula terdaftar sebagai
`"/api/v1/..."` di dalam grup `/api/v1`, sehingga path sebenarnya
`/api/v1/api/v1/...`; bug P0 yang tidak pernah diuji lewat HTTP.
Exit: path slice sekarang relatif (`/devices`, `/device-pairings`); contract
test menutupnya.

Deviation: PLAN §10 P6 (audit `backup.created`)
Reason: slice backup baru ada di P8, jadi belum ada pemanggil `audit.Record`.
Exit: panggil `audit.Record` di `bajet backup` saat P8.

Deviation: PLAN §5 (audit tanpa `budget_id`)
Reason: login gagal untuk username tak dikenal tidak punya user untuk
di-resolve, dan menebak anggaran akan membocorkan relasi.
Exit: event tetap tercatat dengan `actor_user_id`/`budget_id` NULL; login gagal
untuk username yang ada memakai user tersebut. Tidak perlu tindakan lanjut.

## P8 — operasi: backup, restore, ekspor, catatan upgrade (selesai)

- CLI: `bajet backup --out <dir|file>` (VACUUM INTO + `attachments/` +
  `manifest.json` berisi `schema_version`, `app_version`, `created_at`,
  `counts`, sha256 per entri, `checksums_sha256`), `bajet restore --from
  <arsip> [--data-dir] [--force]` (staging + verifikasi sha256 + swap atomik,
  tolak skema lebih baru), `bajet export --budget <id|nama> --format csv|json
  --out <file|->`, `bajet upgrade-notes`. `--data-dir` diterima semua
  subperintah.
- API/P8: `GET/POST /api/v1/backup`, `POST /api/v1/backup/prune`,
  `GET|DELETE /api/v1/backup/:filename`, `GET /api/v1/export?format=csv|json`
  (stream). Backup menolak job paralel dengan 409 `backup_running`; unduhan
  hanya menerima pola nama arsip; audit `backup.created` tercatat.
- UI: Pengaturan → Cadangan menampilkan ukuran DB, jumlah/ukuran lampiran,
  versi skema, tombol buat cadangan (badge saat berjalan), tabel arsip
  (unduh/hapus), input “Simpan N cadangan terakhir”, tombol ekspor CSV/JSON.
- Dokumen: `docs/UPGRADE.md` (prosedur, tabel versi→migrasi, rollback,
  checksums append-only), README “Backup & restore” + “Ekspor”, komentar
  sidecar/cron di `deploy/compose.yml`, kontrak `api/openapi.yaml` 0.7.0.
- Bukti: `just verify` exit 0; test `-race` baru: `TestCLIBackupRestoreRoundTrip`,
  `TestRestoreRejectsCorruptChecksumWithoutPartialFiles`,
  `TestRestoreRejectsNewerSchema`, `TestRestoreRefusesDataWithoutForce`,
  `TestBackupWhileWritingIsConsistent`, `TestCSVHeadersAndRowCountsMatchDatabase`,
  `TestCSVMoneyIsAlwaysDecimalString`, `TestJSONStreamsFiveThousandTransactions`,
  `TestExportPathHasNoFloat64`, `TestBackupLifecycleMatchesSpec`,
  `TestBackupConflictAndPathValidation`, `TestBackupPruneKeepsNewest`,
  `TestExportMatchesSpec`.

Deviation: PLAN §10 P6 (audit `backup.created`)
Reason: slice backup baru ada di P8. Exit: sudah ditutup — HTTP backup mencatat
`backup.created` lewat `audit.Service`; CLI `bajet backup` juga mencatat event
yang sama (aktor sistem, `budget_id` NULL).

Deviation: PILLARS §5 (SQL di luar sqlc untuk `VACUUM INTO`)
Reason: `VACUUM INTO` bukan statement yang bisa digenerate sqlc dan memang satu-
satunya cara snapshot konsisten saat WAL berjalan; seluruh query hitung/ekspor
tetap lewat sqlc (`backup/sqlc`, `export/sqlc`). Exit: tidak perlu selama backup
memakai SQLite.

## P0 — fondasi chassis SQLite + SPA (selesai, jangan diulang)

- Chassis di-fork dari `oss/kinstack`; `CHASSIS_SLUG=bajet`, `CHASSIS_MODULE=bajet`,
  modul Go `bajet`. Postgres/pgx, Valkey, RustFS, Gotenberg, SMTP, OAuth/SAML,
  2FA, Inertia, templ, `vite-go`, dan slice media/notifications/twofactor tidak
  disalin. `platform/authz` diganti `platform/access`.
- SQLite `modernc.org/sqlite` + `database/sql`, DSN WAL + `busy_timeout`, satu
  koneksi tulis, goose dialek `sqlite3`, auto-migrate saat boot.
- `cmd/schema` merender `db/schema.sql` untuk sqlc (`engine: sqlite`).
- `internal/features/apitoken` menjadi device token (`name`, `platform`,
  `token_hash`, `scopes`, `last_used_at`, `revoked_at`) dengan autentikasi bearer.
- Session store SQLite (`fiber.Storage`, janitor 10 menit, clock diinjeksi).
- SPA Vue 3 + Vue Router + TanStack Query + Nuxt UI + Tailwind; Fiber menyajikan
  `public/` dan fallback `index.html` untuk GET non-API.
- `money` dan `quantity` disalin dari `bonkos/erp`; Dockerfile tiga stage
  (bun → golang cgo → distroless cc nonroot).
- Gate `check-money`, `check-api`, `check-sqlite`, `check-chassis` terdaftar di
  `verify-go`.

### Deviasi P0 (masih berlaku)

Invariant: komponen SPA adalah `.vue` SFC dengan `<script setup lang="ts">`;
tidak ada `.tsx` dan `@vitejs/plugin-vue-jsx` bukan dependensi. Pencarian
`templ` hanya sah untuk engine `a-h/templ` atau `resources/views`, yang tidak
ada di repo ini.

Deviation: §11 Boundaries / Reason: `platform/authz` diganti `platform/access`
karena produk ini hanya punya dua peran budget; engine permission multi-tenant
tidak dipakai. / Exit: bila butuh izin per-resource, pulihkan policy engine dan
petakan `routePolicy` ke permission code.

Deviation: §5 Boundaries / Reason: SPA, jadi tidak ada halaman yang dirender
server; cookie hanya untuk autentikasi dan semua data lewat `/api/v1`. / Exit:
tidak perlu; P1 sudah mengisi autentikasi.

Deviation: §5 Determinism / Reason: `check-sqlc.sh` dan `check-complexity.sh`
dibandingkan terhadap snapshot working tree, bukan `HEAD`, karena perubahan
pertama belum punya commit sementara gate harus tetap hijau. / Exit: setelah
commit pertama, kembalikan isi berbasis `HEAD` dan perbarui `chassis.manifest`.

Deviation: §5 Boundaries / Reason: `APP_BASE_URL` boleh `http` di production
karena TLS biasanya diterminasi reverse proxy dan compose default memakai
`http://localhost:8080`; cookie secure tetap diatur terpisah. / Exit: wajibkan
HTTPS di production setelah ada deployment dengan TLS dan `APP_BASE_URL` publik.

Deviation: §4 Determinism / Reason: `sqlc` dijalankan lewat
`go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.31.1` (bukan `go tool`) karena tool
block menarik `pgx` ke `go.mod`, padahal Postgres dilarang. / Exit: bila sqlc
memisahkan driver Postgres dari CLI, pindahkan kembali ke `tool` block.

## Rilis 1.0.0 — bukti (2026-12-13)

| Langkah | Hasil |
| --- | --- |
| `just verify` | exit 0 (frontend 33 test, Go `-race`, staticcheck, chassis, `check-migrations-sealed`, `desktop-check` 11 test, `mobile-check` 25 test) |
| Versi tersinkron | `VERSION`, `package.json`, `desktop/src-tauri/tauri.conf.json`, `mobile/app.json` (`versionCode` 1), `Dockerfile` = `1.0.0` |
| Seal migrasi | 17 migrasi, 17 baris `checksums.tsv`, `just check-migrations-sealed` → `seal: every migration is sealed` |
| `docker build -t ghcr.io/unsafe6230/bajet:1.0.0 .` | exit 0, image 156 MB (`bajet:1.0.0` id `e74fb0da996b`), label OCI lengkap |
| `docker run … ghcr.io/unsafe6230/bajet:1.0.0` | `/health` `{"status":"ok","version":"1.0.0"}`, `/ready` database+sessions ok, healthcheck `healthy` |
| `docker exec … /app/bajet version` | `bajet 1.0.0 (2e357a4, 2026-12-13T09:49:14Z)` |
| Wizard + login | `POST /api/v1/setup` 200 (user `budi`, budget `Rumah`), `GET /api/v1/me` 200 |
| Impor di container | BCA `1350672202Oct2026 GALERI.pdf` → `needs_review`, 104 baris (103 pending, 1 skipped, 0 duplikat), selisih `0.00`; commit `{"imported":103,"skipped":1}`; `transactions.total` = 103 |
| Compose | `docker compose -f deploy/compose.yml config -q` dan `… compose.https.yml config -q` exit 0 |
| Dokerfile tunggal | `Containerfile` dihapus (duplikat), `Dockerfile` jadi satu-satunya; `.dockerignore` tidak lagi mengecualikan `docs` (embed `UPGRADE.md`) dan mengecualikan `mobile/`, `desktop/`, `testdata/` dari konteks build |

Belum dikerjakan karena butuh kredensial/kanal yang tidak ada di mesin ini:

- Publikasi image ke `ghcr.io/unsafe6230/bajet:1.0.0` dan `:latest`
  (`docker push` butuh `docker login ghcr.io`); image sudah dibangun dan diuji
  dengan tag tersebut.
- APK rilis bertanda tangan keystore keluarga (APK uji memakai debug keystore);
  keystore tidak disimpan di repo.
- Installer macOS/Windows dari Tauri (hanya Linux yang bisa dibangun di mesin
  ini; `docs/DESKTOP.md` memuat perintahnya).

Deviation: §5 Hygiene / Reason: `verify-hygiene` ditambah `check-migrations-sealed`
dan `scripts/build-app.sh` memakai `-X main.version` (bukan
`internal/bootstrap.buildVersion`) supaya versi, commit, dan tanggal build bisa
dicetak `bajet version`; dua berkas chassis bersama ikut berubah dan
`scripts/chassis.manifest` di-refresh. / Exit: setelah perubahan chassis masuk ke
bonkos/erp, tarik ulang berkas bersama dan buang deviasi ini.

## CI dan pemindaian keamanan (keputusan, 2026-12-13)

- **Tidak ada Forgejo Actions runner.** `vm-infra` memutuskan "tanpa CI runner"
  karena satu `docker build` bisa >1 GB dan mem-OOM seluruh stack di VM 4 GB
  (`infra.md` §1). Karena itu repo ini **tidak** menyimpan
  `.forgejo/workflows/`; workflow yang antre tanpa runner hanya jadi noise.
- **Renovate** dijalankan instance-wide oleh `vm-infra` (cron Senin 07:00,
  `renovate/config.js`, `requireConfig: "optional"`). Repo ini sengaja **tidak**
  punya `renovate.json`: file repo akan menimpa setelan mingguan bersama
  (automerge, batas PR, minimumReleaseAge).
- **Security scan** mingguan `vm-infra` (Semgrep p/default,p/dockerfile,p/ci +
  Gitleaks, Senin 07:30) memindai semua repo termasuk `bajet`. `just verify-full`
  tetap bisa dijalankan lokal: `check-secrets` kini punya `.gitleaks.toml`
  (sebelumnya gagal karena file yang dirujuk tidak pernah ada).
- Hasil pindai `unsafe6230/bajet` setelah perbaikan: **0 temuan**. Sebelumnya 4:
  dua `gha-curl-pipe-shell` (workflow yang lalu dihapus), satu
  `renovate-missing-minimum-release-age` (config repo yang lalu dihapus), dan
  satu false positive `invalid-usage-of-modified-variable` di
  `internal/features/audit/service.go` yang diperbaiki dengan mengganti nama
  hasil (`prepared`) alih-alih mem-shadow parameter.

## Ukuran image (2026-12-13)

| Versi | Uncompressed | Compressed layers | Isi |
| --- | --- | --- | --- |
| awal 1.0.0 | 156 MB | 43.8 MB | distroless `cc` 42.9 MB + `bajet` 70.3 MB + `migrate` 7.6 MB + SPA 1.55 MB |
| sekarang | **117 MB** | **31.0 MB** | distroless `base` 38.2 MB + `libgcc_s.so.1` 0.2 MB + `bajet` 51.2 MB + SPA 1.55 MB |

Yang diubah:

- Runtime pindah dari `gcr.io/distroless/cc-debian13` ke `base-debian13` + satu
  `libgcc_s.so.1` dari builder; `cc` membawa `libstdc++` yang tidak dipakai
  (cgo + Rust hanya butuh libgcc untuk unwinding). Diuji: image berjalan,
  `/health` dan `/ready` hijau, `statement parse` membaca PDF korpus.
- Biner `migrate` dihapus dari image (`APP_AUTO_MIGRATE=true` sudah menjalankan
  migrasi saat start; `just migrate` tetap ada untuk pengembangan).
- Linker diberi `-linkmode=external -extldflags=-Wl,--gc-sections,-O1`:
  arsip statis Rust tidak dibangun dengan `-ffunction-sections`, jadi tanpa
  `--gc-sections` kode yang tak terpakai ikut tertaut. Biner 70.3 → 51.2 MB.
  Diverifikasi dengan `go test -ldflags=… -run Corpus` (12 bank, 41 fixture
  tetap lulus) dan container: `/health`, `/ready`, `statement parse` (termasuk
  password salah vs benar), lalu impor BCA penuh 104 baris → commit 103
  transaksi.
- `go 1.27.5` + `golang:1.27.5-bookworm` (govulncheck menemukan 6 kerentanan
  stdlib `net/http`/`multipart` yang baru ditutup di 1.27.5).

Batas bawah yang realistis: `libpdf_oxide.a` 93 MB (arsip statis Rust) menjadi
51.2 MB biner akhir; `objcopy --strip-debug` hanya menghemat 175 KB karena
arsipnya memang tanpa debug info. `strip` pada biner tidak mengubah apa pun
(sudah `-s -w`). Backend purego (`-shared`, `libpdf_oxide.so` 28.3 MB, biner ~22 MB) sudah
dicoba: modul upstream tidak mengekspos `DocumentEditor`, `PageInfo`, dan
`IsEncrypted()` bermakna dua nilai di jalur purego, padahal pembaca e-statement
memakai ketiganya (termasuk deteksi password). Jadi ditolak karena alasan
fungsional, bukan angka. UPX sengaja tidak dipakai: menambah ~70 MB RSS per proses pada
host yang dibatasi 300 MB, dan menukar ukuran disk dengan memori bukan
tukaran yang benar untuk aplikasi harian. Mengganti mesin PDF adalah satu-
satunya jalan turun drastis (biner ~15 MB), tetapi akan membuang paritas 41
fixture / 12 bank yang sudah diverifikasi.

## Deployment (2026-12-21)

Bajet berjalan di VM yang sama dengan Forgejo, hanya lewat tailnet.

| Item | Nilai |
| --- | --- |
| URL | `https://duit.ts.mrrizkin.com` (Caddy wildcard `*.ts.mrrizkin.com`, DNS-01) |
| Service | `bajet` di `vm-infra/docker-compose.yml` (`267a67c`), image `ghcr.io/unsafe6230/bajet:1.0.1` (`a5f8b103…`), `mem_limit 256m`, `no-new-privileges` |
| Volume | `vm-infra_bajet-data:/data` (SQLite + lampiran + cadangan), ikut `scripts/restic-backup.sh` |
| Env | `APP_BASE_URL=https://duit.ts.mrrizkin.com`, `APP_TRUST_PROXY=true`, `SECURITY_COOKIE_SECURE=true`, `APP_AUTO_MIGRATE=true` |
| Bukti | `/health` → `{"status":"ok","version":"1.0.1"}`; `/ready` → `{"status":"ready","checks":{"database":"ok","sessions":"ok"}}`; container `healthy`; `docker exec bajet /app/bajet version` → `1.0.1 (a5f8b103a95302421137eb67ee4d5ccaa56c1447, 2026-12-13T11:22:41Z)` |

Wizard `/setup` sengaja dibiarkan untuk pemilik akun. Commit infra:
`vm-infra` `325efe5` (service + Caddy + restic), `fb8f985` (hostname `duit`),
dan `267a67c` (image 1.0.1; belum di-push ke `origin/master`).
