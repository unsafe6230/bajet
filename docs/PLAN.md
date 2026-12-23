# Bajet — Rencana Teknis

Status: **draft untuk direview**. Dokumen ini berisi keputusan dan rencana, bukan
status. Setelah fase-fasenya selesai, bagian yang sudah menjadi kode dihapus.

Referensi yang dibaca untuk dokumen ini:

- `../../oss/kinstack` — chassis (Go 1.27 · Fiber v3 · Vue 3 · Nuxt UI · sqlc · goose).
  Inertia dan templ dibuang (A11); yang dipakai adalah konvensi slice, gate, dan
  komponen Vue-nya.
- `../../saas/bonkos/erp` — standar engineering (`PILLARS.md`), `chassis/justfile`,
  `scripts/chassis.env`, `scripts/chassis.manifest`, `docs/MONEY.md`.
- `../../dak/omniscan` — sumber parsing e-statement: `internal/platform/pdfx` (pdf_oxide),
  `internal/features/estatements/{bca,bri,bni,mandiri,permata,cimb,ocbc,danamon,maybank,bjb,kanti,bpddiy}`,
  corpus `testdata/corpus/*`, pola upload 202 + polling di `internal/platform/scanpipe`.

---

## 1. Produk

Aplikasi budgeting **zero-based / envelope** untuk satu rumah tangga
(2+ akun pengguna yang berbagi budget), self-hosted, satu container, data di SQLite.

Satu server, empat target klien (iOS ditahan, arsitekturnya tetap disiapkan):

| Klien | Status | Teknologi | Konsumsi |
| --- | --- | --- | --- |
| Web (PWA) | v1 | Vue 3 SPA + Vue Router + TanStack Query | HTTP JSON `/api/v1` + cookie session |
| Desktop | v2 | **Tauri 2** + UI SPA yang sama (Rust hanya shell) | HTTP JSON `/api/v1` + device token di OS keychain |
| Mobile (Android) | v3, aktif | Expo React Native | HTTP JSON `/api/v1` + device token |
| Mobile (iOS) | hold — target arsitektur, bukan target rilis | Expo React Native | HTTP JSON `/api/v1` + device token |

Non-goals v1: sinkronisasi rekening via open banking, OCR untuk PDF hasil scan,
multi-currency, investasi/tracking portfolio, kolaborasi lintas rumah tangga,
notifikasi push/email.

## 2. Metode budgeting yang diimplementasikan

Metode inilah yang menentukan skema.

- **Ready to Assign (RTA)**: semua pemasukan masuk ke satu kolam, lalu dibagikan ke
  kategori sampai nol. RTA boleh negatif bila assignment melebihi uang.
- **Tiga kolom per kategori per bulan**: `assigned`, `activity`, `available`.
- **Target per kategori**: `set aside another` vs `refill up to`; cadence `weekly`,
  `monthly`, `yearly`, `custom` (sekali / berulang n bulan), `by date`; bisa
  di-*snooze* per bulan.
- **Overspending uniform** (A25): kelebihan belanja — tunai maupun kartu kredit —
  mengurangi RTA bulan berikutnya lewat `deficit`. Tidak ada pemindahan uang
  otomatis ke pos pembayaran kartu.
- **Pembayaran kartu kredit**: transfer dari akun bank ke akun `kind='credit_card'`;
  baris keluar boleh membawa `category_id` (satu-satunya pengecualian aturan
  transfer tanpa kategori), baris masuk tidak. `available` pos pembayaran turun
  karena `activity` baris keluar.
- **Reconciliation**: status transaksi `uncleared | cleared | reconciled`; saldo
  rekonsiliasi disimpan, selisih dibuat sebagai transaksi penyesuaian eksplisit.
- **Rollover**: `available` positif bulan lalu masuk ke bulan ini; `available`
  negatif tidak ikut, melainkan menjadi `deficit` bulan itu.

Model yang menjadi kontrak (satu fungsi murni `budget.Month`):

```
assigned(M,c)  = budget_assignments.amount_minor (0 bila tidak ada baris)
activity(M,c)  = Σ amount transaksi induk (parent_id NULL, deleted_at NULL)
                 di bulan M dengan category_id = c     (keluar negatif, masuk positif)
avail(M,c)     = assigned(M,c) + activity(M,c) + carry(M,c)
carry(M,c)     = max(0, avail(M-1,c))
deficit(M)     = Σ_c max(0, -avail(M,c))
RTA(M)         = Σ inflow(m ≤ M) − Σ assigned(m ≤ M, c) − Σ deficit(m < M)
inflow(m)      = Σ amount transaksi induk positif di bulan m pada akun on-budget,
                 category_id NULL, dan bukan transfer ke akun on-budget
```

Identitas yang diuji properti dan simulasi: `RTA(M) + Σ_c avail(M,c)` sama dengan
saldo akun on-budget, dikurangi pembayaran kartu kumulatif (baris keluar
berkategori yang masuk ke akun kartu). Identitas versi `+ Σ deficit(m < M)`
tidak dipakai karena menghitung deficit dua kali pada bulan setelah overspending.

