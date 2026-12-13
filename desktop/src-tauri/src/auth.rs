use std::fs;
use std::path::{Path, PathBuf};

use serde::{Deserialize, Serialize};

use crate::error::CmdError;
use crate::prefs;

pub const SERVICE: &str = "id.prodak.bajet";
pub const TOKEN_ACCOUNT: &str = "session";
pub const SERVER_ACCOUNT: &str = "server";
const MAX_TOKEN_BYTES: usize = 4096;

#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize)]
#[serde(rename_all = "lowercase")]
pub enum Backend {
    Keychain,
    File,
}

#[derive(Debug, Clone, PartialEq, Eq, Serialize)]
#[serde(rename_all = "camelCase")]
pub struct AuthSession {
    pub token: String,
    pub server: String,
    pub backend: Backend,
}

#[derive(Debug, Clone, Serialize)]
pub struct StoreResult {
    pub backend: Backend,
}

#[derive(Debug, Serialize, Deserialize)]
struct StoredSession {
    token: String,
    server: String,
}

/// The tiny surface the auth flow needs from an OS keychain.
pub trait SecretStore: Send + Sync {
    fn get(&self, account: &str) -> Result<Option<String>, String>;
    fn set(&self, account: &str, value: &str) -> Result<(), String>;
    fn delete(&self, account: &str) -> Result<(), String>;
}

pub struct KeyringStore;

impl KeyringStore {
    fn entry(account: &str) -> Result<keyring::Entry, String> {
        keyring::Entry::new(SERVICE, account).map_err(|cause| cause.to_string())
    }
}

impl SecretStore for KeyringStore {
    fn get(&self, account: &str) -> Result<Option<String>, String> {
        match Self::entry(account)?.get_password() {
            Ok(value) => Ok(Some(value)),
            Err(keyring::Error::NoEntry) => Ok(None),
            Err(cause) => Err(cause.to_string()),
        }
    }

    fn set(&self, account: &str, value: &str) -> Result<(), String> {
        Self::entry(account)?
            .set_password(value)
            .map_err(|cause| cause.to_string())
    }

    fn delete(&self, account: &str) -> Result<(), String> {
        match Self::entry(account)?.delete_credential() {
            Ok(()) | Err(keyring::Error::NoEntry) => Ok(()),
            Err(cause) => Err(cause.to_string()),
        }
    }
}

pub struct FileStore {
    path: PathBuf,
}

impl FileStore {
    pub fn new(path: PathBuf) -> Self {
        Self { path }
    }

    fn session(&self) -> Result<Option<StoredSession>, CmdError> {
        let raw = match fs::read_to_string(&self.path) {
            Ok(raw) => raw,
            Err(cause) if cause.kind() == std::io::ErrorKind::NotFound => return Ok(None),
            Err(cause) => return Err(CmdError::from(cause)),
        };
        Ok(serde_json::from_str(&raw).ok())
    }

    fn save(&self, token: &str, server: &str) -> Result<(), CmdError> {
        if let Some(parent) = self.path.parent() {
            fs::create_dir_all(parent)?;
            restrict(parent, 0o700)?;
        }
        let body = serde_json::to_vec(&StoredSession {
            token: token.to_string(),
            server: server.to_string(),
        })
        .map_err(|cause| CmdError::new("io_error", cause.to_string()))?;
        let temporary = self.path.with_extension("tmp");
        fs::write(&temporary, body)?;
        restrict(&temporary, 0o600)?;
        fs::rename(&temporary, &self.path)?;
        restrict(&self.path, 0o600)
    }

    fn remove(&self) -> Result<(), CmdError> {
        match fs::remove_file(&self.path) {
            Ok(()) => Ok(()),
            Err(cause) if cause.kind() == std::io::ErrorKind::NotFound => Ok(()),
            Err(cause) => Err(CmdError::from(cause)),
        }
    }
}

#[cfg(unix)]
fn restrict(path: &Path, mode: u32) -> Result<(), CmdError> {
    use std::os::unix::fs::PermissionsExt;

    fs::set_permissions(path, fs::Permissions::from_mode(mode)).map_err(CmdError::from)
}

#[cfg(not(unix))]
fn restrict(_path: &Path, _mode: u32) -> Result<(), CmdError> {
    Ok(())
}

pub struct Auth {
    primary: Box<dyn SecretStore>,
    fallback: FileStore,
}

impl Auth {
    pub fn system() -> Self {
        let path = prefs::config_dir()
            .unwrap_or_else(|| PathBuf::from(".config/bajet"))
            .join("session.json");
        Self::new(Box::new(KeyringStore), path)
    }

    pub fn new(primary: Box<dyn SecretStore>, fallback_path: PathBuf) -> Self {
        Self {
            primary,
            fallback: FileStore::new(fallback_path),
        }
    }

    pub fn store(&self, token: &str, server: &str) -> Result<StoreResult, CmdError> {
        let token = token.trim();
        if token.is_empty() || token.len() > MAX_TOKEN_BYTES {
            return Err(CmdError::new(
                "invalid_token",
                "Token perangkat tidak valid.",
            ));
        }
        let server = normalize_server(server)?;
        if self.write_keychain(token, &server).is_ok() {
            let _ = self.fallback.remove();
            return Ok(StoreResult {
                backend: Backend::Keychain,
            });
        }
        let _ = self.primary.delete(TOKEN_ACCOUNT);
        let _ = self.primary.delete(SERVER_ACCOUNT);
        self.fallback.save(token, &server)?;
        Ok(StoreResult {
            backend: Backend::File,
        })
    }

    fn write_keychain(&self, token: &str, server: &str) -> Result<(), String> {
        self.primary.set(TOKEN_ACCOUNT, token)?;
        self.primary.set(SERVER_ACCOUNT, server)
    }

