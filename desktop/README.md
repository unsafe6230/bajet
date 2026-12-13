# Bajet desktop

Shell Tauri 2 tipis untuk SPA yang sama dengan web (`public/` hasil
`bun run build`). Tidak ada layar, komponen UI, logika bisnis, akses SQLite,
atau parser PDF di sini: Rust hanya menyimpan token, membuka dialog berkas,
meneruskan deep link, dan memeriksa pembaruan.

```
src-tauri/
  Cargo.toml            bin "bajet-desktop"
  tauri.conf.json       productName Bajet, identifier id.prodak.bajet
  tauri.updater.conf.json  di-merge hanya saat TAURI_SIGNING_PUBKEY ada
  capabilities/         izin dialog, opener, deep-link, updater
  icons/                hasil `tauri icon` dari ../icon.svg
  src/main.rs           setup, plugin, daftar command
  src/auth.rs           keychain + fallback berkas 0600
  src/dialog.rs         pick_pdf 16 MB, buka tautan http(s)
  src/prefs.rs          XDG config, parsing bajet://pair
  src/updater.rs        cek pembaruan (hanya bila updater aktif)
```

## Menjalankan

```sh
just desktop-deps    # bun install --cwd desktop + cargo fetch
just dev             # server Go + Vite di :8080/:5173
just desktop-dev     # tauri dev, memuat devUrl 5173
```

## Build dan gate

```sh
just build           # SPA ke public/ + binary Go
just desktop-build   # SPA ke public/ lalu `tauri build` (AppImage + deb)
just desktop-check   # cargo fmt --check, clippy -D warnings, cargo test
```

`tauri.conf.json` memakai `frontendDist: "../../public"`, jadi SPA harus
di-build lebih dulu (resep `desktop-build` melakukannya). Build tanpa
`TAURI_SIGNING_PUBKEY` tidak menyertakan updater dan tidak menaruh pubkey
palsu; `bajet_check_update` lalu menjawab `enabled: false`.

Detail tiga OS, signing/updater, backend keychain per OS, dan batasan ada di
[`../docs/DESKTOP.md`](../docs/DESKTOP.md).
