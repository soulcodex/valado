use std::collections::{BTreeMap, BTreeSet};
use std::path::{Path, PathBuf};

use crate::observation::{Meta, Observations};
use crate::protocol::wire::{
    Diagnostic, DiagnosticCode, Input, InputEntry, InputEntryType, InputRole, InputState,
};
use crate::util::{is_dependency_storage, nfc, sha256_hex, symlink_target, wire_path};

pub struct BuiltInputs {
    pub inputs: Vec<Input>,
    pub diagnostics: Vec<Diagnostic>,
}

pub fn build_inputs(
    root: &Path,
    observations: &Observations,
    configs: &BTreeSet<PathBuf>,
) -> BuiltInputs {
    let mut inputs = BTreeMap::<String, Input>::new();
    let mut diagnostics = Vec::new();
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
    for (path, meta) in &observations.metadata {
        match meta {
            Meta::Directory => {
                if !path.starts_with(root) {
                    continue;
                }
                match directory_input(root, path) {
                    Some(input) => insert(&mut inputs, input),
                    None => diagnostics.push(Diagnostic {
                        code: DiagnosticCode::InputRead,
                        path: input_path(root, path),
                        line: None,
                        column: None,
                    }),
                }
            }
            Meta::Symlink => {
                if let Some(input) = workspace_link(root, observations, path) {
                    insert(&mut inputs, input);
                }
            }
            Meta::File => {}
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
    BuiltInputs {
        inputs: inputs.into_values().collect(),
        diagnostics,
    }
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

fn directory_input(root: &Path, path: &Path) -> Option<Input> {
    let mut entries = Vec::new();
    {
        let read_dir = std::fs::read_dir(path).ok()?;
        for entry in read_dir {
            let entry = entry.ok()?;
            let name = nfc(&entry.file_name().to_string_lossy());
            let entry_type = match entry.file_type() {
                Ok(file_type) if file_type.is_symlink() => InputEntryType::Symlink,
                Ok(file_type) if file_type.is_dir() => InputEntryType::Directory,
                Ok(file_type) if file_type.is_file() => InputEntryType::File,
                _ => InputEntryType::Other,
            };
            entries.push(InputEntry { name, entry_type });
        }
    }
    entries.sort_by(|left, right| left.name.cmp(&right.name));
    Some(Input {
        path: input_path(root, path)?,
        role: InputRole::SourceDirectory,
        state: InputState::Directory,
        sha256: None,
        link_target: None,
        entries: Some(entries),
    })
}
