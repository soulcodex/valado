#![allow(dead_code)]

use std::collections::BTreeSet;
use std::fs;
use std::path::{Path, PathBuf};
use std::sync::atomic::{AtomicUsize, Ordering};

use serde_json::Value;
use valado_typescript_collector::collect;
use valado_typescript_collector::profile::PROFILE;
use valado_typescript_collector::protocol::Request;

static NEXT: AtomicUsize = AtomicUsize::new(0);

pub struct Fixture {
    pub root: PathBuf,
}

impl Drop for Fixture {
    fn drop(&mut self) {
        let _ = fs::remove_dir_all(&self.root);
    }
}

pub fn fixture() -> Fixture {
    fixture_with(
        "{\"compilerOptions\":{\"module\":\"ESNext\",\"moduleResolution\":\"Bundler\"},\"include\":[\"src/**/*\"]}\n",
    )
}

pub fn fixture_with(tsconfig: &str) -> Fixture {
    let root = std::env::temp_dir().join(format!(
        "valado-vue-{}-{}",
        std::process::id(),
        NEXT.fetch_add(1, Ordering::Relaxed)
    ));
    let _ = fs::remove_dir_all(&root);
    fs::create_dir_all(&root).expect("create fixture root");
    write(&root, "package.json", "{\"type\":\"module\"}\n");
    write(&root, "tsconfig.json", tsconfig);
    Fixture { root }
}

pub fn write(root: &Path, relative: &str, body: &str) {
    let path = root.join(relative);
    fs::create_dir_all(path.parent().expect("fixture parent")).expect("create fixture parent");
    fs::write(path, body).expect("write fixture");
}

pub fn frames(root: &Path) -> Vec<Value> {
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

pub fn of_kind<'a>(frames: &'a [Value], kind: &str) -> Vec<&'a Value> {
    frames
        .iter()
        .filter(|frame| frame["kind"] == kind)
        .map(|frame| &frame["payload"])
        .collect()
}

pub fn occurrence_set(frames: &[Value]) -> BTreeSet<(String, String)> {
    of_kind(frames, "occurrence")
        .into_iter()
        .map(|occurrence| {
            (
                occurrence["form"].as_str().unwrap().to_string(),
                occurrence["specifier"].as_str().unwrap().to_string(),
            )
        })
        .collect()
}

pub fn find_occurrence<'a>(frames: &'a [Value], specifier: &str) -> &'a Value {
    of_kind(frames, "occurrence")
        .into_iter()
        .find(|occurrence| occurrence["specifier"] == specifier)
        .expect("occurrence")
}

pub fn source_paths(frames: &[Value]) -> BTreeSet<String> {
    of_kind(frames, "source")
        .into_iter()
        .map(|source| source["path"].as_str().unwrap().to_string())
        .collect()
}

pub fn has_diagnostic(frames: &[Value], code: &str, line: u64, column: u64) -> bool {
    of_kind(frames, "diagnostic").into_iter().any(|diagnostic| {
        diagnostic["code"] == code
            && diagnostic["path"] == "src/App.vue"
            && diagnostic["line"] == line
            && diagnostic["column"] == column
    })
}
