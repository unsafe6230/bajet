# Agent contract

Tujuan: aplikasi anggaran rumah tangga yang dipakai dua orang tiap hari. Setiap
perubahan harus bisa diverifikasi mesin, bukan dijelaskan di komentar.

## Baca dulu

1. `docs/PLAN.md` — arsitektur, skema, fase, dan keputusan yang mengikat.
2. `PILLARS.md` — pillar, gate, dan format deviasi.
3. `docs/MONEY.md` — aturan uang (tidak boleh float).

## Aturan kerja

- Kerjakan satu fase/tugas dari `docs/PLAN.md`; jangan menambah lingkup.
- `just verify` harus hijau sebelum commit. Kalau gagal, perbaiki — jangan
  menonaktifkan gate, jangan `--no-verify` kecuali diminta eksplisit.
- Kode: show don't tell. Tidak ada komentar yang mengulang kode, tidak ada
  abstraksi sekali pakai, satu level abstraksi per fungsi, nesting ≤ 3.
- Uang selalu `money.Amount` / `*_minor`; JSON uang = string. `float64` hanya
  boleh hidup di dalam parser PDF.
- Waktu lewat `clock.Clock`; tidak ada `time.Now` di feature code.
- Setiap query SQL lewat sqlc. Setiap migrasi baru masuk `db/migrations` dan
  di-seal; migrasi yang sudah ada tidak diedit.
- UI: istilah Indonesia sehari-hari (`docs/PLAN.md` §13), angka rata kanan,
  edit inline, satu aksi utama per layar.
- Commit kecil, pesan `feat|fix|chore(scope): kalimat perintah`, tanpa emoji.
- Jangan commit `.env`, `data/`, `artifacts/`, atau file DB.

## Remote

`ssh://git@forgejo:2222/mrrizkin/bajet` (privat). Push ke `main` setelah
`just verify` hijau.
