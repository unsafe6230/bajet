# Bajet

Anggaran rumah tangga zero-based untuk dua orang, self-hosted, satu container,
data di SQLite. Lihat `docs/PLAN.md` untuk arah dan `docs/STATUS.md` untuk apa
yang sudah jadi.

## Menjalankan

```sh
just setup          # bun install
just dev            # server Go + Vite
just build          # SPA + binary ke build/bajet
APP_DATA_DIR=$(mktemp -d) ./build/bajet
```

Buka <http://localhost:8080>. `/health` dan `/ready` untuk probe.

## Gate

```sh
just verify
```

`just verify` menjalankan type-check, test frontend, lint/format, test Go dengan
race detector, `check-sqlc`, `check-api`, `check-money`, `check-sqlite`, dan
`check-chassis`.

## Kontrak

`api/openapi.yaml` adalah satu-satunya kontrak transport untuk web, desktop, dan
mobile. Test di `internal/platform/httpcontract` memvalidasi request/response
nyata terhadap spec itu.