Bulan mengikuti `budget.timezone` (`Asia/Jakarta` default), bukan jam server.

## 3. Keputusan arsitektur

| # | Keputusan | Alasan | Konsekuensi |
| --- | --- | --- | --- |
| A1 | Fork `kinstack`, adopsi `chassis/` + `PILLARS.md` dari `bonkos/erp` | chassis dan gate sudah terbukti; jangan menulis ulang | identitas aplikasi hanya di `scripts/chassis.env` (`CHASSIS_SLUG=bajet`, `CHASSIS_MODULE=bajet`) |
| A2 | **SQLite** (modernc.org/sqlite, pure Go) + `database/sql` | satu image, tanpa layanan eksternal, backup = satu file | tidak ada `pgx`, `lib/pq`, `NUMERIC`, `FOR UPDATE`, advisory lock, `jsonb` |
| A3 | **sqlc engine `sqlite`**, satu `db/schema.sql` dirender dari goose | PILLARS §5: semua SQL digenerate | semua `queries.sql` Postgres harus ditulis ulang; butuh spike §11-1 |
| A4 | goose tetap dipakai (`cmd/migrate`, `cmd/seal`, `cmd/schema`) dengan dialek `sqlite3` | gate `migrations-seal` dan `check-sqlc` tetap berlaku | migrasi harus SQLite-native; tidak boleh `ALTER ... DROP COLUMN` sebelum 3.35 (kita ≥ 3.50) |
| A5 | Auto-migrate saat boot (`APP_AUTO_MIGRATE=true`), `bajet migrate up` tetap ada | self-host satu container tidak boleh butuh init container | migrasi harus idempoten dan aman di tengah request mati |
| A6 | Hapus: Postgres, Valkey, RustFS/S3, Gotenberg, SMTP/email, OAuth, SAML, TOTP/2FA | semuanya layanan/permukaan yang tidak dipakai produk ini | `go.mod` turun ~60 baris; `config/` turun 6 seksi |
| A7 | Session store SQLite (`fiber.Storage` ~80 baris di `internal/platform/sessionstore`) | session harus selamat dari restart, tanpa Valkey | satu penulis; pakai satu koneksi tulis |
| A8 | Lampiran (PDF statement) di disk `DATA_DIR/attachments/`, metadata di DB | streaming file, DB tetap kecil | backup butuh DB + direktori; sediakan `bajet backup` |
| A9 | Auth: username+password (argon2id, `platform/password` dari chassis) + **passkey** (WebAuthn) untuk web & desktop (Tauri WebView = browser context); **device token** untuk Expo | tanpa OAuth; passkey jalan di WebView, tidak di GPUI (karena itu GPUI dibuang) | token disimpan sebagai hash, per-device, bisa dicabut |
| A10 | Otorisasi: `platform/access` kecil (`Authenticated`, `Admin`, `BudgetRole`) menggantikan `platform/authz` + tabel role/permission | 2 pengguna, bukan multi-tenant enterprise; ~2.500 baris kode chassis tidak terpakai | **deviasi PILLARS §11** (routePolicy → permission code) dicatat di PILLARS |
| A11 | **SPA, tanpa Inertia**: Vue 3 + Vue Router + TanStack Query; satu-satunya permukaan data adalah `/api/v1` | web, desktop, mobile memakai kontrak yang sama; PWA/offline butuh cache di klien, bukan props server | `platform/inertia`, `resources/views` (templ), adapter Vite-Go dihapus; auth web = cookie httpOnly + CSRF, native = bearer |
| A12 | `api/openapi.yaml` sebagai kontrak transport; klien TS & Rust digenerate | satu definisi untuk 3 klien | gate `just check-api` (lihat §9) |
| A13 | Uang = `*_minor INTEGER` (rupiah × 100), string di wire, `platform/money` | `docs/MONEY.md` bonkos; float dilarang | parser statement mengembalikan teks nominal, konversi di boundary |
| A14 | Waktu = `TEXT` RFC3339 UTC (`*_at`), clock diinjeksi | SQLite tidak punya tipe waktu; determinisme | semua insert lewat service, bukan `CURRENT_TIMESTAMP` |
| A15 | PDF: `pdfx` (pdf_oxide, cgo) + `pdfcpu` untuk dekripsi, disalin dari omniscan | sudah punya parser 12 bank + corpus parity | build butuh cgo + Rust static lib; image builder bukan distroless-static |
| A16 | Parser statement berjalan **di server saja** | satu implementasi, desktop/mobile tidak mengirim PDF ke pihak lain | desktop cukup upload multipart |
| A17 | Desktop = **Tauri 2** di dalam repo ini (`desktop/`), memuat build SPA yang sama | 95% UI dipakai ulang; Rust hanya untuk keychain, file dialog, updater, window | tidak ada UI kedua yang harus dijaga; hanya Expo (RN) yang menulis UI sendiri |
| A18 | **Tidak ada linked account / bank sync**. Semua transaksi datang dari input manual atau import PDF | agregasi bank menambah vendor, kredensial, dan mode gagal yang tidak sepadan | tidak ada tabel kredensial bank; `statement_imports` adalah satu-satunya jalur masuk non-manual |
| A19 | Kartu kredit masuk v1 (float, pembayaran, overspending non-tunai → utang) | ini bagian metode yang tidak bisa ditunda tanpa membuat saldo salah | butuh kategori pembayaran per kartu dan dua aturan overspending (§2) |
| A20 | Split transaksi dan transaksi terjadwal masuk v1 | keduanya murah sekarang, mahal sebagai migrasi data nanti | `transactions.parent_id` + tabel `schedules`, satu tabel `transaction_splits` |
| A21 | PDF statement disimpan selamanya; UI menyediakan hapus satu / beberapa / semua | self-hosted, arsip = fitur, bukan beban | `attachments/` masuk `bajet backup`; hapus = hapus file + metadata |
| A22 | Bahasa Indonesia default dengan istilah sehari-hari (§13) | metode ini gagal dipakai kalau istilahnya harus dipelajari dulu | katalog `en` dipertahankan di `resources/js/i18n/en`, tapi tidak diprioritaskan |
| A23 | Repo privat di Forgejo (`ssh://git@forgejo:2222/mrrizkin/bajet`); artefak besar di `artifacts/` dan di-`.gitignore` | berkas besar tidak boleh masuk git | tetap lokal di `artifacts/` |
| A24 | Mesin bulan adalah fungsi murni `budget.Month(MonthInput)`; repository mengumpulkan data mentah, handler tidak menghitung | satu tempat untuk RTA, rollover, target, snooze, dan kartu; properti bisa diuji tanpa DB | query hanya membaca baris, tidak ada saldo tersimpan yang bisa melenceng |
| A25 | Overspending uniform: kelebihan belanja tunai dan kartu sama-sama menjadi `deficit` bulan itu dan mengurangi RTA bulan berikutnya; tidak ada auto-move ke pos kartu. Pembayaran kartu = transfer berkategori dari bank ke kartu | metode tetap konsisten untuk kedua jenis uang tanpa tabel pos tersembunyi | `deficit` dihitung ulang dari ledger; pos pembayaran hanya turun lewat `activity` baris keluar |

