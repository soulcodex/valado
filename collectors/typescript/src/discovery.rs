use std::collections::BTreeSet;
use std::path::{Path, PathBuf};

use globset::{GlobBuilder, GlobSet, GlobSetBuilder};

use crate::config::ConfigContext;
use crate::observation::{DirectoryEntry, EntryKind, ObservedFs};
use crate::protocol::wire::{Diagnostic, DiagnosticCode};
use crate::selection;
use crate::util::{nfc, wire_path};

pub struct Seeds {
    pub files: Vec<PathBuf>,
    pub required: Vec<PathBuf>,
    pub diagnostics: Vec<Diagnostic>,
}

pub fn seeds(root: &Path, context: &ConfigContext, fs: &ObservedFs) -> Seeds {
    let mut diagnostics = Vec::new();
    let mut required = Vec::new();
    let selection = selection::effective(context);
    let include = matcher(&selection.patterns, cfg!(target_os = "macos"));
    let exclude = match &context.exclude {
        Some(patterns) => matcher(patterns, cfg!(target_os = "macos")),
        None => matcher(&default_excludes(context), cfg!(target_os = "macos")),
    };
    let (roots, escaping) = selection::enumeration_roots(root, context, &selection.patterns);
    for pattern in escaping {
        diagnostics.push(diagnostic(
            root,
            DiagnosticCode::UnrepresentablePath,
            &pattern,
        ));
    }
    let mut files = BTreeSet::new();
    let (walked, walk_errors) = walk_roots(&roots, &context.dir, fs);
    for path in walk_errors {
        diagnostics.push(diagnostic(root, DiagnosticCode::InputRead, &path));
    }
    for path in &walked {
        if !path.is_file() {
            continue;
        }
        let Some(kind) = media_kind(path) else {
            continue;
        };
        if kind == MediaKind::Json && !selection.explicit.contains(path) {
            continue;
        }
        let matched = include
            .as_ref()
            .is_some_and(|matcher| matcher.is_match(path));
        if !matched
            || exclude
                .as_ref()
                .is_some_and(|matcher| matcher.is_match(path))
        {
            continue;
        }
        if !selection.explicit.contains(path) && wildcard_skip(root, path) {
            continue;
        }
        if is_javascript(path) && !context.allow_js && !selection.explicit.contains(path) {
            continue;
        }
        files.insert(path.clone());
    }
    for path in &selection.explicit {
        if !path.starts_with(root) {
            required.push(path.clone());
            diagnostics.push(diagnostic(root, DiagnosticCode::UnrepresentablePath, path));
            continue;
        }
        if !path.is_file() {
            required.push(path.clone());
            diagnostics.push(diagnostic(
                root,
                DiagnosticCode::MissingRequiredSource,
                path,
            ));
        } else if media_kind(path).is_none() {
            required.push(path.clone());
            diagnostics.push(diagnostic(root, DiagnosticCode::UnsupportedSource, path));
        } else {
            files.insert(path.clone());
        }
    }
    for pattern in &selection.wildcard_files {
        let Some(single) = matcher(std::slice::from_ref(pattern), cfg!(target_os = "macos")) else {
            diagnostics.push(diagnostic(
                root,
                DiagnosticCode::MissingRequiredSource,
                pattern,
            ));
            continue;
        };
        if !walked.iter().any(|path| single.is_match(path)) {
            diagnostics.push(diagnostic(
                root,
                DiagnosticCode::MissingRequiredSource,
                pattern,
            ));
        }
    }
    Seeds {
        files: files.into_iter().collect(),
        required,
        diagnostics,
    }
}

pub fn media_kind(path: &Path) -> Option<MediaKind> {
    let name = path.file_name()?.to_str()?.to_ascii_lowercase();
    if name.ends_with(".json") {
        Some(MediaKind::Json)
    } else if name.ends_with(".d.ts") || name.ends_with(".d.mts") || name.ends_with(".d.cts") {
        Some(MediaKind::Declaration)
    } else if [".ts", ".tsx", ".mts", ".cts", ".js", ".jsx", ".mjs", ".cjs"]
        .iter()
        .any(|extension| name.ends_with(extension))
    {
        Some(MediaKind::Script)
    } else if name.ends_with(".vue") {
        Some(MediaKind::Vue)
    } else {
        None
    }
}

#[derive(Clone, Copy, PartialEq, Eq)]
pub enum MediaKind {
    Script,
    Declaration,
    Json,
    Vue,
}

fn is_javascript(path: &Path) -> bool {
    path.extension()
        .and_then(|extension| extension.to_str())
        .is_some_and(|extension| matches!(extension, "js" | "jsx" | "mjs" | "cjs"))
}

