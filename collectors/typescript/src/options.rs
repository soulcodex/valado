use oxc_resolver::{
    EnforceExtension, ResolveOptions, TsconfigDiscovery, TsconfigOptions, TsconfigReferences,
};

use crate::config::ConfigContext;
use crate::profile::{EXTENSION_ALIASES, Mode, SFC_EXTENSIONS, TS_EXTENSIONS};

pub fn base_options(context: &ConfigContext, mode: Mode) -> ResolveOptions {
    ResolveOptions {
        tsconfig: Some(TsconfigDiscovery::Manual(TsconfigOptions {
            config_file: context.config_path.clone(),
            references: TsconfigReferences::Auto,
        })),
        condition_names: context
            .preset
            .conditions(mode)
            .iter()
            .map(|value| (*value).to_string())
            .collect(),
        extensions: extensions(context.resolve_json),
        extension_alias: EXTENSION_ALIASES
            .iter()
            .map(|(extension, aliases)| {
                (
                    extension.to_string(),
                    aliases.iter().map(|alias| alias.to_string()).collect(),
                )
            })
            .collect(),
        main_fields: vec![
            "types".to_string(),
            "typings".to_string(),
            "main".to_string(),
        ],
        main_files: vec!["index".to_string()],
        modules: vec!["node_modules".to_string()],
        symlinks: true,
        node_path: false,
        package_map: None,
        builtin_modules: true,
        module_type: true,
        enforce_extension: EnforceExtension::Disabled,
        ..ResolveOptions::default()
    }
}

fn extensions(resolve_json: bool) -> Vec<String> {
    let mut extensions: Vec<String> = TS_EXTENSIONS
        .iter()
        .map(|value| (*value).to_string())
        .collect();
    if resolve_json {
        extensions.push(".json".to_string());
    }
    extensions.extend(SFC_EXTENSIONS.iter().map(|value| (*value).to_string()));
    extensions
}
