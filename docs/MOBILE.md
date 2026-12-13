# Mobile — Expo React Native

Mobile adalah klien `/api/v1` ketiga setelah web dan desktop. Android adalah
target rilis; iOS ditahan karena tooling/akun Apple, bukan karena arsitektur.
Tidak ada WebView pembungkus dan tidak ada UI web yang disalin: layarnya
komponen React Native sendiri dengan StyleSheet.

```
mobile/
  app.json            Expo config, scheme "bajet", id.prodak.bajet
  app/                expo-router
  src/api/            client + tipe + modul per slice
  src/lib/            money, dates, session (SecureStore), auth, query
  src/ui/             primitives, lists, ModalSheet, theme
  src/i18n/id.ts      istilah Indonesia
  __tests__/          Jest (jest-expo)
```

## Auth dan jaringan

- Pairing menukar kode enam digit lewat `POST /api/v1/device-pairings/claim`
  dengan `device_name` dari `expo-device` + platform. Respons berisi token,
  user, budget, scopes, dan `device` (public id untuk memutus perangkat).
- Token disimpan bersama alamat server di `expo-secure-store`. Tidak ada cookie
  dan tidak ada CSRF. Setiap request memakai `Authorization: Bearer`.
- `401` menghapus token dan kembali ke `/pair`; `403 insufficient_scope`
  menampilkan “Perangkat ini hanya bisa melihat”; `429` menampilkan pesan batas
  percobaan. `403 session_required` berarti aksi itu hanya ada di web.
- Alamat server divalidasi sebagai `http(s)://host[:port]` tanpa path/query/
  fragmen, lalu trailing slash dibuang. Emulator memakai `10.0.2.2`; bila
  memakai `localhost`, jalankan `adb reverse tcp:8080 tcp:8080`.
- TanStack Query: `staleTime` 30 detik, `retry` 1 untuk query (GET), 0 untuk
  mutasi. Setiap daftar punya `RefreshControl`. Daftar impor mem-poll 2 detik
  hanya selama ada status `parsing` dan aplikasi di depan (`AppState`).

## Uang

API selalu mengirim uang sebagai string dua desimal. Mobile tidak pernah
mengubahnya menjadi `number`: `src/lib/money.ts` memformat `Rp1.043.912`,
mengurai input Indonesia menjadi string wire, dan memakai `BigInt` hanya untuk
tombol cepat. Nominal di state adalah string; konversi terjadi saat menekan
simpan. Test memindai sumber `money.ts` agar `Number()`, `parseFloat()`, dan
`parseInt()` tidak muncul. Angka panjang (`Rp35.685.075.545,86`) memakai
`numberOfLines={1}` + `adjustsFontSizeToFit` supaya tidak pecah ke baris kedua.

## Layar

| Rute | Isi |
| --- | --- |
| `/pair` | alamat server + kode enam digit, pesan per kode, panduan Pengaturan → Perangkat |
| `/(tabs)/budget` | bulan berjalan, tombol bulan sebelumnya/berikutnya, RTA, Dialokasikan/Terpakai, grup → pos dengan tiga angka, sisa negatif merah; ketuk pos untuk alokasi, `⋯` untuk pindah dana |
| `/(tabs)/transactions` | 50 per halaman + `onEndReached`, filter bulan dan pencarian server `q`, FAB transaksi baru |
| `/transaction/new` | rekening, tanggal, penerima + saran, pos + saran, nominal, catatan; uang masuk/keluar. Split dan transfer hanya web |
| `/(tabs)/import` | pilih PDF (maks 16 MB), pilih rekening, multipart, status, polling |
| `/import/[id]` | ringkasan bank/periode/saldo, Terima/Lewati per baris, pos lewat modal, terima semua/lewati duplikat, simpan, ulang bila gagal |
| `/(tabs)/settings` | server, perangkat, terakhir dipakai, versi, putuskan perangkat, buka web |

Istilah dan warna mengikuti `docs/UI.md`: hijau brand `#166534`, angka rata
kanan `tabular-nums`, istilah Anggaran/Terpakai/Sisa/Belum dialokasikan/Impor.

## Build dan verifikasi

