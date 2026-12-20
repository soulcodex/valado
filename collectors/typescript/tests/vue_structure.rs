mod vue_support;

use std::collections::BTreeSet;

use vue_support::{
    find_occurrence, fixture, frames, has_diagnostic, occurrence_set, of_kind, source_paths, write,
};

#[test]
fn dual_scripts_parse_in_source_order_with_setup_first() {
    let fixture = fixture();
    let app = "<script setup lang=\"ts\">\n\
import { first } from \"./first.ts\";\n\
</script>\n\
<script lang=\"ts\">\n\
import { second } from \"./second.ts\";\n\
</script>\n";
    write(&fixture.root, "src/App.vue", app);
    write(&fixture.root, "src/first.ts", "export const first = 1;\n");
    write(&fixture.root, "src/second.ts", "export const second = 1;\n");
    let frames = frames(&fixture.root);
    assert_eq!(of_kind(&frames, "diagnostic").len(), 0);
    let ordered: Vec<&str> = of_kind(&frames, "occurrence")
        .into_iter()
        .map(|occurrence| occurrence["specifier"].as_str().unwrap())
        .collect();
    assert_eq!(ordered, vec!["./first.ts", "./second.ts"]);
    assert_eq!(find_occurrence(&frames, "./first.ts")["line"], 2);
    assert_eq!(find_occurrence(&frames, "./second.ts")["line"], 5);
}

#[test]
fn attribute_forms_quoted_angles_and_lookalikes_are_classified() {
    let fixture = fixture();
    let app = "<script-view>import \"./lookalike.ts\";</script-view>\n\
<template>\n\
  <div title=\"a > b\"><script>import \"./template-decoy.ts\"</script></div>\n\
  <!-- <script>import \"./template-comment.ts\"</script> -->\n\
</template>\n\
<script data-lang=\"coffee\"\n\
  generic=\"T extends Foo<Bar>\"\n\
  data-note=\"line one\n\
line two > value\" lang='ts' setup>\n\
import { model } from \"./model.ts\";\n\
</script>\n\
<script   data-setup=\"true\"   lang = \"js\"  >\n\
import \"./side.ts\";\n\
</script>\n";
    write(&fixture.root, "src/App.vue", app);
    write(&fixture.root, "src/model.ts", "export const model = 1;\n");
    write(&fixture.root, "src/side.ts", "export const side = 1;\n");
    let frames = frames(&fixture.root);
    assert_eq!(of_kind(&frames, "diagnostic").len(), 0);
    assert_eq!(
        occurrence_set(&frames),
        BTreeSet::from([
            ("static-import".to_string(), "./model.ts".to_string()),
            ("side-effect-import".to_string(), "./side.ts".to_string(),),
        ])
    );
}

#[test]
fn explicit_raw_script_languages_parse_without_unknown_fallbacks() {
    let cases = [
        ("", "const value = 1;\n"),
        ("js", "const value = 1;\n"),
        ("ts", "const value: number = 1;\n"),
        ("jsx", "const view = <div />;\n"),
        ("tsx", "const view = <div />;\n"),
    ];
    for (language, body) in cases {
        let fixture = fixture();
        let attribute = if language.is_empty() {
            String::new()
        } else {
            format!(" lang=\"{language}\"")
        };
        let app =
            format!("<script{attribute}>\nimport {{ dep }} from \"./dep.ts\";\n{body}</script>\n");
        write(&fixture.root, "src/App.vue", &app);
        write(&fixture.root, "src/dep.ts", "export const dep = 1;\n");
        let frames = frames(&fixture.root);
        assert_eq!(
            of_kind(&frames, "diagnostic").len(),
            0,
            "language {language:?}"
        );
        assert_eq!(
            occurrence_set(&frames),
            BTreeSet::from([("static-import".to_string(), "./dep.ts".to_string())]),
            "language {language:?}"
        );
        if language == "jsx" || language == "tsx" {
            assert_eq!(find_occurrence(&frames, "./dep.ts")["line"], 2);
        }
    }

    let fixture = fixture();
    write(
        &fixture.root,
        "src/App.vue",
        "<script>\nconst value: number = 1;\n</script>\n",
    );
    let frames = frames(&fixture.root);
    assert!(of_kind(&frames, "diagnostic").iter().any(|diagnostic| {
        diagnostic["code"] == "parse-error"
            && diagnostic["path"] == "src/App.vue"
            && diagnostic["line"] == 2
    }));
    assert!(of_kind(&frames, "occurrence").is_empty());
}

