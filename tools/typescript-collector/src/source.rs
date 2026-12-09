use std::path::Path;

use oxc_span::SourceType;

use crate::discovery::{MediaKind, media_kind};
use crate::observation::ObservedFs;
use crate::profile::MAX_SOURCE_BYTES;
use crate::protocol::wire::{SourceFormat, SourceGoal, SourceMedia};
use crate::util::sha256_hex;

pub struct LoadedSource {
    pub text: String,
    pub sha256: String,
    pub media: SourceMedia,
    pub parse_goal: Option<SourceGoal>,
    pub format: SourceFormat,
    pub source_type: Option<SourceType>,
}

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum SourceError {
    Read,
    TooLarge,
    InvalidUtf8,
    Unsupported,
}

pub fn load(
    path: &Path,
    format: SourceFormat,
    fs: &ObservedFs,
) -> Result<LoadedSource, SourceError> {
    let bytes = fs.read_bytes(path).map_err(|_| SourceError::Read)?;
    if u64::try_from(bytes.len()).unwrap_or(u64::MAX) > MAX_SOURCE_BYTES {
        return Err(SourceError::TooLarge);
    }
    let sha256 = sha256_hex(&bytes);
    let text = String::from_utf8(bytes).map_err(|_| SourceError::InvalidUtf8)?;
    let Some(kind) = media_kind(path) else {
        return Err(SourceError::Unsupported);
    };
    let media = match kind {
        MediaKind::Script => SourceMedia::Script,
        MediaKind::Declaration => SourceMedia::Declaration,
        MediaKind::Json => SourceMedia::Json,
    };
    if kind == MediaKind::Json {
        return Ok(LoadedSource {
            text,
            sha256,
            media,
            parse_goal: None,
            format: SourceFormat::Json,
            source_type: None,
        });
    }
    let source_type = SourceType::from_path(path).map_err(|_| SourceError::Unsupported)?;
    let parse_goal = if source_type.is_module() {
        SourceGoal::Module
    } else if source_type.is_commonjs() {
        SourceGoal::CommonJs
    } else {
        SourceGoal::Unambiguous
    };
    Ok(LoadedSource {
        text,
        sha256,
        media,
        parse_goal: Some(parse_goal),
        format,
        source_type: Some(source_type),
    })
}

pub fn format_for(root: &Path, path: &Path, fs: &ObservedFs) -> Option<SourceFormat> {
    let name = path
        .file_name()
        .and_then(|name| name.to_str())
        .unwrap_or_default();
    let lower = name.to_ascii_lowercase();
    if lower.ends_with(".mts") || lower.ends_with(".mjs") || lower.ends_with(".d.mts") {
        return Some(SourceFormat::Module);
    }
    if lower.ends_with(".cts") || lower.ends_with(".cjs") || lower.ends_with(".d.cts") {
        return Some(SourceFormat::CommonJs);
    }
    nearest_package_format(root, path, fs)
}

pub fn nearest_package_format(root: &Path, path: &Path, fs: &ObservedFs) -> Option<SourceFormat> {
    let mut directory = path.parent()?;
    loop {
        let manifest = directory.join("package.json");
        match fs.read_bytes(&manifest) {
            Ok(bytes) => {
                let value: serde_json::Value = serde_json::from_slice(&bytes).ok()?;
                return Some(
                    if value.get("type").and_then(|value| value.as_str()) == Some("module") {
                        SourceFormat::Module
                    } else {
                        SourceFormat::CommonJs
                    },
                );
            }
            Err(error) if error.kind() == std::io::ErrorKind::NotFound => {}
            Err(_) => return None,
        }
        if directory == root {
            return Some(SourceFormat::CommonJs);
        }
        directory = directory.parent()?;
        if !directory.starts_with(root) {
            return Some(SourceFormat::CommonJs);
        }
    }
}

pub fn source_format(root: &Path, path: &Path, fs: &ObservedFs) -> Option<SourceFormat> {
    match media_kind(path)? {
        MediaKind::Json => Some(SourceFormat::Json),
        MediaKind::Script | MediaKind::Declaration => format_for(root, path, fs),
    }
}
