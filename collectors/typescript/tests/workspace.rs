use std::fs;
use std::path::{Path, PathBuf};

use serde_json::Value;
use valado_typescript_collector::collect;
use valado_typescript_collector::profile::PROFILE;
use valado_typescript_collector::protocol::Request;

fn fixture() -> PathBuf {
    PathBuf::from(env!("CARGO_MANIFEST_DIR")).join("tests/fixtures/workspace")
}

fn frames(root: &Path) -> Vec<Value> {
    let request = Request {
        schema: "valado-typescript-facts/v1".to_string(),
        profile: PROFILE.to_string(),
        root: root.to_path_buf(),
        projects: vec![PathBuf::from("tsconfig.json")],
    };
    collect(&request)
        .expect("collect workspace")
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

fn occurrence(frames: &[Value]) -> &Value {
    kind(frames, "occurrence")
        .into_iter()
        .find(|payload| payload["specifier"] == "@fixture/lib")
        .expect("workspace occurrence")
}

fn link(frames: &[Value]) -> &Value {
    kind(frames, "input")
        .into_iter()
        .find(|input| input["role"] == "workspace-link")
        .expect("workspace link input")
}

fn manifest_sha(frames: &[Value], path: &str) -> String {
    kind(frames, "input")
        .into_iter()
        .find(|input| input["role"] == "package-manifest" && input["path"] == path)
        .and_then(|input| input["sha256"].as_str())
        .expect("manifest input")
        .to_string()
}

#[test]
fn contained_workspace_link_keeps_lexical_and_real_identity() {
    let frames = frames(&fixture());
    let occurrence = occurrence(&frames);
    assert_eq!(occurrence["target"]["kind"], "project");
    assert_eq!(occurrence["target"]["unit"], "packages/lib/index.ts");
    assert_eq!(
        occurrence["target"]["lexicalPath"],
        "node_modules/@fixture/lib/index.ts"
    );
    assert_eq!(occurrence["target"]["realPath"], "packages/lib/index.ts");

    let link = link(&frames);
    assert_eq!(link["path"], "node_modules/@fixture/lib");
    assert_eq!(link["state"], "symlink");
    assert_eq!(link["linkTarget"], "packages/lib");
    assert_eq!(
        manifest_sha(&frames, "packages/lib/package.json"),
        "09137c0ec0f1903d888e00b875741c8a4fcac8c9011e2043dc325f54f23c9bad"
    );
}

#[cfg(unix)]
#[test]
fn workspace_link_change_changes_next_operation_evidence() {
    let temp = std::env::temp_dir().join(format!("valado-workspace-{}", std::process::id()));
    let _ = fs::remove_dir_all(&temp);
    copy_tree(&fixture(), &temp);

    let first = frames(&temp);
    assert_eq!(
        occurrence(&first)["target"]["realPath"],
        "packages/lib/index.ts"
    );
    assert_eq!(link(&first)["linkTarget"], "packages/lib");

    let path = temp.join("node_modules/@fixture/lib");
    fs::remove_file(&path).expect("remove link");
    std::os::unix::fs::symlink("../../packages/next", &path).expect("replace link");

    let second = frames(&temp);
    assert_eq!(
        occurrence(&second)["target"]["realPath"],
        "packages/next/index.ts"
    );
    assert_eq!(
        occurrence(&second)["target"]["lexicalPath"],
        "node_modules/@fixture/lib/index.ts"
    );
    assert_eq!(link(&second)["linkTarget"], "packages/next");
    assert_eq!(
        manifest_sha(&second, "packages/next/package.json"),
        "ca94959d541ccc024a528c7294aa706389deb6a977589832ac0c10f34e05849a"
    );
    let _ = fs::remove_dir_all(&temp);
}

#[cfg(unix)]
fn copy_tree(source: &Path, target: &Path) {
    fs::create_dir_all(target).expect("create fixture copy");
    for entry in fs::read_dir(source).expect("read fixture").flatten() {
        let path = entry.path();
        let destination = target.join(entry.file_name());
        let file_type = entry.file_type().expect("fixture type");
        if file_type.is_symlink() {
            let link = fs::read_link(&path).expect("fixture link");
            std::os::unix::fs::symlink(link, destination).expect("copy fixture link");
        } else if file_type.is_dir() {
            copy_tree(&path, &destination);
        } else {
            fs::copy(&path, destination).expect("copy fixture file");
        }
    }
}

#[cfg(unix)]
#[test]
fn outside_root_workspace_link_is_non_pass() {
    let temp = std::env::temp_dir().join(format!("valado-outside-{}", std::process::id()));
    let _ = fs::remove_dir_all(&temp);
    copy_tree(&fixture(), &temp);
    let outside = std::env::temp_dir().join(format!("valado-target-{}", std::process::id()));
    let _ = fs::remove_dir_all(&outside);
    fs::create_dir_all(&outside).expect("outside package");
    fs::write(
        outside.join("package.json"),
        "{\"name\":\"@fixture/lib\",\"version\":\"3.0.0\",\"type\":\"module\",\"exports\":\"./index.ts\"}\n",
    )
    .expect("outside manifest");
    fs::write(outside.join("index.ts"), "export const outside = 3;\n").expect("outside source");

    let link_path = temp.join("node_modules/@fixture/lib");
    fs::remove_file(&link_path).expect("remove link");
    std::os::unix::fs::symlink(&outside, &link_path).expect("outside link");

    let frames = frames(&temp);
    assert!(
        kind(&frames, "occurrence")
            .iter()
            .all(|occurrence| occurrence["specifier"] != "@fixture/lib")
    );
    assert!(
        kind(&frames, "diagnostic")
            .iter()
            .any(|diagnostic| diagnostic["code"] == "unrepresentable-path")
    );
    let _ = fs::remove_dir_all(&temp);
    let _ = fs::remove_dir_all(&outside);
}
