//go:build integration

package typescript_test

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

const representationPassPolicy = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  src:
    paths: ["src/**"]
  packages:
    paths: ["packages/**"]
  external-pkg:
    imports:
      exact: external-pkg
rules:
  - id: src-deps
    from: src
    allow:
      components: [src, packages, external-pkg]
      kinds: [project, external, standard-library]
  - id: packages-deps
    from: packages
    allow:
      components: [src, packages, external-pkg]
      kinds: [project, external, standard-library]
limits: {max_findings: 20}
`

const representationProjectDeniedPolicy = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  src:
    paths: ["src/**"]
  packages:
    paths: ["packages/**"]
  external-pkg:
    imports:
      exact: external-pkg
rules:
  - id: src-deps
    from: src
    allow:
      components: [external-pkg]
      kinds: [external, standard-library]
  - id: packages-deps
    from: packages
    allow:
      components: [src, packages, external-pkg]
      kinds: [project, external, standard-library]
limits: {max_findings: 20}
`

const representationNonProjectDeniedPolicy = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  src:
    paths: ["src/**"]
  packages:
    paths: ["packages/**"]
  external-pkg:
    imports:
      exact: external-pkg
rules:
  - id: src-deps
    from: src
    allow:
      components: [src, packages]
      kinds: [project]
  - id: packages-deps
    from: packages
    allow:
      components: [src, packages, external-pkg]
      kinds: [project, external, standard-library]
