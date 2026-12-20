mod vue_support;

use std::collections::BTreeSet;

use vue_support::{
    find_occurrence, fixture, frames, has_diagnostic, occurrence_set, of_kind, write,
};

#[test]
fn cross_block_require_reference_is_unsupported_without_guessed_edge() {
    let fixture = fixture();
    let app = "<script lang=\"ts\">\n\
import { allowed } from \"./allowed.ts\";\n\
const require = (value: string) => value;\n\
export const value = allowed;\n\
</script>\n\
<script setup lang=\"ts\">\n\
const loaded = require(\"./forbidden.ts\");\n\
void loaded;\n\
</script>\n";
    write(&fixture.root, "src/App.vue", app);
    write(
        &fixture.root,
        "src/allowed.ts",
        "export const allowed = 1;\n",
    );
    write(
        &fixture.root,
        "src/forbidden.ts",
        "export const forbidden = 1;\n",
    );
    let frames = frames(&fixture.root);
    assert!(
        has_diagnostic(&frames, "unsupported-source", 7, 16),
        "{:?}",
        of_kind(&frames, "diagnostic")
    );
    assert_eq!(
        occurrence_set(&frames),
        BTreeSet::from([("static-import".to_string(), "./allowed.ts".to_string())])
    );
    assert_eq!(of_kind(&frames, "diagnostic").len(), 1);
}

#[test]
fn cross_block_create_require_and_loader_names_are_unsupported() {
    let fixture = fixture();
    let app = "<script lang=\"ts\">\n\
import { createRequire } from \"node:module\";\n\
const load = createRequire(import.meta.url);\n\
export const value = load;\n\
</script>\n\
<script setup lang=\"ts\">\n\
const loaded = load(\"./forbidden.ts\");\n\
const other = createRequire(import.meta.url)(\"./forbidden.ts\");\n\
void loaded;\n\
void other;\n\
</script>\n";
    write(&fixture.root, "src/App.vue", app);
    write(
        &fixture.root,
        "src/forbidden.ts",
        "export const forbidden = 1;\n",
    );
    let frames = frames(&fixture.root);
    assert!(has_diagnostic(&frames, "unsupported-source", 7, 16));
    assert!(has_diagnostic(&frames, "unsupported-source", 8, 15));
    assert_eq!(
        occurrence_set(&frames),
        BTreeSet::from([("static-import".to_string(), "node:module".to_string())])
    );
    assert_eq!(of_kind(&frames, "diagnostic").len(), 2);
}

#[test]
fn cross_block_url_reference_does_not_invent_a_file_url_edge() {
    let fixture = fixture();
    let app = "<script lang=\"ts\">\n\
const URL = class {};\n\
export const value = URL;\n\
</script>\n\
<script setup lang=\"ts\">\n\
const loaded = import(new URL(\"./forbidden.ts\", import.meta.url).href);\n\
</script>\n";
    write(&fixture.root, "src/App.vue", app);
    write(
        &fixture.root,
        "src/forbidden.ts",
        "export const forbidden = 1;\n",
    );
    let frames = frames(&fixture.root);
    assert!(
        has_diagnostic(&frames, "unsupported-source", 6, 27),
        "{:?}",
        of_kind(&frames, "diagnostic")
    );
    assert!(of_kind(&frames, "occurrence").is_empty());
    assert_eq!(of_kind(&frames, "diagnostic").len(), 1);
}

#[test]
fn same_name_loader_bindings_in_both_scripts_remain_independent() {
    let fixture = fixture();
    let app = "<script lang=\"ts\">\n\
import { createRequire } from \"node:module\";\n\
const load = createRequire(import.meta.url);\n\
export const first = load(\"./first.ts\");\n\
</script>\n\
<script setup lang=\"ts\">\n\
import { createRequire } from \"node:module\";\n\
const load = createRequire(import.meta.url);\n\
const second = load(\"./second.ts\");\n\
</script>\n";
    write(&fixture.root, "src/App.vue", app);
    write(&fixture.root, "src/first.ts", "export const first = 1;\n");
    write(&fixture.root, "src/second.ts", "export const second = 1;\n");
    let frames = frames(&fixture.root);
    assert_eq!(of_kind(&frames, "diagnostic").len(), 0);
    assert_eq!(
        occurrence_set(&frames),
        BTreeSet::from([
            ("static-import".to_string(), "node:module".to_string()),
            ("create-require".to_string(), "./first.ts".to_string()),
            ("create-require".to_string(), "./second.ts".to_string()),
        ])
    );
    assert_eq!(find_occurrence(&frames, "./first.ts")["line"], 4);
    assert_eq!(find_occurrence(&frames, "./second.ts")["line"], 9);
}

#[test]
fn erased_normal_type_alias_does_not_shadow_setup_global_url() {
    let fixture = fixture();
    let app = "<script lang=\"ts\">\n\
type URL = string;\n\
export const value = 1;\n\
</script>\n\
<script setup lang=\"ts\">\n\
const loaded = import(new URL(\"./dep.ts\", import.meta.url).href);\n\
void loaded;\n\
</script>\n";
    write(&fixture.root, "src/App.vue", app);
    write(&fixture.root, "src/dep.ts", "export const dep = 1;\n");
    let frames = frames(&fixture.root);
    assert_eq!(of_kind(&frames, "diagnostic").len(), 0);
    assert_eq!(
        occurrence_set(&frames),
        BTreeSet::from([("file-url".to_string(), "./dep.ts".to_string())])
    );
}

#[test]
fn setup_local_require_does_not_change_normal_global_require() {
    let fixture = fixture();
    let app = "<script lang=\"ts\">\n\
const dep = require(\"./dep.ts\");\n\
export const value = dep;\n\
</script>\n\
<script setup lang=\"ts\">\n\
const require = (value: string) => value;\n\
const local = require(\"./local.ts\");\n\
void local;\n\
</script>\n";
    write(&fixture.root, "src/App.vue", app);
    write(&fixture.root, "src/dep.ts", "export const dep = 1;\n");
    write(&fixture.root, "src/local.ts", "export const local = 1;\n");
    let frames = frames(&fixture.root);
    assert_eq!(of_kind(&frames, "diagnostic").len(), 0);
    assert_eq!(
        occurrence_set(&frames),
        BTreeSet::from([("require".to_string(), "./dep.ts".to_string())])
    );
}