fn default_excludes(context: &ConfigContext) -> Vec<PathBuf> {
    let mut patterns = vec![
        context.dir.join("**/node_modules/**"),
        context.dir.join("**/bower_components/**"),
        context.dir.join("**/jspm_packages/**"),
    ];
    if let Some(out_dir) = &context.tsconfig.compiler_options.out_dir {
        patterns.push(context.dir.join(out_dir).join("**/*"));
    }
    if let Some(declaration_dir) = &context.tsconfig.compiler_options.declaration_dir {
        patterns.push(context.dir.join(declaration_dir).join("**/*"));
    }
    patterns
}

fn diagnostic(root: &Path, code: DiagnosticCode, path: &Path) -> Diagnostic {
    Diagnostic {
        code,
        path: wire_path(root, path),
        line: None,
        column: None,
    }
}

fn wildcard_skip(root: &Path, path: &Path) -> bool {
    let Ok(relative) = path.strip_prefix(root) else {
        return true;
    };
    relative.components().any(|component| {
        let name = component.as_os_str().to_string_lossy();
        name.starts_with('.') || name.ends_with(".min.js")
    })
}

fn walk_roots(
    roots: &[PathBuf],
    context_dir: &Path,
    fs: &ObservedFs,
) -> (Vec<PathBuf>, Vec<PathBuf>) {
    let mut walked = Vec::new();
    let mut errors = Vec::new();
    for directory in roots {
        if directory == context_dir {
            walk(directory, fs, &mut walked, &mut errors);
            continue;
        }
        match std::fs::metadata(directory) {
            Ok(metadata) if metadata.is_dir() => {
                walk(directory, fs, &mut walked, &mut errors);
            }
            Ok(_) => {}
            Err(error) if error.kind() == std::io::ErrorKind::NotFound => {}
            Err(_) => errors.push(directory.clone()),
        }
    }
    (walked, errors)
}

fn walk(directory: &Path, fs: &ObservedFs, files: &mut Vec<PathBuf>, errors: &mut Vec<PathBuf>) {
    let read_dir = match std::fs::read_dir(directory) {
        Ok(read_dir) => read_dir,
        Err(_) => {
            errors.push(directory.to_path_buf());
            return;
        }
    };
    let mut entries = Vec::new();
    for entry in read_dir {
        match entry {
            Ok(entry) => entries.push(entry),
            Err(_) => {
                errors.push(directory.to_path_buf());
                return;
            }
        }
    }
    entries.sort_by_key(std::fs::DirEntry::file_name);
    let mut enumerated = Vec::with_capacity(entries.len());
    for entry in entries {
        let path = entry.path();
        let file_type = match entry.file_type() {
            Ok(file_type) => file_type,
            Err(_) => {
                errors.push(path);
                continue;
            }
        };
        enumerated.push(DirectoryEntry {
            name: nfc(&entry.file_name().to_string_lossy()),
            kind: entry_kind(&file_type),
        });
        if file_type.is_dir() {
            let name = entry.file_name();
            let name = name.to_string_lossy();
            if matches!(
                name.as_ref(),
                "node_modules" | "bower_components" | "jspm_packages" | ".git" | ".hg" | ".svn"
            ) {
                continue;
            }
            walk(&path, fs, files, errors);
        } else if file_type.is_file() {
            files.push(path);
        }
    }
    fs.record_directory(directory, enumerated);
}

fn entry_kind(file_type: &std::fs::FileType) -> EntryKind {
    if file_type.is_symlink() {
        EntryKind::Symlink
    } else if file_type.is_dir() {
        EntryKind::Directory
    } else if file_type.is_file() {
        EntryKind::File
    } else {
        EntryKind::Other
    }
}

fn matcher(patterns: &[PathBuf], case_insensitive: bool) -> Option<GlobSet> {
    let mut builder = GlobSetBuilder::new();
    for pattern in patterns {
        let pattern = pattern.to_string_lossy().replace('\\', "/");
        let pattern = ts_glob(&pattern);
        builder.add(
            GlobBuilder::new(&pattern)
                .literal_separator(true)
                .case_insensitive(case_insensitive)
                .build()
                .ok()?,
        );
        builder.add(
            GlobBuilder::new(&format!("{pattern}/**"))
                .literal_separator(true)
                .case_insensitive(case_insensitive)
                .build()
                .ok()?,
        );
    }
    builder.build().ok()
}

fn ts_glob(pattern: &str) -> String {
    let mut output = String::with_capacity(pattern.len());
    for character in pattern.chars() {
        match character {
            '*' | '?' => output.push(character),
            '[' | ']' | '{' | '}' | '(' | ')' | '!' | '+' | '@' | '|' | '^' | '$' | '\\' => {
                output.push('\\');
                output.push(character);
            }
            _ => output.push(character),
        }
    }
    output
}
