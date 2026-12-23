# Standar UI

Berlaku untuk semua layar Bajet (web, Tauri, dan nanti Expo memakai dokumen ini
sebagai acuan perilaku, bukan komponen).

Sumber kebenaran komponen: Nuxt UI 4 (`U*`). Daftar lengkap 125+ komponen ada
di <https://ui.nuxt.com/llms.txt> (atau sitemap Markdown
<https://ui.nuxt.com/sitemap.md>). Sebelum menulis markup, cari komponennya di
MCP Nuxt UI (`https://ui.nuxt.com/mcp`: `search_components`, `get_component`,
`get_example`) atau di template resmi (`list_templates` → repo-nya).

Jangan menumpuk kartu: `UCard` tidak boleh berisi `UCard` lain atau blok visual
kartu (latar `bg-elevated` + sudut membulat) di dalamnya. Di dalam `UCard`, pakai
`USeparator` dan section polos; `UEmpty` di dalam `UCard` wajib
`variant="naked"` agar tidak menampilkan bingkai kartu kedua. 

Tata letak halaman memakai `UDashboardPanel` dengan slot `#header` untuk
navbar/toolbar (termasuk `#toolbar` milik halaman seperti header anggaran) dan
`#body` untuk konten halaman (`overflow-y-auto`). Header, toolbar, sidebar, dan
panel tetap diam; hanya area konten di bawah header yang di-scroll. Jangan
menaruh konten halaman di slot default karena tidak ikut bisa di-scroll.
Area konten utama dibuat full-bleed seperti YNAB: slot `#body`
`UDashboardPanel` wajib memakai `p-0 sm:p-0` (default `sm:p-6` harus dikalahkan
responsifnya), dan pembungkus halaman tidak memakai padding samping (cukup
`py-2`). Tabel/kartu konten menempel ke tepi sidebar dan tepi kanan viewport;
header halaman tetap `px-3 py-2 sm:px-4`. Padding hanya di dalam komponen: sel
tabel `px-2 py-1.5`, panel detail `p-3`; jangan memakai `p-4 sm:p-6` atau
`px-*` di pembungkus halaman. Ruang napas ditempatkan di bagian selain tepi
konten: header halaman `px-4 py-3 sm:px-5`, bar filter `px-4 py-3`, panel kanan
`p-4` dengan header/footer `px-4 py-3`, item akun sidebar `px-2.5 py-2`, dan
kartu mobile `px-3 py-3`.

## 1. Prinsip

1. **Tampilkan, jangan jelaskan.** Angka, label, dan warna cukup. Tidak ada
   paragraf pengantar, tidak ada tooltip yang mengulang label, tidak ada
   onboarding tour.
2. **Satu aksi utama per layar.** Sisanya `variant="ghost"` atau masuk menu baris.
3. **Angka adalah isi.** Rata kanan, `tabular-nums`, satuan di belakang
   (`Rp1.043.912`), tidak pernah lewat `toLocaleString` langsung — selalu
   `lib/money.ts`.
4. **Status punya bentuk, bukan hanya warna.** Kurang = badge `Kurang Rp50.000`,
   lewat = `Lewat Rp50.000`, penuh = centang. Warna hanya penguat.
5. **Edit di tempat.** Nominal dan kategori diubah di baris tabel, bukan di
   halaman form terpisah.

## 2. Tata letak register anggaran

Acuan visual adalah tabel register anggaran: sidebar akun, header bulan + RTA,
tabel pos, dan panel detail. Bahasa tetap Bahasa Indonesia sehari-hari
(lihat `docs/PLAN.md` §13).

- **User menu sidebar**: tombol profil memakai avatar DiceBear **Jonna**
  (`https://api.dicebear.com/11.x/jonna/svg?seed=<username>`) lewat `UUser`
  `:avatar`; menu dropdown berisi `Pengaturan` dan `Perangkat` lalu `Keluar`.
  Ikon roda gigi terpisah di footer sidebar dihapus karena pengaturan sudah ada
  di dropdown.