limits: {max_findings: 20}
`

func representationRepository(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	writeProductFile(t, root, "package.json", "{\"type\":\"module\"}\n")
	writeProductFile(t, root, "tsconfig.json",
		"{\"compilerOptions\":{\"module\":\"node16\",\"moduleResolution\":\"node16\","+
			"\"baseUrl\":\".\",\"paths\":{\"@app/*\":[\"src/*\"]}},\"include\":[\"src/**/*.ts\"]}\n")
	writeProductFile(t, root, "valado.yaml", representationPassPolicy)
	writeProductFile(t, root, "src/main.ts",
		"import type { Shape } from \"./types.js\";\n"+
			"export { value } from \"./reexport.js\";\n"+
			"import(\"./lazy.js\");\n"+
			"import { alias } from \"@app/alias.js\";\n"+
			"import { lib } from \"@fixture/lib\";\n"+
			"import fs from \"node:fs\";\n"+
			"import ext from \"external-pkg\";\n"+
			"export const total: Shape = { value: lib + alias + ext + fs.constants.O_RDONLY };\n")
	writeProductFile(t, root, "src/types.ts", "export type Shape = { value: number };\n")
	writeProductFile(t, root, "src/reexport.ts", "export const value = 1;\n")
	writeProductFile(t, root, "src/lazy.ts", "export const lazy = 1;\n")
	writeProductFile(t, root, "src/alias.ts", "export const alias = 1;\n")
	writeProductFile(t, root, "packages/lib/index.ts", "export const lib = 1;\n")
	writeProductFile(t, root, "packages/lib/package.json", "{\"name\":\"@fixture/lib\",\"type\":\"module\"}\n")
	writeProductFile(t, root, "node_modules/external-pkg/package.json",
		"{\"name\":\"external-pkg\",\"type\":\"module\",\"exports\":\"./index.js\"}\n")
	writeProductFile(t, root, "node_modules/external-pkg/index.js", "export default { constants: { O_RDONLY: 0 } };\n")
	link := filepath.Join(root, "node_modules", "@fixture", "lib")
	if err := os.MkdirAll(filepath.Dir(link), 0o755); err != nil {
		t.Fatalf("create workspace link parent: %v", err)
	}
	if err := os.Symlink("../../packages/lib", link); err != nil {
		t.Fatalf("create workspace link: %v", err)
	}
	return root
}

func TestProductRepresentativeTargetsAndLocations(t *testing.T) {
	family := prepareDevFamily(t)
	root := representationRepository(t)
	environment := productEnvironment(t, family.xdg)
	selection := []string{"--adapter", "typescript", "--format", "json"}

	status, stdout, stderr := runProduct(t, environment, append([]string{"check", root}, selection...)...)
	if status != 0 || stderr != "" {
		t.Fatalf("pass status=%d stderr=%q stdout=%s", status, stderr, stdout)
	}
	passed := decodeProductResult(t, stdout)
	if passed.Result != "pass" || passed.Summary.Units != 6 || passed.Summary.Edges != 7 ||
		passed.Summary.Violations != 0 {
		t.Fatalf("pass result = %+v", passed)
	}

	writeProductFile(t, root, "valado.yaml", representationProjectDeniedPolicy)
	status, stdout, stderr = runProduct(t, environment, append([]string{"check", root}, selection...)...)
	if status != 1 || stderr != "" {
		t.Fatalf("project deny status=%d stderr=%q stdout=%s", status, stderr, stdout)
	}
	projectDenied := decodeProductResult(t, stdout)
	if projectDenied.Result != "violation" || projectDenied.Summary.Edges != 7 ||
		projectDenied.Summary.Violations != 5 || len(projectDenied.Findings) != 5 {
		t.Fatalf("project deny result = %+v", projectDenied)
	}
	wantProjects := []string{
		"packages/lib/index.ts", "src/alias.ts", "src/lazy.ts", "src/reexport.ts", "src/types.ts",
	}
	if got := sortedFindingDependencies(projectDenied); !equalStrings(got, wantProjects) {
		t.Fatalf("project dependencies = %v, want %v", got, wantProjects)
	}
	lines := make([]int, 0, 5)
	for _, finding := range projectDenied.Findings {
		if finding.Source == nil || finding.Source.Unit != "src/main.ts" ||
			finding.Location == nil || finding.Location.Path != "src/main.ts" {
			t.Fatalf("project finding = %+v", finding)
		}
		lines = append(lines, finding.Location.Line)
	}
	sort.Ints(lines)
	if !equalInts(lines, []int{1, 2, 3, 4, 5}) {
		t.Fatalf("project finding lines = %v, want 1..5", lines)
	}
	lazyFinding := findingByDependency(t, projectDenied, "src/lazy.ts")
	status, stdout, stderr = runProduct(t, environment,
		append([]string{"explain", lazyFinding.ID, root}, selection...)...)
	if status != 1 || stderr != "" {
		t.Fatalf("lazy explain status=%d stderr=%q stdout=%s", status, stderr, stdout)
	}
	if explained := decodeProductResult(t, stdout); explained.Explanation == nil ||
		explained.Explanation.Target == nil ||
		explained.Explanation.Target.Unit != "src/lazy.ts" ||
		explained.Explanation.Target.Kind != "project" {
		t.Fatalf("lazy explanation = %+v", explained.Explanation)
	}

	writeProductFile(t, root, "valado.yaml", representationNonProjectDeniedPolicy)
	status, stdout, stderr = runProduct(t, environment, append([]string{"check", root}, selection...)...)
	if status != 1 || stderr != "" {
		t.Fatalf("non-project deny status=%d stderr=%q stdout=%s", status, stderr, stdout)
	}
	nonProjectDenied := decodeProductResult(t, stdout)
	if nonProjectDenied.Result != "violation" || nonProjectDenied.Summary.Violations != 2 ||
		len(nonProjectDenied.Findings) != 2 {
		t.Fatalf("non-project deny result = %+v", nonProjectDenied)
	}
	kinds := map[string]string{}
	for _, finding := range nonProjectDenied.Findings {
		if finding.Dependency == nil {
			t.Fatalf("non-project finding = %+v", finding)
		}
		kinds[finding.Dependency.ID] = finding.Dependency.Kind
	}
	if kinds["external-pkg"] != "external" || kinds["node/fs"] != "standard-library" {
		t.Fatalf("non-project kinds = %v", kinds)
	}
}

func sortedFindingDependencies(result productResult) []string {
	dependencies := make([]string, 0, len(result.Findings))
	for _, finding := range result.Findings {
		if finding.Dependency != nil {
			dependencies = append(dependencies, finding.Dependency.ID)
		}
	}
	sort.Strings(dependencies)
	return dependencies
}

func equalStrings(left, right []string) bool {
	return strings.Join(left, "\x00") == strings.Join(right, "\x00")
}

func equalInts(left, right []int) bool {
	if len(left) != len(right) {
		return false
	}
	for index := range left {
		if left[index] != right[index] {
			return false
		}
	}
	return true
}
