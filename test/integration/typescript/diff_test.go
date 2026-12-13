//go:build integration

package typescript_test

import (
	"os"
	"path/filepath"
	"testing"
)

const diffBasePolicy = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  app:
    paths: ["src/**", "packages/**"]
rules:
  - id: app-deps
    from: app
    allow:
      kinds: [project]
limits: {max_findings: 10}
`

const diffCandidatePolicy = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  app:
    paths: ["src/**", "packages/**"]
rules:
  - id: app-deps
    from: app
    allow:
      kinds: [project, external]
limits: {max_findings: 10}
`

func diffRepository(t *testing.T, policy string) string {
	t.Helper()
	root := t.TempDir()
	writeProductFile(t, root, "package.json", "{\"type\":\"module\"}\n")
	writeProductFile(t, root, "tsconfig.json",
		"{\"compilerOptions\":{\"module\":\"node16\",\"moduleResolution\":\"node16\"},\"include\":[\"src/**/*.ts\"]}\n")
	writeProductFile(t, root, "packages/a/tsconfig.json",
		"{\"compilerOptions\":{\"module\":\"node16\",\"moduleResolution\":\"node16\"},\"include\":[\"src/**/*.ts\"]}\n")
	writeProductFile(t, root, "valado.yaml", policy)
	writeProductFile(t, root, "src/main.ts", "import { dep } from \"./dep.js\";\nexport const value = dep;\n")
	writeProductFile(t, root, "src/dep.ts", "export const dep = 1;\n")
	writeProductFile(t, root, "packages/a/src/main.ts", "import { dep } from \"./dep.js\";\nexport const value = dep;\n")
	writeProductFile(t, root, "packages/a/src/dep.ts", "export const dep = 1;\n")
	return root
}

func TestProductDiffAppliesOneProjectUnionToBothRoots(t *testing.T) {
	family := prepareDevFamily(t)
	base := diffRepository(t, diffBasePolicy)
	candidate := diffRepository(t, diffCandidatePolicy)
	environment := productEnvironment(t, family.xdg)
	args := []string{"policy", "diff", base, candidate,
		"--adapter", "typescript",
		"--project", "tsconfig.json",
		"--project", "packages/a/tsconfig.json",
		"--format", "json"}

	status, stdout, stderr := runProduct(t, environment, args...)
	if status != 0 || stderr != "" {
		t.Fatalf("diff status=%d stderr=%q stdout=%s", status, stderr, stdout)
	}
	result := decodeProductResult(t, stdout)
	if result.Result != "pass" || result.Equivalent == nil || *result.Equivalent ||
		result.Summary.Changes == 0 || result.Base == nil || result.Candidate == nil ||
		len(result.Base.PolicyHash) != 64 || len(result.Candidate.PolicyHash) != 64 ||
		result.Base.PolicyHash == result.Candidate.PolicyHash {
		t.Fatalf("diff result = %+v", result)
	}

	if err := os.Remove(filepath.Join(candidate, "packages", "a", "tsconfig.json")); err != nil {
		t.Fatalf("remove candidate project: %v", err)
	}
	status, stdout, stderr = runProduct(t, environment, args...)
	if status != 1 || stderr != "" {
		t.Fatalf("missing project status=%d stderr=%q stdout=%s", status, stderr, stdout)
	}
	blocked := decodeProductResult(t, stdout)
	if blocked.Result == "pass" || blocked.Equivalent != nil {
		t.Fatalf("missing project result = %+v", blocked)
	}
	if blocked.Result != "incomplete" && blocked.Result != "invalid-policy" {
		t.Fatalf("missing project result = %+v", blocked)
	}
}
