use std::collections::BTreeMap;
use std::fs;
use std::path::{Path, PathBuf};

use serde_json::Value;
use valado_typescript_collector::collect;
use valado_typescript_collector::protocol::Request;

struct Fixture(PathBuf);

impl Drop for Fixture {
    fn drop(&mut self) {
        let _ = fs::remove_dir_all(&self.0);
    }
}

fn fixture() -> Fixture {
    let root = std::env::temp_dir().join(format!(
        "valado-typescript-inputs-{}-{:?}",
        std::process::id(),
        std::thread::current().id()
    ));
    let _ = fs::remove_dir_all(&root);
    write(&root.join("package.json"), "{\"type\":\"module\"}");
    write(
        &root.join("tsconfig.json"),
        "{\"compilerOptions\":{\"module\":\"node16\",\"moduleResolution\":\"node16\"},\"include\":[\"src/**/*.ts\"]}",
    );
    write(&root.join("src/a/main.ts"), "export const value = 1;\n");
    fs::create_dir_all(root.join("src/empty")).expect("create empty directory");
    Fixture(root)
}

fn write(path: &Path, body: &str) {
    fs::create_dir_all(path.parent().expect("fixture parent")).expect("create fixture parent");
    fs::write(path, body).expect("write fixture");
}

fn frames(root: &Path) -> Vec<Value> {
    let request = Request {
        schema: "valado-typescript-facts/v1".to_string(),
        profile: "oxc-static-v1".to_string(),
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

fn inputs_of_role<'a>(frames: &'a [Value], role: &str) -> Vec<&'a Value> {
    frames
        .iter()
        .filter(|frame| frame["kind"] == "input")
        .map(|frame| &frame["payload"])
        .filter(|payload| payload["role"] == role)
        .collect()
}

#[test]
fn enumeration_and_probe_facts_reflect_first_party_walk_time() {
    let fixture = fixture();
    let frames = frames(&fixture.0);
    let directories: BTreeMap<&str, &Value> = inputs_of_role(&frames, "source-directory")
        .into_iter()
        .map(|payload| (payload["path"].as_str().expect("directory path"), payload))
        .collect();
    assert_eq!(
        directories.keys().copied().collect::<Vec<_>>(),
        vec![".", "src", "src/a", "src/empty"]
    );
    assert_eq!(
        directories["src/empty"]["entries"],
        Value::Array(Vec::new())
    );
    let root_entries: Vec<&str> = directories["."]["entries"]
        .as_array()
        .expect("root entries")
        .iter()
        .map(|entry| entry["name"].as_str().expect("entry name"))
        .collect();
    assert_eq!(root_entries, vec!["package.json", "src", "tsconfig.json"]);
    assert_eq!(directories["src"]["entries"][0]["type"], "directory");
    assert_eq!(directories["src/a"]["entries"][0]["name"], "main.ts");
    assert_eq!(directories["src/a"]["entries"][0]["type"], "file");

    let missing: Vec<&str> = inputs_of_role(&frames, "resolution-probe")
        .into_iter()
        .map(|payload| payload["path"].as_str().expect("probe path"))
        .collect();
    assert_eq!(missing, vec!["src/a/package.json", "src/package.json"]);
    for payload in inputs_of_role(&frames, "resolution-probe") {
        assert_eq!(payload["state"], "missing");
    }

    let end = frames.last().expect("end frame");
    assert_eq!(end["kind"], "end");
    assert_eq!(
        end["payload"]["inputs"].as_u64().expect("input count"),
        frames
            .iter()
            .filter(|frame| frame["kind"] == "input")
            .count() as u64
    );
}
