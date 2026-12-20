use std::collections::BTreeSet;
use std::path::PathBuf;

use serde_json::Value;
use valado_typescript_collector::collect;
use valado_typescript_collector::profile::PROFILE;
use valado_typescript_collector::protocol::Request;

fn frames(name: &str) -> Vec<Value> {
    let root = PathBuf::from(env!("CARGO_MANIFEST_DIR"))
        .join("tests")
        .join("fixtures")
        .join(name);
    let request = Request {
        schema: "valado-typescript-facts/v1".to_string(),
        profile: PROFILE.to_string(),
        root,
        projects: vec![PathBuf::from("tsconfig.json")],
    };
    collect(&request)
        .expect("collect fixture")
        .frames()
        .into_iter()
        .map(|frame| serde_json::to_value(frame).expect("serialize frame"))
        .collect()
}

fn of_kind<'a>(frames: &'a [Value], kind: &str) -> Vec<&'a Value> {
    frames
        .iter()
        .filter(|frame| frame["kind"] == kind)
        .map(|frame| &frame["payload"])
        .collect()
}

fn occurrence_set(frames: &[Value]) -> BTreeSet<(String, String)> {
    of_kind(frames, "occurrence")
        .into_iter()
        .map(|payload| {
            (
                payload["form"].as_str().unwrap().to_string(),
                payload["specifier"].as_str().unwrap().to_string(),
            )
        })
        .collect()
}

fn find_occurrence<'a>(frames: &'a [Value], specifier: &str) -> &'a Value {
    of_kind(frames, "occurrence")
        .into_iter()
        .find(|payload| payload["specifier"] == specifier)
        .expect("occurrence")
}

#[test]
fn basic_fixture_reports_required_forms_and_targets() {
    let frames = frames("basic");
    assert_eq!(of_kind(&frames, "diagnostic").len(), 0);
    let expected = BTreeSet::from([
        ("side-effect-import".to_string(), "./side.js".to_string()),
        ("static-import".to_string(), "./dep.js".to_string()),
        ("static-import".to_string(), "./types.js".to_string()),
        ("re-export".to_string(), "./reexport.js".to_string()),
        ("re-export".to_string(), "./all.js".to_string()),
        ("import-equals".to_string(), "./eq".to_string()),
        ("require".to_string(), "./req".to_string()),
        ("static-import".to_string(), "node:module".to_string()),
        ("create-require".to_string(), "./loaded".to_string()),
        ("require".to_string(), "./template".to_string()),
        ("require".to_string(), "./tpl".to_string()),
        ("dynamic-import".to_string(), "./lazy.js".to_string()),
        ("file-url".to_string(), "./url.ts".to_string()),
        (
            "side-effect-import".to_string(),
            "../generated/excluded.js".to_string(),
        ),
        ("side-effect-import".to_string(), "lib".to_string()),
        ("side-effect-import".to_string(), "node:fs".to_string()),
        ("side-effect-import".to_string(), "./after.js".to_string()),
    ]);
    assert_eq!(occurrence_set(&frames), expected);
    assert!(!occurrence_set(&frames).contains(&("require".to_string(), "./shadowed".to_string())));
}

#[test]
fn basic_fixture_preserves_imported_excluded_sources_and_locations() {
    let frames = frames("basic");
    let sources: BTreeSet<String> = of_kind(&frames, "source")
        .into_iter()
        .map(|payload| payload["path"].as_str().unwrap().to_string())
        .collect();
    assert!(sources.contains("generated/excluded.ts"));
    assert!(sources.contains("src/main.mts"));

    let after = find_occurrence(&frames, "./after.js");
    assert_eq!(after["line"], 19);
    assert_eq!(after["column"], 28);
    let import_type = find_occurrence(&frames, "./types.js");
    assert_eq!(import_type["typeOnly"], true);
    let main = of_kind(&frames, "source")
        .into_iter()
        .find(|source| source["path"] == "src/main.mts")
        .expect("main source");
    assert_eq!(
        main["sha256"],
        "a8db931d17e070222622cf91ba95c476e26127439b739b3d24d67ccd57bd4105"
    );
    assert_eq!(of_kind(&frames, "occurrence").len(), 17);
}

#[test]
fn basic_fixture_classifies_external_and_standard_library() {
    let frames = frames("basic");
    let external = find_occurrence(&frames, "lib");
    assert_eq!(external["target"]["kind"], "external");
    assert_eq!(external["target"]["identity"], "lib");
    assert_eq!(
        external["target"]["lexicalPath"],
        "node_modules/lib/index.js"
    );
    let builtin = find_occurrence(&frames, "node:fs");
    assert_eq!(builtin["target"]["kind"], "standard-library");
    assert_eq!(builtin["target"]["identity"], "node/fs");
}

