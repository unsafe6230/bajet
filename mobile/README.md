# Bajet Mobile — Expo (Android rilis, iOS ditahan)

Satu paket kode untuk Android dan iOS. Android dibangun dan diuji; iOS belum
dibangun hanya karena tooling/akun Apple, bukan karena ada fork kode.

```
app/            expo-router: pair, (tabs)/{budget,transactions,import,settings},
                transaction/new, import/[id]
src/api/        client, types, budget, transactions, imports, pairing
src/lib/        money (string-only), dates, query, session (SecureStore), auth
src/ui/         komponen kecil sendiri (StyleSheet, bukan port Nuxt UI)
src/i18n/id.ts  seluruh teks Indonesia
__tests__/      money, client, pairing, filter transaksi
```

## Menjalankan

```sh
just mobile-deps                 # bun install --cwd mobile
just mobile-check                # tsc --noEmit + jest
just mobile-build                # expo prebuild + gradlew assembleRelease
just mobile-apk                  # path APK release
```

Prasyarat build Android: JDK 21 (Gradle 9/AGP 9 menolak JDK 27), Android SDK
dengan platform/build-tools yang diminta Expo, dan `ANDROID_HOME`. Set
`JAVA_HOME` ke JDK 21 sebelum `just mobile-build` bila `java` default lebih baru.

## Server lokal dan emulator

Server HTTP lokal diizinkan oleh build (`usesCleartextTraffic`) karena dipakai
untuk self-host dan pengujian. Alamat default layar pairing adalah
`http://10.0.2.2:8080` untuk emulator. Bila memakai `localhost`:

```sh
adb reverse tcp:8080 tcp:8080
```

Pasang APK lalu buka aplikasi:

```sh
adb install -r mobile/android/app/build/outputs/apk/release/app-release.apk
adb shell am start -n id.prodak.bajet/.MainActivity
```

Kode pairing dibuat dari web: **Pengaturan → Perangkat → Hubungkan perangkat**,
berlaku lima menit dan sekali pakai. Tidak ada password yang disimpan di
perangkat; token perangkat disimpan di `expo-secure-store`. Bila SecureStore
tidak tersedia, aplikasi menolak menyimpan dan menampilkan pesan — tidak ada
fallback ke AsyncStorage.

## Signing rilis

Tanpa env signing, `expo prebuild` menandatangani release dengan debug keystore
(untuk uji internal). Untuk rilis nyata, set:

```sh
export BAJET_KEYSTORE_PATH=/path/keystore.jks
export BAJET_KEYSTORE_PASSWORD=...
export BAJET_KEY_ALIAS=upload          # opsional, default upload
export BAJET_KEY_PASSWORD=...          # opsional, default kata sandi keystore
just mobile-build
```

`mobile/scripts/apply-signing.mjs` menambahkan `signingConfigs.release` ke
`android/app/build.gradle` hasil prebuild dan menolak build bila path diset
tanpa kata sandi. Keystore, kata sandi, APK, AAB, `node_modules`, dan
`mobile/android/` tidak pernah di-commit.

## iOS

Belum dibangun/diuji. `app.json` sudah memuat `ios.bundleIdentifier`
`id.prodak.bajet` dan kode tidak memakai API khusus Android. Saat akun/tooling
Apple tersedia: `bunx expo prebuild --platform ios`, buka workspace Xcode, dan
ulangi cek yang sama; tidak boleh membuat paket/fork kedua.

## Berkas impor

`expo-document-picker` menyalin PDF ke direktori cache, yang bisa dipurge
Android kapan saja (gejalanya unggahan gagal dengan `ENOENT`). Saat dipilih,
berkas dipindah ke `Paths.document/imports` (`stageUpload`) lalu dihapus setelah
unggahan selesai atau modal ditutup (`discardStaged`). Batas unggah 16 MB
diperiksa dari `asset.size` sebelum dikirim.
