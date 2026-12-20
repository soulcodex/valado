use std::collections::BTreeSet;
use std::path::PathBuf;

use serde_json::Value;
use valado_typescript_collector::collect;
use valado_typescript_collector::profile::PROFILE;
use valado_typescript_collector::protocol::Request;

fn frames(name: &str) -> Vec<Value> {
    let root = PathBuf::from(env!("CARGO_MANIFEST_DIR"))
        .join("tests/fixtures/overlap")
        .join(name);
    let request = Request {
        schema: "valado-typescript-facts/v1".to_string(),
        profile: PROFILE.to_string(),
        root,
        projects: vec![
            PathBuf::from("tsconfig.a.json"),
            PathBuf::from("tsconfig.b.json"),
        ],
    };
    collect(&request)
        .expect("collect overlap")
        .frames()
        .into_iter()
        .map(|frame| serde_json::to_value(frame).expect("serialize frame"))
        .collect()
}

fn kind<'a>(frames: &'a [Value], kind: &str) -> Vec<&'a Value> {
    frames
        .iter()
        .filter(|frame| frame["kind"] == kind)
        .map(|frame| &frame["payload"])
        .collect()
}

fn end(frames: &[Value]) -> &Value {
    kind(frames, "end")[0]
}

#[test]
fn conflicting_same_preset_seeds_do_not_pick_a_target() {
    let frames = frames("seed");
    assert_eq!(kind(&frames, "context").len(), 2);
    let diagnostics = kind(&frames, "diagnostic");
    assert_eq!(diagnostics.len(), 1);
    assert_eq!(diagnostics[0]["code"], "conflicting-context");
    assert_eq!(diagnostics[0]["path"], "main.ts");
    assert_eq!(kind(&frames, "occurrence").len(), 0);
    let source = kind(&frames, "source")
        .into_iter()
        .find(|source| source["path"] == "main.ts")
        .expect("main source");
    assert_eq!(
        source["contexts"],
        serde_json::json!(["tsconfig.a.json", "tsconfig.b.json"])
    );
    let end = end(&frames);
    assert_eq!(end["requiredSources"], 1);
    assert_eq!(end["completedSources"], 1);
    assert_eq!(end["occurrences"], 0);
    assert_eq!(end["diagnostics"], 1);
}

#[test]
fn equivalent_contexts_collapse_despite_different_config_ids_and_irrelevant_options() {
    let frames = frames("equivalent");
    assert_eq!(kind(&frames, "context").len(), 2);
    assert_eq!(kind(&frames, "diagnostic").len(), 0);
    let occurrences = kind(&frames, "occurrence");
    assert_eq!(occurrences.len(), 1);
    assert_eq!(occurrences[0]["specifier"], "alias");
    assert_eq!(occurrences[0]["target"]["unit"], "target.ts");
    let source = kind(&frames, "source")
        .into_iter()
        .find(|source| source["path"] == "main.ts")
        .expect("main source");
    assert_eq!(
        source["contexts"],
        serde_json::json!(["tsconfig.a.json", "tsconfig.b.json"])
    );
    let target = kind(&frames, "source")
        .into_iter()
        .find(|source| source["path"] == "target.ts")
        .expect("target source");
    assert_eq!(
        target["contexts"],
        serde_json::json!(["tsconfig.a.json", "tsconfig.b.json"])
    );
    assert_eq!(end(&frames)["occurrences"], 1);
}

#[test]
fn conflicting_closure_owner_suppresses_only_ambiguous_source_occurrences() {
    let frames = frames("closure");
    let diagnostics = kind(&frames, "diagnostic");
    assert_eq!(diagnostics.len(), 1);
    assert_eq!(diagnostics[0]["code"], "conflicting-context");
    assert_eq!(diagnostics[0]["path"], "b/main.ts");
    assert_eq!(diagnostics[0]["line"], 1);
    assert_eq!(diagnostics[0]["column"], 8);

    let occurrences: BTreeSet<(String, String)> = kind(&frames, "occurrence")
        .into_iter()
        .map(|occurrence| {
            (
                occurrence["source"].as_str().unwrap().to_string(),
                occurrence["specifier"].as_str().unwrap().to_string(),
            )
        })
        .collect();
    assert_eq!(
        occurrences,
        BTreeSet::from([
            ("a/main.ts".to_string(), "../shared.js".to_string()),
            ("b/main.ts".to_string(), "../shared.js".to_string()),
        ])
    );
    let sources: BTreeSet<String> = kind(&frames, "source")
        .into_iter()
        .map(|source| source["path"].as_str().unwrap().to_string())
        .collect();
    assert_eq!(
        sources,
        BTreeSet::from([
            "a/main.ts".to_string(),
            "b/main.ts".to_string(),
            "shared.ts".to_string(),
        ])
    );
    assert_eq!(end(&frames)["occurrences"], 2);
    assert_eq!(end(&frames)["diagnostics"], 1);
}

#[test]
fn contexts_are_emitted_in_normalized_id_order_without_changing_selection() {
    let root = std::env::temp_dir().join(format!(
        "valado-typescript-context-order-{}",
        std::process::id()
    ));
    let _ = std::fs::remove_dir_all(&root);
    for name in ["z", "a"] {
        let directory = root.join(name);
        std::fs::create_dir_all(&directory).expect("create context directory");
        std::fs::write(
            directory.join("tsconfig.json"),
            "{\"compilerOptions\":{\"module\":\"node16\",\"moduleResolution\":\"node16\"},\"files\":[]}",
        )
        .expect("write context config");
    }
    let request = Request {
        schema: "valado-typescript-facts/v1".to_string(),
        profile: PROFILE.to_string(),
        root: root.clone(),
        projects: vec![
            PathBuf::from("z/tsconfig.json"),
            PathBuf::from("a/tsconfig.json"),
        ],
    };
    let frames: Vec<Value> = collect(&request)
        .expect("collect ordered contexts")
        .frames()
        .into_iter()
        .map(|frame| serde_json::to_value(frame).expect("serialize frame"))
        .collect();
    let _ = std::fs::remove_dir_all(&root);

    let ids: Vec<&str> = kind(&frames, "context")
        .into_iter()
        .map(|context| context["id"].as_str().expect("context id"))
        .collect();
    assert_eq!(ids, vec!["a/tsconfig.json", "z/tsconfig.json"]);
    assert_eq!(kind(&frames, "diagnostic").len(), 0);
    assert_eq!(
        kind(&frames, "start")[0]["projects"],
        serde_json::json!(["z/tsconfig.json", "a/tsconfig.json"])
    );
}
