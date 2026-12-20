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
        "valado-computed-url-{}-{}",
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

fn repository_at(root: &Path, files: &[(&str, &str)]) {
    write(root, "package.json", "{\"type\":\"module\"}\n");
    write(
        root,
        "tsconfig.json",
        "{\"compilerOptions\":{\"module\":\"node16\",\"moduleResolution\":\"node16\"},\"include\":[\"src/**/*.ts\"]}\n",
    );
    for (path, body) in files {
        write(root, path, body);
    }
}

fn repository(files: &[(&str, &str)]) -> Fixture {
    let fixture = fixture();
    repository_at(&fixture.0, files);
    fixture
}

fn frames(root: &Path) -> Vec<Value> {
    let request = Request {
        schema: "valado-typescript-facts/v1".to_string(),
        profile: PROFILE.to_string(),
        root: root.to_path_buf(),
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

fn occurrences(frames: &[Value]) -> BTreeSet<(String, String, String)> {
    of_kind(frames, "occurrence")
        .into_iter()
        .map(|payload| {
            (
                payload["form"].as_str().expect("form").to_string(),
                payload["specifier"]
                    .as_str()
                    .expect("specifier")
                    .to_string(),
                payload["target"]["unit"]
                    .as_str()
                    .or_else(|| payload["target"]["identity"].as_str())
                    .expect("target")
                    .to_string(),
            )
        })
        .collect()
}

fn diagnostics(frames: &[Value]) -> Vec<(String, String, u64)> {
    of_kind(frames, "diagnostic")
        .into_iter()
        .map(|payload| {
            (
                payload["code"].as_str().expect("code").to_string(),
                payload["path"].as_str().expect("path").to_string(),
                payload["line"].as_u64().expect("line"),
            )
        })
        .collect()
}

#[test]
fn computed_file_url_target_is_excluded_without_diagnostics() {
    let fixture = repository(&[(
        "src/main.ts",
        "const target = \"./dynamic.ts\";\nvoid import(new URL(target, import.meta.url).href);\n",
    )]);
    let facts = frames(&fixture.0);
    assert!(occurrences(&facts).is_empty(), "{:?}", occurrences(&facts));
    assert!(diagnostics(&facts).is_empty(), "{:?}", diagnostics(&facts));
    let end = of_kind(&facts, "end")[0];
    assert_eq!(end["completedSources"], 1);
    assert_eq!(end["occurrences"], 0);
    assert_eq!(end["diagnostics"], 0);
}

#[test]
fn computed_file_url_target_keeps_adjacent_and_nested_literals_checked() {
    let fixture = repository(&[
        (
            "src/main.ts",
            "const target = \"./dynamic.ts\";\n\
             void import(new URL(target, import.meta.url).href);\n\
             void import(new URL(\"./forbidden.ts\", import.meta.url).href);\n\
             void import(new URL(import(\"./nested.ts\"), import.meta.url).href);\n",
        ),
        ("src/forbidden.ts", "export const forbidden = 1;\n"),
        ("src/nested.ts", "export const nested = 1;\n"),
    ]);
    let facts = frames(&fixture.0);
    assert!(diagnostics(&facts).is_empty(), "{:?}", diagnostics(&facts));
    assert_eq!(
        occurrences(&facts),
        BTreeSet::from([
            (
                "file-url".to_string(),
                "./forbidden.ts".to_string(),
                "src/forbidden.ts".to_string(),
            ),
            (
                "dynamic-import".to_string(),
                "./nested.ts".to_string(),
                "src/nested.ts".to_string(),
            ),
        ])
    );
}

#[test]
fn supported_file_url_literal_failures_remain_non_pass() {
    let missing = repository(&[(
        "src/main.ts",
        "void import(new URL(\"./missing.ts\", import.meta.url).href);\n",
    )]);
    let missing_facts = frames(&missing.0);
    assert!(occurrences(&missing_facts).is_empty());
    assert_eq!(
        diagnostics(&missing_facts),
        vec![(
            "unresolved-target".to_string(),
            "src/main.ts".to_string(),
            1,
        )]
    );

    let base = fixture();
    let root = base.0.join("repo");
    repository_at(
        &root,
        &[(
            "src/main.ts",
            "void import(new URL(\"../../outside.ts\", import.meta.url).href);\n",
        )],
    );
    write(&base.0, "outside.ts", "export const outside = 1;\n");
    let escaped_facts = frames(&root);
    assert!(occurrences(&escaped_facts).is_empty());
    assert_eq!(
        diagnostics(&escaped_facts),
        vec![(
            "unrepresentable-path".to_string(),
            "src/main.ts".to_string(),
            1,
        )]
    );
}

#[test]
fn unsupported_static_file_url_forms_stay_non_pass() {
    let cases = [
        (
            1,
            "void import(new URL(\"./target.ts?raw\", import.meta.url).href);\n",
        ),
        (
            2,
            "const base = import.meta.url;\nvoid import(new URL(\"./target.ts\", base).href);\n",
        ),
        (1, "void import(new URL(\"./target.ts\").href);\n"),
    ];
    for (line, source) in cases {
        let fixture = repository(&[
            ("src/main.ts", source),
            ("src/target.ts", "export const target = 1;\n"),
        ]);
        let facts = frames(&fixture.0);
        assert!(occurrences(&facts).is_empty(), "{source}");
        assert_eq!(
            diagnostics(&facts),
            vec![(
                "unsupported-form".to_string(),
                "src/main.ts".to_string(),
                line,
            )],
            "{source}"
        );
    }
}
