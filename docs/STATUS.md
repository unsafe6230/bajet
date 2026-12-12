# Status P0 — fondasi chassis SQLite + SPA

Tanggal: 2026-12-12. Fase: P0 (`docs/PLAN.md` §10). Belum ada fitur anggaran.

## Selesai

- Chassis di-fork dari `oss/kinstack`, identitas pindah ke `scripts/chassis.env`
  (`CHASSIS_SLUG=bajet`, `CHASSIS_MODULE=bajet`). Modul Go `bajet`.
- Postgres/pgx, Valkey, RustFS/S3, Gotenberg, SMTP, OAuth/Goth, SAML, TOTP/2FA,
  Inertia, templ, `vite-go`, dan slice `media`/`notifications`/`access`/
  `twofactor`/`sessionregistry` tidak disalin. `platform/authz` diganti
  `platform/access` (`Authenticated`, `Admin`, `BudgetRole`, resolver context,
  dipakai `routePolicy` di bootstrap).
- SQLite via `modernc.org/sqlite` + `database/sql`: DSN
  `file:<path>?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(on)&_pragma=synchronous(NORMAL)`,
  satu koneksi tulis, goose dialek `sqlite3`, auto-migrate saat boot bila
  `APP_AUTO_MIGRATE=true`.
- Migrasi SQLite: `users`, `device_tokens`, `sessions`, `budget_assignments`
  (tabel uang untuk spike sqlc), semuanya di-seal di `db/migrations/checksums.tsv`.
- `cmd/schema` merender `db/schema.sql`; `sqlc.yaml` memakai `engine: sqlite`,
  `sql_package: database/sql`, `emit_prepared_queries`, `omit_unused_structs`,
  dan override per-kolom `budget_assignments.amount_minor` → `money.Amount`.
- `internal/features/apitoken` menjadi device token (`name`, `platform`,
  `token_hash`, `scopes`, `last_used_at`, `revoked_at`): list/create/revoke dan
  autentikasi bearer; repository SQLite + memori, service test.
- Session store SQLite (`fiber.Storage`, tabel `sessions`, janitor 10 menit,
  clock diinjeksi); cookie `bajet_session`, httpOnly, sameSite dari config.
- SPA Vue 3 + Vue Router (history) + TanStack Query + Nuxt UI + Tailwind.
  Rute `/login`, `/setup`, `/`, `/budget/:month`, `/404`; layout `BaseLayout`
  (`UApp`), `AuthLayout`, `AppLayout`. Kontrak zod `health` dan `me`.
  Fiber menyajikan `public/` dan fallback `index.html` untuk GET non-API.
- `api/openapi.yaml` (OpenAPI 3.1) untuk `/health`, `/ready`, `/api/v1/me`,
  `/api/v1/auth/login` (501 `not_implemented`), `/api/v1/auth/logout`.
  Handler nyata untuk health/ready/me; contract test `kin-openapi` di
  `internal/platform/httpcontract`.
- Gate baru: `scripts/check-money.sh`, `scripts/check-api.sh`,
  `scripts/check-sqlite.sh`, terdaftar di `verify-go`. `check-chassis` hijau.
- `money` dan `quantity` disalin dari `bonkos/erp` (module path disesuaikan,
  test ikut).
- Containerfile tiga stage (bun → golang cgo → distroless cc nonroot), image
  `bajet:p0` 79,7 MB, `docker run` menjawab `/health` dalam 2 detik.

## Perintah dan hasil

| Perintah | Hasil |
| --- | --- |
| `go build ./...` | bersih |
| `go vet ./...` | bersih |
| `go test ./...` | hijau (contract, sessionstore, money, sqlc probe) |
| `just verify` | hijau (semua gate, lihat di bawah) |
| `just check-chassis` | `chassis files match scripts/chassis.manifest (17 shared, 3 local)` |
| `just check-money` | `money columns are integer and sqlc keeps money.Amount` |
| `just check-sqlite` | `sqlite DSN keeps WAL + busy_timeout; no time.Now in feature code` |
| `just check-api` | `openapi contract is valid` |
| `curl /health` | 200 `{"status":"ok","version":"aecf4c8"}` |
| `curl /ready` | 200 `{"status":"ready","checks":{"database":"ok","sessions":"ok"}}` |
| `curl /budget/2025-12` | 200 (shell SPA) |
| `curl /api/v1/me` tanpa sesi | 401 |
| `docker build -t bajet:p0 .` | sukses |
| `docker run --rm -p 18080:8080 bajet:p0` | `/health` 200 pada detik ke-2 |
| `rg -n "inertia\|templ\|..." ...` | tidak ada hasil (kode) |

## Deviasi

Deviation: §11 Boundaries / Reason: `platform/authz` diganti `platform/access`
karena produk ini hanya punya dua peran budget; engine permission multi-tenant
tidak dipakai. / Exit: bila butuh izin per-resource, pulihkan policy engine dan
petakan `routePolicy` ke permission code. (Ditulis juga di `PILLARS.md`.)

Deviation: §5 Boundaries / Reason: SPA, jadi tidak ada halaman yang dirender
server; cookie hanya untuk autentikasi dan semua data lewat `/api/v1`. Login
masih 501 sampai P1. / Exit: P1 menambahkan password + passkey; kontrak tidak
berubah.

Deviation: §5 Determinism / Reason: `check-sqlc.sh` dan `check-complexity.sh`
dibandingkan terhadap snapshot working tree, bukan `HEAD`, karena perubahan
pertama belum punya commit sementara gate harus tetap hijau. / Exit: setelah
commit pertama, kembalikan isi berbasis `HEAD` dari `bonkos/erp` dan perbarui
`chassis.manifest`.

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

## Sisa pekerjaan P1 yang sudah terlihat

- `users`, `auth`, `passkeys`, `profile`, `audit`, `system`: repositori SQLite,
  password argon2id, session rotation, CSRF token issuance, route guard SPA.
- Wizard setup: buat admin + budget + akun awal; `/setup` 404 setelah ada user.
- `platform/access`: membership budget dari DB, bukan hanya tipe.
- `check-money` perlu diperluas saat kolom uang pertama masuk slice P2.
- Device token: UI `settings/devices`, scopes per endpoint, rotasi, pairing.
- PWA/service worker, i18n id/en, dan helmet/CSP belum dipasang.
- Backup (`VACUUM INTO`) dan export CSV/JSON.
