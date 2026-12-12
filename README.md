# Bajet

Anggaran rumah tangga zero-based. Satu container, satu file SQLite.

```bash
just setup      # deps + git hooks
just dev        # API :8080 + Vite :5173
just verify     # gate sebelum push
just build      # binary + aset
docker build -t bajet .
```

Pertama kali dibuka, `/setup` membuat akun admin. Tidak ada pendaftaran publik.

- Rencana & keputusan: `docs/PLAN.md`
- Standar engineering: `PILLARS.md`, `docs/MONEY.md`
- Referensi metode (register): `artifacts/`
