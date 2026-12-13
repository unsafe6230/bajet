use std::env;
use std::path::PathBuf;
use std::sync::Mutex;

use serde::{Deserialize, Serialize};

/// `<XDG_CONFIG_HOME>/bajet`, falling back to `$HOME/.config/bajet`.
pub fn config_dir() -> Option<PathBuf> {
    if let Ok(value) = env::var("XDG_CONFIG_HOME") {
        if !value.trim().is_empty() {
            return Some(PathBuf::from(value).join("bajet"));
        }
    }
    env::var("HOME")
        .ok()
        .filter(|value| !value.trim().is_empty())
        .map(|home| PathBuf::from(home).join(".config/bajet"))
}

#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub struct PairLink {
    pub server: String,
    pub code: String,
}

/// Holds a deep link that arrived before the webview started listening.
#[derive(Default)]
pub struct PendingPair(Mutex<Option<PairLink>>);

impl PendingPair {
    pub fn store(&self, link: PairLink) {
        if let Ok(mut slot) = self.0.lock() {
            *slot = Some(link);
        }
    }

    pub fn take(&self) -> Option<PairLink> {
        self.0.lock().ok().and_then(|mut slot| slot.take())
    }
}

/// Parses `bajet://pair?server=<url>&code=<6 digit>` without touching the webview.
pub fn parse_pair_link(raw: &str) -> Option<PairLink> {
    let query = raw.strip_prefix("bajet://pair?")?;
    let mut server = None;
    let mut code = None;
    for part in query.split('&') {
        let Some((key, value)) = part.split_once('=') else {
            continue;
        };
        let decoded = urlencoding::decode(value).ok()?.into_owned();
        match key {
            "server" => server = Some(decoded),
            "code" => code = Some(decoded),
            _ => {}
        }
    }
    let server = server.filter(|value| !value.trim().is_empty())?;
    let code =
        code.filter(|value| value.len() == 6 && value.chars().all(|c| c.is_ascii_digit()))?;
    Some(PairLink { server, code })
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn parses_the_deep_link_payload() {
        let link = parse_pair_link("bajet://pair?server=http%3A%2F%2Flocalhost%3A8080&code=123456")
            .unwrap();
        assert_eq!(link.server, "http://localhost:8080");
        assert_eq!(link.code, "123456");
    }

    #[test]
    fn rejects_other_schemes_and_bad_codes() {
        assert!(parse_pair_link("https://pair?code=123456").is_none());
        assert!(parse_pair_link("bajet://pair?server=http://localhost&code=12345").is_none());
        assert!(parse_pair_link("bajet://pair?code=123456").is_none());
    }

    #[test]
    fn pending_link_is_taken_once() {
        let pending = PendingPair::default();
        let link = PairLink {
            server: "http://localhost:8080".into(),
            code: "123456".into(),
        };
        pending.store(link.clone());
        assert_eq!(pending.take(), Some(link));
        assert_eq!(pending.take(), None);
    }
}
