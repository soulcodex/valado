//go:build integration

package typescript_test

import (
	"path/filepath"
	"testing"
)

const vueEnvelopePolicy = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  app:
    paths: ["src/App.vue"]
  forbidden:
    paths: ["src/forbidden.ts", "src/decoy.ts"]
rules:
  - id: app-deps
    from: app
    allow:
      components: [app]
      kinds: [project]
  - id: forbidden-deps
    from: forbidden
    allow:
      components: [forbidden]
      kinds: [project]
limits: {max_findings: 10}
`

func vueEnvelopeRoot(t *testing.T, app string) string {
	t.Helper()
	root := t.TempDir()
	write(t, filepath.Join(root, "package.json"), "{\"type\":\"module\"}\n")
	write(t, filepath.Join(root, "tsconfig.json"),
		"{\"compilerOptions\":{\"module\":\"ESNext\",\"moduleResolution\":\"Bundler\"},\"include\":[\"src/**/*\"]}\n")
	write(t, filepath.Join(root, "valado.yaml"), vueEnvelopePolicy)
	write(t, filepath.Join(root, "src", "App.vue"), app)
	write(t, filepath.Join(root, "src", "forbidden.ts"), "export const forbidden = 1;\n")
	write(t, filepath.Join(root, "src", "decoy.ts"), "export const decoy = 1;\n")
	return root
}

func TestVueInterpolationEnvelopesKeepRealScriptPolicyDecision(t *testing.T) {
	family := prepareDevFamily(t)
	environment := productEnvironment(t, family.xdg)
	cases := []struct {
		name     string
		app      string
		repaired string
		line     int
	}{
		{
			name: "template-interpolation",
			app: `<template>{{ "</template><script>import './decoy.ts';</script><template>" }}</template>
<script setup lang="ts">
import "./forbidden.ts";
</script>
`,
			repaired: `<template>{{ "</template><script>import './decoy.ts';</script><template>" }}</template>
<script setup lang="ts">
</script>
`,
			line: 3,
		},
		{
			name: "rcdata-interpolation",
			app: `<template><textarea>{{ "</textarea></template><script>import './decoy.ts';</script><template><textarea>" }}</textarea></template>
<script setup lang="ts">
import "./forbidden.ts";
</script>
`,
			repaired: `<template><textarea>{{ "</textarea></template><script>import './decoy.ts';</script><template><textarea>" }}</textarea></template>
<script setup lang="ts">
</script>
`,
			line: 3,
		},
		{
			name: "v-pre",
			app: `<template>
<div v-pre>{{ "</div></template>
<script setup lang="ts">
import "./forbidden.ts";
</script>
<docs>" }}</docs>
`,
			repaired: `<template>
<div v-pre>{{ "</div></template>
<script setup lang="ts">
</script>
<docs>" }}</docs>
`,
			line: 4,
		},
		{
			name: "void-v-pre",
			app: `<template><img v-pre>
{{ "</template><script>import './decoy.ts';</script><template>" }}
</template>
<script setup lang="ts">
import "./forbidden.ts";
</script>
`,
			repaired: `<template><img v-pre>
{{ "</template><script>import './decoy.ts';</script><template>" }}
</template>
<script setup lang="ts">
</script>
`,
			line: 5,
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			root := vueEnvelopeRoot(t, testCase.app)
			status, result := runSelectionCheck(t, environment, root)
			if status != 1 || result.Result != "violation" || result.Summary.Units != 3 ||
				result.Summary.Edges != 1 || result.Summary.Violations != 1 ||
				result.Summary.Incomplete != 0 || len(result.Findings) != 1 {
				t.Fatalf("deny result = %+v", result)
			}
			finding := result.Findings[0]
			if finding.Code != "dependency-not-allowed" ||
				finding.Source == nil || finding.Source.Unit != "src/App.vue" ||
				finding.Dependency == nil || finding.Dependency.ID != "src/forbidden.ts" ||
				finding.Dependency.Kind != "project" || finding.Rule != "app-deps" ||
				finding.Location == nil || finding.Location.Path != "src/App.vue" ||
				finding.Location.Line != testCase.line {
				t.Fatalf("deny finding = %+v source=%+v dependency=%+v location=%+v",
					finding, finding.Source, finding.Dependency, finding.Location)
			}

			write(t, filepath.Join(root, "src", "App.vue"), testCase.repaired)
			status, result = runSelectionCheck(t, environment, root)
			if status != 0 || result.Result != "pass" || result.Summary.Units != 3 ||
				result.Summary.Edges != 0 || result.Summary.Violations != 0 ||
				result.Summary.Incomplete != 0 || len(result.Findings) != 0 {
				t.Fatalf("repaired result = %+v", result)
			}
		})
	}
}
