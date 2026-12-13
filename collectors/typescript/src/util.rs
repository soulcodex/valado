use std::collections::BTreeMap;
use std::fmt::Write;
use std::path::{Component, Path, PathBuf};

use sha2::{Digest, Sha256};
use unicode_normalization::UnicodeNormalization;

pub fn sha256_hex(bytes: &[u8]) -> String {
    let digest = Sha256::digest(bytes);
    let mut output = String::with_capacity(64);
    for byte in digest {
        write!(&mut output, "{byte:02x}").expect("writing to a String cannot fail");
    }
    output
}

pub fn nfc(value: &str) -> String {
    value.nfc().collect()
}

pub fn normalized_components(path: &Path) -> Vec<String> {
    let mut parts = Vec::new();
    for part in path.components() {
        match part {
            Component::Normal(value) => parts.push(nfc(&value.to_string_lossy())),
            Component::ParentDir => {
                parts.pop();
            }
            Component::CurDir | Component::RootDir | Component::Prefix(_) => {}
        }
    }
    parts
}

pub fn join_components(parts: &[String]) -> String {
    parts.join("/")
}

pub fn wire_path(root: &Path, path: &Path) -> Option<String> {
    let relative = path.strip_prefix(root).ok()?;
    Some(join_components(&normalized_components(relative)))
}

pub fn is_dependency_storage(root: &Path, path: &Path) -> bool {
    path.strip_prefix(root)
        .map(|relative| {
            normalized_components(relative)
                .iter()
                .any(|part| part == "node_modules")
        })
        .unwrap_or(false)
}

pub fn package_name(specifier: &str) -> Option<String> {
    if specifier.starts_with('.') || specifier.starts_with('/') || specifier.is_empty() {
        return None;
    }
    let mut parts = specifier.split('/');
    let first = parts.next()?;
    if first.starts_with('@') {
        let second = parts.next()?;
        Some(format!("{first}/{second}"))
    } else {
        Some(first.to_string())
    }
}

pub fn symlink_target(root: &Path, link: &Path, target: &Path) -> Option<PathBuf> {
    let resolved = if target.is_absolute() {
        target.to_path_buf()
    } else {
        link.parent()?.join(target)
    };
    if resolved.starts_with(root) {
        Some(resolved)
    } else {
        None
    }
}

pub fn claim_logical(
    logical: &mut BTreeMap<String, PathBuf>,
    root: &Path,
    path: &Path,
) -> Option<String> {
    let wire = wire_path(root, path)?;
    if wire.is_empty() {
        return None;
    }
    match logical.get(&wire) {
        Some(existing) if existing != path => None,
        _ => {
            logical.insert(wire.clone(), path.to_path_buf());
            Some(wire)
        }
    }
}
