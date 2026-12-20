use std::fmt::Write as _;
use std::io::Write;
use std::path::PathBuf;
use std::process::{Command, Output, Stdio};

use serde_json::Value;
use sha2::{Digest, Sha256};

use valado_typescript_collector::profile::{LOCK_FILE, PROFILE, PROTOCOL};

fn binary() -> &'static str {
    env!("CARGO_BIN_EXE_valado-typescript-collector")
}

fn build_id() -> String {
    format!("{}/{}", env!("CARGO_PKG_NAME"), env!("CARGO_PKG_VERSION"))
}

fn lock_sha256() -> String {
    let mut encoded = String::with_capacity(64);
    for byte in Sha256::digest(LOCK_FILE.as_bytes()) {
        write!(encoded, "{byte:02x}").expect("format lock digest");
    }
    encoded
}

fn run(input: &[u8], argument: &str) -> Output {
    let mut child = Command::new(binary())
        .arg(argument)
        .stdin(Stdio::piped())
        .stdout(Stdio::piped())
        .stderr(Stdio::piped())
        .spawn()
        .expect("spawn collector");
    child
        .stdin
        .as_mut()
        .expect("stdin")
        .write_all(input)
        .expect("write request");
    child.wait_with_output().expect("collector output")
}

fn request(root: &PathBuf) -> Vec<u8> {
    serde_json::to_vec(&serde_json::json!({
        "schema": PROTOCOL,
        "profile": PROFILE,
        "root": root,
        "projects": ["tsconfig.json"]
    }))
    .expect("encode request")
}

#[test]
fn process_emits_one_complete_bounded_terminal() {
    let root = PathBuf::from(env!("CARGO_MANIFEST_DIR")).join("tests/fixtures/basic");
    let output = run(&request(&root), "collect");
    assert!(output.status.success());
    assert!(output.stderr.is_empty());
    let frames: Vec<Value> = String::from_utf8(output.stdout)
        .expect("utf8 stdout")
        .lines()
        .map(|line| serde_json::from_str(line).expect("ndjson frame"))
        .collect();
    assert!(frames.len() > 2);
    assert_eq!(frames.first().unwrap()["kind"], "start");
    assert_eq!(frames.last().unwrap()["kind"], "end");
    let start = frames.first().unwrap()["payload"]
        .as_object()
        .expect("start payload");
    assert_eq!(
        start.get("buildID").and_then(Value::as_str),
        Some(build_id().as_str())
    );
    assert_eq!(
        start.get("lockSHA256").and_then(Value::as_str),
        Some(lock_sha256().as_str())
    );
    assert!(!start.contains_key("buildId"));
    assert!(!start.contains_key("lockSha256"));
    for (index, frame) in frames.iter().enumerate() {
        assert_eq!(frame["sequence"], index as u64);
    }
    let end = &frames.last().unwrap()["payload"];
    let count = |kind: &str| frames.iter().filter(|frame| frame["kind"] == kind).count() as u64;
    assert_eq!(end["sources"], count("source"));
    assert_eq!(end["inputs"], count("input"));
    assert_eq!(end["occurrences"], count("occurrence"));
    assert_eq!(end["diagnostics"], count("diagnostic"));
    assert_eq!(end["completedSources"], count("source"));
}

#[test]
fn malformed_requests_emit_no_protocol_success() {
    let root = PathBuf::from(env!("CARGO_MANIFEST_DIR")).join("tests/fixtures/basic");
    let valid = request(&root);
    let mut unknown = valid.clone();
    unknown.pop();
    unknown.extend_from_slice(br#","extra":0}"#);
    let duplicate = format!(
        r#"{{"schema":"{PROTOCOL}","schema":"{PROTOCOL}","profile":"{PROFILE}","root":"/tmp","projects":["tsconfig.json"]}}"#
    );
    let wrong_schema = format!(
        r#"{{"schema":"wrong","profile":"{PROFILE}","root":"/tmp","projects":["tsconfig.json"]}}"#
    );
    for input in [
        &b""[..],
        &b"{"[..],
        unknown.as_slice(),
        duplicate.as_bytes(),
        wrong_schema.as_bytes(),
    ] {
        let output = run(input, "collect");
        assert_eq!(output.status.code(), Some(2));
        assert!(output.stdout.is_empty());
        assert!(!output.stderr.is_empty());
    }
}

#[test]
fn old_profile_request_emits_no_protocol_success() {
    let root = PathBuf::from(env!("CARGO_MANIFEST_DIR")).join("tests/fixtures/basic");
    let input = serde_json::to_vec(&serde_json::json!({
        "schema": PROTOCOL,
        "profile": "oxc-static-v2",
        "root": root,
        "projects": ["tsconfig.json"]
    }))
    .expect("encode old-profile request");
    let output = run(&input, "collect");
    assert_eq!(output.status.code(), Some(2));
    assert!(output.stdout.is_empty());
    assert!(String::from_utf8_lossy(&output.stderr).contains("unsupported profile: oxc-static-v2"));
}

#[test]
fn wrong_argv_emits_no_protocol_success() {
    let output = run(b"", "inspect");
    assert_eq!(output.status.code(), Some(2));
    assert!(output.stdout.is_empty());
    assert!(!output.stderr.is_empty());
}

#[test]
fn oversized_request_is_rejected_before_protocol_output() {
    use valado_typescript_collector::profile::MAX_REQUEST_BYTES;
    let input = vec![b'x'; MAX_REQUEST_BYTES + 1];
    let output = run(&input, "collect");
    assert_eq!(output.status.code(), Some(2));
    assert!(output.stdout.is_empty());
    assert!(!output.stderr.is_empty());
}
