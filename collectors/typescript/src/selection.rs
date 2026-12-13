use std::collections::BTreeSet;
use std::path::{Path, PathBuf};

use crate::config::ConfigContext;

pub struct Selection {
    pub explicit: BTreeSet<PathBuf>,
    pub wildcard_files: Vec<PathBuf>,
    pub patterns: Vec<PathBuf>,
}

pub fn effective(context: &ConfigContext) -> Selection {
    let explicit = context
        .files
        .iter()
        .flatten()
        .filter(|path| !has_wildcard(path))
        .cloned()
        .collect();
    let wildcard_files: Vec<PathBuf> = context
        .files
        .iter()
        .flatten()
        .filter(|path| has_wildcard(path))
        .cloned()
        .collect();
    let mut patterns = context.include.clone().unwrap_or_else(|| {
        if context.files.is_none() {
            vec![context.dir.join("**/*")]
        } else {
            Vec::new()
        }
    });
    patterns.extend(wildcard_files.iter().cloned());
    Selection {
        explicit,
        wildcard_files,
        patterns,
    }
}

pub fn has_wildcard(path: &Path) -> bool {
    path.to_string_lossy().contains(['*', '?'])
}

pub fn enumeration_roots(
    root: &Path,
    context: &ConfigContext,
    patterns: &[PathBuf],
) -> (Vec<PathBuf>, Vec<PathBuf>) {
    if !within(root, &context.dir) {
        return (Vec::new(), vec![context.dir.clone()]);
    }
    let mut roots = BTreeSet::from([context.dir.clone()]);
    let mut escaping = Vec::new();
    for pattern in patterns {
        let Some(directory) = pattern_root(pattern) else {
            escaping.push(pattern.clone());
            continue;
        };
        if !within(root, &directory) {
            escaping.push(pattern.clone());
            continue;
        }
        roots.insert(directory);
    }
    let all: Vec<PathBuf> = roots.into_iter().collect();
    let roots = all
        .iter()
        .filter(|directory| {
            !all.iter()
                .any(|parent| parent != *directory && directory.starts_with(parent))
        })
        .cloned()
        .collect();
    (roots, escaping)
}

fn pattern_root(pattern: &Path) -> Option<PathBuf> {
    if !pattern.is_absolute() {
        return None;
    }
    let mut prefix = PathBuf::new();
    for component in pattern.components() {
        if component.as_os_str().to_string_lossy().contains(['*', '?']) {
            return Some(prefix);
        }
        prefix.push(component);
    }
    if prefix.is_dir() {
        Some(prefix)
    } else {
        prefix.parent().map(Path::to_path_buf)
    }
}

fn within(root: &Path, path: &Path) -> bool {
    path.strip_prefix(root).is_ok()
}
