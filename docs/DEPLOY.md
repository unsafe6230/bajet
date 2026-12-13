# Deploy dan operasi

Panduan ini untuk operator yang menjalankan Bajet sendiri di satu mesin
(home server, VPS kecil, atau laptop yang selalu hidup). Satu container berisi
aplikasi, migrasi, dan perintah administrasi; data ada di volume `/data`.

## Prasyarat

- Docker 24+ dengan Compose v2 (`docker compose version`).
- Port 8080 untuk mode cepat, atau port 80/443 bila memakai TLS.
- RAM 256 MB cukup; image rilis 140 MB di disk dan ~38 MB saat di-pull
  (amd64; arm64 ~36 MB). Mesin PDF-nya statis, jadi sebagian besar ukuran ada
  di biner aplikasi.
- Domain yang A/AAAA-nya menunjuk ke mesin ini bila memakai Caddy.
- Tidak ada database eksternal, Redis, atau object storage. SQLite + lampiran
  hidup di `/data`.

## Cepat: satu container

```sh
docker run -d --name bajet --restart unless-stopped \
  -p 8080:8080 \
  -e APP_BASE_URL=http://localhost:8080 \
  -v bajet-data:/data \
  ghcr.io/mrrizkin/bajet:1.0.0
```

Buka `http://localhost:8080`. Request pertama diarahkan ke wizard `/setup`.
Ganti `APP_BASE_URL` dengan alamat yang benar-benar dibuka browser; alamat itu
dipakai WebAuthn dan tautan pairing perangkat.

Untuk build lokal tanpa registry:

```sh
docker build -t ghcr.io/mrrizkin/bajet:1.0.0 .
```

## Compose

```sh
cp .env.example .env        # opsional; compose punya default
docker compose -f deploy/compose.yml up -d
docker compose -f deploy/compose.yml logs -f bajet
```

`deploy/compose.yml` memakai image rilis, volume `bajet-data`, dan
`SECURITY_COOKIE_SECURE: "true"`. Container berjalan `read_only` dengan `/tmp`
sebagai tmpfs; satu-satunya jalur tulis adalah `/data`.

Variabel yang dibaca compose (semua punya default):

| Variabel | Default | Keterangan |
| --- | --- | --- |
| `APP_BASE_URL` | `http://localhost:8080` | origin publik; harus sama dengan URL di browser |
| `BAJET_PORT` | `8080` | port host yang dipetakan ke 8080 |
| `APP_TRUST_PROXY` | `false` | `true` bila di belakang reverse proxy |
| `APP_TIMEZONE` | `Asia/Jakarta` | zona tampilan tanggal |
| `LOG_LEVEL` | `info` | `debug`, `info`, `warn`, `error` |

Bind ke alamat tertentu bila port tidak boleh terbuka ke internet:

```yaml
ports:
  - "127.0.0.1:8080:8080"
# atau alamat Tailscale/LAN:
# - "100.x.y.z:8080:8080"
```

## TLS dengan Caddy

Caddy menerbitkan dan memperbarui sertifikat otomatis.

```sh
export BAJET_DOMAIN=bajet.example.com
export APP_BASE_URL=https://bajet.example.com
docker compose -f deploy/compose.yml -f deploy/compose.https.yml up -d
```

File `deploy/compose.https.yml` meng-include compose utama, menambah Caddy 2,
dan menyetel `APP_TRUST_PROXY=true` agar cookie dan log melihat skema HTTPS.
Domain diambil dari `BAJET_DOMAIN`; Caddyfile ada di `deploy/Caddyfile`.

Tanpa domain, tetap pakai mode cepat di localhost. Jangan mengarahkan pengguna
ke `http://` di jaringan publik: cookie sesi ditandai `Secure`, dan password
serta PDF melewati jaringan.

## Wizard pertama dan akun pasangan

1. Buka `APP_BASE_URL`; isi wizard: nama pengguna, nama tampilan, kata sandi,
   nama anggaran, bulan pertama.
2. Wizard membuat pengguna pertama (owner), anggaran, dan membership owner,
   lalu langsung masuk. Tidak ada pendaftaran publik.
3. Tambahkan akun pasangan dari **Pengaturan → Anggota** atau CLI:

   ```sh
   docker compose exec bajet /app/bajet user add \
     --username istri --display-name "Istri" --password-stdin
   ```

   Lalu di **Pengaturan → Anggota** pilih pengguna tersebut dan beri role
   `member`. Keduanya melihat anggaran yang sama; `member` tidak boleh
   menambah anggota atau melihat audit.
4. Pasangkan desktop/Android lewat **Pengaturan → Perangkat** (kode enam digit,
   berlaku lima menit).

## Backup

Backup adalah satu arsip `bajet-backup-YYYYMMDD-HHMMSS.tar.gz`: snapshot SQLite
(`VACUUM INTO`), lampiran PDF, dan `manifest.json` berisi versi skema serta
sha256 setiap entri.