Deviasi yang harus ditulis di `PILLARS.md` saat implementasi:

1. §11 — `platform/authz` diganti `platform/access` + membership per budget.
2. §5 — nominal uang melewati `float64` **hanya di dalam parser PDF** (warisan
   omniscan); dikonversi dari teks nominal ke `minor` di boundary dan dijaga
   pemeriksaan aritmetika statement (opening + kredit − debit = closing).
3. §5 — SQL tidak seluruhnya `sqlc`: `VACUUM INTO` (backup) dan DDL migrasi
   dijalankan langsung.

## 4. Delta terhadap chassis

| Komponen kinstack | Bajet | Catatan |
| --- | --- | --- |
| `platform/database` (pgx pool) | SQLite: satu koneksi tulis, `busy_timeout=5000`, `journal_mode=WAL`, `foreign_keys=on`, `synchronous=NORMAL` | `SetMaxOpenConns(1)` untuk penulis; reader lewat koneksi yang sama sampai terbukti perlu dua pool |
| `config/database.go` | `DB_PATH` + `DATA_DIR` | validasi: direktori ada & bisa ditulis, file DB tidak boleh di tmpfs |
| `config/valkey.go`, `rustfs.go`, `email.go`, `oauth`, `saml`, `totp` | dihapus | |
| `platform/inertia`, `resources/views` (templ), `vite-go` | dihapus | SPA hasil Vite di-embed ke binary Go (`internal/web`); Fiber hanya menyajikan `/` dan file aset yang ada (tanpa fallback path karena router memakai hash) |
| `resources/js/pages/*` (Inertia, `defineOptions({layout})`) | `resources/js/routes/*` (Vue Router) + `resources/js/queries/*` (TanStack Query) | |
| `features/apitoken` | dipertahankan, diubah menjadi **device token** (`name`, `platform`, `last_used_at`, `revoked_at`, scopes) | dipakai desktop/mobile |
| `features/users`, `profile`, `passkeys`, `audit`, `system` | dipertahankan, disederhanakan | hapus 2FA, invite email, override permission |
| `features/media`, `notifications` | dihapus | lampiran masuk slice `statement` |
| `platform/pdf` (Gotenberg) | dihapus | tidak ada dokumen server-side yang perlu dirender |
| `resources/js/pages/{access,media,notifications,apitoken}` | diganti `{budget,accounts,transactions,import,settings,devices}` | |
| Dockerfile | dua stage: bun → go (cgo, pdf_oxide install) → `gcr.io/distroless/cc-debian13` | bukan `static` karena cgo |
| `deploy/compose.yml` | satu service + satu volume `/data` | tanpa `depends_on` |

Ukuran target: image runtime < 120 MB, RSS idle < 80 MB, `docker run` pertama
langsung membuka halaman setup.

## 5. Skema data

