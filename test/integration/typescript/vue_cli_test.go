//go:build integration

package typescript_test

import (
	"path/filepath"
	"testing"
)

func vueSelectionRoot(t *testing.T, app string, extra map[string]string) string {
	t.Helper()
	root := t.TempDir()
	write(t, filepath.Join(root, "package.json"), "{\"type\":\"module\"}\n")
	write(t, filepath.Join(root, "tsconfig.json"),
		"{\"compilerOptions\":{\"module\":\"ESNext\",\"moduleResolution\":\"Bundler\"},\"include\":[\"src/**/*\"]}\n")
	write(t, filepath.Join(root, "valado.yaml"), selectionPolicy)
	write(t, filepath.Join(root, "src", "App.vue"), app)
	for path, body := range extra {
		write(t, filepath.Join(root, path), body)
	}
	return root
}

func TestVueDeceptiveMarkupIsIgnoredByCLI(t *testing.T) {
	family := prepareDevFamily(t)
	app := "<template>\n" +
		"  <div title=\">\"><script>import \"./forbidden.ts\"</script></div>\n" +
		"  <!-- <script>import \"./forbidden.ts\"</script> -->\n" +
		"</template>\n" +
		"<style>/* <script>import \"./forbidden.ts\"</script> */</style>\n" +
		"<!-- <script>import \"./forbidden.ts\"</script> -->\n" +
		"<docs><script>import \"./forbidden.ts\"</script></docs>\n" +
		"<script setup lang=\"ts\">\n" +
		"import { allowed } from \"./allowed.ts\";\n" +
		"</script>\n"
	root := vueSelectionRoot(t, app, map[string]string{
		"src/allowed.ts":   "export const allowed = 1;\n",
		"src/forbidden.ts": "export const forbidden = 1;\n",
	})
	status, result := runSelectionCheck(t, productEnvironment(t, family.xdg), root)
	if status != 0 || result.Result != "pass" || result.Summary.Units != 3 ||
		result.Summary.Edges != 1 || result.Summary.Violations != 0 ||
		result.Summary.Incomplete != 0 || len(result.Findings) != 0 {
		t.Fatalf("deceptive markup result = %+v", result)
	}
}

func TestVueUnsupportedAndMalformedScriptsAreLocatedNonPass(t *testing.T) {
	family := prepareDevFamily(t)
	environment := productEnvironment(t, family.xdg)
	cases := map[string]string{
		"unknown-language": "<script lang=\"coffee\">\nimport \"./forbidden.ts\";\n</script>\n",
		"unterminated":     "<script lang=\"ts\">\nimport \"./forbidden.ts\";\n",
	}
	for name, app := range cases {
		t.Run(name, func(t *testing.T) {
			root := vueSelectionRoot(t, app, map[string]string{
				"src/forbidden.ts": "export const forbidden = 1;\n",
			})
			status, result := runSelectionCheck(t, environment, root)
			if status != 1 || result.Result != "incomplete" ||
				result.Summary.Units != 2 || result.Summary.Edges != 0 ||
				result.Summary.Violations != 0 || result.Summary.Incomplete != 1 ||
				len(result.Findings) != 1 {
				t.Fatalf("%s result = %+v", name, result)
			}
			finding := result.Findings[0]
			if finding.Code != "unsupported-source" || finding.State != "incomplete" ||
				finding.Message != "typescript source is unsupported" ||
				finding.Source != nil || finding.Dependency != nil ||
				finding.Location == nil || finding.Location.Path != "src/App.vue" ||
				finding.Location.Line != 1 {
				t.Fatalf("%s finding = %+v", name, finding)
			}
		})
	}
}

func TestVueUnicodeCrlfEvidencePassesIndependentRecheck(t *testing.T) {
	family := prepareDevFamily(t)
	app := "<template><p>😀</p></template>\r\n" +
		"<script lang=\"ts\">\r\n" +
		"const label = \"😀\"; import { allowed } from \"./allowed.ts\";\r\n" +
		"export const value = allowed + label;\r\n" +
		"</script>\r\n"
	root := vueSelectionRoot(t, app, map[string]string{
		"src/allowed.ts": "export const allowed = 1;\n",
	})
	status, result := runSelectionCheck(t, productEnvironment(t, family.xdg), root)
	if status != 0 || result.Result != "pass" || result.Summary.Units != 2 ||
		result.Summary.Edges != 1 || result.Summary.Violations != 0 ||
		result.Summary.Incomplete != 0 || len(result.Findings) != 0 {
		t.Fatalf("unicode CRLF result = %+v", result)
	}
}

func TestVueCrossBlockLoaderIsExplicitIncompleteInCLI(t *testing.T) {
	family := prepareDevFamily(t)
	app := "<script lang=\"ts\">\n" +
		"const require = (value: string) => value;\n" +
		"</script>\n" +
		"<script setup lang=\"ts\">\n" +
		"const loaded = require(\"./forbidden.ts\");\n" +
		"void loaded;\n" +
		"</script>\n"
	root := vueSelectionRoot(t, app, map[string]string{
		"src/forbidden.ts": "export const forbidden = 1;\n",
	})
	status, result := runSelectionCheck(t, productEnvironment(t, family.xdg), root)
	if status != 1 || result.Result != "incomplete" || result.Summary.Units != 2 ||
		result.Summary.Edges != 0 || result.Summary.Violations != 0 ||
		result.Summary.Incomplete != 1 || len(result.Findings) != 1 {
		t.Fatalf("cross-block result = %+v", result)
	}
	finding := result.Findings[0]
	if finding.Code != "unsupported-source" || finding.State != "incomplete" ||
		finding.Location == nil || finding.Location.Path != "src/App.vue" ||
		finding.Location.Line != 5 {
		t.Fatalf("cross-block finding = %+v", finding)
	}
}
