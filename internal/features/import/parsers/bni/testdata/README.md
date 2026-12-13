# BNI statement fixtures

`BNI_2034760912_Mutasi_Agustus_2026.pdf` is a real retail (TAPLUS) statement a
client reported as unreadable: 2 pages, period 1–31 August 2026, account
`2034760912`. It is the only retail BNI sample we have; every earlier sample was
corporate or a transaction inquiry.

- Password: `28021980` (user password; the file is AES-256 encrypted)
- Permissions: print allowed, copy disabled. The native reader (`pdfx`) reads
  the text layer regardless, and so must production.
- Shape: each transaction occupies three text rows — date, then amount and
  running balance, then time and the rest of the description — and one record
  straddles the page break. Header totals: opening 498,306, credit
  99,675,085, debit 90,145,528, closing 10,027,863.

The PDF is kept encrypted on purpose: how the document opens is part of the
bug it was added for. `bni_retail_2034760912.layout.json` is the layout that
was recorded from pdfplumber when the sidecar still extracted text (tolerance
2.0, no metadata). It is the input the parser is pinned against, not something
the current build regenerates: `pdfx` reproduces the same words and rows, and the
difference is covered by `testdata/corpus` (BNI fixtures with recorded parse
output). Do not hand-edit the golden.