Semua tabel: `id INTEGER PRIMARY KEY`, `public_id TEXT UNIQUE` untuk handle
eksternal, `created_at`/`updated_at TEXT`, FK `ON DELETE` eksplisit, `CHECK`
untuk setiap enum. Nama kolom uang berakhiran `_minor`, waktu `_at`, bulan
`_month` (`YYYY-MM`), tanggal `_date` (`YYYY-MM-DD`).

```text
users              id, public_id, username UNIQUE(lower), display_name, password_hash,
                   is_admin, is_active, locale, last_login_at, created_at, updated_at, deleted_at
user_sessions      id, public_id, user_id, session_id UNIQUE, ip, user_agent,
                   created_at, last_seen_at, revoked_at
auth_passkeys      id, user_id, credential_id BLOB UNIQUE, name, credential_json, created_at, last_used_at
device_tokens      id, public_id, user_id, name, platform, token_hash UNIQUE,
                   scopes, created_at, last_used_at, revoked_at

budgets            id, public_id, name, currency, timezone, first_month,
                   created_by, created_at, updated_at
budget_members     budget_id, user_id, role CHECK('owner','member'), created_at
                   PRIMARY KEY (budget_id, user_id)

accounts           id, public_id, budget_id, name, kind CHECK('checking','savings','cash','e_wallet',
                   'credit_card','line_of_credit','mortgage','auto_loan','student_loan',
                   'personal_loan','medical_debt','other_debt','asset','liability',
                   'loan','tracking'), opening_balance_minor, payment_category_id,
                   is_on_budget, is_closed, sort_order, created_at, updated_at
category_groups    id, public_id, budget_id, name, sort_order, is_hidden
categories         id, public_id, budget_id, group_id, name, sort_order, is_hidden,
                   is_deleted, created_at, updated_at
category_targets   id, category_id, cadence CHECK('weekly','monthly','yearly','custom','by_date'),
                   behavior CHECK('set_aside','refill','have_balance'), amount_minor,
                   due_day, due_month, due_date, repeat_months, start_month, end_month,
                   created_at, updated_at        -- satu target aktif per kategori
target_snoozes     category_id, month, created_at   PRIMARY KEY (category_id, month)
undo_nodes         id, public_id, budget_id, parent_id, actor_user_id, action, label_key,
                   label_params, target, inverse_patch, forward_patch, schema_version,
                   depth, created_at
undo_heads         budget_id PRIMARY KEY, head_node_id, redo_child_id, updated_at, updated_by

payees             id, public_id, budget_id, name UNIQUE(budget_id, lower), last_category_id,
                   ignored, created_at, updated_at
transactions       id, public_id, budget_id, account_id, payee_id, category_id NULL,
                   occurred_on DATE, amount_minor, memo, state CHECK('uncleared','cleared','reconciled'),
                   source CHECK('manual','import','scheduled','adjustment'),
                   transfer_group_id, parent_id, import_row_id, created_by,
                   created_at, updated_at, deleted_at
budget_assignments budget_id, month, category_id, amount_minor, updated_at
                   PRIMARY KEY (budget_id, month, category_id)
reconciliations    id, public_id, account_id, reconciled_on, statement_balance_minor,
                   adjustment_transaction_id, created_at

statement_imports  id, public_id, budget_id, account_id, filename, stored_path,
                   sha256, bytes, page_count, password_used INTEGER,
                   bank_profile, detected_at, period_start, period_end,
                   opening_balance_minor, closing_balance_minor,
                   state CHECK('uploaded','parsing','needs_review','committed','failed','discarded'),
                   error_code, error_detail, created_by, created_at, committed_at
statement_rows     id, import_id, ordinal, occurred_on, description_raw, amount_minor,
                   balance_after_minor, direction CHECK('credit','debit'),
                   status CHECK('pending','accepted','skipped','duplicate','edited'),
                   transaction_id NULL, dedupe_hash,
                   suggested_category_id, suggested_payee_name
```

Indeks minimal: `transactions(budget_id, occurred_on)`, `transactions(account_id, occurred_on)`,
`transactions(import_row_id)`, `budget_assignments(budget_id, month)`, `budget_assignments(category_id)`,
`category_targets(category_id)`,
`budget_members(user_id)`, `statement_rows(import_id, ordinal)`.

Aturan integritas yang diuji:

- `transactions.amount_minor != 0`; `transfer_group_id` selalu berpasangan (2 baris,
  beda akun, jumlah 0).
- Transaksi dengan `category_id` NULL hanya boleh inflow (RTA) atau transfer.
- `budget_assignments.month >= budgets.first_month`.
- Baris statement yang `accepted` wajib punya `transaction_id`.

## 6. Slice & rute

Slice baru (mengikuti bentuk kanonik `handler.go · service.go · repository.go ·
repository_sql.go · repository_mem.go · dto.go · errors.go · queries.sql`):