    pub fn load(&self) -> Result<Option<AuthSession>, CmdError> {
        if let Some(session) = self.load_keychain() {
            return Ok(Some(session));
        }
        let Some(stored) = self.fallback.session()? else {
            return Ok(None);
        };
        Ok(Some(AuthSession {
            token: stored.token,
            server: stored.server,
            backend: Backend::File,
        }))
    }

    fn load_keychain(&self) -> Option<AuthSession> {
        let token = self.primary.get(TOKEN_ACCOUNT).ok().flatten()?;
        let server = self.primary.get(SERVER_ACCOUNT).ok().flatten()?;
        if token.is_empty() || server.is_empty() {
            return None;
        }
        Some(AuthSession {
            token,
            server,
            backend: Backend::Keychain,
        })
    }

    pub fn clear(&self) -> Result<(), CmdError> {
        let _ = self.primary.delete(TOKEN_ACCOUNT);
        let _ = self.primary.delete(SERVER_ACCOUNT);
        self.fallback.remove()
    }
}

pub fn normalize_server(raw: &str) -> Result<String, CmdError> {
    let trimmed = raw.trim().trim_end_matches('/');
    let lower = trimmed.to_ascii_lowercase();
    if !lower.starts_with("http://") && !lower.starts_with("https://") {
        return Err(CmdError::new(
            "invalid_server",
            "Alamat server harus diawali http:// atau https://.",
        ));
    }
    let authority = trimmed
        .split_once("://")
        .map(|(_, rest)| rest)
        .unwrap_or_default();
    if authority.is_empty() || authority.contains(char::is_whitespace) {
        return Err(CmdError::new(
            "invalid_server",
            "Alamat server tidak valid.",
        ));
    }
    if authority.contains('/') || authority.contains('?') || authority.contains('#') {
        return Err(CmdError::new(
            "invalid_server",
            "Alamat server hanya boleh berisi skema, host, dan port.",
        ));
    }
    Ok(trimmed.to_string())
}

#[cfg(test)]
mod tests {
    use std::collections::HashMap;
    use std::sync::Mutex;

    use tempfile::TempDir;

    use super::*;

    #[derive(Default)]
    struct MemoryStore {
        entries: Mutex<HashMap<String, String>>,
        failing: bool,
    }

    impl MemoryStore {
        fn failing() -> Self {
            Self {
                entries: Mutex::new(HashMap::new()),
                failing: true,
            }
        }
    }

    impl SecretStore for MemoryStore {
        fn get(&self, account: &str) -> Result<Option<String>, String> {
            if self.failing {
                return Err("no secret service".into());
            }
            Ok(self.entries.lock().unwrap().get(account).cloned())
        }

        fn set(&self, account: &str, value: &str) -> Result<(), String> {
            if self.failing {
                return Err("no secret service".into());
            }
            self.entries
                .lock()
                .unwrap()
                .insert(account.to_string(), value.to_string());
            Ok(())
        }

        fn delete(&self, account: &str) -> Result<(), String> {
            if self.failing {
                return Err("no secret service".into());
            }
            self.entries.lock().unwrap().remove(account);
            Ok(())
        }
    }

    fn auth(store: impl SecretStore + 'static) -> (Auth, TempDir) {
        let dir = TempDir::new().unwrap();
        let auth = Auth::new(Box::new(store), dir.path().join("bajet/session.json"));
        (auth, dir)
    }

    #[test]
    fn store_load_and_clear_round_trip() {
        let (auth, _dir) = auth(MemoryStore::default());
        let stored = auth.store("token-abc", "http://localhost:8080/").unwrap();
        assert_eq!(stored.backend, Backend::Keychain);

        let loaded = auth.load().unwrap().unwrap();
        assert_eq!(loaded.token, "token-abc");
        assert_eq!(loaded.server, "http://localhost:8080");
        assert_eq!(loaded.backend, Backend::Keychain);

        auth.clear().unwrap();
        assert!(auth.load().unwrap().is_none());
    }

    #[test]
    fn keychain_failure_falls_back_to_a_0600_file() {
        let (auth, dir) = auth(MemoryStore::failing());
        let stored = auth.store("token-abc", "https://bajet.example").unwrap();
        assert_eq!(stored.backend, Backend::File);

        let path = dir.path().join("bajet/session.json");
        let loaded = auth.load().unwrap().unwrap();
        assert_eq!(loaded.token, "token-abc");
        assert_eq!(loaded.backend, Backend::File);

        #[cfg(unix)]
        {
            use std::os::unix::fs::PermissionsExt;
            let mode = fs::metadata(&path).unwrap().permissions().mode() & 0o777;
            assert_eq!(mode, 0o600);
        }

        auth.clear().unwrap();
        assert!(!path.exists());
    }

    #[test]
    fn server_must_be_an_http_origin() {
        assert_eq!(
            normalize_server("http://localhost:8080/").unwrap(),
            "http://localhost:8080"
        );
        assert_eq!(
            normalize_server("https://bajet.example").unwrap(),
            "https://bajet.example"
        );
        for raw in [
            "",
            "localhost:8080",
            "ftp://bajet.example",
            "http://",
            "http://bajet.example/api",
            "http://bajet example",
        ] {
            assert!(normalize_server(raw).is_err(), "{raw} should be rejected");
        }
    }

    #[test]
    fn rejects_empty_and_oversized_tokens() {
        let (auth, _dir) = auth(MemoryStore::default());
        assert_eq!(
            auth.store("", "http://localhost:8080").unwrap_err().code,
            "invalid_token"
        );
        let huge = "x".repeat(MAX_TOKEN_BYTES + 1);
        assert_eq!(
            auth.store(&huge, "http://localhost:8080").unwrap_err().code,
            "invalid_token"
        );
    }
}