- **Refleksi** (`/reflect`): menu baru di sidebar, bottom nav mobile, dan
  command palette. Halaman memakai `UChart` Nuxt UI (peer `@tanstack/charts`):
  kartu statistik `Pemasukan`, `Pengeluaran`, `Arus kas bersih`, `Tingkat
  menabung`; chart `donut` rincian pengeluaran bulan terpilih dengan navigasi
  bulan sebelumnya/berikutnya, sakelar `Kelompok`/`Kategori`, total di tengah
  chart, dan daftar rincian di kanan berisi nama, nominal, bar proporsional,
  serta persentase; kartu daftar kanan tinggi tetap (456px) dengan isi
  `overflow-y-auto` sehingga tinggi tidak berubah saat kelompok/pos banyak;
  chart `bar` **Arus kas bulanan** dengan sumbu 12 bulan terakhir (bulan tanpa
  data tetap tampil nol; `Pemasukan` vs `Pengeluaran`), sumbu Y disingkat
  dengan dua desimal (`Rp8,00 jt`, `Rp500,00 rb`, tooltip tetap nominal lengkap;
  suffix satuan dari i18n `money.short*`) beserta rata-rata
  pengeluaran per bulan. Pemilih bulan memakai pola yang
  sama dengan halaman Anggaran: tombol sebelumnya/berikutnya, dropdown 12 bulan
  + tahun sebelumnya/berikutnya + `Bulan ini`, dan `?month=YYYY-MM`.
  Data dihitung dari `activity_minor` negatif pada `monthView` (kelompok/pos
  tersembunyi dan pos pembayaran kartu dilewati); bulan kosong menampilkan
  `UEmpty`.
- **Sidebar gelap** (`AppLayout`) memuat nama anggaran, navigasi utama
  (Anggaran, Transaksi, Refleksi, Impor), lalu daftar akun on-budget dengan total
  saldo dan saldo per akun. Saldo negatif (kartu kredit) memakai pill
  merah. Klik akun membuka register `/transactions?account=<id>`.
- **Sidebar ciut** memakai `UDashboardSidebarCollapse` di header: lebar penuh
  menampilkan merek + tombol ciut, terciut menjadi rail ikon 64px dengan tombol
  tampilkan; `UNavigationMenu` `collapsed` menampilkan ikon + tooltip dan avatar
  footer sejajar tengah dengan ikon. Status ciut disimpan di
  `localStorage` (`UDashboardGroup storage="local"`, id sidebar tetap)
  sehingga bertahan saat pindah halaman dan reload. Saat terciut, ikon Akun
  membuka `UPopover` hover berisi daftar akun + saldo, tombol `Kelola akun`,
  atau aksi `Tambah akun pertama` bila kosong.
- **Akun**: tombol `Kelola akun` di sidebar dihapus; klik header `Akun` atau ikon
  Akun saat terciut membuka `/accounts`. Halaman akun kosong menampilkan
  `UEmpty` dengan aksi `Tambah akun pertama` yang membuka modal tambah akun;
  sidebar juga menyediakan aksi yang sama.
- **Header anggaran** berisi navigasi bulan, kartu RTA (hijau/merah) dengan label
  "Belum dialokasikan", tombol `Alokasikan` (dropdown auto-assign: isi yang
  kurang, salinan bulan lalu, pengeluaran bulan lalu, rata-rata 3 bulan, nolkan
  sisa/alokasi), dan tab filter (`Semua`, `Kurang`, `Sisa`, `Lewat`, `Dilewati`).
- **Urutan kelompok/pos**: setiap kelompok dan pos (kecuali grup pembayaran
  kartu) punya handle drag di kiri nama; drag ke atas/bawah pos lain untuk
  mengubah urutan, dengan garis indikator sebelum/sesudah target. Pos juga bisa
  dipindah ke kelompok lain: drop ke baris pos menyisipkan sebelum/sesudahnya,
  drop ke baris kelompok menaruhnya di awal/akhir kelompok. Grup pembayaran
  kartu menampilkan ikon kunci dan slotnya tidak bergeser saat grup lain
  diurutkan; pos tidak bisa dipindah masuk/keluar grup tersebut. Menu baris
  tetap menyediakan Naikkan/Turunkan urutan sebagai fallback keyboard/mobile.
- **Tabel anggaran** bergaya register: baris kelompok berlatar tipis, baris pos
  dengan nama + petunjuk target (`Kurang RpX` / `Target RpY · bulanan`) +
  `UProgress` tipis, kolom `Dialokasikan` bisa diedit inline, `Terpakai` redup,
  dan `Sisa` memakai `AvailablePill` (hijau = target penuh, kuning = kurang,
  merah = lewat; tanpa target = teks biasa).
