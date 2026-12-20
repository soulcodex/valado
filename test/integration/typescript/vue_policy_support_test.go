//go:build integration

package typescript_test

import (
	"encoding/json"
	"path/filepath"
	"testing"
)

const vueActiveCapabilityManifest = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  backend:
    paths: ["backend/**"]
  app:
    paths: ["src/App.vue"]
capabilities:
  backend-api:
    target: backend
    go:
      package: example.com/missing/backend
      functions: [Run]
    reason: Use the backend entrypoint.
    owner: platform-team
    reference: VUE-1
rules:
  - id: backend-run
    from: backend
    allow:
      capabilities: [backend-api]
      kinds: [project]
  - id: app-deps
    from: app
    allow:
      capabilities: [backend-api]
      kinds: [project]
limits: {max_findings: 10}
`

const vueDormantCapabilityManifest = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  backend:
    paths: ["backend/**"]
  app:
    paths: ["src/App.vue"]
  forbidden:
    paths: ["src/forbidden.ts"]
capabilities:
  backend-api:
    target: backend
    go:
      package: example.com/missing/backend
      functions: [Run]
    reason: Use the backend entrypoint.
    owner: platform-team
    reference: VUE-2
rules:
  - id: backend-run
    from: backend
    allow:
      capabilities: [backend-api]
      kinds: [project]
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

const vuePolicyContextManifest = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  app:
    paths: ["src/{context}/**"]
rules:
  - id: app-deps
    from: app
    allow:
      components: [app]
      kinds: [project]
contexts: [web]
limits: {max_findings: 10}
`

const vueExceptionManifest = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  app:
    paths: ["src/App.vue"]
  forbidden:
    paths: ["src/forbidden.ts"]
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
exceptions:
  - id: vue-legacy-import
    source: app
    dependency: src/forbidden.ts
    reason: Temporary migration.
    owner: platform-team
    reference: VUE-3
    expires_on: "2099-12-31"
limits: {max_findings: 10}
`

const vuePolicyTemplateOnly = "<template><main /></template>\n"

const vuePolicyForbiddenImport = "<template><main /></template>\n" +
	"<script setup lang=\"ts\">\n" +
	"import { forbidden } from \"./forbidden.ts\";\n" +
	"export const value = forbidden;\n" +
	"</script>\n"

const vuePolicyRepairedImport = "<template><main /></template>\n" +
	"<script setup lang=\"ts\">\n" +
	"export const value = 1;\n" +
	"</script>\n"

type vuePolicyConfigResult struct {
	Result     string           `json:"result"`
	PolicyHash string           `json:"policyHash"`
	Summary    productSummary   `json:"summary"`
	Findings   []productFinding `json:"findings"`
	Report     *struct {
		Contexts struct {
			Mode       string   `json:"mode"`
			Declared   []string `json:"declared"`
			Observed   []string `json:"observed"`
			Dormant    []string `json:"dormant"`
			Undeclared []string `json:"undeclared"`
		} `json:"contexts"`
	} `json:"report"`
}

func vuePolicyRoot(t *testing.T, manifest string, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	write(t, filepath.Join(root, "package.json"), "{\"type\":\"module\"}\n")
	write(t, filepath.Join(root, "tsconfig.json"),
		"{\"compilerOptions\":{\"module\":\"ESNext\",\"moduleResolution\":\"Bundler\"},\"include\":[\"src/**/*\"]}\n")
	write(t, filepath.Join(root, "valado.yaml"), manifest)
	for path, body := range files {
		write(t, filepath.Join(root, path), body)
	}
	return root
}

func runVuePolicy(t *testing.T, environment []string, root string, command ...string) (int, string) {
	t.Helper()
	args := append(append([]string{}, command...), root, "--adapter", "typescript", "--format", "json")
	status, stdout, stderr := runProduct(t, environment, args...)
	if stderr != "" {
		t.Fatalf("%v status=%d stderr=%q stdout=%s", command, status, stderr, stdout)
	}
	return status, stdout
}

func decodeVueConfig(t *testing.T, stdout string) vuePolicyConfigResult {
	t.Helper()
	var result vuePolicyConfigResult
	if err := json.Unmarshal([]byte(stdout), &result); err != nil {
		t.Fatalf("decode config result: %v\n%s", err, stdout)
	}
	return result
}
