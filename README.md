# Bajet

[![CI](https://github.com/unsafe6230/bajet/actions/workflows/ci.yml/badge.svg)](https://github.com/unsafe6230/bajet/actions/workflows/ci.yml)
[![Security](https://github.com/unsafe6230/bajet/actions/workflows/security.yml/badge.svg)](https://github.com/unsafe6230/bajet/actions/workflows/security.yml)
[![License: MIT](https://img.shields.io/badge/license-MIT-green.svg)](LICENSE)

Bajet adalah aplikasi anggaran rumah tangga zero-based untuk dua orang yang
berbagi satu keuangan. Setiap rupiah diberi tugas sebelum dibelanjakan, impor
e-statement bank mengisi transaksi tanpa ketik ulang, dan seluruh data tinggal
di satu container SQLite milik sendiri. Dibuat untuk suami–istri yang ingin
tahu ke mana uang pergi tanpa spreadsheet yang rapuh atau langganan bulanan.

## Fitur utama

- **Anggaran zero-based dua orang.** Alokasi per kategori, sisa belum dialokasi
  (RTA), target bulanan/mingguan/tanggal, rollover, dan kartu kredit dengan pos
  pembayaran sendiri.
- **Impor e-statement 12 bank.** Unggah PDF, bank dideteksi otomatis, baris
  direview, duplikat ditandai, lalu commit idempoten. PDF asli tersimpan.
- **Pencatatan harian cepat.** Pengeluaran, pemasukan, transfer, split, jadwal,
  dan rekonsiliasi saldo; angka rata kanan dan edit langsung di tabel.
- **Web PWA, desktop, Android.** Web bisa dipasang sebagai PWA (service worker
  + manifest) dengan URL hash `#/...`, punya cache aset offline, dan memperbarui
  versi hanya saat pengguna menekan Muat ulang. Desktop Tauri 2 dan aplikasi
  Android memasang perangkat lewat kode enam digit.
- **Backup satu berkas.** Snapshot SQLite + lampiran + manifest sha256; restore
  memverifikasi isi sebelum mengganti data.
- **Self-hosted.** Tanpa layanan pihak ketiga, tanpa telemetri keluar, satu
  executable tunggal dengan web tertanam (atau satu image Docker).

## Tangkapan layar

| Anggaran di desktop | Review impor |
| --- | --- |
| ![Anggaran bulanan di desktop](docs/screenshots/budget-desktop.png) | ![Review baris impor](docs/screenshots/import-review.png) |

| Anggaran di Android | Pengaturan perangkat |
| --- | --- |
| ![Anggaran di ponsel](docs/screenshots/budget-mobile.png) | ![Pengaturan perangkat](docs/screenshots/settings-perangkat.png) |

## Cepat

Satu baris, data di volume Docker:

```sh
docker run -d --name bajet --restart unless-stopped \
  -p 8080:8080 \
  -e APP_BASE_URL=http://localhost:8080 \
  -v bajet-data:/data \
  ghcr.io/unsafe6230/bajet:1.0.1
```

Atau lewat Compose, termasuk contoh TLS otomatis dengan Caddy:

```sh
docker compose -f deploy/compose.yml up -d
# TLS: isi BAJET_DOMAIN lalu
# docker compose -f deploy/compose.yml -f deploy/compose.https.yml up -d
```

Buka `http://localhost:8080`. Request pertama masuk ke wizard `/setup`: buat
akun pemilik, nama anggaran, dan bulan pertama. Setelah itu tambahkan akun
pasangan dari **Pengaturan → Anggota** dengan role `member`. Tidak ada
pendaftaran publik.

Build lokal:

```sh
docker build -t ghcr.io/unsafe6230/bajet:1.0.1 .
just build && ./build/bajet version
```

`just build` membangun SPA ke `internal/web/public` lalu meng-embed-nya ke
`build/bajet`; executable itu bisa disalin ke mana saja dan dijalankan tanpa
folder `public/` (seperti PocketBase):

```sh
./build/bajet --data-dir ./data
# buka http://localhost:8080
```

Panduan lengkap: [`docs/DEPLOY.md`](docs/DEPLOY.md).

## Konfigurasi

Semua variabel punya default; `.env.example` berisi daftar yang sama dengan
komentar. Produksi wajib `APP_ENV=production`, `APP_BASE_URL` sesuai origin
publik, dan `SECURITY_COOKIE_SECURE=true`.

| Variabel | Default | Keterangan |
| --- | --- | --- |
| `APP_NAME` | `Bajet` | Nama di log dan judul |
| `APP_ENV` | `development` | `development`, `test`, `staging`, `production` |
| `APP_ADDR` | `:8080` | Alamat listen proses |
| `APP_BASE_URL` | `http://localhost:5173` | Origin publik untuk cookie, WebAuthn, pairing |
| `APP_DATA_DIR` | `data` | Direktori database, lampiran, cadangan; container `/data` |
| `APP_AUTO_MIGRATE` | `true` non-production | Jalankan migrasi saat start |
| `APP_TRUST_PROXY` | `false` | Percayai `X-Forwarded-*` dari reverse proxy |
| `APP_TIMEZONE` | `Asia/Jakarta` | Zona waktu batas hari/bulan |
| `DB_PATH` | `<APP_DATA_DIR>/bajet.db` | Lokasi database bila tidak ingin default |
| `LOG_LEVEL` | `info` | `debug`, `info`, `warn`, `error` |
| `SECURITY_COOKIE_SECURE` | `true` di production | Cookie hanya lewat HTTPS |
| `SECURITY_COOKIE_SAME_SITE` | `Lax` | `Lax`, `Strict`, `None` |
| `SECURITY_CSRF_ENABLED` | `true` | Double-submit CSRF untuk request cookie |
| `SESSION_IDLE_TIMEOUT` | `24h` | Umur sesi menganggur |
| `INGEST_MAX_BYTES` | `16777216` | Batas body request |
| `APP_IMPORT_WORKERS` | `2` | Worker parsing PDF |
| `APP_IMPORT_MAX_BYTES` | `16777216` | Batas satu berkas impor |

## Backup dan restore

Cadangan adalah satu arsip `bajet-backup-YYYYMMDD-HHMMSS.tar.gz` berisi snapshot
SQLite (`VACUUM INTO`, aman saat server berjalan), direktori `attachments/`, dan
`manifest.json` dengan versi skema serta sha256 setiap entri.

```sh
docker compose exec bajet /app/bajet backup --out /data/backups
docker run --rm -v bajet-restore:/data -v "$PWD:/backup:ro" \
  --entrypoint /app/bajet ghcr.io/unsafe6230/bajet:1.0.1 \
  restore --from /backup/bajet-backup-20261213-021500.tar.gz --data-dir /data --force
```

Restore memverifikasi manifest dan semua sha256 di direktori staging, menolak
arsip dari skema yang lebih baru, dan tidak menyentuh direktori tujuan bila
verifikasi gagal. Tanpa `--force`, restore menolak direktori yang sudah berisi
data. Contoh cron dan restore drill ada di [`docs/DEPLOY.md`](docs/DEPLOY.md).

Ekspor untuk portabilitas:

```sh
./build/bajet export --data-dir /data --budget "Rumah" --format csv --out /tmp/rumah.zip
./build/bajet export --data-dir /data --budget "Rumah" --format json --out /tmp/rumah.json
```

Uang selalu string desimal (`"150000.00"`), tidak ada float di jalur ekspor.

## Upgrade

1. Backup.
2. Ganti tag image dan `docker compose up -d`.
3. Goose menjalankan migrasi yang belum ada; tidak ada langkah manual.
4. Periksa `curl -fsS localhost:8080/ready`.

Rollback aplikasi berarti restore arsip sebelum upgrade, bukan downgrade
skema. Catatan breaking change dan tabel versi → migrasi ada di
[`docs/UPGRADE.md`](docs/UPGRADE.md). Prosedur rilis ada di
[`docs/RELEASE.md`](docs/RELEASE.md).

## Desktop

Shell Tauri 2 dari build SPA yang sama. Server tetap satu; desktop hanya perlu
alamat server + kode pairing.

```sh
just desktop-deps     # toolchain JS desktop + crate Rust
just desktop-dev      # jendela Tauri (devUrl 5173)
just desktop-build    # SPA ke public/ lalu AppImage + deb di Linux
just desktop-check    # cargo fmt --check, clippy -D warnings, cargo test
```

Token disimpan di keychain OS; bila tidak ada Secret Service, fallback ke
`$XDG_CONFIG_HOME/bajet/session.json` bermode `0600`. Detail tiga OS,
signing/updater, dan batasan ada di [`docs/DESKTOP.md`](docs/DESKTOP.md).

## Mobile

Aplikasi Android asli (Expo React Native, expo-router) memakai `/api/v1` yang
sama. iOS belum dibangun; kodenya satu paket, tanpa fork.

```sh
just mobile-deps     # bun install --cwd mobile
just mobile-check    # tsc --noEmit + jest
just mobile-build    # expo prebuild Android + gradlew assembleRelease
just mobile-apk      # path APK release
```

Di emulator alamat default `http://10.0.2.2:8080`; untuk `localhost` jalankan
`adb reverse tcp:8080 tcp:8080`. Detail dan signing ada di
[`docs/MOBILE.md`](docs/MOBILE.md).

## Keamanan

- Self-hosted. Tidak ada telemetri, sinkronisasi cloud, atau akses pihak ketiga.
- Pakai TLS untuk akses di luar localhost. Cookie sesi `HttpOnly`, `Secure` di
  produksi, dan request mutasi butuh token CSRF.
- Satu anggaran per keluarga. Role hanya `owner` dan `member`; tidak ada
  multi-tenant publik.
- Login dibatasi 10 percobaan salah per 15 menit untuk satu pasangan pengguna
  dan alamat.
- Image berjalan sebagai `nonroot`, filesystem read-only dengan tmpfs `/tmp`,
  dan `no-new-privileges`.
- Binding ke `127.0.0.1` atau alamat Tailscale bila server tidak boleh terbuka
  ke internet.

Laporkan masalah keamanan secara privat ke pemilik repo, bukan di issue publik.

## Pengembangan

```sh
just setup      # bun install
just dev        # server Go + Vite
just verify     # gate: tipe, test, lint, format, migrasi, SQL, uang, API
just build      # SPA + binary ke build/bajet
```

`api/openapi.yaml` adalah satu-satunya kontrak transport. `db/migrations`
append-only dan disegel lewat `just migrations-seal`.

## Lisensi

[MIT](LICENSE) © 2026 unsafe6230. Pakai, ubah, dan sebar ulang bebas selama
notis hak cipta ikut disertakan. Tidak ada jaminan.

Repo kanonik: `git.ts.mrrizkin.com/mrrizkin/bajet` (privat, tempat rilis
dibangun). Salinan publik: `github.com/unsafe6230/bajet`. Laporan keamanan:
lihat [SECURITY.md](SECURITY.md), bukan issue publik.