- **Panel detail pos** menempel di kanan pada desktop dan slideover di mobile:
  angka Sisa, rincian bulan lalu/dialokasikan/terpakai, kartu Target dengan
  form inline dengan field berbeda per jadwal seperti video: tab `UTabs` 4
  pilihan (mingguan, bulanan, tahunan, khusus; `by_date` lama di backend tidak
  ditampilkan), `Yang dibutuhkan`/`Nominal target`; mingguan memilih hari
  (`USelect` Senin–Minggu), bulanan memilih tanggal (`USelect` hari terakhir
  bulan atau 1–31), tahunan memilih tanggal via `UInputDate`, khusus memilih
  tanggal `UInputDate`, `USwitch` Ulangi, dan `UInputNumber` interval bulan;
  perilaku memakai `USelect` dengan label Bulan/Tahun depan/Saya ingin,
  `Simpan target`/`Batal`. Lalu aksi pindah dana/lewati/atur target, dan
  transaksi terakhir.
- **Register transaksi/akun** punya header nama akun + saldo, kolom
  `Uang keluar` dan `Uang masuk` terpisah di desktop (di mobile digabung jadi
  `Nominal`), ikon status cocok/belum/kunci yang bisa diklik, dan catatan.
- **Daftar akun** satu list penuh (`border-y`, tanpa kartu terpisah per grup)
  dengan dua subjudul di dalamnya: `Akun anggaran` (dipakai sehari-hari dan ikut
  amplop anggaran) dan `Akun pelacak` (KPR/utang, aset, kewajiban; tidak ikut
  amplop anggaran). Istilah `Luar anggaran` sebagai judul kolom dihapus agar
  tidak ambigu.
- **Pengaturan** hanya memuat `Anggota`, `Perangkat`, `Lampiran`, `Aktivitas`,
  `Cadangan`, dan `Preferensi`; halaman `Kategori` dan `Target` sudah dihapus
  (rute `/settings/categories` dan `/settings/targets` → 404). `/settings`
  diarahkan ke `/settings/preferences`; tautan pengaturan di sidebar, palette,
  dan bottom nav mobile memakai `/settings/preferences`.
- **Tambah akun manual (unlinked)**: tombol `Tambah akun` langsung membuka
  modal form tunggal `AddAccountModal` (tanpa langkah linked/unlinked, tanpa
  modal bertumpuk, dan tanpa tombol Kembali). Isinya `Nama akun`, `Jenis akun`
  berupa `USelectMenu` searchable dengan label grup + opsi (`Akun anggaran`:
  Giro, Tabungan, Tunai, E-wallet, Kartu kredit, Limit kredit; `KPR dan utang`: KPR,
  Kredit kendaraan, Kredit pendidikan, Kredit pribadi, Utang medis, Utang lain;
  `Akun pelacak`: Aset (mis. investasi), Kewajiban), dan `Saldo akun saat ini`.
  Petunjuk grup terpilih dan peringatan tanda saldo utang tampil sebagai teks
  redup di bawah field; error validasi (`Wajib diisi`, nominal tidak valid)
  hanya muncul setelah `Simpan` dan langsung hilang saat field diperbaiki.
  `loan`/`tracking` lama tetap dibaca. Saldo utang dimasukkan positif lalu
  disimpan negatif; jenis akun anggaran otomatis `is_on_budget=true`,
  KPR/utang/pelacak `false`. Istilah UI memakai **akun** (bukan rekening):
  `Kelola akun`, `Tambah akun`, `Daftar akun`.
