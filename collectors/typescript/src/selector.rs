use std::collections::BTreeMap;
use std::path::Path;

use oxc_resolver::TsConfig;
use serde_json::Value;

use crate::observation::ObservedFs;
use crate::profile::Preset;
use crate::protocol::wire::DiagnosticCode;

pub fn admit(fs: &ObservedFs, tsconfig: &TsConfig, module: &str) -> Result<Preset, DiagnosticCode> {
    let module_resolution = string_selector(fs, tsconfig, "moduleResolution")?;
    let no_resolve = bool_selector(fs, tsconfig, "noResolve")?;
    let types = array_selector(fs, tsconfig, "types")?;
    let type_roots = array_selector(fs, tsconfig, "typeRoots")?;
    let module_detection = string_selector(fs, tsconfig, "moduleDetection")?;
    if no_resolve == Some(true)
        || types.is_some_and(|items| !items.is_empty())
        || type_roots.is_some_and(|items| !items.is_empty())
        || module_detection
            .as_deref()
            .is_some_and(|value| !value.eq_ignore_ascii_case("auto"))
    {
        return Err(DiagnosticCode::UnsupportedProfile);
    }
    preset(module_resolution.as_deref(), module)
}

fn preset(module_resolution: Option<&str>, module: &str) -> Result<Preset, DiagnosticCode> {
    let module = module.to_ascii_lowercase();
    match module_resolution.map(str::to_ascii_lowercase).as_deref() {
        Some("node16") if module == "node16" => Ok(Preset::Node16),
        Some("nodenext") if module == "nodenext" => Ok(Preset::NodeNext),
        Some("bundler") if module == "esnext" || module == "preserve" => Ok(Preset::Bundler),
        Some(_) => Err(DiagnosticCode::UnsupportedProfile),
        None if module == "node16" => Ok(Preset::Node16),
        None if module == "nodenext" => Ok(Preset::NodeNext),
        None if module == "preserve" => Ok(Preset::Bundler),
        None => Err(DiagnosticCode::UnsupportedProfile),
    }
}

fn selector(
    fs: &ObservedFs,
    tsconfig: &TsConfig,
    key: &str,
) -> Result<Option<Value>, DiagnosticCode> {
    let mut paths = vec![tsconfig.path().to_path_buf()];
    paths.extend(tsconfig.extended_paths().iter().cloned());
    for path in paths {
        let raw = RawConfig::read(fs, &path)?;
        if let Some(value) = raw.options.get(key) {
            return Ok(if value.is_null() {
                None
            } else {
                Some(value.clone())
            });
        }
        if raw.extends == Extends::Multiple {
            return Err(DiagnosticCode::UnsupportedProfile);
        }
    }
    Ok(None)
}

fn string_selector(
    fs: &ObservedFs,
    tsconfig: &TsConfig,
    key: &str,
) -> Result<Option<String>, DiagnosticCode> {
    match selector(fs, tsconfig, key)? {
        None => Ok(None),
        Some(Value::String(value)) => Ok(Some(value)),
        Some(_) => Err(DiagnosticCode::UnsupportedProfile),
    }
}

fn bool_selector(
    fs: &ObservedFs,
    tsconfig: &TsConfig,
    key: &str,
) -> Result<Option<bool>, DiagnosticCode> {
    match selector(fs, tsconfig, key)? {
        None => Ok(None),
        Some(Value::Bool(value)) => Ok(Some(value)),
        Some(_) => Err(DiagnosticCode::UnsupportedProfile),
    }
}

fn array_selector(
    fs: &ObservedFs,
    tsconfig: &TsConfig,
    key: &str,
) -> Result<Option<Vec<Value>>, DiagnosticCode> {
    match selector(fs, tsconfig, key)? {
        None => Ok(None),
        Some(Value::Array(items)) => Ok(Some(items)),
        Some(_) => Err(DiagnosticCode::UnsupportedProfile),
    }
}

struct RawConfig {
    options: BTreeMap<String, Value>,
    extends: Extends,
}

#[derive(PartialEq, Eq)]
enum Extends {
    None,
    Multiple,
}

impl RawConfig {
    fn read(fs: &ObservedFs, path: &Path) -> Result<Self, DiagnosticCode> {
        let bytes = fs
            .read_bytes(path)
            .map_err(|_| DiagnosticCode::UnsupportedProfile)?;
        let mut text = String::from_utf8(bytes).map_err(|_| DiagnosticCode::UnsupportedProfile)?;
        json_strip_comments::strip(&mut text).map_err(|_| DiagnosticCode::UnsupportedProfile)?;
        let value: Value =
            serde_json::from_str(&text).map_err(|_| DiagnosticCode::UnsupportedProfile)?;
        let options = value
            .get("compilerOptions")
            .and_then(Value::as_object)
            .map(|object| {
                object
                    .iter()
                    .map(|(key, value)| (key.clone(), value.clone()))
                    .collect()
            })
            .unwrap_or_default();
        let extends = match value.get("extends") {
            Some(Value::Array(_)) => Extends::Multiple,
            _ => Extends::None,
        };
        Ok(Self { options, extends })
    }
}
