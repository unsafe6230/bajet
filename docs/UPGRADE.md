# Upgrade, rollback, dan catatan rilis

Dokumen ini untuk operator yang menjalankan Bajet sendiri. Migrasi dijalankan
otomatis saat proses start (`APP_AUTO_MIGRATE=true`), tetapi backup tetap
langkah pertama: migrasi yang sudah berjalan tidak bisa dibatalkan dengan
mengganti image.

## Prosedur upgrade

1. **Stop** container lama.
2. **Backup** data sebelum menyentuh image:
   `bajet backup --out /data/backups` (atau tombol Pengaturan → Cadangan).
3. **Pull** image baru, lalu **start**. Goose menjalankan migrasi yang belum
   ada di database; tidak ada langkah manual.
4. Periksa `/ready`. Kalau gagal, jangan lanjut memakai data yang sudah
   dimigrasi — pulihkan backup dari langkah 2 (lihat Rollback).

Backup saat server berjalan memakai `VACUUM INTO`, jadi langkah 1 boleh
dilewati untuk backup terjadwal; tetap hentikan proses sebelum mengganti
image agar tidak ada request yang menulis saat migrasi berjalan.

## Versi aplikasi dan migrasi

Versi di `api/openapi.yaml` adalah versi kontrak. Versi image mengikuti commit
yang di-build. Tabel ini memetakan rilis ke migrasi yang pertama kali muncul.

| Versi | Migrasi baru | Isi |
| --- | --- | --- |
| 0.1.0 | `202601010001`–`202601010013` | pengguna, sesi, passkey, anggaran, kategori, rekening, transaksi, split, rekonsiliasi, jadwal |
| 0.2.0 | `202601010014` | mesin bulan: alokasi, target, snooze, pos pembayaran kartu |
| 0.3.0 | — | UI budget, transaksi, akun, rekonsiliasi |
| 0.4.0 | `202601010015`–`202601010016` | impor e-statement, lampiran, nomor rekening |
| 0.5.0 | `202601010017` | pairing perangkat, scope token, audit akses |
| 0.6.0 | — | kontrak API P6 |
| 0.7.0 | — | cadangan, restore, ekspor CSV/JSON, catatan upgrade |

`bajet upgrade-notes` mencetak file ini dari binary, tanpa perlu checkout repo.

## Rollback

Rollback aplikasi bukan rollback skema. Langkah yang aman:

1. Stop container baru.
2. Restore backup yang dibuat sebelum upgrade:
   `bajet restore --from <arsip> --data-dir <DATA_DIR> --force`.
   Restore menolak arsip yang `schema_version`-nya lebih baru dari binary yang
   menjalankannya (`backup_dari_versi_lebih_baru`), jadi jalankan restore dengan
   binary versi arsip tersebut.
3. Jalankan image lama terhadap `DATA_DIR` hasil restore.

Restore menulis ke `<DATA_DIR>.tmp`, memverifikasi manifest dan sha256 setiap
entri, lalu mengganti direktori tujuan sekaligus. Kalau verifikasi gagal,
direktori tujuan tidak berubah.

## Catatan breaking change

- **0.7.0** — `bajet backup` adalah satu-satunya format arsip yang didukung
  (`bajet-backup-YYYYMMDD-HHMMSS.tar.gz`). Restore menolak arsip tanpa
  `manifest.json`, arsip dengan sha256 yang tidak cocok, dan arsip dari skema
  yang lebih baru. Ekspor uang selalu string desimal (`"150000.00"`); tidak ada
  angka JSON untuk nominal.
- **0.5.0** — platform token menjadi `web`, `desktop`, `mobile`, `cli`. Token
  `android`/`ios` lama dimigrasi menjadi `mobile`; token harus dipasangkan ulang
  bila scope-nya tidak lagi cukup.
- **0.4.0** — lampiran statement disimpan di `DATA_DIR/attachments`; backup
  tanpa direktori itu tidak lengkap.

## checksums.tsv

`db/migrations/checksums.tsv` bersifat **append-only** setelah rilis pertama.
Baris lama tidak boleh diedit dan migrasi yang sudah dirilis tidak boleh
diubah; koreksi selalu berupa migrasi baru. `just migrations-seal` hanya
menambahkan baris untuk migrasi yang belum disegel, dan build gagal kalau file
yang sudah disegel berubah.

Manifest backup menyimpan `checksums_sha256`, yaitu sha256 dari file
`checksums.tsv` yang dipakai binary saat backup dibuat. Nilai ini membantu
menentukan binary mana yang harus dipakai untuk restore arsip lama.
