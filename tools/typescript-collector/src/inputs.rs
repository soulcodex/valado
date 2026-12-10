use std::collections::{BTreeMap, BTreeSet};
use std::path::{Path, PathBuf};

use crate::observation::{DirectoryEntry, EntryKind, Meta, Observations};
use crate::protocol::wire::{Input, InputEntry, InputEntryType, InputRole, InputState};
use crate::util::{is_dependency_storage, sha256_hex, symlink_target, wire_path};

pub fn build_inputs(
    root: &Path,
    observations: &Observations,
    configs: &BTreeSet<PathBuf>,
) -> Vec<Input> {
    let mut inputs = BTreeMap::<String, Input>::new();
    for (path, bytes) in &observations.files {
        let role = if configs.contains(path) {
            InputRole::Config
        } else if path.file_name().is_some_and(|name| name == "package.json") {
            InputRole::PackageManifest
        } else {
            continue;
        };
        if let Some(input) = file_input(root, path, role, bytes) {
            insert(&mut inputs, input);
        }
    }
    for (path, entries) in &observations.directories {
        if !path.starts_with(root) {
            continue;
        }
        if let Some(input) = directory_input(root, path, entries) {
            insert(&mut inputs, input);
        }
    }
    for (path, meta) in &observations.metadata {
        if *meta == Meta::Symlink
            && let Some(input) = workspace_link(root, observations, path)
        {
            insert(&mut inputs, input);
        }
    }
    for path in &observations.missing {
        let role = if is_config(path) {
            InputRole::Config
        } else {
            InputRole::ResolutionProbe
        };
        if let Some(path) = input_path(root, path) {
            insert(
                &mut inputs,
                Input {
                    path,
                    role,
                    state: InputState::Missing,
                    sha256: None,
                    link_target: None,
                    entries: None,
                },
            );
        }
    }
    inputs.into_values().collect()
}

fn input_path(root: &Path, path: &Path) -> Option<String> {
    if path == root {
        Some(".".to_string())
    } else {
        wire_path(root, path).filter(|path| !path.is_empty())
    }
}

fn is_config(path: &Path) -> bool {
    path.file_name()
        .is_some_and(|name| name == "tsconfig.json" || name == "jsconfig.json")
}

fn insert(inputs: &mut BTreeMap<String, Input>, input: Input) {
    let key = format!("{:?}:{:?}:{}", input.role, input.state, input.path);
    inputs.entry(key).or_insert(input);
}

fn file_input(root: &Path, path: &Path, role: InputRole, bytes: &[u8]) -> Option<Input> {
    Some(Input {
        path: input_path(root, path)?,
        role,
        state: InputState::File,
        sha256: Some(sha256_hex(bytes)),
        link_target: None,
        entries: None,
    })
}

fn workspace_link(root: &Path, observations: &Observations, path: &Path) -> Option<Input> {
    let target = observations.links.get(path)?;
    if !path.starts_with(root) || !is_dependency_storage(root, path) {
        return None;
    }
    let resolved = symlink_target(root, path, target)?;
    let target_wire = wire_path(root, &resolved)?;
    if target_wire.is_empty() || target_wire.split('/').any(|part| part == "node_modules") {
        return None;
    }
    Some(Input {
        path: wire_path(root, path)?,
        role: InputRole::WorkspaceLink,
        state: InputState::Symlink,
        sha256: None,
        link_target: Some(target_wire),
        entries: None,
    })
}

fn directory_input(root: &Path, path: &Path, entries: &[DirectoryEntry]) -> Option<Input> {
    let entries = entries
        .iter()
        .map(|entry| InputEntry {
            name: entry.name.clone(),
            entry_type: match entry.kind {
                EntryKind::File => InputEntryType::File,
                EntryKind::Directory => InputEntryType::Directory,
                EntryKind::Symlink => InputEntryType::Symlink,
                EntryKind::Other => InputEntryType::Other,
            },
        })
        .collect();
    Some(Input {
        path: input_path(root, path)?,
        role: InputRole::SourceDirectory,
        state: InputState::Directory,
        sha256: None,
        link_target: None,
        entries: Some(entries),
    })
}
