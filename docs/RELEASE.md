# Checklist rilis

Dokumen ini adalah urutan yang dijalankan untuk setiap tag. Semua langkah
harus punya output, bukan klaim.

## 0. Siapkan

- [ ] `git status` bersih setelah commit rilis; tidak ada `.env`, `data/`,
      `artifacts/`, atau file DB yang ikut.
- [ ] `VERSION`, `package.json`, `desktop/src-tauri/tauri.conf.json`,
      `mobile/app.json`, dan `Dockerfile` menyebut versi yang sama.
- [ ] `CHANGELOG.md` punya bagian versi ini.
- [ ] `docs/UPGRADE.md` memetakan versi ke migrasi baru.

## 1. Gate

```sh
just verify
```

- [ ] Exit 0.
- [ ] `check-migrations-sealed` ikut berjalan dan lulus.
- [ ] Test gate migrasi lulus:
      `go test ./db/migrations -run TestCheck -v`.

## 2. Seal migrasi

```sh
just migrations-seal
git diff -- db/migrations/checksums.tsv
just check-migrations-sealed
```

- [ ] Hanya baris baru yang muncul; baris lama tidak berubah.
- [ ] Tidak ada migrasi lama yang diedit. Koreksi selalu migrasi baru.
- [ ] `checksums.tsv` append-only sejak `1.0.0`.

## 3. Build dan uji image

```sh
docker build -t bajet:1.0.1 .
docker images bajet:1.0.1
```

Untuk rilis, biarkan GitHub Actions yang membangun dan mempublikasikan image
(`.github/workflows/release.yml`, dipicu tag `v*`, amd64 + arm64). Jalankan
lokal hanya untuk memeriksa lebih dulu.

- [ ] Build sukses dari cache.
- [ ] Jalankan container dengan volume `/data`, buka wizard, login,
      `GET /api/v1/me`, unggah satu PDF korpus, tunggu `needs_review`, commit,
      lalu query `COUNT(*)` transaksi dari container.
- [ ] `docker exec <container> /app/bajet version` mencetak versi rilis.
- [ ] Ukuran image dicatat di `docs/STATUS.md`.

## 4. Compose

```sh
docker compose -f deploy/compose.yml config -q
docker compose -f deploy/compose.https.yml config -q
```

- [ ] Keduanya exit 0.
- [ ] Tag image di compose sama dengan versi rilis.
- [ ] `SECURITY_COOKIE_SECURE: "true"`, `read_only: true`, tmpfs, dan
      `no-new-privileges` masih ada.

## 5. Dokumen

- [ ] README: quickstart, 4 screenshot di `docs/screenshots/` (masing-masing
      ≤ 200 KB), tabel konfigurasi, backup, upgrade, desktop, mobile, keamanan.
- [ ] `docs/DEPLOY.md`, `docs/RELEASE.md`, `CHANGELOG.md` mutakhir.
- [ ] `docs/STATUS.md` bagian rilis berisi checklist dan hasil.

## 6. Artefak aplikasi

Desktop (mesin dengan Rust):

```sh
just desktop-deps
just desktop-build
just desktop-check
```

- [ ] AppImage dan `.deb`/installer lain di
      `desktop/src-tauri/target/release/bundle/`.
- [ ] Versi di nama berkas = versi rilis.

Android:

```sh
just mobile-deps
just mobile-check
just mobile-build
just mobile-apk
```

- [ ] `mobile/app.json` versi dan `android.versionCode` benar.
- [ ] APK rilis ditandatangani dengan keystore keluarga; keystore dan
      password tidak pernah masuk repo.
- [ ] iOS belum dirilis; kode tidak di-fork.

## 7. Tag dan publikasi

```sh
git tag -a v1.0.1 -m "Bajet 1.0.1"
git push origin main
git push origin v1.0.1
```

- [ ] Tag annotated dan menunjuk commit yang sudah lolos gate.
- [ ] Image dipublikasikan sebagai
      `ghcr.io/unsafe6230/bajet:1.0.1` dan `:latest` hanya setelah tag.
      Publikasi otomatis lewat `.github/workflows/release.yml`; cek
      `gh run list --workflow=release.yml` sampai hijau, lalu
      `docker manifest inspect ghcr.io/unsafe6230/bajet:1.0.1` untuk memastikan
      dua arsitektur ada.
- [ ] Halaman rilis mencantumkan changelog, cara upgrade, dan backup.

## 8. Setelah rilis

- [ ] Backup otomatis berjalan di mesin produksi.
- [ ] Restore drill ke volume baru berhasil.
- [ ] `/ready` hijau dan healthcheck container `healthy`.
- [ ] Catat hasil di `docs/STATUS.md`.