- **Mobile**: navigasi web memakai **bottom navigation** tetap berisi enam tab
  (`Anggaran`, `Transaksi`, `Refleksi`, `Akun`, `Impor`, `Pengaturan`) dengan
  `aria-current`, safe-area bawah, dan `#body` diberi `pb-20 lg:pb-0`; sidebar
  gelap + hamburger disembunyikan di bawah `lg`, topbar mobile berisi merek
  anggaran + cari. Semua tabel data berubah menjadi **list kartu** (`lg:hidden`)
  dan tabel desktop memakai `hidden lg:block`. Setiap baris list memakai
  `SwipeRow`: geser kanan membuka aksi kiri, geser kiri membuka aksi kanan
  (lebar 112px, `touch-pan-y`, klik setelah geser diredam, klik aksi menutup
  baris). Peta aksi: transaksi kanan = tandai/ batalkan cocok, kiri = `Hapus`,
  tap kartu = ubah lengkap; pos anggaran kanan = `Detail` (buka panel), kiri =
  `Sembunyikan`/`Tampilkan`; impor kanan = `Buka`, kiri = `Hapus`; detail impor
  kanan = `Setujui`, kiri = `Lewati`; pengaturan kanan = `Ubah`, kiri = `Hapus`;
  perangkat kanan = `Putar`, kiri = `Cabut`; lampiran kiri = `Hapus`; cadangan
  kanan = `Unduh`, kiri = `Hapus`; aktivitas hanya list baca. Swipe tidak
  menggantikan tombol menu baris, modal konfirmasi tetap dipakai untuk hapus
  akun/impor/lampiran/cadangan.
- **Klik kanan baris anggaran** membuka popover edit di posisi kursor: `UInput`
  nama + `Sembunyikan/Tampilkan`, `Hapus`, `Batal`, `Simpan` (pola sama untuk
  kelompok dan pos). Tombol `Tambah kelompok` di header membuka input inline
  (`UInput` + Enter/Simpan/Batal) dan tombol `+` di baris kelompok membuka baris
  input inline tepat di bawah kelompok; tidak ada modal tambah. Kelompok kosong
  tetap tampil di filter `Semua`. Baris tersembunyi tetap tampil redup dengan
  badge `Tersembunyi` agar bisa ditampilkan lagi. Klik kanan baris transaksi
  membuka `UContextMenu` (`Ubah lengkap`, `Duplikat`, `Tandai cocok/belum cocok`, `Hapus`).
- **Edit transaksi langsung di sel register**: tanggal, penerima, pos, akun,
  catatan, dan uang keluar/masuk/nominal memakai `InlineTextCell` /
  `InlineSelectCell`. Double-click sel (atau Enter keyboard) → input/select
  muncul; `Enter`, blur, atau memilih opsi menyimpan, `Esc` membatalkan. Sel
  kosong tetap bisa diisi. Kolom penerima menerima nama baru: ketik lalu pilih
  opsi `Tambah "..."` atau tekan Enter untuk membuat penerima dan memakainya.
  Sel split (pos/nominal) dan transfer (penerima/pos/akun) read-only inline;
  gunakan `Ubah lengkap` (modal) untuk split/transfer.

Tema mengikuti dokumen Nuxt UI (Sky/Mist, Figtree, Material Symbols, radius
0.25rem, default `MD, Soft`): konfigurasi ada di `vite.config.ts` (`ui.colors`,
`ui.icons`, default varian soft) dan variabel tema ekspor ada di
`resources/css/global.css`. Tidak ada warna kustom/literal di komponen; semua
warna memakai token semantik Nuxt UI (`bg-default`, `bg-elevated`, `text-error`,
`text-warning`, `text-success`, `bg-primary/10`, `UBadge`).

## 2. Peta komponen (wajib)

