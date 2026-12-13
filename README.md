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

## Desktop

Desktop adalah shell Tauri 2 dari build SPA yang sama, bukan aplikasi kedua.
Server tetap satu dan sama; desktop hanya perlu alamat server + kode pairing.

```sh
just desktop-deps     # toolchain JS desktop + crate Rust
just dev              # server Go + Vite
just desktop-dev      # jendela Tauri (devUrl 5173)
just desktop-build    # SPA ke public/ lalu AppImage + deb di Linux
just desktop-check    # cargo fmt --check, clippy -D warnings, cargo test
```

Pasangkan lewat **Pengaturan → Perangkat** di web, lalu masukkan alamat server +
kode di layar **Hubungkan perangkat** desktop, atau pakai deep link
`bajet://pair?server=http://localhost:8080&code=123456`. Token disimpan di
keychain OS; bila tidak ada Secret Service, fallback ke
`$XDG_CONFIG_HOME/bajet/session.json` bermode `0600`. Detail build tiga OS,
signing/updater, dan batasan ada di [`docs/DESKTOP.md`](docs/DESKTOP.md).

## Mobile

Aplikasi Android asli (Expo React Native, expo-router) memakai `/api/v1` yang
sama dengan web dan desktop. iOS belum dibangun; kodenya satu paket, tanpa fork.

```sh
just mobile-deps     # bun install --cwd mobile
just mobile-check    # tsc --noEmit + jest (skip + exit 0 tanpa bun/node_modules)
just mobile-build    # expo prebuild Android + gradlew assembleRelease
just mobile-apk      # path APK release
```

Pasangkan lewat **Pengaturan → Perangkat** di web, lalu masukkan alamat server +
kode enam digit. Token disimpan di `expo-secure-store` (tanpa fallback
AsyncStorage). Di emulator, alamat default `http://10.0.2.2:8080`; untuk
`localhost` jalankan `adb reverse tcp:8080 tcp:8080`. Build rilis memakai debug
keystore bila env signing kosong, dan wajib memakai `BAJET_KEYSTORE_PATH` +
`BAJET_KEYSTORE_PASSWORD` bila diset. Detail, batasan, dan signing ada di
[`docs/MOBILE.md`](docs/MOBILE.md) dan [`mobile/README.md`](mobile/README.md).

## Gate

```sh
just verify
```

`just verify` menjalankan type-check, test frontend, lint/format, test Go dengan
race detector, `check-sqlc`, `check-api`, `check-money`, `check-sqlite`, `check-chassis`,
dan `mobile-check` (otomatis dilewati bila `bun`/`mobile/node_modules` tidak ada).

## Kontrak

`api/openapi.yaml` adalah satu-satunya kontrak transport untuk web, desktop, dan
mobile. Test di `internal/platform/httpcontract` memvalidasi request/response
nyata terhadap spec itu.

## Backup & restore

Cadangan adalah satu arsip `bajet-backup-YYYYMMDD-HHMMSS.tar.gz` berisi snapshot
SQLite (`VACUUM INTO`, aman saat server berjalan), direktori `attachments/`, dan
`manifest.json` dengan versi skema serta sha256 setiap entri.

```sh
# server berjalan: snapshot konsisten tanpa mematikan proses
./build/bajet backup --data-dir /data --out /data/backups

# pindah ke mesin lain atau pulihkan setelah upgrade
./build/bajet restore --from bajet-backup-20261213-040506.tar.gz --data-dir /data
```

Restore memverifikasi manifest dan semua sha256 di direktori staging, menolak
arsip dari skema yang lebih baru, dan tidak menyentuh direktori tujuan bila
verifikasi gagal. Tanpa `--force`, restore menolak direktori yang sudah berisi
data.

Dari UI: **Pengaturan → Cadangan** menampilkan ukuran basis data, jumlah dan
ukuran lampiran, versi skema, daftar arsip (unduh/hapus), tombol “Buat cadangan
sekarang”, dan pembersihan otomatis yang menyimpan N arsip terbaru.

Contoh cron harian (backup lalu simpan 14 arsip terbaru):

```cron
15 2 * * * cd /srv/bajet && ./bajet backup --data-dir /data --out /data/backups && \
  find /data/backups -name 'bajet-backup-*.tar.gz' -type f | sort | head -n -14 | xargs -r rm --
```

## Ekspor

Ekspor seluruh anggaran untuk portabilitas atau analisis:

```sh
./build/bajet export --data-dir /data --budget "Rumah" --format csv --out /tmp/rumah.zip
./build/bajet export --data-dir /data --budget "Rumah" --format json --out /tmp/rumah.json
```

CSV adalah zip berisi `accounts.csv`, `categories.csv`, `payees.csv`,
`transactions.csv`, `splits.csv`, `assignments.csv`, `targets.csv`,
`imports.csv`, `import_rows.csv`, dan `README.txt`. JSON adalah satu dokumen
dengan `{version, exported_at, budget, accounts, categories, ...}`. Uang selalu
string desimal (`"150000.00"`), tanggal `YYYY-MM-DD`, waktu RFC3339; tidak ada
float di jalur ekspor.

Dari UI, tombol **Ekspor CSV** dan **Ekspor JSON** mengunduh lewat
`GET /api/v1/export?format=csv|json` (stream, tanpa menampung seluruh ledger di
memori).
