# Desktop — Tauri 2

Desktop adalah shell tipis untuk SPA yang sama dengan web. Tidak ada layar atau
komponen UI khusus desktop; `internal/web/public/` hasil `vite build` dimuat apa adanya oleh
WebView. Semua data tetap lewat `/api/v1` milik server yang sama.

```
desktop/
  src-tauri/        Rust: keychain, dialog PDF, deep link, updater
  package.json      @tauri-apps/cli + api
  icon.svg          sumber ikon (tauri icon)
```

## Menjalankan

```sh
just desktop-deps                  # bun install --cwd desktop + cargo fetch
just dev                           # server Go + Vite (web)
just desktop-dev                   # jendela Tauri memuat http://localhost:5173
```

`desktop-dev` menjalankan `tauri dev`; Tauri menyalakan Vite lewat
`beforeDevCommand`. Server harus hidup di `http://localhost:8080` (atau alamat
lain yang diisi di layar pairing).

## Build

```sh
just build          # SPA ke internal/web/public/ + binary Go (SPA ter-embed)
just desktop-build  # SPA ke internal/web/public/ lalu tauri build (AppImage + deb di Linux)
just desktop-check  # cargo fmt --check + clippy -D warnings + cargo test
```

Hasil Linux:

```
desktop/src-tauri/target/release/bundle/appimage/Bajet_0.1.0_amd64.AppImage
desktop/src-tauri/target/release/bundle/deb/Bajet_0.1.0_amd64.deb
```

Target lain memakai perintah yang sama di mesinnya:

| OS | Prasyarat | Hasil |
| --- | --- | --- |
| Linux | `webkit2gtk-4.1`, `libsoup-3.0`, `gtk+-3.0`, `patchelf`, `file` | `.AppImage`, `.deb` |
| macOS | Xcode Command Line Tools | `.app`, `.dmg` (tambah `"dmg"` ke `bundle.targets`) |
| Windows | WebView2, Visual Studio Build Tools | `.msi` (tambah `"msi"` ke `bundle.targets`) |

Build lintas OS tidak dilakukan dari Linux; jalankan `just desktop-build` di
runner masing-masing. `just desktop-check` hanya butuh Rust dan berjalan di
ketiganya.

## Pairing, token, dan deep link

1. Web: **Pengaturan → Perangkat → Hubungkan perangkat** membuat kode enam digit
   (berlaku lima menit, sekali pakai).
2. Desktop: layar **Hubungkan perangkat** meminta alamat server + kode, lalu
   `POST /api/v1/device-pairings/claim`. Token perangkat disimpan di keychain OS.
3. Deep link `bajet://pair?server=<url>&code=<6 digit>` mengisi formulir dan
   langsung mengirim. Instance kedua meneruskan URL ke instance yang sudah
   berjalan (`tauri-plugin-single-instance`).

Kredensial disimpan dengan `keyring` service `id.prodak.bajet`, akun `session`
(token) dan `server` (base URL). Bila Secret Service/Keychain/Windows Credential
Manager tidak tersedia (mis. sesi SSH tanpa D-Bus), shell jatuh ke
`$XDG_CONFIG_HOME/bajet/session.json` (atau `~/.config/bajet/session.json`)
bermode `0600` dan mengembalikan `backend: "file"`; kartu **Aplikasi desktop** di
Pengaturan menampilkan backend yang dipakai.

Desktop memakai `Authorization: Bearer <token>` dan tidak mengirim cookie atau
header CSRF. Web tetap memakai cookie sesi + `X-CSRF-Token`. Karena WebView
memuat aset dari protokol `tauri://localhost` (Windows:
`http://tauri.localhost`), server mengizinkan tiga origin itu lewat CORS tanpa
credentials; ini satu-satunya perubahan server yang dibutuhkan P7.

## Signing dan updater

`tauri-plugin-updater` hanya didaftarkan bila build dibuat dengan
`TAURI_SIGNING_PUBKEY`:

```sh
TAURI_SIGNING_PUBKEY="$(cat ~/.config/bajet/updater.pub)" just desktop-build
```

Tanpa variabel itu updater dimatikan dan `bajet_check_update` menjawab
`{enabled: false}`; tidak ada pubkey palsu di repo. Endpoint rilis ada di
`desktop/src-tauri/tauri.updater.conf.json` (ganti host Forgejo sesuai instalasi)
dan baru dipakai saat build bertanda tangan. Artefak ditandatangani dengan
`TAURI_SIGNING_PRIVATE_KEY` + `TAURI_SIGNING_PRIVATE_KEY_PASSWORD` milik operator;
kunci privat tidak pernah masuk repo. Tauri menerbitkan `latest.json` di samping
artefak rilis.

## Batasan

- **WebView per OS**: Linux WebKitGTK, macOS WKWebView, Windows WebView2.
  Perbedaan rendering kecil (font, scrollbar, dialog berkas) tetapi bukan
  perilaku aplikasi. Cookie SameSite tidak relevan di desktop karena bearer.
- **WebAuthn**: origin WebView adalah `tauri://localhost`, sedangkan passkey
  server memakai `APP_BASE_URL`. Login password + pairing adalah jalur utama
  desktop; passkey di desktop belum dijanjikan sampai origin-nya diselaraskan.
- **Tidak ada logika bisnis di Rust**: tidak ada SQLite, parser PDF, atau
  perhitungan uang. PDF dipilih lewat dialog, dibaca, lalu dikirim multipart ke
  server (batas 16 MB, kode `file_too_large`).
- **CSP** sengaja `null` di `tauri.conf.json` karena aset SPA memakai inline
  style Nuxt UI; CSP ketat bisa ditambahkan setelah build aset punya hash stabil.
- **Updater** tidak aktif pada build tanpa kunci; lihat bagian di atas.
- **Deep link registration** di Linux dipasang oleh paket `.deb`/AppImage saat
  instalasi; menjalankan binary mentah dari `target/release` tidak mendaftarkan
  skema, tetapi URL tetap diterima sebagai argumen dan diteruskan single-instance.
- **Build SPA masuk `internal/web/public/`** dan di-embed ke binary Go; folder
  itu di-commit agar `go build ./cmd/bajet` menghasilkan executable lengkap
  tanpa langkah Node. Artefak biner tetap tidak di-commit.
