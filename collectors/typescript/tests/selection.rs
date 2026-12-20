use std::collections::BTreeSet;
use std::fs;
use std::path::{Path, PathBuf};
use std::sync::atomic::{AtomicUsize, Ordering};

use serde_json::Value;
use valado_typescript_collector::collect;
use valado_typescript_collector::profile::PROFILE;
use valado_typescript_collector::protocol::Request;

static NEXT: AtomicUsize = AtomicUsize::new(0);

struct Fixture(PathBuf);

impl Drop for Fixture {
    fn drop(&mut self) {
        let _ = fs::remove_dir_all(&self.0);
    }
}

fn fixture() -> Fixture {
    let root = std::env::temp_dir().join(format!(
        "valado-selection-{}-{}",
        std::process::id(),
        NEXT.fetch_add(1, Ordering::Relaxed)
    ));
    let _ = fs::remove_dir_all(&root);
    fs::create_dir_all(&root).expect("create fixture root");
    Fixture(root)
}

fn write(root: &Path, path: &str, body: &str) {
    let path = root.join(path);
    fs::create_dir_all(path.parent().expect("fixture parent")).expect("create fixture parent");
    fs::write(path, body).expect("write fixture");
}

fn repository(config_path: &str, tsconfig: &str, files: &[(&str, &str)]) -> Fixture {
    let fixture = fixture();
    write(&fixture.0, config_path, tsconfig);
    for (path, body) in files {
        write(&fixture.0, path, body);
    }
    fixture
}

