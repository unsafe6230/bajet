use serde::Serialize;
use tauri::AppHandle;
use tauri_plugin_updater::UpdaterExt;

use crate::error::CmdError;

#[derive(Debug, Clone, Serialize)]
#[serde(rename_all = "camelCase")]
pub struct UpdateInfo {
    pub enabled: bool,
    pub version: Option<String>,
    pub notes: Option<String>,
}

/// Only a build made with a real signing key has an updater endpoint; without
/// it the command reports `enabled: false` instead of inventing a pubkey.
pub fn updater_enabled() -> bool {
    option_env!("TAURI_SIGNING_PUBKEY").is_some()
}

pub async fn check(app: &AppHandle) -> Result<UpdateInfo, CmdError> {
    if !updater_enabled() {
        return Ok(UpdateInfo {
            enabled: false,
            version: None,
            notes: None,
        });
    }
    let updater = app
        .updater()
        .map_err(|cause| CmdError::new("updater_unavailable", cause.to_string()))?;
    let update = updater
        .check()
        .await
        .map_err(|cause| CmdError::new("updater_failed", cause.to_string()))?;
    Ok(match update {
        Some(update) => UpdateInfo {
            enabled: true,
            version: Some(update.version),
            notes: update.body,
        },
        None => UpdateInfo {
            enabled: true,
            version: None,
            notes: None,
        },
    })
}
