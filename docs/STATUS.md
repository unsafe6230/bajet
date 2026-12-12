# Status — Bajet

Tanggal: 2026-12-13. Fase terakhir yang selesai: **P3 (mesin anggaran bulanan:
assignment, RTA, target, snooze, rollover, kartu kredit)**. Import PDF dan UI
budget belum dikerjakan.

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
- `money` dan `quantity` disalin dari `bonkos/erp`; Containerfile tiga stage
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