| Slice | Isi |
| --- | --- |
| `setup` | wizard pertama kali: buat admin, budget, akun awal; 404 setelah ada user |
| `budget` | bulan, RTA, assign, pindah uang, snooze, target, ringkasan kategori |
| `accounts` | CRUD akun, saldo, rekonsiliasi |
| `transactions` | CRUD, transfer, split (P2), filter, pencarian |
| `payees` | CRUD, auto-kategori dari riwayat |
| `statement` | upload → parse → review → commit, profil bank, dedupe |
| `devices` | device token untuk desktop/mobile |
| `undo` | pohon undo/redo per anggaran: snapshot patch, checkout cabang, batas 500 node; impor dikecualikan |
| `export` | CSV/JSON seluruh budget (portabilitas, wajib untuk self-host) |

Slice chassis yang dipertahankan: `auth`, `passkeys`, `users`, `profile`, `audit`, `system`.

Rute SPA (`vue-router`, history mode): `/setup`, `/login`, `/`, `/admin`, `/admin/users`, `/admin/site`, `/:budgetId/budget/:month`,
`/accounts`, `/accounts/:id`, `/transactions`, `/import`, `/import/:id`,
`/settings/{budget,categories,targets,members,devices,backup}`. Guard rute
memakai `GET /api/v1/me`; tidak ada halaman yang dirender server.

API v1 adalah satu-satunya permukaan data untuk ketiga klien:

```
POST   /api/v1/auth/login              web: set cookie · native: terbitkan device token
POST   /api/v1/auth/logout             cabut sesi / token
GET    /api/v1/me
POST   /api/v1/auth/passkeys/{begin,finish}
GET    /api/v1/budgets
GET    /api/v1/budgets/:id/months/:month
POST   /api/v1/budgets/:id/months/:month/assignments
GET    /api/v1/budgets/:id/accounts
GET    /api/v1/budgets/:id/transactions?since=&page=&per_page=
POST   /api/v1/budgets/:id/transactions
GET    /api/v1/budgets/:id/payees | /categories | /targets
POST   /api/v1/imports                 multipart: file, account_id, password?
GET    /api/v1/imports/:id             status + rows (poll 202)
PATCH  /api/v1/imports/:id/rows        terima/skip/ubah kategori
POST   /api/v1/imports/:id/commit
GET    /api/v1/budgets/:id/undo
POST   /api/v1/budgets/:id/undo | /undo/redo | /undo/checkout
POST   /api/v1/users/{public_id}/admin
GET    /api/v1/sync?since=<cursor>     (P7, untuk delta)
```

Konvensi wire: `snake_case`, uang sebagai string (`"150000.00"`), tanggal
`YYYY-MM-DD`, waktu RFC3339, ID = `public_id`, error `{code, message, field?}`,
list selalu punya `{items, page:{page, per_page, total, has_next}}`.

## 7. Pipeline import e-statement

Menyalin arsitektur omniscan, ditambah persistensi dan review.

```
upload (multipart, max 16 MB, .pdf)
  → simpan ke DATA_DIR/attachments/<sha256>.pdf  (idempoten per sha256)
  → state=parsing (job di goroutine terbatas, 2 konkuren)
      → pdfx.ExtractBytes(data, password, tolerance)        [pdf_oxide]
        · ErrPasswordRequired / ErrPasswordIncorrect        → 422 dengan kode jelas
        · terenkripsi owner-password                        → dekripsi pdfcpu lalu ulang
      → detect(): aturan "halaman 1 menyebut bank X" → pilih parser
      → parser bank → Statement{info, opening, closing, []Transaction}
      → validasi aritmetika: opening + Σcredit − Σdebit == closing
        · gagal → state=failed, error_code=balance_mismatch (tidak boleh di-commit)
      → simpan statement_rows (dedupe_hash per baris)
      → state=needs_review
  → UI review: baris per baris, saran kategori dari (payee, riwayat),
    tandai duplikat terhadap transaksi manual ±3 hari nominal sama,
    bulk accept, edit kategori
  → commit (satu transaksi DB): buat transaksi, set import_row.transaction_id,
    state=committed, catat saldo awal bila akun baru
```

Detail yang menentukan:

- **Parser bank = paket terpisah** per bank, salinan omniscan, dengan corpus
  `.pdf` + `.expected.json` ikut disalin ke `testdata/corpus/<bank>/`. Test
  parity lama menjadi regression test kita.
- **Deteksi bank** memakai teks halaman 1 (bukan nama file), dengan daftar aturan
  per bank; kalau ambigu, user memilih profil secara eksplisit.
- **Nominal**: parser menghasilkan teks nominal (`AmountText`) di samping
  `float64` warisan; boundary mengubah teks → `money.Amount` dan menolak > 2
  desimal. Ini yang menghapus float dari jalur uang.
- **Dedupe**: `sha256(account|date|amount|description_normalized|balance_after)`
  untuk import yang sama; untuk import berikutnya, cocokkan dengan transaksi
  yang sudah ada (`account`, `amount`, `date ± 3 hari`, deskripsi mirip) dan
  tandai `duplicate` (default tidak dipilih).
- **Password PDF** tidak disimpan. Hanya `password_used BOOLEAN`.
- **Retensi**: PDF disimpan (untuk audit & re-parse). `settings/backup` punya
  tombol hapus lampiran > N bulan.

