# Uang di Bajet

Nilai uang disimpan sebagai bilangan bulat minor unit (`money.Amount`, skala 2:
1 rupiah = 100 minor). Tidak ada `float64` di jalur uang, tidak ada desimal
biner di database, dan JSON mengirim uang sebagai string (`"1250000.50"`),
bukan angka, supaya peramban tidak melewati float.

Aturan yang mengikat:

1. Kolom database yang menyebut uang bertipe `INTEGER` dengan akhiran `_minor`;
   `check-money` menolak `REAL`/`FLOAT`/`DOUBLE`.
2. Query SQL lewat sqlc, dan field `*_minor` dipetakan ke `money.Amount` lewat
   `go_type`; `check-money` menolak field `*Minor` bertipe `int64` mentah.
3. Teks uang masuk lewat `money.ParsePlain` (mesin, titik desimal) atau
   `money.ParseID` (Indonesia, koma desimal). `money.Parse` menolak bentuk yang
   ambigu seperti `"1.043"` alih-alih menebak.
4. Pembulatan hanya terjadi di akhir operasi rasio, dengan mode eksplisit
   (`HalfUp`, `HalfEven`, `TowardZero`, `AwayFromZero`).

## Deviasi: float di lapisan parser warisan

Deviation: §5 Boundaries (money)
Reason: dua belas parser bank di `internal/features/import/parsers/<bank>`
disalin apa adanya dari omniscan, termasuk `float64`, karena corpus dan test
paritasnya dibekukan terhadap perilaku itu. Mengubah parser menjadi integer
sebelum korpusnya terbukti akan mencampur dua perubahan (port dan refactor) dan
menghapus satu-satunya bukti bahwa hasil parse tidak berubah. Karena itu float
hanya hidup di dalam paket parser, dan `internal/features/import/normalize.go`
adalah satu-satunya titik konversi:

- `MinorFromFloat` mengubah lewat teks desimal:
  `strconv.FormatFloat(v, 'f', 2, 64)` lalu `money.Parse`. `int64(v*100)` tidak
  dipakai: `0.1+0.2` adalah `0.30000000000000004`, dan pemotongan setelahnya
  kehilangan satu sen.
- Nilai dengan `|v| >= 1e13`, `NaN`, atau `Inf` ditolak (`ErrAmountOutOfRange`),
  bukan dibulatkan. `money.Parse` sendiri menolak lebih dari dua angka desimal,
  jadi tidak ada pembulatan diam-diam di batas ini.
- Baris dengan nominal nol dibuang oleh adapter: itu penanda saldo (`SALDO
  AWAL`), bukan perpindahan uang.
- Aritmetika statement diverifikasi dengan toleransi nol:
  `opening + Σcredit − Σdebit == closing`. Selisih dikembalikan sebagai
  `ErrBalanceMismatch` beserta angka pembuka, kredit, debit, hasil hitung, dan
  penutup; saldo tidak pernah "diperbaiki".

Batasan float di luar paket parser dijaga mesin (dijalankan dari akar repo):
`rg -n "float64" internal/features/import --glob '!**/parsers/**'` hanya
boleh menemukan `normalize.go` (di boundary) atau kosong. Glob harus `**`:
ripgrep mencocokkan glob ke path lengkap, jadi `!parsers/**` tidak mengecualikan
direktori bersarang.

Exit: hapus deviasi ini ketika parser bank ditulis ulang memakai integer dan
korpus (beserta test paritas) lulus tanpa jalur float. Sampai saat itu,
`normalize.go` tetap satu-satunya tempat float menjadi uang.
