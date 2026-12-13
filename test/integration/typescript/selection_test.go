//go:build integration

package typescript_test

import (
	"path/filepath"
	"testing"
)

const selectionPolicy = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  source:
    paths: ["**"]
rules:
  - id: source-dependencies
    from: source
    allow:
      components: [source]
      kinds: [project]
limits: {max_findings: 20}
`

func selectionRepository(t *testing.T, tsconfig string, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	write(t, filepath.Join(root, "valado.yaml"), selectionPolicy)
	write(t, filepath.Join(root, "tsconfig.json"), tsconfig)
	for path, body := range files {
		write(t, filepath.Join(root, path), body)
	}
	return root
}

func runSelectionCheck(
	t *testing.T,
	environment []string,
	root string,
	extra ...string,
) (int, productResult) {
	t.Helper()
	args := append([]string{"check", root, "--adapter", "typescript"}, extra...)
	args = append(args, "--format", "json")
	status, stdout, stderr := runProduct(t, environment, args...)
	if stderr != "" {
		t.Fatalf("selection check status=%d stderr=%q stdout=%s", status, stderr, stdout)
	}
	return status, decodeProductResult(t, stdout)
}

func TestSourceSelectionAbsentDefaultsToTypeScriptOnly(t *testing.T) {
	family := prepareDevFamily(t)
	root := selectionRepository(t,
		`{"compilerOptions":{"module":"node16","moduleResolution":"node16"}}`,
		map[string]string{
			"package.json":  "{\"type\":\"module\"}",
			"src/main.ts":   "import { dep } from \"./dep.js\";\nexport const value = dep;\n",
			"src/dep.ts":    "export const dep = 1;\n",
			"src/helper.js": "export const helper = 1;\n",
			"data.json":     "{\"value\":1}",
		})
	status, result := runSelectionCheck(t, productEnvironment(t, family.xdg), root)
	if status != 0 || result.Result != "pass" || result.Summary.Units != 2 ||
		result.Summary.Edges != 1 || result.Summary.Violations != 0 || len(result.Findings) != 0 {
		t.Fatalf("absent selection = %+v", result)
	}
}

func TestSourceSelectionExplicitEmptyDoesNotSelectOutsideSource(t *testing.T) {
	family := prepareDevFamily(t)
	environment := productEnvironment(t, family.xdg)
	cases := map[string]string{
		"files":   `{"compilerOptions":{"module":"node16","moduleResolution":"node16"},"files":[]}`,
		"include": `{"compilerOptions":{"module":"node16","moduleResolution":"node16"},"include":[]}`,
		"both":    `{"compilerOptions":{"module":"node16","moduleResolution":"node16"},"files":[],"include":[]}`,
	}
	for name, tsconfig := range cases {
		t.Run(name, func(t *testing.T) {
			root := selectionRepository(t, tsconfig, map[string]string{
				"src/outside.ts": "import fs from \"node:fs\";\nexport const value = fs;\n",
			})
			status, result := runSelectionCheck(t, environment, root)
			if status != 0 || result.Result != "pass" || result.Summary.Units != 0 ||
				result.Summary.Edges != 0 || result.Summary.Violations != 0 {
				t.Fatalf("empty selection %s = %+v", name, result)
			}
		})
	}
}

func TestSourceSelectionAnchoredSiblingAndInheritedIncludes(t *testing.T) {
	family := prepareDevFamily(t)
	environment := productEnvironment(t, family.xdg)
	t.Run("local", func(t *testing.T) {
		root := t.TempDir()
		write(t, filepath.Join(root, "valado.yaml"), selectionPolicy)
		write(t, filepath.Join(root, "package.json"), "{\"type\":\"module\"}")
		write(t, filepath.Join(root, "tsconfig.json"),
			`{"compilerOptions":{"module":"node16","moduleResolution":"node16"},"include":["src/**/*.ts"]}`)
		write(t, filepath.Join(root, "src/main.ts"),
			"import fs from \"node:fs\";\nexport const value = fs;\n")
		status, result := runSelectionCheck(t, environment, root)
		if status != 1 || result.Result != "violation" || result.Summary.Units != 1 ||
			result.Summary.Edges != 1 || result.Summary.Violations != 1 || len(result.Findings) != 1 {
			t.Fatalf("local selection = %+v", result)
		}
		assertSelectionFinding(t, result, "src/main.ts", "node/fs")
	})
	t.Run("sibling", func(t *testing.T) {
		root := t.TempDir()
		write(t, filepath.Join(root, "valado.yaml"), selectionPolicy)
		write(t, filepath.Join(root, "package.json"), "{\"type\":\"module\"}")
		write(t, filepath.Join(root, "packages/app/tsconfig.json"),
			`{"compilerOptions":{"module":"node16","moduleResolution":"node16"},"include":["../../shared/**/*.ts"]}`)
		write(t, filepath.Join(root, "packages/app/src/main.ts"), "export const app = 1;\n")
		write(t, filepath.Join(root, "shared/main.ts"),
			"import fs from \"node:fs\";\nexport const value = fs;\n")
		status, result := runSelectionCheck(t, environment, root, "--project", "packages/app/tsconfig.json")
		if status != 1 || result.Result != "violation" || result.Summary.Units != 1 ||
			result.Summary.Edges != 1 || result.Summary.Violations != 1 || len(result.Findings) != 1 {
			t.Fatalf("sibling selection = %+v", result)
		}
		assertSelectionFinding(t, result, "shared/main.ts", "node/fs")
	})
	t.Run("inherited", func(t *testing.T) {
		root := t.TempDir()
		write(t, filepath.Join(root, "valado.yaml"), selectionPolicy)
		write(t, filepath.Join(root, "package.json"), "{\"type\":\"module\"}")
		write(t, filepath.Join(root, "tsconfig.base.json"),
			`{"compilerOptions":{"module":"node16","moduleResolution":"node16"},"include":["shared/**/*.ts"]}`)
		write(t, filepath.Join(root, "packages/app/tsconfig.json"),
			`{"extends":"../../tsconfig.base.json"}`)
		write(t, filepath.Join(root, "packages/app/src/main.ts"), "export const app = 1;\n")
		write(t, filepath.Join(root, "packages/app/shared/decoy.ts"),
			"import fs from \"node:fs\";\nexport const decoy = fs;\n")
		write(t, filepath.Join(root, "shared/main.ts"),
			"import fs from \"node:fs\";\nexport const value = fs;\n")
		status, result := runSelectionCheck(t, environment, root, "--project", "packages/app/tsconfig.json")
		if status != 1 || result.Result != "violation" || result.Summary.Units != 1 ||
			result.Summary.Edges != 1 || result.Summary.Violations != 1 || len(result.Findings) != 1 {
			t.Fatalf("inherited selection = %+v", result)
		}
		assertSelectionFinding(t, result, "shared/main.ts", "node/fs")
	})
}

func TestSourceSelectionJSONDataTargets(t *testing.T) {
	family := prepareDevFamily(t)
	root := selectionRepository(t,
		`{"compilerOptions":{"module":"node16","moduleResolution":"node16","resolveJsonModule":true},"files":["src/main.ts","explicit.json"]}`,
		map[string]string{
			"package.json":  "{\"type\":\"module\"}",
			"src/main.ts":   "import imported from \"../imported.json\";\nexport const value = imported;\n",
			"explicit.json": "{\"explicit\":1}",
			"imported.json": "{\"imported\":1}",
		})
	status, result := runSelectionCheck(t, productEnvironment(t, family.xdg), root)
	if status != 0 || result.Result != "pass" || result.Summary.Units != 3 ||
		result.Summary.Edges != 1 || result.Summary.Violations != 0 {
		t.Fatalf("JSON selection = %+v", result)
	}
}

func TestSourceSelectionRefusesEscapingAndUnsupported(t *testing.T) {
	family := prepareDevFamily(t)
	environment := productEnvironment(t, family.xdg)
	base := t.TempDir()
	root := filepath.Join(base, "repo")
	write(t, filepath.Join(root, "valado.yaml"), selectionPolicy)
	write(t, filepath.Join(root, "packages/app/tsconfig.json"),
		`{"compilerOptions":{"module":"node16","moduleResolution":"node16"},"include":["../../../outside/**/*.ts"]}`)
	write(t, filepath.Join(base, "outside/main.ts"), "export const outside = 1;\n")
	status, result := runSelectionCheck(t, environment, root, "--project", "packages/app/tsconfig.json")
	if status != 1 || result.Result != "incomplete" || result.Summary.Units != 0 {
		t.Fatalf("escaping selection = %+v", result)
	}

	unsupported := selectionRepository(t,
		`{"compilerOptions":{"module":"node16","moduleResolution":"node16"},"files":["src/main.txt"]}`,
		map[string]string{"src/main.txt": "not a source"})
	status, result = runSelectionCheck(t, environment, unsupported)
	if status != 1 || result.Result != "incomplete" || result.Summary.Units != 0 ||
		len(result.Findings) != 1 || result.Findings[0].Code != "unsupported-source" {
		t.Fatalf("unsupported selection = %+v", result)
	}
}

func assertSelectionFinding(t *testing.T, result productResult, source, dependency string) {
	t.Helper()
	finding := result.Findings[0]
	if finding.Source == nil || finding.Source.Unit != source || finding.Dependency == nil ||
		finding.Dependency.ID != dependency || finding.Location == nil || finding.Location.Line != 1 {
		t.Fatalf("selection finding = %+v", finding)
	}
}
