//go:build integration

package typescript_test

import (
	"path/filepath"
	"testing"
)

func computedCheck(t *testing.T, environment []string, root string) (int, productResult) {
	t.Helper()
	status, stdout, stderr := runProduct(t, environment,
		"check", root, "--adapter", "typescript", "--format", "json")
	if stderr != "" {
		t.Fatalf("check status=%d stderr=%q stdout=%s", status, stderr, stdout)
	}
	return status, decodeProductResult(t, stdout)
}

func assertComputedIncomplete(t *testing.T, environment []string, root, code string, line int) {
	t.Helper()
	status, result := computedCheck(t, environment, root)
	if status != 1 || result.Result != "incomplete" || result.Summary.Incomplete != 1 ||
		result.Summary.Violations != 0 || result.Summary.Edges != 0 || len(result.Findings) != 1 {
		t.Fatalf("incomplete result = %+v", result)
	}
	finding := result.Findings[0]
	if finding.State != "incomplete" || finding.Code != code || finding.Location == nil ||
		finding.Location.Path != "src/main.ts" || finding.Location.Line != line {
		t.Fatalf("incomplete finding = %+v location=%+v", finding, finding.Location)
	}
}

func TestProductComputedFileUrlTargetsPreservePolicyOutcomes(t *testing.T) {
	family := prepareDevFamily(t)
	environment := productEnvironment(t, family.xdg)

	t.Run("computed-target-passes", func(t *testing.T) {
		root := productRepository(t)
		writeProductFile(t, root, "src/main.ts",
			"const target = \"./forbidden.ts\";\nvoid import(new URL(target, import.meta.url).href);\n")
		status, result := computedCheck(t, environment, root)
		if status != 0 || result.Result != "pass" || result.Summary.Units != 3 ||
			result.Summary.Edges != 0 || result.Summary.Violations != 0 ||
			result.Summary.Incomplete != 0 || len(result.Findings) != 0 {
			t.Fatalf("computed URL result = %+v", result)
		}
	})

	t.Run("ordinary-computed-imports-stay-pass", func(t *testing.T) {
		root := productRepository(t)
		writeProductFile(t, root, "src/main.ts",
			"const target = \"./forbidden.ts\";\nvoid import(target);\nvoid require(target);\n")
		status, result := computedCheck(t, environment, root)
		if status != 0 || result.Result != "pass" || result.Summary.Units != 3 ||
			result.Summary.Edges != 0 || result.Summary.Violations != 0 ||
			result.Summary.Incomplete != 0 || len(result.Findings) != 0 {
			t.Fatalf("ordinary computed result = %+v", result)
		}
	})

	t.Run("adjacent-forbidden-literal-still-violates", func(t *testing.T) {
		root := productRepository(t)
		writeProductFile(t, root, "src/main.ts",
			"const target = \"./forbidden.ts\";\n"+
				"void import(new URL(target, import.meta.url).href);\n"+
				"void import(new URL(\"./forbidden.ts\", import.meta.url).href);\n")
		status, result := computedCheck(t, environment, root)
		if status != 1 || result.Result != "violation" || result.Summary.Units != 3 ||
			result.Summary.Edges != 1 || result.Summary.Violations != 1 ||
			result.Summary.Incomplete != 0 || len(result.Findings) != 1 {
			t.Fatalf("adjacent forbidden result = %+v", result)
		}
		finding := result.Findings[0]
		if finding.Code != "dependency-not-allowed" || finding.Rule != "main-deps" ||
			finding.Source == nil || finding.Source.Unit != "src/main.ts" ||
			finding.Dependency == nil || finding.Dependency.ID != "src/forbidden.ts" ||
			finding.Dependency.Kind != "project" || finding.Location == nil ||
			finding.Location.Path != "src/main.ts" || finding.Location.Line != 3 {
			t.Fatalf("adjacent forbidden finding = %+v source=%+v dependency=%+v location=%+v",
				finding, finding.Source, finding.Dependency, finding.Location)
		}
	})

	t.Run("nested-required-literal-still-visited", func(t *testing.T) {
		root := productRepository(t)
		writeProductFile(t, root, "src/main.ts",
			"void import(new URL(import(\"./forbidden.ts\"), import.meta.url).href);\n")
		status, result := computedCheck(t, environment, root)
		if status != 1 || result.Result != "violation" || result.Summary.Units != 3 ||
			result.Summary.Edges != 1 || result.Summary.Violations != 1 ||
			result.Summary.Incomplete != 0 || len(result.Findings) != 1 {
			t.Fatalf("nested literal result = %+v", result)
		}
		finding := result.Findings[0]
		if finding.Code != "dependency-not-allowed" || finding.Rule != "main-deps" ||
			finding.Source == nil || finding.Source.Unit != "src/main.ts" ||
			finding.Dependency == nil || finding.Dependency.ID != "src/forbidden.ts" ||
			finding.Dependency.Kind != "project" || finding.Location == nil ||
			finding.Location.Path != "src/main.ts" || finding.Location.Line != 1 {
			t.Fatalf("nested literal finding = %+v source=%+v dependency=%+v location=%+v",
				finding, finding.Source, finding.Dependency, finding.Location)
		}
	})

	t.Run("missing-literal-stays-incomplete", func(t *testing.T) {
		root := productRepository(t)
		writeProductFile(t, root, "src/main.ts",
			"void import(new URL(\"./missing.ts\", import.meta.url).href);\n")
		assertComputedIncomplete(t, environment, root, "unresolved-target", 1)
	})

	t.Run("escaping-literal-stays-incomplete", func(t *testing.T) {
		base := t.TempDir()
		root := filepath.Join(base, "repo")
		writeProductFile(t, root, "package.json", "{\"type\":\"module\"}\n")
		writeProductFile(t, root, "tsconfig.json",
			"{\"compilerOptions\":{\"module\":\"node16\",\"moduleResolution\":\"node16\"},"+
				"\"include\":[\"src/**/*.ts\"]}\n")
		writeProductFile(t, root, "valado.yaml", productPolicy)
		writeProductFile(t, root, "src/main.ts",
			"void import(new URL(\"../../outside.ts\", import.meta.url).href);\n")
		write(t, filepath.Join(base, "outside.ts"), "export const outside = 1;\n")
		assertComputedIncomplete(t, environment, root, "unrepresentable-path", 1)
	})

	t.Run("unsupported-static-url-stays-incomplete", func(t *testing.T) {
		cases := []struct {
			name   string
			source string
			line   int
		}{
			{
				"literal-query",
				"void import(new URL(\"./forbidden.ts?raw\", import.meta.url).href);\n",
				1,
			},
			{
				"literal-base",
				"const base = import.meta.url;\n" +
					"void import(new URL(\"./forbidden.ts\", base).href);\n",
				2,
			},
			{"missing-argument", "void import(new URL(\"./forbidden.ts\").href);\n", 1},
		}
		for _, testCase := range cases {
			t.Run(testCase.name, func(t *testing.T) {
				root := productRepository(t)
				writeProductFile(t, root, "src/main.ts", testCase.source)
				assertComputedIncomplete(t, environment, root, "unsupported-form", testCase.line)
			})
		}
	})
}