Bank yang ikut di porting (urutan prioritas ditentukan user, §12):
BCA, Mandiri, BRI, BNI, Permata, CIMB, OCBC, Danamon, Maybank, BJB, Kanti, BPD DIY.

## 8. Klien

### Web (v1) — Vue SPA + PWA
Vue 3 + Vue Router + TanStack Query + Nuxt UI. Tidak ada Inertia.

- **Server state** sepenuhnya TanStack Query (`queries/budget.ts`, `queries/transactions.ts`);
  kunci query `['budget', monthId]`, invalidasi setelah mutasi. Tidak ada store global:
  state yang tersisa hanya UI (bulan aktif, filter, dialog) di `ref` per halaman.
- **PWA**: service worker (vite-plugin-pwa) meng-cache shell + aset; data dibaca dari
  cache TanStack Query (`staleTime` pendek, `gcTime` panjang) sehingga bulan yang
  sudah dibuka tetap terbaca offline.
- **Offline tulis**: mutasi optimistik + antrean (`persistQueryClient`), dikirim ulang
  saat online; konflik diselesaikan server-wins dengan toast, bukan dialog.
- Layar utama `/budget/:month` berupa tabel register: kiri grup + pos, kanan panel detail
  pos. Tiga kolom `dialokasikan · terpakai · sisa`. Edit nominal inline (klik angka),
  `Enter` simpan, `Esc` batal, `Cmd+Z` batalkan lewat toast.
- Kontrak zod di `resources/js/lib/contracts/*` dibangkitkan dari `api/openapi.yaml`
  (`just api-generate`), bukan ditulis tangan.
- A11y: satu `<main>`, skip link, focus terlihat, `prefers-reduced-motion`, angka
  `font-variant-numeric: tabular-nums`.

### Desktop — Tauri 2 (v2, `desktop/` di repo ini)
Desktop adalah **shell**, bukan aplikasi kedua. UI yang dimuat adalah build SPA
yang sama dengan web (`internal/web/public/`), dibungkus Tauri.

```
desktop/            src-tauri/ (Rust, tipis) + build SPA yang sama
  src-tauri/src     commands: simpan/ambil token dari OS keychain, file dialog PDF,
                    deep link pairing, updater; tanpa logika bisnis
```

- Tidak ada komponen UI baru. Perbedaan web vs desktop ditekan ke dua tempat:
  `lib/platform.ts` (deteksi `window.__TAURI__`) dan satu provider auth
  (`cookie` di web, `bearer` + keychain di desktop).
- Passkey berjalan karena WebView punya WebAuthn; tidak perlu alur login khusus.
- File PDF dipilih lewat `tauri-plugin-dialog`, dibaca, lalu di-`POST` multipart ke
  server — tidak ada parsing di klien.
- Update: `tauri-plugin-updater` menunjuk rilis di Forgejo; build ditandatangani.
- Target: macOS (universal), Linux (AppImage), Windows (MSI). Tauri 2 stabil;
  risiko jauh lebih kecil dari GPUI dan tidak ada UI baru untuk ditulis.
- Keyboard shortcut tetap sama dengan web; tidak ada shortcut eksklusif desktop.

### Mobile — Expo React Native (v3, Android aktif · iOS hold)
Mobile adalah target rilis, bukan rencana jauh: Android dibangun lebih dulu,
iOS ditahan hanya karena tooling/akun Apple, bukan karena arsitektur. Karena itu
`/api/v1` harus selesai dan stabil sebelum P9 dimulai, dan aturan berikut
mengikat sejak P6:

- API versioned, JSON stabil, upload multipart, token per-device, pagination
  yang sama dengan desktop.
- Tidak ada asumsi cookie/Inertia di `/api/v1`; tidak ada endpoint yang
  mengembalikan HTML.
- Passkey: Android lewat Credential Manager (`react-native-passkey`), iOS nanti
  lewat ASAuthorization. Login password → device token tetap ada sebagai jalur
  utama dan jalur pemulihan.
- Uang dan tanggal dibaca dari string API, tidak pernah `number` mentah untuk
  nominal.
- Satu paket kode (`bajet-mobile`) untuk kedua platform; tidak ada fork iOS.

## 9. Gate

`just verify` mengikuti chassis bonkos (verify-frontend / verify-go / verify-hygiene),
ditambah gate baru:

| Gate | Menentukan |
| --- | --- |
| `check-api` | `api/openapi.yaml` valid, dan setiap respons `/api/v1` di contract test cocok dengan spec (`kin-openapi` middleware hanya di test) |
| `check-money` | migrasi: tidak ada kolom bernuansa uang bertipe float; `internal/**/sqlc/*.go` tidak boleh punya field `*Minor int64` (harus `money.Amount`) — menyalin `db/migrations/schema_integrity_test.go` bonkos |
| `check-statements` | corpus: setiap fixture `.pdf` menghasilkan JSON identik dengan `.expected.json` (parity omniscan dipertahankan) |
| `check-sqlite` | DSN memuat `journal_mode(WAL)` dan `busy_timeout`; tidak ada `time.Now` di feature code (sudah ada di `check-determinism`) |
| `check-slice-layout` | bentuk slice kanonik (sudah ada) |