| Kebutuhan | Komponen |
| --- | --- |
| Shell aplikasi | `UApp` (BaseLayout) |
| Layout beranda | `UDashboardGroup` + `UDashboardSidebar` + `UDashboardPanel` + `UDashboardNavbar` + `UDashboardToolbar` |
| Sidebar/nav | `UNavigationMenu` di dalam `UDashboardSidebar`, `UDashboardSidebarToggle` |
| Konten terpusat (auth, setup) | `UContainer` + `UCard` |
| Tabel data | `DataGrid` untuk register transaksi dan tabel anggaran desktop (`gridId`, seleksi, clipboard, resize kolom, baris bersarang, `#cell-<kolom>` slot) atau `UTable` untuk tabel ringkas lain (`v-model:row-selection`, `#<kolom>-cell` slot, `:loading`) |
| Tab pilihan | `UTabs` (`variant="pill"`, `:content="false"`) |
| Baris kosong | `UEmpty` (icon, title, action; `variant="naked"` bila di dalam `UCard`) |
| Tombol | `UButton` (+ `UFieldGroup` untuk tombol bulan) |
| Input teks/uang | `UInput` (`inputmode="decimal"`, model `string`) |
| Input angka non-uang | `UInputNumber` |
| Tanggal | `UInputDate` |
| Pilih satu dari banyak | `USelectMenu` (`:search-input`, `:filter-fields`) |
| Pilih banyak | `USelectMenu multiple` |
| Form | `UForm` + `UFormField` (`:error`, `#hint`) — validasi zod di `:schema` |
| Modal | `UModal` (`v-model:open`, `#header` `#body` `#footer`, `:dismissible="false"` untuk form kotor) |
| Panel samping (detail pos) | `USlideover` (mobile) / `UCard` (desktop ≥ xl) |
| Menu aksi baris | `UDropdownMenu` |
| Konfirmasi destruktif | `UModal` + `UButton color="error"` yang menyebut apa yang hilang |
| Notifikasi hasil | `useToast()` (`UApp` sudah menyediakan) |
| Error halaman | `UAlert` (inline) / `UError` (404, 500) |
| Badge status | `UBadge` (color + variant `subtle`) |
| Progres target | `UProgress` + label `terkumpul/butuh` |
| Edit cepat baris anggaran (klik kanan) | popover absolut dengan `UInput` + `UButton` |
| Menu klik kanan transaksi | `UContextMenu` |
| Tambah akun manual (unlinked) | `AddAccountModal` (`components/accounts/AddAccountModal.vue`) |
| Jenis & grup akun | `lib/accounts.ts` (`ACCOUNT_KINDS`, `ACCOUNT_TYPE_GROUPS`) |
| List mobile dengan geser aksi | `SwipeRow` (`components/SwipeRow.vue`) |
| Navigasi bottom mobile | `nav` tetap di `AppLayout` + `UButton` (6 tab) |
| Edit transaksi inline | `InlineTextCell`, `InlineSelectCell` |
| Pill sisa pos | `AvailablePill` (`components/budget/AvailablePill.vue`) |
| Daftar akun sidebar | `ul` + `UButton` block di `AppLayout` |
| Tab pengaturan | `UTabs` / `UNavigationMenu orientation="vertical"` |
| Paginasi | `UPagination` (`v-model:page`, `:total`, `:items-per-page`) |
| Cari cepat / command | `UCommandPalette` (`Cmd+K`) |
| Petunjuk shortcut | `UKbd` |
| Ikon | `UIcon` via `lib/icons.ts` (kunci semantik, bukan nama ikon) |
| Anggota | `UUser` / `UAvatarGroup` |
| Import PDF (P5) | `UFileUpload` + `UProgress` |
| Skeleton saat memuat | `USkeleton` (bukan teks "Memuat…") |
| Pohon riwayat undo | `USlideover` + `UndoTree` (`components/undo/UndoTree.vue` + `lib/undoTree.ts`); tombol `UndoButtons` di header halaman |
| Daftar anggaran setelah login | `BudgetsView` (`/`) tanpa sidebar; `UInput` cari + pilihan tampilan kisi (default)/daftar/tabel (`UTable`) yang tersimpan di localStorage |
| Ganti anggaran di dalam anggaran | `UDropdownMenu` selector di header sidebar di sebelah `UDashboardSidebarCollapse`, pola `TeamsMenu` template dashboard Nuxt UI (ikon saja saat ciut); memilih anggaran mengganti `params.budgetId` di path |
| Layout pasca-login | `PostLoginLayout` tanpa sidebar untuk `/budgets` dan `/admin*`; menu Administrasi hanya di sini, bukan di `AppLayout` |
| Hub administrasi | `/admin` menampilkan daftar halaman admin (kisi default/daftar/tabel) sebelum masuk ke `/admin/users` atau `/admin/site` |
| Administrasi pengguna | `AdminView` (`/admin`) khusus admin: daftar cari + modal tambah/ubah/kata sandi |

## 3. Pola wajib

### Tabel anggaran

Tabel anggaran desktop (`BudgetView`) memakai `DataGrid` dengan baris grup dan
pos lewat `getSubRows`; kartu mobile tetap cabang terpisah. Subtotal grup
dihitung di `queries/budget.ts`, bukan di template. Sel Sisa memakai
`AvailablePill`. Pola lengkap ada di bagian Grid data.

### Grid data (`DataGrid`)

`DataGrid` (`components/ui/data-grid/DataGrid.vue`) dipakai untuk register
transaksi dan tabel anggaran desktop; `UTable` tetap untuk tabel ringkas lain.
Slot sel bernama `#cell-<id>` dengan props `{ row, rowId, rowIndex, ... }` (`row`
adalah data baris, bukan `row.original`).