```sh
just mobile-deps
just mobile-check          # tsc --noEmit + jest, skip + exit 0 tanpa bun/node_modules
just mobile-build          # expo prebuild + gradlew assembleRelease
just mobile-apk
```

`mobile/android/` adalah hasil prebuild dan di-gitignore; `just mobile-build`
meregenerasinya. Release memakai debug keystore bila env signing kosong, dan
wajib memakai `BAJET_KEYSTORE_PATH` + `BAJET_KEYSTORE_PASSWORD`
(`BAJET_KEY_ALIAS`, `BAJET_KEY_PASSWORD` opsional) bila diset. Tidak ada
keystore atau secret di repo.

## Batasan

- iOS belum dibangun/diuji; satu paket kode, tanpa fork.
- Split transaksi dan transfer tidak ada di mobile; layar transaksi menjelaskan
  bahwa keduanya baru tersedia di web.
- Passkey mobile belum diaktifkan; pairing kode adalah jalur utama.
- `DELETE /api/v1/devices/:id` menerima bearer token perangkat sendiri
  (perubahan P9 di server; sebelumnya hanya sesi web), sehingga tombol Putuskan
  perangkat benar-benar mencabut token di server, bukan hanya lokal.

## Bukti verifikasi (2026-12-13)

| Perintah | Hasil |
| --- | --- |
| `just mobile-check` | `tsc --noEmit` bersih; 4 suite, 25 test lulus |
| `just verify` | exit 0 |
| `just mobile-build` | `BUILD SUCCESSFUL`; `app-release.apk` 93.799.216 byte |
| `adb install` | sukses di emulator Pixel 7 Android 13 setelah `adb reverse tcp:8080 tcp:8080` |
| pairing | kode `850536` dari `POST /api/v1/device-pairings` → layar Anggaran |
| transaksi mobile | `TokoP9`, 2026-12-13, Makan di luar, BCA, `-38500.00` → `GET .../transactions?month=2026-12` `total` 2 → 3 |
| impor mobile | `BJB Agustus 26.pdf` diunggah lewat document picker → 84 baris; “Terima semua” + “Simpan” → `84 transaksi dibuat, 0 dilewati`; import `u1mf9ytgh3mllpaltpaj6t9i` `committed`; Agustus 2026 0 → 80 transaksi (4 baris bertanggal 31 Jul) |
| putuskan perangkat | `POST /api/v1/device-pairings` + pairing ulang; tombol Putuskan perangkat → `revoked_at` terisi di `GET /api/v1/devices`, layar kembali ke `/pair` |

JSON setelah transaksi dibuat dari layar `/transaction/new`:

```json
{
  "items": [
    {
      "public_id": "2a77sbsonit9j4rwizqge7pj",
      "account_public_id": "e6ep45qfkr7w1onlp3esh762",
      "payee_public_id": "q5xxz0sng09g8ab9uc0n2qec",
      "category_public_id": "hx8069ae6xeaa4z8vyx7u1lq",
      "occurred_on": "2026-12-13",
      "amount": "-38500.00",
      "memo": "",
      "state": "cleared",
      "source": "manual",
      "transfer_group_id": null,
      "balance_after": "164855372.29"
    },
    {
      "public_id": "amu72z6c51mydudpuqro7boc",
      "occurred_on": "2026-12-13",
      "amount": "-45000.00"
    },
    {
      "public_id": "kwpkpyp74k3dmjg57m2qsnh0",
      "occurred_on": "2026-12-01",
      "amount": "7000000.00"
    }
  ],
  "page": { "page": 1, "per_page": 50, "total": 3, "has_next": false }
}
```

## Catatan bug yang ditemukan saat verifikasi

- `expo-document-picker` menyalin berkas ke direktori cache; Android dapat
  mem-purge direktori itu sebelum tombol unggah ditekan (gejala:
  `FileSystemFile.bytes` → `ENOENT`). `stageUpload()` memindahkan berkas ke
  `Paths.document/imports` saat dipilih dan `discardStaged()` menghapusnya
  setelah unggah atau saat modal ditutup. Dibuktikan dengan menunggu 45 detik
  antara memilih PDF dan menekan “Unggah PDF”: unggahan berhasil.
