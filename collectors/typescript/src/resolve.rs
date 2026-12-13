use std::path::{Path, PathBuf};

use oxc_resolver::{ResolveContext, ResolveError, ResolverGeneric, TsConfig};

use crate::config::ConfigContext;
use crate::discovery::media_kind;
use crate::observation::ObservedFs;
use crate::options::base_options;
use crate::profile::Mode;
use crate::protocol::wire::Target;
use crate::util::{is_dependency_storage, package_name, wire_path};

pub struct Resolvers {
    pub import: ResolverGeneric<ObservedFs>,
    pub require: ResolverGeneric<ObservedFs>,
}

impl Resolvers {
    pub fn new(context: &ConfigContext, fs: &ObservedFs) -> Self {
        Self {
            import: ResolverGeneric::new_with_file_system(
                fs.clone(),
                base_options(context, Mode::Import),
            ),
            require: ResolverGeneric::new_with_file_system(
                fs.clone(),
                base_options(context, Mode::Require),
            ),
        }
    }
}

#[derive(Clone, Debug, PartialEq, Eq)]
pub enum TargetFacts {
    Project {
        unit: String,
        lexical: String,
        real: String,
        real_path: PathBuf,
    },
    External {
        identity: String,
        lexical: String,
        real: String,
    },
    Builtin {
        identity: String,
    },
}

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum ResolveFailure {
    Unresolved,
    OutsideRoot,
    NoIdentity,
}

pub fn resolve(
    resolver: &ResolverGeneric<ObservedFs>,
    root: &Path,
    importer_dir: &Path,
    specifier: &str,
    tsconfig: &TsConfig,
    extension_required: bool,
    fs: &ObservedFs,
) -> Result<TargetFacts, ResolveFailure> {
    if extension_required
        && specifier.starts_with('.')
        && Path::new(specifier).extension().is_none()
    {
        return Err(ResolveFailure::Unresolved);
    }
    let mut context = ResolveContext::default();
    let resolution =
        resolver.resolve_with_context(importer_dir, specifier, Some(tsconfig), &mut context);
    let resolution = match resolution {
        Ok(resolution) => resolution,
        Err(ResolveError::Builtin { resolved, .. }) => {
            let name = resolved.trim_start_matches("node:");
            return Ok(TargetFacts::Builtin {
                identity: format!("node/{name}"),
            });
        }
        Err(_) => return Err(ResolveFailure::Unresolved),
    };
    let lexical = resolution.path().to_path_buf();
    let real = std::fs::canonicalize(&lexical).map_err(|_| ResolveFailure::Unresolved)?;
    if !lexical.starts_with(root) || !real.starts_with(root) {
        return Err(ResolveFailure::OutsideRoot);
    }
    let mut lexical_wire = wire_path(root, &lexical).ok_or(ResolveFailure::OutsideRoot)?;
    let real_wire = wire_path(root, &real).ok_or(ResolveFailure::OutsideRoot)?;
    if is_dependency_storage(root, &real) {
        let identity = package_name(specifier).ok_or(ResolveFailure::NoIdentity)?;
        Ok(TargetFacts::External {
            identity,
            lexical: lexical_wire,
            real: real_wire,
        })
    } else {
        if let Some(wire) = workspace_lexical(fs, root, importer_dir, specifier, &real) {
            lexical_wire = wire;
        }
        Ok(TargetFacts::Project {
            unit: real_wire.clone(),
            lexical: lexical_wire,
            real: real_wire,
            real_path: real,
        })
    }
}

fn workspace_lexical(
    fs: &ObservedFs,
    root: &Path,
    importer_dir: &Path,
    specifier: &str,
    real: &Path,
) -> Option<String> {
    let name = package_name(specifier)?;
    let mut directory = importer_dir;
    loop {
        let link = directory.join("node_modules").join(&name);
        if let Some(target) = fs.observe_symlink(&link) {
            let joined = if target.is_absolute() {
                target
            } else {
                link.parent()?.join(target)
            };
            let link_real = std::fs::canonicalize(joined).ok()?;
            let rest = real.strip_prefix(link_real).ok()?;
            return wire_path(root, &link.join(rest));
        }
        if directory == root {
            return None;
        }
        directory = directory.parent()?;
        if !directory.starts_with(root) {
            return None;
        }
    }
}

pub fn target_wire(target: TargetFacts) -> Target {
    match target {
        TargetFacts::Project {
            unit,
            lexical,
            real,
            ..
        } => Target::Project {
            unit,
            lexical_path: lexical,
            real_path: real,
        },
        TargetFacts::External {
            identity,
            lexical,
            real,
        } => Target::External {
            identity,
            lexical_path: lexical,
            real_path: real,
        },
        TargetFacts::Builtin { identity } => Target::StandardLibrary { identity },
    }
}

pub fn file_url_target(
    root: &Path,
    importer: &Path,
    specifier: &str,
) -> Result<TargetFacts, ResolveFailure> {
    let joined = importer.parent().unwrap_or(root).join(specifier);
    let real = std::fs::canonicalize(joined).map_err(|_| ResolveFailure::Unresolved)?;
    if !real.starts_with(root) {
        return Err(ResolveFailure::OutsideRoot);
    }
    if !real.is_file() || media_kind(&real).is_none() {
        return Err(ResolveFailure::Unresolved);
    }
    let real_wire = wire_path(root, &real).ok_or(ResolveFailure::OutsideRoot)?;
    let lexical_wire = wire_path(root, &importer.parent().unwrap_or(root).join(specifier))
        .ok_or(ResolveFailure::OutsideRoot)?;
    Ok(TargetFacts::Project {
        unit: real_wire.clone(),
        lexical: lexical_wire,
        real: real_wire,
        real_path: real,
    })
}