```vue
<DataGrid
  :rows="items"
  :columns="columns"
  :get-row-id="rowId"
  :loading="query.isPending.value"
  :empty-text="t('transaction.none')"
  :aria-label="t('transaction.title')"
  grid-id="transactions"
  sticky-header
  selection-mode="range"
>
  <template #cell-amount="{ row }">
    <InlineTextCell ... />
  </template>
</DataGrid>
```

- `gridId` menyimpan lebar, urutan, pin, dan kolom tersembunyi di localStorage
  (`bajet:data-grid:v1:<gridId>`); `defaultColumnLayout` mengatur awal. Register
  transaksi memakai `gridId="transactions"`, tabel anggaran `gridId="budget"`.
- Baris bersarang memakai `getSubRows` + `expanded` terkontrol
  (`v-model:expanded`, `getRowId`). `BudgetView` memakai `@row-click` untuk
  memilih pos (`{ event, row, rowId, rowIndex }`, target interaktif diabaikan)
  dan `row-class` untuk latar grup, baris tersembunyi/terpilih, serta indikator
  drag (`bajet-reorder-*`).

```vue
<DataGrid
  v-model:expanded="expanded"
  :rows="rows"
  :columns="columns"
  :get-row-id="rowId"
  :get-sub-rows="subRows"
  :loading="view.isPending.value"
  :row-class="rowClass"
  :empty-text="t('common.empty')"
  :aria-label="t('budget.title')"
  :show-default-expander="false"
  grid-id="budget"
  sticky-header
  @row-click="selectRow">
  <template #cell-name="{ row, expanded, toggleExpanded }">...</template>
</DataGrid>
```

- `show-default-expander="false"` mematikan tombol buka/tutup, spacer, dan
  indentasi bawaan agar pemanggil bisa memakai kontrol sendiri (di anggaran:
  `ReorderHandle`, tombol buka/tutup aksesibel, dan indentasi pos). Prop ini
  default `true` untuk pemakai lain.
- Seleksi baris tetap memakai `selection-mode="row"`/`range`; klik baris biasa
  memakai `@row-click` tanpa mengubah mode seleksi.
- `selection-mode="range"` menyalakan seleksi sel dan salin TSV. Sel berisi
  tombol/input tetap interaktif sehingga double-click edit inline dan menu baris
  bekerja; jangan menonaktifkan seleksi global.
- Menu konteks lewat slot `#context-menu` (`row`, `rowId`, `close`,
  `startEdit`), atau bungkus dengan `UContextMenu` dan capture
  `[data-row-id]`; baris grid berupa `div`, bukan `tbody tr`.
- Edit bawaan memakai `editable` + slot sel (`editing`, `draft`,
  `commitEdit`), atau komponen edit inline seperti `InlineTextCell`.
- `loading` menampilkan skeleton, `empty-text` menampilkan `DataGridEmpty`.
  Layar yang punya kartu mobile terpisah tetap memakai cabang `isWide`.
- `fill` membuat DataGrid mengambil sisa tinggi induk dan scroll hanya di dalam
  area baris, sementara header kolom dan footer tetap terlihat. Pasangkan dengan
  `AppLayout fill` (body tidak ikut scroll di desktop) serta induk `flex min-h-0
  flex-1 flex-col`; filter/toolbar halaman dan paginasi menjadi `shrink-0`.
  Register transaksi dan tabel anggaran memakai pola ini agar filter, header
  tabel, dan paginasi diam sementara hanya baris yang bergulir.

### Form dalam modal

```vue
<UModal v-model:open="open" :dismissible="!dirty">
  <template #header><h2 class="text-base font-semibold">{{ t('transaction.new') }}</h2></template>
  <template #body>
    <UForm :schema="schema" :state="state" class="space-y-4" @submit="submit">
      <UFormField :label="t('field.amount')" name="amount" required>
        <UInput v-model="state.amount" inputmode="decimal" autofocus />
      </UFormField>
      <UFormField :label="t('field.account')" name="accountId">
        <USelectMenu v-model="state.accountId" :items="accounts" label-key="name" />
      </UFormField>
    </UForm>
  </template>
  <template #footer>
    <div class="flex w-full justify-end gap-2">
      <UButton variant="ghost" @click="open = false">{{ t('action.cancel') }}</UButton>
      <UButton type="submit" :loading="saving">{{ t('action.save') }}</UButton>
    </div>
  </template>
</UModal>
```