Test yang wajib ada per fase:

- Properti (`testing/quick`): `available` tidak pernah "menghilang" — jumlah
  `available` semua kategori + RTA == total saldo akun on-budget, untuk sembarang
  urutan operasi assign/transaksi/transfer.
- Simulasi (`dstsim`, pola `apitoken`, sudah dipakai chassis): assign + belanja +
  rollover bulan, dengan clock simulasi, invariant di atas dicek setiap operasi.
- Fuzz: parser deteksi bank dan parser nominal (`money.Parse`).
- Contract: OpenAPI vs handler.
- Golden: corpus statement.

## 10. Fase

Setiap fase berakhir dengan `just verify` hijau dan bisa di-`docker run`.

| Fase | Isi | Kriteria selesai |
| --- | --- | --- |
| **P0** | Fork kinstack → `bajet`; chassis bonkos; hapus Postgres/Valkey/RustFS/Gotenberg/SMTP/OAuth/SAML/2FA/Inertia/templ; SQLite + goose + sqlc sqlite; session store SQLite; `/api/v1` + OpenAPI + device token + `check-api`; shell SPA; Dockerfile cgo | image jalan, `docker run` → `/setup`, `just verify` hijau, `check-money` + `check-api` ada |
| **P1** | `users`, `auth`, `passkeys`, `profile`, `audit`, `system` diadaptasi; `platform/access`; budget + membership; wizard setup; tanpa signup publik; CLI `bajet user add/passwd` | 2 akun berbagi 1 budget; passkey login; tidak ada rute yang bocor lintas budget (test) |
| **P2** | akun, kategori, grup, payee, transaksi, transfer, saldo, rekonsiliasi | input manual lengkap; saldo akun = opening + Σ transaksi (test) |
| **P3** | mesin bulan: assignment, RTA, target (semua cadence), snooze, rollover, kartu kredit | invariant §2 lulus properti + simulasi |
| **P4** | UI budget (tabel 3 kolom, panel kategori), transaksi, akun, rekonsiliasi; i18n id/en | alur harian: catat transaksi < 10 detik; axe bersih untuk halaman utama |
| **P5** | import: porting `pdfx` + **12 parser bank** + corpus; upload/poll/review/commit; deteksi bank; dedupe; hapus lampiran (satu/beberapa/semua) | seluruh corpus lulus; commit idempoten; statement bersaldo tidak cocok ditolak |
| **P6** | pairing perangkat lewat browser, scopes, rotasi token; audit akses | desktop bisa login tanpa mengetik password berulang |
| **P7** | Desktop Tauri 2: shell SPA, keychain token, file dialog, updater; build macOS/Windows/Linux | installer ketiga OS dari satu build SPA; tidak ada komponen UI baru |
| **P8** | operasi: `bajet backup` (`VACUUM INTO` + tar lampiran), `bajet restore`, export CSV/JSON, upgrade notes, seed demo | backup → restore di mesin lain menghasilkan data identik |
| **P9** | Mobile Expo (Android rilis, iOS menyusul): login device token, budget bulan, transaksi, upload statement, review import. **Status: selesai di working tree, belum di-commit.** | APK bisa dipakai harian untuk mencatat transaksi; kode iOS tidak di-fork
| **P30** | Drag-and-drop urutan kelompok/pos; grup pembayaran kartu otomatis terkunci di slotnya (tidak harus paling bawah) | urutan tersimpan atomik + undo, grup kredit tidak bisa dipindah/diubah urutannya, tes backend + util frontend hijau
| **P32a** | Pengingat umum per anggaran (recurrence, biaya perkiraan, pos terkait) + halaman kalender minggu/bulan/tahun | CRUD/complete + undo, occurrence akhir bulan/kabisat, kalender menggabungkan pengingat & jadwal, tes backend + kontrak + frontend hijau; notifikasi & rutinitas ditahan
| **P32b** | Login pihak ketiga (OIDC, Google, Apple) dengan goth + pengaturan admin untuk registrasi publik | konfigurasi provider tersimpan di DB tanpa membocorkan secret, callback state tervalidasi, registrasi publik bisa dibuka/ditutup, tes backend + kontrak + frontend hijau
| **P33** | DataGrid komposit: fondasi, tata letak/kolom (resize, pin, urut, sembunyi), seleksi + clipboard, edit inline + menu konteks, baris bersarang + urut ulang, virtualisasi + mode server manual; migrasi register Transaksi dan tabel anggaran desktop | lebar/urutan/pin/sembunyi tersimpan per `gridId`, seleksi sel/baris/rentang + salin TSV, edit inline + validasi, menu konteks, baris bersarang + drag urut, virtualisasi tinggi tetap, paginasi manual milik pemanggil; tes util frontend + type-check + gate hijau; `UTable` tetap untuk tabel ringkas lain dan kartu mobile tidak berubah

## 11. Spike yang harus selesai sebelum fase terkait

