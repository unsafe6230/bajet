fn main() {
    println!("cargo:rerun-if-env-changed=TAURI_SIGNING_PUBKEY");
    tauri_build::build()
}
