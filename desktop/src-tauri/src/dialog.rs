use std::fs;
use std::path::Path;

use base64::Engine;
use serde::Serialize;
use tauri::{AppHandle, Wry};
use tauri_plugin_dialog::DialogExt;
use tauri_plugin_opener::OpenerExt;

use crate::error::CmdError;

pub const MAX_PDF_BYTES: u64 = 16 * 1024 * 1024;

#[derive(Debug, Clone, PartialEq, Eq, Serialize)]
#[serde(rename_all = "camelCase")]
pub struct PickedPdf {
    pub name: String,
    pub bytes_base64: String,
    pub size: u64,
}

pub fn validate_pdf(name: &str, size: u64) -> Result<(), CmdError> {
    if !name.to_ascii_lowercase().ends_with(".pdf") {
        return Err(CmdError::new("invalid_file_type", "Berkas harus PDF."));
    }
    if size == 0 {
        return Err(CmdError::new("empty_file", "Berkas kosong."));
    }
    if size > MAX_PDF_BYTES {
        return Err(CmdError::new("file_too_large", "Berkas melebihi 16 MB."));
    }
    Ok(())
}

pub fn validate_external(url: &str) -> Result<(), CmdError> {
    let lower = url.trim().to_ascii_lowercase();
    if !lower.starts_with("https://") && !lower.starts_with("http://") {
        return Err(CmdError::new(
            "invalid_url",
            "Hanya tautan http(s) yang dibuka.",
        ));
    }
    Ok(())
}

pub fn open_external(app: &AppHandle<Wry>, url: &str) -> Result<(), CmdError> {
    validate_external(url)?;
    app.opener()
        .open_url(url, None::<&str>)
        .map_err(|cause| CmdError::new("open_failed", cause.to_string()))
}

pub fn pick_pdf(app: &AppHandle<Wry>) -> Result<Option<PickedPdf>, CmdError> {
    let Some(selected) = app
        .dialog()
        .file()
        .add_filter("PDF", &["pdf"])
        .blocking_pick_file()
    else {
        return Ok(None);
    };
    let path = selected
        .into_path()
        .map_err(|cause| CmdError::new("invalid_path", cause.to_string()))?;
    read_pdf(&path).map(Some)
}

fn read_pdf(path: &Path) -> Result<PickedPdf, CmdError> {
    let name = path
        .file_name()
        .and_then(|value| value.to_str())
        .unwrap_or("statement.pdf")
        .to_string();
    let size = fs::metadata(path)?.len();
    validate_pdf(&name, size)?;
    let bytes = fs::read(path)?;
    if bytes.len() as u64 > MAX_PDF_BYTES {
        return Err(CmdError::new("file_too_large", "Berkas melebihi 16 MB."));
    }
    Ok(PickedPdf {
        name,
        bytes_base64: base64::engine::general_purpose::STANDARD.encode(bytes),
        size,
    })
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn accepts_a_pdf_at_the_limit() {
        assert!(validate_pdf("statement.PDF", MAX_PDF_BYTES).is_ok());
        assert!(validate_pdf("statement.pdf", 1).is_ok());
    }

    #[test]
    fn rejects_large_files_with_a_stable_code() {
        let failure = validate_pdf("statement.pdf", MAX_PDF_BYTES + 1).unwrap_err();
        assert_eq!(failure.code, "file_too_large");
    }

    #[test]
    fn rejects_wrong_extensions_and_empty_files() {
        assert_eq!(
            validate_pdf("statement.txt", 10).unwrap_err().code,
            "invalid_file_type"
        );
        assert_eq!(
            validate_pdf("statement.pdf", 0).unwrap_err().code,
            "empty_file"
        );
    }

    #[test]
    fn open_external_rejects_non_http_schemes() {
        assert_eq!(
            validate_external("file:///etc/passwd").unwrap_err().code,
            "invalid_url"
        );
        assert!(validate_external("https://bajet.example").is_ok());
    }
}