### Riwayat perubahan (undo tree)

- Pohon riwayat dibuka dari tombol `Riwayat` di header halaman/topbar;
  `UndoTree` menampilkan jalur aktif `Kondisi awal` → HEAD dalam satu kolom.
  Cabang non-aktif ditandai tombol chevron bulat primary di baris node induk
  tempat cabang dimulai (tanpa baris chip dan tanpa teks jumlah langkah); edge
  SVG digambar dari titik node induk ke titik node anak (lurus untuk jalur
  aktif, kurva halus untuk cabang yang diindentasi), klik chevron membuka
  subtree bertingkat dengan edge sendiri, klik node memanggil checkout.
- Baris tidak dibungkus card; latar hover hanya muncul saat hover, node aktif
  ditandai ring + badge `Saat ini`.
- Shortcut `Cmd/Ctrl+Z` dan `Shift+Cmd/Ctrl+Z` tidak aktif saat fokus di input,
  textarea, select, atau contenteditable. Toast hasil undo/redo menyediakan aksi
  `Ulangi`/`Batalkan`.

### Umpan balik

- Mutasi sukses yang tidak mengubah fokus: tidak ada toast (angka sudah berubah).
- Mutasi sukses destruktif: toast dengan `actions: [{ label: 'Urungkan', onClick: restore }]`
  selama 5 detik. Tidak ada dialog konfirmasi untuk hapus satu baris.
- Gagal: `UAlert` di atas form (bukan toast) untuk error yang butuh perbaikan;
  toast hanya untuk kegagalan jaringan.

### Keadaan kosong

`UEmpty` dengan satu aksi. Tidak ada ilustrasi copy panjang.

## 4. Larangan (digate `just check-ui`)

- Markup mentah untuk elemen interaktif atau tabular:
  `<table> <thead> <tbody> <tr> <th> <td> <button> <input> <select> <textarea> <dialog>`.
- Warna literal (`#rrggbb`, `rgb()`, `hsl()`) dan kelas warna mentah
  (`bg-white`, `text-gray-500`); warna lewat token tema Nuxt UI (`text-muted`,
  `bg-elevated`, `color="primary|error|warning|success|neutral"`).
- Lebar/tinggi tetap untuk kontainer data (`w-[...px]`) kecuali kolom sempit
  (angka, tanggal).
- Teks UI di luar `i18n/id.ts`.
- `fetch` di komponen; semua lewat `lib/http.ts` + TanStack Query.
- Tiga level `<div>` berturut-turut tanpa alasan layout (pakai `UCard`,
  `UContainer`, `USeparator`).

## 5. Ikon, shortcut, aksesibilitas

- Ikon dari `resources/js/lib/icons.ts`; nama ikon tidak muncul di komponen.
- Shortcut: `/` cari, `n` baru, `j`/`k` baris, `Esc` tutup, `Cmd+K` palette,
  `Cmd+Z` batalkan perubahan terakhir, `Shift+Cmd+Z` ulangi. Semua bisa dimatikan di Preferensi (localStorage
  `bajet.shortcuts`), dan tidak aktif saat fokus di input.
- Satu `<main id="main-content">`; skip link di `BaseLayout`; fokus kembali ke
  pemicu setelah modal/slideover ditutup; `aria-live="polite"` pada angka RTA.
- Kontras ≥ 4.5:1 untuk teks, ≥ 3:1 untuk batas kontrol.

## 6. Verifikasi

```bash
just check-ui        # gate: markup, warna, teks, ikon
just demo-seed       # data untuk dilihat
just dev             # API 8080 + Vite 5173
```

Lalu dengan `playwright-cli`:

```bash
playwright-cli open http://localhost:5173/budget/2026-01
playwright-cli snapshot                # struktur + label terbaca
playwright-cli resize 1440 900         # desktop
playwright-cli resize 390 844          # mobile
```

Yang diperiksa di snapshot, bukan selera: semua kontrol punya nama aksesibel,
angka punya satuan, tidak ada teks "memuat", tabel bisa dioperasikan keyboard,
dan panel detail tidak menutupi tombol simpan.