1. **sqlc + SQLite + modernc + goose** (sebelum P0 selesai): satu slice probe
   (`accounts`) dengan `TIMESTAMP`/`TEXT`, `emit_prepared_queries`, `RETURNING`,
   `ON CONFLICT DO UPDATE`, `LIMIT/OFFSET`, dan `go_type` override `*_minor` →
   `money.Amount`. Exit: `just sqlc-generate` bersih dan test repository lulus.
2. **pdf_oxide di container** (sebelum P5) — **selesai untuk `linux/amd64`,
   `linux/arm64` belum terbukti** (P5a, 2026-12-13). `Dockerfile` menjalankan
   `go run github.com/yfedoseev/pdf_oxide/go/cmd/install -write-flags` di stage
   Go sebelum `go build`. Bukti: `docker build --platform linux/amd64` 307 s,
   image 154 MB, binary 67 MB, `ldd` hanya `libm/libgcc_s/libc` (tidak ada
   `libpdf_oxide.so`), dan
   `docker run --rm -v "$PWD/testdata/corpus:/testdata/corpus:ro"
   --entrypoint /app/bajet bajet:p5a statement parse
   '/testdata/corpus/bca/1350672202Oct2026 GALERI.pdf'`
   mencetak `row_count` 104 dari PDF ber-owner-password.
   arm64 ditolak sebagai bukti: mesin ini tidak punya binfmt/qemu-aarch64
   (`/proc/sys/fs/binfmt_misc` kosong), jadi `RUN go run` pada base arm64 akan
   berhenti dengan `exec format error`, bukan membuktikan apa pun. Installer
   memilih arsip dari `GOOS/GOARCH` builder, jadi build arm64 di runner arm64
   memakai jalur yang sama.
3. **Kunci tulis SQLite** (sebelum P3): dua request assign bersamaan; ukur
   `SQLITE_BUSY`. Exit: tidak ada 500, retry `busy_timeout` cukup, atau putuskan
   antrean tulis tunggal di Go.
4. **pdfcpu dekripsi** (sebelum P5) — **selesai** (P5a). `pdfx.ExtractBytes`
   memakai `ErrPasswordRequired`/`ErrPasswordIncorrect`; CLI memetakannya ke
   exit 3/4 dan kode `password_required`/`password_incorrect`. Fixture Mandiri
   `ConsolidatedStatement_...pdf` tanpa password → exit 3, password salah →
   exit 4, password benar (`28121985`) → dekripsi lolos dan parser membaca 402
   baris; CLI lalu keluar 8 `balance_mismatch` karena fixture itu ada di daftar
   xfail aritmetika. Fixture BCA ber-owner-password
   (`1350672202Oct2026 GALERI.pdf`) terbaca tanpa password di container
   (`TestCommittedOwnerPasswordStatementParses` + `docker run` di atas).
5. **Tauri 2 di tiga OS** (sebelum P7): shell memuat build SPA, keychain, file
   dialog. Exit: daftar batasan WebView per OS ditulis (cookie SameSite, WebAuthn
   origin `tauri://localhost`), build CI hijau untuk ketiga target.

## 12. Keputusan dari review (2025-12-12)

1. **Semua bank** di omniscan diporting sekarang (12 profil) beserta corpus; urutan
   uji mengikuti bank yang dipakai sehari-hari.
2. **Kartu kredit v1**. Tidak ada linked account / bank sync — manual + import PDF (A18).
3. **Split transaksi dan transaksi terjadwal** masuk v1 (A20).
4. **Web = SPA + PWA**, Inertia dibuang, TanStack Query untuk server state (A11).
5. **PDF disimpan selamanya**, dengan hapus satu / beberapa / semua (A21).
6. **Bahasa Indonesia** sebagai default, istilah sehari-hari (§13); katalog `en` tetap ada.
7. Artefak besar di `artifacts/`, di-`.gitignore` (A23).

Sisa yang perlu dipastikan (tidak menghambat P0):

- Mata uang: satu mata uang per budget, default IDR. Kalau butuh USD, bilang sekarang.
- Nama: binary & image `bajet`; modul Go `bajet`; slug `bajet`.

## 13. Bahasa & UI

Aturan: UI tidak menjelaskan metode. Istilah yang dipakai adalah kata yang sudah
dipakai orang di rumah. Tidak ada tooltip yang mengulang label — kalau sebuah
angka butuh penjelasan, layoutnya yang salah.

Standar UI yang mengikat:

- Angka rata kanan, `tabular-nums`, ribuan titik, desimal koma (`Rp1.043.912,50`);
  nominal tanpa `,00` kalau bulat.
- Warna semantik: hijau = target penuh, kuning = kurang, merah = lewat, abu = kosong.
  Warna tidak pernah satu-satunya pembawa makna (selalu ada angka/ikon).
- Satu aksi utama per layar; aksi destruktif menyebut apa yang hilang.
- Edit inline untuk semua angka; tidak ada halaman form terpisah untuk mengubah nominal.
- Keyboard: `/` cari, `n` transaksi baru, `j/k` navigasi baris, `Esc` batal, `Cmd+Z` undo.
- Tanpa onboarding tour dan tanpa copy pemasaran.

