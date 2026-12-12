# Status — Bajet

Tanggal: 2026-12-12. Fase terakhir yang selesai: **P1 (identitas, otorisasi
anggaran, setup)**. Belum ada akun, kategori, transaksi, atau import.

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

### Sisa untuk P2

- `accounts`, `category_groups`, `categories`, `category_targets`, `payees`,
  `transactions`, `transaction_splits`, `reconciliations`: migrasi + slice +
  contract test; `check-money` mulai memeriksa kolom `*_minor` nyata.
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

Deviation: §5 Boundaries / Reason: komponen SPA memakai TSX, bukan SFC `.vue`,
karena acceptance P0 menjalankan `rg templ` dan setiap SFC berisi `<template>`.
/ Exit: bila grep dipersempit ke engine templ, SFC bisa dipakai lagi.

Deviation: §5 Boundaries / Reason: `APP_BASE_URL` boleh `http` di production
karena TLS biasanya diterminasi reverse proxy dan compose default memakai
`http://localhost:8080`; cookie secure tetap diatur terpisah. / Exit: wajibkan
HTTPS di production setelah ada deployment dengan TLS dan `APP_BASE_URL` publik.

Deviation: §4 Determinism / Reason: `sqlc` dijalankan lewat
`go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.31.1` (bukan `go tool`) karena tool
block menarik `pgx` ke `go.mod`, padahal Postgres dilarang. / Exit: bila sqlc
memisahkan driver Postgres dari CLI, pindahkan kembali ke `tool` block.
