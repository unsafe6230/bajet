#![cfg_attr(not(debug_assertions), windows_subsystem = "windows")]

mod auth;
mod dialog;
mod error;
mod prefs;
mod updater;

use serde::Serialize;
use tauri::{AppHandle, Emitter, Manager, State};

use crate::error::CmdError;

#[derive(Debug, Clone, Serialize)]
struct VersionInfo {
    version: String,
    tauri: String,
}

#[tauri::command]
fn bajet_version() -> VersionInfo {
    VersionInfo {
        version: env!("CARGO_PKG_VERSION").to_string(),
        tauri: tauri::VERSION.to_string(),
    }
}

#[tauri::command]
async fn bajet_auth_store(token: String, server: String) -> Result<auth::StoreResult, CmdError> {
    auth::Auth::system().store(&token, &server)
}

#[tauri::command]
async fn bajet_auth_load() -> Result<Option<auth::AuthSession>, CmdError> {
    auth::Auth::system().load()
}

#[tauri::command]
async fn bajet_auth_clear() -> Result<(), CmdError> {
    auth::Auth::system().clear()
}

#[tauri::command]
async fn bajet_pick_pdf(app: AppHandle) -> Result<Option<dialog::PickedPdf>, CmdError> {
    dialog::pick_pdf(&app)
}

#[tauri::command]
async fn bajet_open_external(app: AppHandle, url: String) -> Result<(), CmdError> {
    dialog::open_external(&app, &url)
}

#[tauri::command]
async fn bajet_check_update(app: AppHandle) -> Result<updater::UpdateInfo, CmdError> {
    updater::check(&app).await
}

#[tauri::command]
fn bajet_take_pair_link(pending: State<'_, prefs::PendingPair>) -> Option<prefs::PairLink> {
    pending.take()
}

fn handle_pair_link(app: &AppHandle, raw: &str) {
    let Some(link) = prefs::parse_pair_link(raw) else {
        return;
    };
    if let Some(pending) = app.try_state::<prefs::PendingPair>() {
        pending.store(link.clone());
    }
    if let Some(window) = app.get_webview_window("main") {
        let _ = window.show();
        let _ = window.set_focus();
    }
    let _ = app.emit("bajet://pair", link);
}

fn main() {
    let builder = tauri::Builder::default()
        .plugin(tauri_plugin_single_instance::init(|app, argv, _cwd| {
            if let Some(url) = argv
                .iter()
                .find(|argument| argument.starts_with("bajet://"))
            {
                handle_pair_link(app, url);
            }
        }))
        .plugin(tauri_plugin_deep_link::init())
        .plugin(tauri_plugin_dialog::init())
        .plugin(tauri_plugin_opener::init())
        .manage(prefs::PendingPair::default());
    let builder = if updater::updater_enabled() {
        builder.plugin(tauri_plugin_updater::Builder::new().build())
    } else {
        builder
    };
    builder
        .invoke_handler(tauri::generate_handler![
            bajet_version,
            bajet_auth_store,
            bajet_auth_load,
            bajet_auth_clear,
            bajet_pick_pdf,
            bajet_open_external,
            bajet_check_update,
            bajet_take_pair_link,
        ])
        .setup(|app| {
            use tauri_plugin_deep_link::DeepLinkExt;

            let handle = app.handle().clone();
            app.deep_link().on_open_url(move |event| {
                for url in event.urls() {
                    handle_pair_link(&handle, url.as_str());
                }
            });
            if let Ok(Some(urls)) = app.deep_link().get_current() {
                for url in urls {
                    handle_pair_link(app.handle(), url.as_str());
                }
            }
            Ok(())
        })
        .run(tauri::generate_context!())
        .expect("error while running tauri application");
}
