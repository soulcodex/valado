//go:build integration

package typescript_test

import (
	"path/filepath"
	"testing"
)

const vuePolicy = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  app:
    paths: ["src/App.vue"]
  widgets:
    paths: ["src/widgets/**"]
  secrets:
    paths: ["src/secrets/**"]
rules:
  - id: app-uses-widgets
    from: app
    allow:
      components: [app, widgets]
      kinds: [project]
  - id: widgets-use-widgets
    from: widgets
    allow:
      components: [widgets]
      kinds: [project]
  - id: secrets-are-local
    from: secrets
    allow:
      components: [secrets]
      kinds: [project]
limits: {max_findings: 10}
`

func vueRepository(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	write(t, filepath.Join(root, "package.json"), "{\"type\":\"module\"}\n")
	write(t, filepath.Join(root, "tsconfig.json"),
		"{\"compilerOptions\":{\"module\":\"ESNext\",\"moduleResolution\":\"Bundler\",\"baseUrl\":\".\",\"paths\":{\"@/*\":[\"./src/*\"]}},\"files\":[\"src/App.vue\"]}\n")
	write(t, filepath.Join(root, "valado.yaml"), vuePolicy)
	write(t, filepath.Join(root, "src", "App.vue"),
		"<template><main /></template>\n"+
			"<script lang=\"ts\">\n"+
			"import { Label } from \"@/widgets/Label.vue\";\n"+
			"export const title = Label;\n"+
			"</script>\n"+
			"<script setup lang=\"ts\">\n"+
			"import { Button } from \"@/widgets/Button.vue\";\n"+
			"export const used = Button;\n"+
			"</script>\n")
	write(t, filepath.Join(root, "src", "widgets", "Label.vue"),
		"<template><span>label</span></template>\n")
	write(t, filepath.Join(root, "src", "widgets", "Button.vue"),
		"<template><button /></template>\n"+
			"<script setup lang=\"ts\">\n"+
			"import { secret } from \"../secrets/secret.ts\";\n"+
			"export const button = secret;\n"+
			"</script>\n")
	write(t, filepath.Join(root, "src", "secrets", "secret.ts"), "export const secret = 1;\n")
	return root
}

func TestVueInlineScriptsDenyRepairAndTargetTraversal(t *testing.T) {
	family := prepareDevFamily(t)
	root := vueRepository(t)
	environment := productEnvironment(t, family.xdg)
	selection := []string{"--adapter", "typescript", "--format", "json"}

	status, stdout, stderr := runProduct(t, environment, append([]string{"config", "check", root}, selection...)...)
	if status != 0 || stderr != "" {
		t.Fatalf("config check status=%d stderr=%q stdout=%s", status, stderr, stdout)
	}
	configResult := decodeProductResult(t, stdout)
	if configResult.Result != "pass" || configResult.Summary.Violations != 0 {
		t.Fatalf("config check result = %+v", configResult)
	}

	status, stdout, stderr = runProduct(t, environment, append([]string{"check", root}, selection...)...)
	if status != 1 || stderr != "" {
		t.Fatalf("deny status=%d stderr=%q stdout=%s", status, stderr, stdout)
	}
	denied := decodeProductResult(t, stdout)
	if denied.Result != "violation" || denied.Summary.Units != 4 ||
		denied.Summary.Edges != 3 || denied.Summary.Violations != 1 || len(denied.Findings) != 1 {
		t.Fatalf("deny result = %+v", denied)
	}
	finding := denied.Findings[0]
	if finding.Source == nil || finding.Source.Unit != "src/widgets/Button.vue" ||
		finding.Dependency == nil || finding.Dependency.ID != "src/secrets/secret.ts" ||
		finding.Rule != "widgets-use-widgets" || finding.Location == nil ||
		finding.Location.Path != "src/widgets/Button.vue" || finding.Location.Line != 3 {
		t.Fatalf("deny finding = %+v source=%+v dependency=%+v location=%+v",
			finding, finding.Source, finding.Dependency, finding.Location)
	}

	write(t, filepath.Join(root, "src", "widgets", "Button.vue"),
		"<template><button /></template>\n"+
			"<script setup lang=\"ts\">\n"+
			"export const button = 1;\n"+
			"</script>\n")
	status, stdout, stderr = runProduct(t, environment, append([]string{"check", root}, selection...)...)
	if status != 0 || stderr != "" {
		t.Fatalf("repair status=%d stderr=%q stdout=%s", status, stderr, stdout)
	}
	repaired := decodeProductResult(t, stdout)
	if repaired.Result != "pass" || repaired.Summary.Units != 3 ||
		repaired.Summary.Edges != 2 || repaired.Summary.Violations != 0 || len(repaired.Findings) != 0 {
		t.Fatalf("repaired result = %+v", repaired)
	}
}