#[test]
fn basic_fixture_preserves_input_hashes_and_end_counts() {
    let frames = frames("basic");
    let inputs = of_kind(&frames, "input");
    let config = inputs
        .iter()
        .find(|input| input["role"] == "config" && input["path"] == "tsconfig.json")
        .expect("config input");
    assert_eq!(config["state"], "file");
    assert_eq!(
        config["sha256"],
        "8a7e3a2b464d25adf83e484d5612e9f394f67fe1b8b965dad6bd5e5f10c3624b"
    );
    let manifest = inputs
        .iter()
        .find(|input| input["role"] == "package-manifest" && input["path"] == "package.json")
        .expect("manifest input");
    assert_eq!(
        manifest["sha256"],
        "866944dcd32efd6c18150b6c68227c6c236b2a12c192f5f82c504651258402ae"
    );

    let start = &of_kind(&frames, "start")[0];
    let end = &of_kind(&frames, "end")[0];
    assert_eq!(start["requiredSources"], 15);
    assert_eq!(end["requiredSources"], 15);
    assert_eq!(end["completedSources"], 15);
    assert_eq!(end["sources"], of_kind(&frames, "source").len());
    assert_eq!(end["inputs"], inputs.len());
}

#[test]
fn node16_and_bundler_differ_on_extensionless_static_import() {
    let node = frames("mode/node16");
    assert_eq!(
        occurrence_set(&node),
        BTreeSet::from([("require".to_string(), "./dep".to_string())])
    );
    let diagnostics = of_kind(&node, "diagnostic");
    assert_eq!(diagnostics.len(), 1);
    assert_eq!(diagnostics[0]["code"], "unresolved-target");
    assert_eq!(diagnostics[0]["path"], "src/main.ts");
    assert_eq!(diagnostics[0]["line"], 1);
    assert_eq!(diagnostics[0]["column"], 8);

    let bundler = frames("mode/bundler");
    assert_eq!(
        occurrence_set(&bundler),
        BTreeSet::from([
            ("side-effect-import".to_string(), "./dep".to_string()),
            ("require".to_string(), "./dep".to_string()),
        ])
    );
    assert_eq!(of_kind(&bundler, "diagnostic").len(), 0);
}

#[test]
fn unsupported_profile_is_a_complete_safe_non_pass() {
    let frames = frames("profile-classic");
    let start = &of_kind(&frames, "start")[0];
    assert_eq!(start["contextCount"], 0);
    let diagnostics = of_kind(&frames, "diagnostic");
    assert_eq!(diagnostics.len(), 1);
    assert_eq!(diagnostics[0]["code"], "unsupported-profile");
    assert_eq!(diagnostics[0]["path"], "tsconfig.json");
    assert_eq!(of_kind(&frames, "end").len(), 1);
}

#[test]
fn missing_explicit_source_is_declared_but_not_completed() {
    let frames = frames("missing");
    let start = &of_kind(&frames, "start")[0];
    let end = &of_kind(&frames, "end")[0];
    assert_eq!(start["requiredSources"], 1);
    assert_eq!(end["completedSources"], 0);
    let diagnostics = of_kind(&frames, "diagnostic");
    assert_eq!(diagnostics.len(), 1);
    assert_eq!(diagnostics[0]["code"], "missing-required-source");
    assert_eq!(diagnostics[0]["path"], "src/missing.ts");
}

#[test]
fn parse_failure_keeps_source_identity_and_non_pass() {
    let frames = frames("parse");
    let sources = of_kind(&frames, "source");
    assert!(sources.iter().any(|source| source["path"] == "src/main.ts"));
    let diagnostics = of_kind(&frames, "diagnostic");
    assert!(diagnostics.iter().any(
        |diagnostic| diagnostic["code"] == "parse-error" && diagnostic["path"] == "src/main.ts"
    ));
    let end = &of_kind(&frames, "end")[0];
    assert_eq!(end["completedSources"], sources.len());
}

#[test]
fn missing_config_is_config_load_non_pass() {
    let frames = frames("no-config");
    let start = &of_kind(&frames, "start")[0];
    assert_eq!(start["contextCount"], 0);
    let diagnostics = of_kind(&frames, "diagnostic");
    assert_eq!(diagnostics.len(), 1);
    assert_eq!(diagnostics[0]["code"], "config-load");
    assert_eq!(diagnostics[0]["path"], "tsconfig.json");
    assert_eq!(of_kind(&frames, "end").len(), 1);
}
