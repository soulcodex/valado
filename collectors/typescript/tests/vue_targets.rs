mod vue_support;

use std::collections::BTreeSet;

use vue_support::{
    find_occurrence, fixture, fixture_with, frames, occurrence_set, of_kind, source_paths, write,
};

#[test]
fn typescript_imports_vue_and_vue_targets_close_over_vue_and_typescript() {
    let fixture = fixture_with(
        "{\"compilerOptions\":{\"module\":\"ESNext\",\"moduleResolution\":\"Bundler\"},\"files\":[\"src/main.ts\"]}\n",
    );
    write(&fixture.root, "src/main.ts", "import \"./widget.vue\";\n");
    write(
        &fixture.root,
        "src/widget.vue",
        "<script>\nimport \"./child.vue\";\n</script>\n",
    );
    write(
        &fixture.root,
        "src/child.vue",
        "<script setup lang=\"ts\">\nimport { value } from \"./dep.ts\";\n</script>\n",
    );
    write(&fixture.root, "src/dep.ts", "export const value = 1;\n");
    let frames = frames(&fixture.root);
    assert_eq!(of_kind(&frames, "diagnostic").len(), 0);
    assert_eq!(
        source_paths(&frames),
        BTreeSet::from([
            "src/child.vue".to_string(),
            "src/dep.ts".to_string(),
            "src/main.ts".to_string(),
            "src/widget.vue".to_string(),
        ])
    );
    assert_eq!(
        occurrence_set(&frames),
        BTreeSet::from([
            ("side-effect-import".to_string(), "./widget.vue".to_string()),
            ("side-effect-import".to_string(), "./child.vue".to_string()),
            ("static-import".to_string(), "./dep.ts".to_string()),
        ])
    );
    let root_edge = find_occurrence(&frames, "./widget.vue");
    assert_eq!(root_edge["source"], "src/main.ts");
    assert_eq!(root_edge["target"]["unit"], "src/widget.vue");
    let vue_edge = find_occurrence(&frames, "./child.vue");
    assert_eq!(vue_edge["source"], "src/widget.vue");
    assert_eq!(vue_edge["target"]["unit"], "src/child.vue");
    let type_edge = find_occurrence(&frames, "./dep.ts");
    assert_eq!(type_edge["source"], "src/child.vue");
    assert_eq!(type_edge["target"]["unit"], "src/dep.ts");
    for source in ["src/widget.vue", "src/child.vue"] {
        let payload = of_kind(&frames, "source")
            .into_iter()
            .find(|item| item["path"] == source)
            .expect("vue source");
        assert_eq!(payload["media"], "vue");
        assert_eq!(payload["contexts"], serde_json::json!(["tsconfig.json"]));
    }
}

#[test]
fn aliases_extension_priority_and_explicit_vue_targets_resolve() {
    let fixture = fixture_with(
        "{\"compilerOptions\":{\"module\":\"ESNext\",\"moduleResolution\":\"Bundler\",\"baseUrl\":\".\",\"paths\":{\"@/*\":[\"./src/*\"]}},\"include\":[\"src/**/*\"]}\n",
    );
    write(
        &fixture.root,
        "src/App.vue",
        "<script setup lang=\"ts\">\n\
import { choice } from \"./choice\";\n\
import { explicit } from \"./explicit.vue\";\n\
import { child } from \"@/components/Child\";\n\
</script>\n",
    );
    write(&fixture.root, "src/choice.ts", "export const choice = 1;\n");
    write(
        &fixture.root,
        "src/choice.vue",
        "<template><p>not chosen</p></template>\n",
    );
    write(
        &fixture.root,
        "src/explicit.vue",
        "<template><p>explicit</p></template>\n",
    );
    write(
        &fixture.root,
        "src/components/Child.vue",
        "<template><p>child</p></template>\n",
    );
    let frames = frames(&fixture.root);
    assert_eq!(of_kind(&frames, "diagnostic").len(), 0);
    assert_eq!(
        source_paths(&frames),
        BTreeSet::from([
            "src/App.vue".to_string(),
            "src/choice.ts".to_string(),
            "src/choice.vue".to_string(),
            "src/components/Child.vue".to_string(),
            "src/explicit.vue".to_string(),
        ])
    );
    assert_eq!(
        find_occurrence(&frames, "./choice")["target"]["unit"],
        "src/choice.ts"
    );
    assert_eq!(
        find_occurrence(&frames, "./explicit.vue")["target"]["unit"],
        "src/explicit.vue"
    );
    assert_eq!(
        find_occurrence(&frames, "@/components/Child")["target"]["unit"],
        "src/components/Child.vue"
    );
}

#[test]
fn vue_discovery_does_not_require_allow_js_and_skips_ordinary_javascript() {
    let fixture = fixture();
    write(
        &fixture.root,
        "src/App.vue",
        "<script>\nimport \"./dep.ts\";\n</script>\n",
    );
    write(&fixture.root, "src/dep.ts", "export const dep = 1;\n");
    write(&fixture.root, "src/helper.js", "export const helper = 1;\n");
    let frames = frames(&fixture.root);
    assert_eq!(of_kind(&frames, "diagnostic").len(), 0);
    assert_eq!(
        source_paths(&frames),
        BTreeSet::from(["src/App.vue".to_string(), "src/dep.ts".to_string()])
    );
    assert_eq!(
        occurrence_set(&frames),
        BTreeSet::from([("side-effect-import".to_string(), "./dep.ts".to_string())])
    );
}