fn frames(root: &Path, projects: &[&str]) -> Vec<Value> {
    let request = Request {
        schema: "valado-typescript-facts/v1".to_string(),
        profile: PROFILE.to_string(),
        root: root.to_path_buf(),
        projects: projects.iter().map(PathBuf::from).collect(),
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

fn sources(frames: &[Value]) -> BTreeSet<String> {
    of_kind(frames, "source")
        .into_iter()
        .map(|source| source["path"].as_str().unwrap().to_string())
        .collect()
}

fn diagnostic_codes(frames: &[Value]) -> Vec<String> {
    of_kind(frames, "diagnostic")
        .into_iter()
        .map(|diagnostic| diagnostic["code"].as_str().unwrap().to_string())
        .collect()
}

#[test]
fn absent_selectors_default_to_typescript_family_without_json() {
    let fixture = repository(
        "tsconfig.json",
        r#"{"compilerOptions":{"module":"node16","moduleResolution":"node16"}}"#,
        &[
            ("package.json", "{\"type\":\"module\"}"),
            ("src/main.ts", "export const value = 1;\n"),
            ("src/types.d.ts", "export type Shape = { value: number };\n"),
            ("src/helper.js", "export const helper = 1;\n"),
            ("data.json", "{\"value\":1}"),
        ],
    );
    let frames = frames(&fixture.0, &["tsconfig.json"]);
    assert_eq!(
        sources(&frames),
        BTreeSet::from(["src/main.ts".to_string(), "src/types.d.ts".to_string()])
    );
    assert!(diagnostic_codes(&frames).is_empty());
    assert_eq!(of_kind(&frames, "start")[0]["requiredSources"], 2);
}

#[test]
fn explicit_empty_selectors_do_not_scan() {
    for (name, selectors) in [
        ("files", r#""files":[]"#),
        ("include", r#""include":[]"#),
        ("both", r#""files":[],"include":[]"#),
    ] {
        let fixture = repository(
            "tsconfig.json",
            &format!(
                r#"{{"compilerOptions":{{"module":"node16","moduleResolution":"node16"}},{selectors}}}"#
            ),
            &[
                ("src/main.ts", "export const value = 1;\n"),
                ("src/outside.ts", "export const outside = 1;\n"),
            ],
        );
        let frames = frames(&fixture.0, &["tsconfig.json"]);
        assert!(sources(&frames).is_empty(), "{name}");
        assert!(diagnostic_codes(&frames).is_empty(), "{name}");
        assert_eq!(of_kind(&frames, "start")[0]["requiredSources"], 0, "{name}");
    }
}

#[test]
fn explicit_files_select_only_listed_and_bypass_exclude() {
    let fixture = repository(
        "tsconfig.json",
        r#"{"compilerOptions":{"module":"node16","moduleResolution":"node16"},"files":["src/main.ts"],"exclude":["src/main.ts"]}"#,
        &[
            ("src/main.ts", "export const value = 1;\n"),
            ("src/outside.ts", "export const outside = 1;\n"),
        ],
    );
    let frames = frames(&fixture.0, &["tsconfig.json"]);
    assert_eq!(
        sources(&frames),
        BTreeSet::from(["src/main.ts".to_string()])
    );
    assert!(diagnostic_codes(&frames).is_empty());
}

#[test]
fn empty_solution_selects_referenced_project() {
    let fixture = repository(
        "tsconfig.json",
        r#"{"compilerOptions":{"module":"node16","moduleResolution":"node16"},"files":[],"references":[{"path":"packages/lib"}]}"#,
        &[
            (
                "packages/lib/tsconfig.json",
                r#"{"compilerOptions":{"module":"node16","moduleResolution":"node16"},"include":["src/**/*.ts"]}"#,
            ),
            ("packages/lib/src/index.ts", "export const value = 1;\n"),
        ],
    );
    let frames = frames(&fixture.0, &["tsconfig.json"]);
    assert_eq!(
        sources(&frames),
        BTreeSet::from(["packages/lib/src/index.ts".to_string()])
    );
    assert_eq!(of_kind(&frames, "context").len(), 2);
}

#[test]
fn sibling_anchored_include_is_enumerated() {
    let fixture = repository(
        "packages/app/tsconfig.json",
        r#"{"compilerOptions":{"module":"node16","moduleResolution":"node16"},"include":["../../shared/**/*.ts"]}"#,
        &[
            ("package.json", "{\"type\":\"module\"}"),
            ("packages/app/src/main.ts", "export const app = 1;\n"),
            (
                "shared/main.ts",
                "import { dep } from \"./dep.js\";\nexport const value = dep;\n",
            ),
            ("shared/dep.ts", "export const dep = 1;\n"),
        ],
    );
    let frames = frames(&fixture.0, &["packages/app/tsconfig.json"]);
    assert_eq!(
        sources(&frames),
        BTreeSet::from(["shared/dep.ts".to_string(), "shared/main.ts".to_string()])
    );
    assert_eq!(of_kind(&frames, "occurrence")[0]["specifier"], "./dep.js");
}

#[test]
fn inherited_anchored_include_is_not_rebased() {
    let fixture = repository(
        "packages/app/tsconfig.json",
        r#"{"extends":"../../tsconfig.base.json"}"#,
        &[
            ("package.json", "{\"type\":\"module\"}"),
            (
                "tsconfig.base.json",
                r#"{"compilerOptions":{"module":"node16","moduleResolution":"node16"},"include":["shared/**/*.ts"]}"#,
            ),
            ("packages/app/src/main.ts", "export const app = 1;\n"),
            ("packages/app/shared/decoy.ts", "export const decoy = 1;\n"),
            ("shared/main.ts", "export const value = 1;\n"),
        ],
    );
    let frames = frames(&fixture.0, &["packages/app/tsconfig.json"]);
    assert_eq!(
        sources(&frames),
        BTreeSet::from(["shared/main.ts".to_string()])
    );
}

#[test]
fn wildcard_allow_js_still_excludes_json() {
    let fixture = repository(
        "tsconfig.json",
        r#"{"compilerOptions":{"module":"node16","moduleResolution":"node16","allowJs":true}}"#,
        &[
            ("src/main.ts", "export const value = 1;\n"),
            ("src/helper.js", "export const helper = 1;\n"),
            ("src/types.d.ts", "export type Shape = { value: number };\n"),
            ("data.json", "{\"value\":1}"),
        ],
    );
    let frames = frames(&fixture.0, &["tsconfig.json"]);
    assert_eq!(
        sources(&frames),
        BTreeSet::from([
            "src/helper.js".to_string(),
            "src/main.ts".to_string(),
            "src/types.d.ts".to_string(),
        ])
    );
}

#[test]
fn explicit_and_imported_json_remain_sources() {
    let fixture = repository(
        "tsconfig.json",
        r#"{"compilerOptions":{"module":"node16","moduleResolution":"node16","resolveJsonModule":true},"files":["src/main.ts","explicit.json"]}"#,
        &[
            ("package.json", "{\"type\":\"module\"}"),
            (
                "src/main.ts",
                "import imported from \"../imported.json\";\nexport const value = imported;\n",
            ),
            ("explicit.json", "{\"explicit\":1}"),
            ("imported.json", "{\"imported\":1}"),
        ],
    );
    let frames = frames(&fixture.0, &["tsconfig.json"]);
    assert_eq!(
        sources(&frames),
        BTreeSet::from([
            "explicit.json".to_string(),
            "imported.json".to_string(),
            "src/main.ts".to_string(),
        ])
    );
}

#[test]
fn escaping_and_unsupported_selection_is_a_safe_non_pass() {
    let escaping = repository(
        "packages/app/tsconfig.json",
        r#"{"compilerOptions":{"module":"node16","moduleResolution":"node16"},"include":["../../../outside/**/*.ts"]}"#,
        &[],
    );
    let outside = escaping.0.with_file_name(format!(
        "outside-{}-{}",
        std::process::id(),
        NEXT.fetch_add(1, Ordering::Relaxed)
    ));
    write(&outside, "main.ts", "export const outside = 1;\n");
    let escaped = frames(&escaping.0, &["packages/app/tsconfig.json"]);
    assert!(sources(&escaped).is_empty());
    assert_eq!(
        diagnostic_codes(&escaped),
        vec!["unrepresentable-path".to_string()]
    );
    let _ = fs::remove_dir_all(outside);

    let unsupported = repository(
        "tsconfig.json",
        r#"{"compilerOptions":{"module":"node16","moduleResolution":"node16"},"files":["src/main.txt"]}"#,
        &[("src/main.txt", "not a source")],
    );
    let refused = frames(&unsupported.0, &["tsconfig.json"]);
    assert!(sources(&refused).is_empty());
    assert_eq!(
        diagnostic_codes(&refused),
        vec!["unsupported-source".to_string()]
    );
}
