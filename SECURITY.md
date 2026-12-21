# Keamanan

Bajet menyimpan data keuangan satu rumah, jadi laporan masalah keamanan
ditangani sebelum hal lain.

## Melaporkan

Kirim laporan **privat** ke pemilik repo (GitHub: *Security → Report a
vulnerability*, atau email di profil `unsafe6230`). Jangan membuka issue publik
untuk bug yang bisa dieksploitasi.

Sertakan: versi (output `bajet version`), langkah reproduksi, dan dampaknya.
Balasan pertama biasanya dalam beberapa hari; perbaikan dirilis sebagai patch
`1.0.x`.

## Cakupan

- Autentikasi sesi (cookie HttpOnly + CSRF), token perangkat (scope, rotasi,
  pencabutan), passkey.
- Otorisasi per anggaran (non-anggota mendapat 404, bukan 403).
- Pemisahan data antar anggaran, termasuk lampiran PDF.
- Unggahan PDF dan parser bank (batas ukuran, nama berkas, sandi salah).
- Backup/restore (verifikasi sha256, penolakan skema lebih baru, path
  traversal).

## Bukan celah

- Tidak ada perlindungan terhadap operator yang memegang `/data`; SQLite dan
  lampiran tidak dienkripsi di disk. Pakai enkripsi disk atau volume terenkripsi.
- Menjalankan di belakang TLS dengan `SECURITY_COOKIE_SECURE=true` adalah
  tanggung jawab operator; lihat `docs/DEPLOY.md`.