#[test]
fn unsupported_scripts_are_located_non_pass() {
    let cases: [(&str, &str, u64, u64); 10] = [
        (
            "unknown-language",
            "<script lang=\"coffee\">\nimport \"./dep.ts\";\n</script>\n",
            1,
            15,
        ),
        (
            "dynamic-colon-language",
            "<script :lang=\"ts\">\nimport \"./dep.ts\";\n</script>\n",
            1,
            9,
        ),
        (
            "dynamic-v-bind-language",
            "<script v-bind:lang=\"ts\">\nimport \"./dep.ts\";\n</script>\n",
            1,
            9,
        ),
        (
            "external-src",
            "<script src=\"./external.ts\">\nimport \"./dep.ts\";\n</script>\n",
            1,
            9,
        ),
        (
            "setup-with-src",
            "<script setup src=\"./external.ts\"></script>\n",
            1,
            15,
        ),
        (
            "unterminated-script",
            "<script lang=\"ts\">\nimport \"./dep.ts\";\n",
            1,
            1,
        ),
        (
            "unterminated-comment",
            "<!-- <script>import \"./dep.ts\";</script>",
            1,
            1,
        ),
        (
            "unterminated-quote",
            "<script lang=\"ts>\nconst value = 1;\n",
            1,
            14,
        ),
        (
            "malformed-closing",
            "<script lang=\"ts\">\nimport \"./dep.ts\";\n</script foo>\n",
            3,
            1,
        ),
        (
            "uppercase-tag",
            "<Script lang=\"ts\">\nimport \"./dep.ts\";\n</Script>\n",
            1,
            1,
        ),
    ];
    for (name, app, line, column) in cases {
        let fixture = fixture();
        write(&fixture.root, "src/App.vue", app);
        write(&fixture.root, "src/dep.ts", "export const dep = 1;\n");
        let frames = frames(&fixture.root);
        assert!(
            has_diagnostic(&frames, "unsupported-source", line, column),
            "{name}: {:?}",
            of_kind(&frames, "diagnostic")
        );
        assert!(of_kind(&frames, "occurrence").is_empty(), "{name}");
    }

    let fixture = fixture();
    write(
        &fixture.root,
        "src/App.vue",
        "<script lang=\"ts\" lang=\"js\">\nimport \"./dep.ts\";\n</script>\n",
    );
    write(&fixture.root, "src/dep.ts", "export const dep = 1;\n");
    let frames = frames(&fixture.root);
    assert!(has_diagnostic(&frames, "unsupported-source", 1, 19));
    assert!(of_kind(&frames, "occurrence").is_empty());
}

#[test]
fn duplicate_script_blocks_are_located_not_ignored() {
    for setup in ["", " setup"] {
        let fixture = fixture();
        let app = format!(
            "<script{setup} lang=\"ts\">\nimport \"./dep.ts\";\n</script>\n\
<script{setup} lang=\"ts\">\nimport \"./dep.ts\";\n</script>\n"
        );
        write(&fixture.root, "src/App.vue", &app);
        write(&fixture.root, "src/dep.ts", "export const dep = 1;\n");
        let frames = frames(&fixture.root);
        assert!(has_diagnostic(&frames, "unsupported-source", 4, 1));
        assert_eq!(of_kind(&frames, "occurrence").len(), 1);
        assert_eq!(find_occurrence(&frames, "./dep.ts")["line"], 2);
    }
}

#[test]
fn valid_script_after_unsupported_script_is_still_reported() {
    let fixture = fixture();
    let app = "<script lang=\"ts\">\n\
import { value } from \"./dep.ts\";\n\
</script>\n\
<script lang=\"coffee\">\n\
import \"./bad.ts\";\n\
</script>\n";
    write(&fixture.root, "src/App.vue", app);
    write(&fixture.root, "src/dep.ts", "export const dep = 1;\n");
    let frames = frames(&fixture.root);
    assert!(has_diagnostic(&frames, "unsupported-source", 4, 15));
    assert_eq!(
        occurrence_set(&frames),
        BTreeSet::from([("static-import".to_string(), "./dep.ts".to_string())])
    );
    assert_eq!(find_occurrence(&frames, "./dep.ts")["line"], 2);
    assert_eq!(
        source_paths(&frames),
        BTreeSet::from(["src/App.vue".to_string(), "src/dep.ts".to_string()])
    );
}

#[test]
fn unicode_crlf_and_original_offsets_preserve_utf16_positions() {
    let fixture = fixture();
    let app = "<template><p>😀</p></template>\r\n\
<script lang=\"ts\">\r\n\
const label = \"😀\"; import { dep } from \"./dep.ts\";\r\n\
</script>\r\n";
    write(&fixture.root, "src/App.vue", app);
    write(&fixture.root, "src/dep.ts", "export const dep = 1;\n");
    let frames = frames(&fixture.root);
    assert_eq!(of_kind(&frames, "diagnostic").len(), 0);
    let occurrence = find_occurrence(&frames, "./dep.ts");
    let absolute = app.find("\"./dep.ts\"").expect("authored specifier offset");
    assert_eq!(occurrence["span"]["start"], absolute as u64);
    assert_eq!(occurrence["span"]["end"], (absolute + 10) as u64);
    assert_eq!(occurrence["raw"], "\"./dep.ts\"");
    assert_eq!(occurrence["line"], 3);
    assert_eq!(occurrence["column"], 41);
    assert_eq!(occurrence["target"]["kind"], "project");
    assert_eq!(occurrence["target"]["unit"], "src/dep.ts");
}
