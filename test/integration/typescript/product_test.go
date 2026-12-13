//go:build integration

package typescript_test

import (
	"path/filepath"
	"testing"
)

const productPolicy = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  main:
    paths: ["src/main.ts"]
  allowed:
    paths: ["src/allowed.ts"]
  forbidden:
    paths: ["src/forbidden.ts"]
rules:
  - id: main-deps
    from: main
    allow:
      components: [allowed]
      kinds: [project]
  - id: allowed-deps
    from: allowed
    allow:
      kinds: [standard-library]
  - id: forbidden-deps
    from: forbidden
    allow:
      kinds: [standard-library]
limits: {max_findings: 10}
`

const productMainAllowed = `import { allowed } from "./allowed.js";

const name = "./forbidden.js";
void import(name);
export const value = allowed;
`

const productMainDenied = `import { allowed } from "./allowed.js";
import { forbidden } from "./forbidden.js";

const name = "./forbidden.js";
void import(name);
export const value = allowed + forbidden;
`

func productRepository(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	writeProductFile(t, root, "package.json", "{\"type\":\"module\"}\n")
	writeProductFile(t, root, "tsconfig.json",
		"{\"compilerOptions\":{\"module\":\"node16\",\"moduleResolution\":\"node16\"},\"include\":[\"src/**/*.ts\"]}\n")
	writeProductFile(t, root, "valado.yaml", productPolicy)
	writeProductFile(t, root, "src/main.ts", productMainAllowed)
	writeProductFile(t, root, "src/allowed.ts", "export const allowed = 1;\n")
	writeProductFile(t, root, "src/forbidden.ts", "export const forbidden = 1;\n")
	return root
}

func writeProductFile(t *testing.T, root, relative, body string) {
	t.Helper()
	write(t, filepath.Join(root, relative), body)
}

func TestProductAllowDenyRepairAndExplainFreshness(t *testing.T) {
	family := prepareDevFamily(t)
	root := productRepository(t)
	environment := productEnvironment(t, family.xdg)
	selection := []string{"--adapter", "typescript", "--format", "json"}

	status, stdout, stderr := runProduct(t, environment, append([]string{"check", root}, selection...)...)
	if status != 0 || stderr != "" {
		t.Fatalf("allow status=%d stderr=%q stdout=%s", status, stderr, stdout)
	}
	allowed := decodeProductResult(t, stdout)
	if allowed.Result != "pass" || allowed.Summary.Units != 3 || allowed.Summary.Edges != 1 ||
		allowed.Summary.Violations != 0 || len(allowed.Findings) != 0 {
		t.Fatalf("allow result = %+v", allowed)
	}

	writeProductFile(t, root, "src/main.ts", productMainDenied)
	status, stdout, stderr = runProduct(t, environment, append([]string{"check", root}, selection...)...)
	if status != 1 || stderr != "" {
		t.Fatalf("deny status=%d stderr=%q stdout=%s", status, stderr, stdout)
	}
	denied := decodeProductResult(t, stdout)
	if denied.Result != "violation" || denied.Summary.Units != 3 || denied.Summary.Edges != 2 ||
		denied.Summary.Violations != 1 || len(denied.Findings) != 1 {
		t.Fatalf("deny result = %+v", denied)
	}
	finding := denied.Findings[0]
	if finding.Source == nil || finding.Source.Unit != "src/main.ts" ||
		finding.Dependency == nil || finding.Dependency.ID != "src/forbidden.ts" ||
		finding.Dependency.Kind != "project" || finding.Rule != "main-deps" ||
		finding.Location == nil || finding.Location.Path != "src/main.ts" ||
		finding.Location.Line != 2 {
		t.Fatalf("deny finding = %+v source=%+v dependency=%+v location=%+v",
			finding, finding.Source, finding.Dependency, finding.Location)
	}
	if finding.ID == "" {
		t.Fatal("deny finding has no stable ID")
	}

	status, stdout, stderr = runProduct(t, environment,
		append([]string{"explain", finding.ID, root}, selection...)...)
	if status != 1 || stderr != "" {
		t.Fatalf("explain status=%d stderr=%q stdout=%s", status, stderr, stdout)
	}
	explained := decodeProductResult(t, stdout)
	if len(explained.Findings) != 1 || explained.Findings[0].ID != finding.ID ||
		explained.Explanation == nil || explained.Explanation.Target == nil ||
		explained.Explanation.Target.Unit != "src/forbidden.ts" ||
		explained.Explanation.Target.Kind != "project" ||
		explained.Explanation.Decision == nil ||
		explained.Explanation.Decision.Verdict != "denied" {
		t.Fatalf("explained = %+v", explained)
	}

	writeProductFile(t, root, "src/main.ts", productMainAllowed)
	status, stdout, stderr = runProduct(t, environment,
		append([]string{"explain", finding.ID, root}, selection...)...)
	if status != 1 || stderr != "" {
		t.Fatalf("removed explain status=%d stderr=%q stdout=%s", status, stderr, stdout)
	}
	removed := decodeProductResult(t, stdout)
	if removed.Result != "incomplete" || removed.Explanation != nil || len(removed.Findings) != 1 ||
		removed.Findings[0].Code != "finding-not-observed" {
		t.Fatalf("removed finding result = %+v", removed)
	}

	status, stdout, stderr = runProduct(t, environment, append([]string{"check", root}, selection...)...)
	if status != 0 || stderr != "" {
		t.Fatalf("repair status=%d stderr=%q stdout=%s", status, stderr, stdout)
	}
	if repaired := decodeProductResult(t, stdout); repaired.Result != "pass" {
		t.Fatalf("repair result = %+v", repaired)
	}
}
