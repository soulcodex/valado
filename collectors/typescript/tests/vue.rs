mod vue_support;

use std::collections::BTreeSet;

use sha2::{Digest, Sha256};
use vue_support::{
    find_occurrence, fixture, frames, has_diagnostic, occurrence_set, of_kind, source_paths, write,
};

fn digest(data: &[u8]) -> String {
    let mut encoded = String::new();
    for byte in Sha256::digest(data) {
        use std::fmt::Write as _;
        write!(&mut encoded, "{byte:02x}").expect("format digest");
    }
    encoded
}

#[test]
fn vue_normal_and_setup_scripts_extract_original_locations() {
    let fixture = fixture();
    let app = "<template>\n\
  <div>import \"./template-only.ts\"</div>\n\
  <script>import \"./template-script.ts\"</script>\n\
  <template v-if=\"ok\"><span /></template>\n\
</template>\n\
<!-- <script>import \"./comment.ts\"</script> -->\n\
<docs>\n\
  <script>import \"./custom.ts\"</script>\n\
</docs>\n\
<style>\n\
/* <script>import \"./style.ts\"</script> */\n\
</style>\n\
<script lang=\"ts\">\n\
import { dep } from \"./dep.ts\";\n\
export const value = dep;\n\
</script>\n\
<script setup lang=\"ts\">\n\
import type { Shape } from \"./types.ts\";\n\
const shape: Shape = { ok: true };\n\
export const lazy = () => import(\"./lazy.ts\");\n\
void shape;\n\
</script>\n";
    write(&fixture.root, "src/App.vue", app);
    write(&fixture.root, "src/dep.ts", "export const dep = 1;\n");
    write(
        &fixture.root,
        "src/types.ts",
        "export type Shape = { ok: boolean };\n",
    );
    write(&fixture.root, "src/lazy.ts", "export const lazy = 1;\n");

    let frames = frames(&fixture.root);
    assert_eq!(of_kind(&frames, "diagnostic").len(), 0);
    assert_eq!(
        source_paths(&frames),
        BTreeSet::from([
            "src/App.vue".to_string(),
            "src/dep.ts".to_string(),
            "src/lazy.ts".to_string(),
            "src/types.ts".to_string(),
        ])
    );
    let app_source = of_kind(&frames, "source")
        .into_iter()
        .find(|source| source["path"] == "src/App.vue")
        .expect("App.vue source");
    assert_eq!(app_source["media"], "vue");
    assert_eq!(app_source["sha256"], digest(app.as_bytes()));
    assert_eq!(
        occurrence_set(&frames),
        BTreeSet::from([
            ("static-import".to_string(), "./dep.ts".to_string()),
            ("static-import".to_string(), "./types.ts".to_string()),
            ("dynamic-import".to_string(), "./lazy.ts".to_string()),
        ])
    );
    assert_eq!(find_occurrence(&frames, "./types.ts")["typeOnly"], true);

    let expected = [
        (
            "./dep.ts",
            14_u64,
            21_u64,
            "import { dep } from \"./dep.ts\";",
        ),
        (
            "./types.ts",
            18,
            28,
            "import type { Shape } from \"./types.ts\";",
        ),
        (
            "./lazy.ts",
            20,
            34,
            "export const lazy = () => import(\"./lazy.ts\");",
        ),
    ];
    for (specifier, line, column, source_line) in expected {
        let occurrence = find_occurrence(&frames, specifier);
        let quoted = format!("\"{specifier}\"");
        let absolute = app.find(&quoted).expect("authored specifier offset");
        assert_eq!(occurrence["span"]["start"], absolute as u64);
        assert_eq!(occurrence["span"]["end"], (absolute + quoted.len()) as u64);
        assert_eq!(occurrence["raw"], quoted);
        assert_eq!(occurrence["line"], line);
        assert_eq!(occurrence["column"], column);
        assert!(source_line.contains(&quoted));
    }
}

#[test]
fn vue_scripts_share_static_reexport_type_and_dynamic_extraction() {
    let fixture = fixture();
    let app = "<script setup lang=\"ts\">\n\
import { dep } from \"./dep.ts\";\n\
export { dep } from \"./again.ts\";\n\
export * from \"./all.ts\";\n\
type Shape = import(\"./types.ts\").Shape;\n\
const lazy = () => import(\"./lazy.ts\");\n\
</script>\n";
    write(&fixture.root, "src/App.vue", app);
    for (name, body) in [
        ("dep.ts", "export const dep = 1;\n"),
        ("again.ts", "export const dep = 1;\n"),
        ("all.ts", "export const all = 1;\n"),
        ("types.ts", "export type Shape = { ok: boolean };\n"),
        ("lazy.ts", "export const lazy = 1;\n"),
    ] {
        write(&fixture.root, &format!("src/{name}"), body);
    }
    let frames = frames(&fixture.root);
    assert_eq!(of_kind(&frames, "diagnostic").len(), 0);
    assert_eq!(
        occurrence_set(&frames),
        BTreeSet::from([
            ("static-import".to_string(), "./dep.ts".to_string()),
            ("re-export".to_string(), "./again.ts".to_string()),
            ("re-export".to_string(), "./all.ts".to_string()),
            ("import-type".to_string(), "./types.ts".to_string()),
            ("dynamic-import".to_string(), "./lazy.ts".to_string()),
        ])
    );
}

#[test]
fn scriptless_vue_and_empty_script_are_valid_zero_occurrence_sources() {
    let fixture = fixture();
    write(
        &fixture.root,
        "src/TemplateOnly.vue",
        "<template><div /></template>\n",
    );
    write(
        &fixture.root,
        "src/Empty.vue",
        "<script setup lang=\"ts\"></script>\n",
    );
    let frames = frames(&fixture.root);
    assert_eq!(of_kind(&frames, "diagnostic").len(), 0);
    assert_eq!(
        source_paths(&frames),
        BTreeSet::from([
            "src/Empty.vue".to_string(),
            "src/TemplateOnly.vue".to_string(),
        ])
    );
    assert_eq!(of_kind(&frames, "occurrence").len(), 0);
}

#[test]
fn parser_diagnostic_maps_to_absolute_original_file_line() {
    let fixture = fixture();
    let app = "<script lang=\"ts\">\n\
const broken = ;\n\
</script>\n\
<script setup lang=\"ts\">\n\
import { value } from \"./dep.ts\";\n\
</script>\n";
    write(&fixture.root, "src/App.vue", app);
    write(&fixture.root, "src/dep.ts", "export const dep = 1;\n");
    let frames = frames(&fixture.root);
    assert!(has_diagnostic(&frames, "parse-error", 2, 16));
    let occurrence = find_occurrence(&frames, "./dep.ts");
    assert_eq!(occurrence["line"], 5);
    assert_eq!(occurrence["column"], 23);
}
