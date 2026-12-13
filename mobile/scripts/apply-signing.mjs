import { readFileSync, writeFileSync } from 'node:fs';

const path = process.env.BAJET_KEYSTORE_PATH;
if (!path) {
  process.exit(0);
}
const password = process.env.BAJET_KEYSTORE_PASSWORD;
if (!password) {
  console.error('BAJET_KEYSTORE_PASSWORD wajib diisi bila BAJET_KEYSTORE_PATH diset.');
  process.exit(1);
}
const alias = process.env.BAJET_KEY_ALIAS ?? 'upload';
const keyPassword = process.env.BAJET_KEY_PASSWORD ?? password;
const gradlePath = new URL('../android/app/build.gradle', import.meta.url);
let gradle = readFileSync(gradlePath, 'utf8');

const releaseConfig = `    signingConfigs {
        release {
            storeFile file(System.getenv("BAJET_KEYSTORE_PATH"))
            storePassword System.getenv("BAJET_KEYSTORE_PASSWORD")
            keyAlias System.getenv("BAJET_KEY_ALIAS") ?: "upload"
            keyPassword System.getenv("BAJET_KEY_PASSWORD") ?: System.getenv("BAJET_KEYSTORE_PASSWORD")
        }
        debug {`;
if (!gradle.includes('release {\n            storeFile file(System.getenv("BAJET_KEYSTORE_PATH"))')) {
  gradle = gradle.replace('    signingConfigs {\n        debug {', releaseConfig);
}
const debugSigning = 'signingConfig signingConfigs.debug';
const buildTypes = gradle.indexOf('buildTypes {');
const releaseIndex = buildTypes < 0 ? -1 : gradle.indexOf('release {', buildTypes);
if (buildTypes < 0 || releaseIndex < 0) {
  console.error('release build type tidak ditemukan di build.gradle.');
  process.exit(1);
}
const before = gradle.slice(0, releaseIndex);
const after = gradle.slice(releaseIndex).replace(debugSigning, 'signingConfig signingConfigs.release');
if (after === gradle.slice(releaseIndex)) {
  console.error('signingConfig release tidak ditemukan.');
  process.exit(1);
}
gradle = before + after;
writeFileSync(gradlePath, gradle);
console.log(`signing release memakai ${path} (alias ${alias}, ${keyPassword === password ? 'kata sandi keystore' : 'kata sandi kunci terpisah'})`);