Manual:

```sh
docker compose exec bajet /app/bajet backup --out /data/backups
```

Jadwal cron di host:

```cron
15 2 * * * cd /srv/bajet && docker compose exec -T bajet /app/bajet backup --out /data/backups >> /var/log/bajet-backup.log 2>&1
```

Salin `/data/backups` keluar mesin (rsync, restic, atau `docker cp`) minimal
seminggu sekali. Backup yang hanya ada di volume yang sama bukan backup.

Uji restore berkala ke volume baru, jangan ke data produksi:

```sh
docker run --rm -v bajet-restore:/data -v "$PWD/backup:/backup:ro" \
  --entrypoint /app/bajet ghcr.io/mrrizkin/bajet:1.0.0 \
  restore --from /backup/bajet-backup-20261213-021500.tar.gz --data-dir /data --force
```

Restore memverifikasi manifest dan sha256 setiap entri, menulis ke
`<DATA_DIR>.tmp`, lalu mengganti direktori tujuan sekaligus. Perintah mencetak
jumlah transaksi, akun, kategori, impor, dan lampiran yang dipulihkan.

## Upgrade

1. Backup dulu (lihat di atas).
2. Ganti tag image, lalu `docker compose up -d`.
3. Goose menjalankan migrasi yang belum ada saat start (`APP_AUTO_MIGRATE=true`).
4. Periksa `curl -fsS localhost:8080/ready` dan halaman utama.

Detail dan catatan breaking change ada di [`UPGRADE.md`](UPGRADE.md).

## Rollback

Rollback aplikasi bukan rollback skema. Kalau image baru gagal:

1. Stop container baru.
2. Restore arsip yang dibuat sebelum upgrade dengan binary yang sama dengan
   arsip itu (restore menolak arsip dari skema yang lebih baru).
3. Jalankan tag image lama terhadap direktori hasil restore.

## Hardening

- **Jangan buka port ke internet tanpa TLS.** Pakai Caddy, atau bind ke
  `127.0.0.1`/alamat Tailscale dan akses lewat VPN.
- `SECURITY_COOKIE_SECURE=true` di produksi. Set `false` hanya untuk uji LAN
  tanpa TLS, dan jangan lupa mengembalikannya.
- `SECURITY_CSRF_ENABLED=true` (default). Jangan matikan.
- Batasi laju di proxy bila terbuka ke internet. Contoh Caddy dengan plugin
  `caddy-ratelimit` (butuh image Caddy kustom):

  ```caddyfile
  rate_limit {
    zone login {
      key {remote_host}
      events 20
      window 1m
    }
  }
  ```

  Alternatif tanpa plugin: firewall yang hanya mengizinkan IP keluarga, atau
  Tailscale.
- Jalankan `docker compose exec bajet /app/bajet user list` untuk memastikan
  tidak ada akun tak dikenal.
- Satu anggaran per keluarga. Bajet tidak dirancang untuk multi-tenant publik.

## Monitoring

- `GET /health` — proses hidup; mengembalikan `{"status":"ok","version":"1.0.0"}`.
- `GET /ready` — database dan session store bisa dijangkau; 200 atau 503.
- `docker inspect --format '{{.State.Health.Status}}' bajet` memakai
  `/app/bajet healthcheck` (GET `/ready`, exit 0/1).
- Log terstruktur ke stdout. `request_id` ada di setiap baris request.

## Troubleshooting

| Gejala | Sebab dan tindakan |
| --- | --- |
| Impor gagal `password_required` | PDF e-statement terkunci. Unggah ulang dengan password PDF di kolom yang tersedia. |
| Impor gagal `password_incorrect` | Password PDF salah; coba password lain. Bank kadang memakai tanggal lahir atau NIK. |
| Impor gagal `unknown_bank` / `ambiguous_bank` | Profil bank tidak dikenali. Pilih bank manual lewat `POST /imports/{id}/retry` atau unggah format lain. |
| `balance_mismatch` | Saldo akhir statement tidak cocok dengan baris. Periksa halaman yang hilang; commit ditolak sampai saldo cocok. |
| Login `423 account_locked` | 10 percobaan salah dalam 15 menit. Tunggu 15 menit atau restart container (hitungan ada di memori per proses). |
| `502` dari Caddy | Container `bajet` belum sehat. Cek `docker compose ps` dan `docker logs`. |
| Cookie tidak tersimpan | `APP_BASE_URL` tidak sama dengan origin browser, atau `SECURITY_COOKIE_SECURE=true` dipakai di HTTP non-localhost. |

Perintah administrasi di container:

```sh
docker exec bajet /app/bajet version
docker exec bajet /app/bajet healthcheck
docker exec bajet /app/bajet user list
docker exec bajet /app/bajet upgrade-notes
```
