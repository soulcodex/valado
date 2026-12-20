mod vue_support;

use vue_support::{find_occurrence, fixture, frames, of_kind, write};

fn assert_single_real_import(name: &str, app: &str, line: u64) {
    let fixture = fixture();
    write(&fixture.root, "src/App.vue", app);
    write(
        &fixture.root,
        "src/forbidden.ts",
        "export const forbidden = 1;\n",
    );
    write(
        &fixture.root,
        "src/template-decoy.ts",
        "export const decoy = 1;\n",
    );
    let frames = frames(&fixture.root);
    let diagnostics = of_kind(&frames, "diagnostic");
    assert!(diagnostics.is_empty(), "{name}: {diagnostics:?}");
    let occurrences = of_kind(&frames, "occurrence");
    assert_eq!(occurrences.len(), 1, "{name}: {occurrences:?}");
    let occurrence = find_occurrence(&frames, "./forbidden.ts");
    let quoted = "\"./forbidden.ts\"";
    let absolute = app.find(quoted).expect("authored specifier offset");
    assert_eq!(occurrence["source"], "src/App.vue", "{name}");
    assert_eq!(occurrence["form"], "side-effect-import", "{name}");
    assert_eq!(occurrence["raw"], quoted, "{name}");
    assert_eq!(occurrence["span"]["start"], absolute as u64, "{name}");
    assert_eq!(
        occurrence["span"]["end"],
        (absolute + quoted.len()) as u64,
        "{name}"
    );
    assert_eq!(occurrence["line"], line, "{name}");
    assert_eq!(occurrence["column"], 8, "{name}");
    assert_eq!(occurrence["target"]["kind"], "project", "{name}");
    assert_eq!(occurrence["target"]["unit"], "src/forbidden.ts", "{name}");
}

#[test]
fn default_interpolation_envelopes_are_opaque_to_template_tags() {
    let cases = [
        (
            "template",
            "<template>{{ \"</template><script>import './template-decoy.ts';</script><template>\" }}</template>\n\
<script setup lang=\"ts\">\n\
import \"./forbidden.ts\";\n\
</script>\n",
        ),
        (
            "textarea-rcdata",
            "<template><textarea>{{ \"</textarea></template><script>import './template-decoy.ts';</script><template><textarea>\" }}</textarea></template>\n\
<script setup lang=\"ts\">\n\
import \"./forbidden.ts\";\n\
</script>\n",
        ),
        (
            "title-rcdata",
            "<template><title>{{ \"</title></template><script>import './template-decoy.ts';</script><template><title>\" }}</title></template>\n\
<script setup lang=\"ts\">\n\
import \"./forbidden.ts\";\n\
</script>\n",
        ),
        (
            "matched-script-literal",
            "<template>{{ \"<script>not a real script</script>\" }}</template>\n\
<script setup lang=\"ts\">\n\
import \"./forbidden.ts\";\n\
</script>\n",
        ),
    ];
    for (name, app) in cases {
        assert_single_real_import(name, app, 3);
    }
}

#[test]
fn v_pre_boundaries_disable_and_restore_interpolation_for_their_element() {
    let cases = [
        (
            "control",
            "<template>\n\
<div v-pre>{{ \"</div></template>\n\
<script setup lang=\"ts\">\n\
import \"./forbidden.ts\";\n\
</script>\n\
<docs>\" }}</docs>\n",
            4,
        ),
        (
            "nested-child-close",
            "<template>\n\
<div v-pre>\n\
  <span></span>\n\
  {{ \"</div></template>\n\
<script setup lang=\"ts\">\n\
import \"./forbidden.ts\";\n\
</script>\n\
<docs>\" }}</docs>\n",
            6,
        ),
        (
            "nested-same-name-close",
            "<template>\n\
<div v-pre>\n\
  <div></div>\n\
  {{ \"</div></template>\n\
<script setup lang=\"ts\">\n\
import \"./forbidden.ts\";\n\
</script>\n\
<docs>\" }}</docs>\n",
            6,
        ),
        (
            "boundary-restoration",
            "<template>\n\
<div v-pre>{{ \"ignored\" }}</div>\n\
{{ \"</template><script>import './template-decoy.ts';</script><template>\" }}\n\
</template>\n\
<script setup lang=\"ts\">\n\
import \"./forbidden.ts\";\n\
</script>\n",
            6,
        ),
        (
            "void-child-preserves-ancestor",
            "<template>\n\
<div v-pre>\n\
  <img v-pre>\n\
  {{ \"</div></template>\n\
<script setup lang=\"ts\">\n\
import \"./forbidden.ts\";\n\
</script>\n\
<docs>\" }}</docs>\n",
            6,
        ),
    ];
    for (name, app, line) in cases {
        assert_single_real_import(name, app, line);
    }
}

#[test]
fn void_elements_do_not_create_lasting_v_pre_boundaries() {
    let cases = [
        (
            "img",
            "<template><img v-pre>\n\
{{ \"</template><script>import './template-decoy.ts';</script><template>\" }}\n\
</template>\n\
<script setup lang=\"ts\">\n\
import \"./forbidden.ts\";\n\
</script>\n",
        ),
        (
            "input",
            "<template><input v-pre>\n\
{{ \"</template><script>import './template-decoy.ts';</script><template>\" }}\n\
</template>\n\
<script setup lang=\"ts\">\n\
import \"./forbidden.ts\";\n\
</script>\n",
        ),
    ];
    for (name, app) in cases {
        assert_single_real_import(name, app, 5);
    }
}

#[test]
fn raw_script_and_style_content_does_not_admit_interpolation() {
    let cases = [
        (
            "script",
            "<template>\n\
  <script>{{ \"</script><template><script>\" }}</script>\n\
  </template>\n\
</template>\n\
<script setup lang=\"ts\">\n\
import \"./forbidden.ts\";\n\
</script>\n",
        ),
        (
            "style",
            "<template>\n\
  <style>{{ \"</style><template><style>\" }}</style>\n\
  </template>\n\
</template>\n\
<script setup lang=\"ts\">\n\
import \"./forbidden.ts\";\n\
</script>\n",
        ),
    ];
    for (name, app) in cases {
        assert_single_real_import(name, app, 6);
    }
}
