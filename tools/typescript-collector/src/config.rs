use std::collections::{BTreeMap, BTreeSet};
use std::path::{Path, PathBuf};
use std::sync::Arc;

use oxc_resolver::{
    ResolveOptions, ResolverGeneric, TsConfig, TsconfigDiscovery, TsconfigOptions,
    TsconfigReferences,
};

use crate::observation::ObservedFs;
use crate::profile::Preset;
use crate::protocol::wire::{Diagnostic, DiagnosticCode};
use crate::selector;
use crate::util::{join_components, normalized_components, wire_path};

#[derive(Clone, Debug, PartialEq, Eq)]
pub struct ContextIdentity {
    preset: Preset,
    allow_js: bool,
    resolve_json: bool,
    base: Option<String>,
    paths: BTreeMap<String, Vec<String>>,
    root_dirs: Vec<String>,
    module_suffixes: Vec<String>,
    custom_conditions: Vec<String>,
}

pub struct ConfigContext {
    pub id: String,
    pub config_path: PathBuf,
    pub tsconfig: Arc<TsConfig>,
    pub preset: Preset,
    pub module: String,
    pub references: Vec<String>,
    pub dir: PathBuf,
    pub allow_js: bool,
    pub resolve_json: bool,
    pub files: Vec<PathBuf>,
    pub include: Vec<PathBuf>,
    pub exclude: Option<Vec<PathBuf>>,
    pub identity: ContextIdentity,
}

pub struct Configs {
    pub contexts: Vec<ConfigContext>,
    pub config_paths: BTreeSet<PathBuf>,
    pub diagnostics: Vec<Diagnostic>,
}

pub fn load(root: &Path, projects: &[PathBuf], fs: &ObservedFs) -> Configs {
    let mut configs = Configs {
        contexts: Vec::new(),
        config_paths: BTreeSet::new(),
        diagnostics: Vec::new(),
    };
    let mut seen = BTreeSet::new();
    for project in projects {
        let path = root.join(project);
        if !path.starts_with(root) {
            push(
                &mut configs.diagnostics,
                DiagnosticCode::UnrepresentablePath,
                Some(project.to_string_lossy().to_string()),
            );
            continue;
        }
        let resolver = resolver_for(&path, fs);
        let tsconfig = match resolver.resolve_tsconfig(&path) {
            Ok(tsconfig) => tsconfig,
            Err(_) => {
                push(
                    &mut configs.diagnostics,
                    DiagnosticCode::ConfigLoad,
                    Some(project.to_string_lossy().to_string()),
                );
                continue;
            }
        };
        add_context(root, &tsconfig, fs, &mut configs, &mut seen);
    }
    configs
}

fn resolver_for(config_path: &Path, fs: &ObservedFs) -> ResolverGeneric<ObservedFs> {
    let options = ResolveOptions {
        tsconfig: Some(TsconfigDiscovery::Manual(TsconfigOptions {
            config_file: config_path.to_path_buf(),
            references: TsconfigReferences::Auto,
        })),
        ..ResolveOptions::default()
    };
    ResolverGeneric::new_with_file_system(fs.clone(), options)
}

fn add_context(
    root: &Path,
    tsconfig: &Arc<TsConfig>,
    fs: &ObservedFs,
    configs: &mut Configs,
    seen: &mut BTreeSet<PathBuf>,
) {
    let config_path = tsconfig.path().to_path_buf();
    configs.config_paths.insert(config_path.clone());
    for extended in tsconfig.extended_paths() {
        configs.config_paths.insert(extended.clone());
    }
    if !seen.insert(config_path.clone()) {
        return;
    }
    if !tsconfig.diagnostics().is_empty() {
        push(
            &mut configs.diagnostics,
            DiagnosticCode::ConfigDiagnostic,
            wire_path(root, &config_path),
        );
    }
    let module = tsconfig.compiler_options.module.clone().unwrap_or_default();
    match build_context(root, tsconfig, fs, module) {
        Ok(context) => configs.contexts.push(context),
        Err(code) => push(
            &mut configs.diagnostics,
            code,
            wire_path(root, &config_path),
        ),
    }
    for reference in &tsconfig.references_resolved {
        add_context(root, reference, fs, configs, seen);
    }
}

fn build_context(
    root: &Path,
    tsconfig: &Arc<TsConfig>,
    fs: &ObservedFs,
    module: String,
) -> Result<ConfigContext, DiagnosticCode> {
    let preset = selector::admit(fs, tsconfig, &module)?;
    let config_path = tsconfig.path().to_path_buf();
    let dir = tsconfig.directory().to_path_buf();
    let allow_js = tsconfig.compiler_options.allow_js.unwrap_or(false);
    let resolve_json = tsconfig
        .compiler_options
        .resolve_json_module
        .unwrap_or(false);
    let base = match tsconfig.compiler_options.base_url.as_ref() {
        Some(base) if base.is_absolute() => base.clone(),
        Some(base) => dir.join(base),
        None => dir.clone(),
    };
    let paths: BTreeMap<String, Vec<PathBuf>> = tsconfig
        .compiler_options
        .paths
        .as_ref()
        .map(|paths| {
            paths
                .iter()
                .map(|(key, values)| (key.clone(), values.clone()))
                .collect()
        })
        .unwrap_or_default();
    let identity = ContextIdentity {
        preset,
        allow_js,
        resolve_json,
        base: if tsconfig.compiler_options.base_url.is_some() || !paths.is_empty() {
            Some(normalized_path(&base))
        } else {
            None
        },
        paths: paths
            .into_iter()
            .map(|(key, values)| {
                (
                    key,
                    values.iter().map(|value| normalized_path(value)).collect(),
                )
            })
            .collect(),
        root_dirs: tsconfig
            .compiler_options
            .root_dirs
            .clone()
            .unwrap_or_default()
            .iter()
            .map(|value| normalized_path(value))
            .collect(),
        module_suffixes: tsconfig
            .compiler_options
            .module_suffixes
            .clone()
            .unwrap_or_default(),
        custom_conditions: {
            let mut conditions = tsconfig
                .compiler_options
                .custom_conditions
                .clone()
                .unwrap_or_default();
            conditions.sort();
            conditions.dedup();
            conditions
        },
    };
    let references = tsconfig
        .references
        .iter()
        .filter_map(|reference| {
            let path = if reference.path.is_absolute() {
                reference.path.clone()
            } else {
                dir.join(&reference.path)
            };
            wire_path(root, &path)
        })
        .collect();
    Ok(ConfigContext {
        id: wire_path(root, &config_path).ok_or(DiagnosticCode::UnrepresentablePath)?,
        config_path,
        tsconfig: Arc::clone(tsconfig),
        preset,
        module,
        references,
        dir,
        allow_js,
        resolve_json,
        files: tsconfig.files.clone().unwrap_or_default(),
        include: tsconfig.include.clone().unwrap_or_default(),
        exclude: tsconfig.exclude.clone(),
        identity,
    })
}

fn normalized_path(path: &Path) -> String {
    join_components(&normalized_components(path))
}

fn push(diagnostics: &mut Vec<Diagnostic>, code: DiagnosticCode, path: Option<String>) {
    diagnostics.push(Diagnostic {
        code,
        path,
        line: None,
        column: None,
    });
}
