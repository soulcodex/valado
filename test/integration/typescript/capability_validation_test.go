//go:build integration

package typescript_test

import (
	"strings"
	"testing"
)

func TestProductDormantCapabilityPreservesManifestValidation(t *testing.T) {
	family := prepareDevFamily(t)
	environment := productEnvironment(t, family.xdg)

	t.Run("malformed capability declaration", func(t *testing.T) {
		manifest := strings.Replace(mixedGoCapabilityManifest,
			"functions: [Run]", "functions: [run]", 1)
		root := mixedRepository(t, manifest)
		for _, adapter := range []string{"typescript", "go"} {
			status, stdout, stderr := runProduct(t, environment,
				"config", "check", root, "--adapter", adapter, "--format", "json")
			if status != 1 || stderr != "" {
				t.Fatalf("%s status=%d stderr=%q stdout=%s", adapter, status, stderr, stdout)
			}
			result := verifyConfigCheckWithStatus(t, stdout)
			if result.Result != "invalid-policy" || len(result.Findings) != 1 ||
				result.Findings[0].Code != "invalid-capability" {
				t.Fatalf("%s invalid declaration result = %+v", adapter, result)
			}
		}
		status, stdout, stderr := runProduct(t, environment,
			"check", root, "--adapter", "typescript", "--format", "json")
		if status != 1 || stderr != "" {
			t.Fatalf("typescript check status=%d stderr=%q stdout=%s", status, stderr, stdout)
		}
		checked := decodeProductResult(t, stdout)
		if checked.Result != "invalid-policy" || len(checked.Findings) != 1 ||
			checked.Findings[0].Code != "invalid-capability" {
			t.Fatalf("typescript invalid declaration check = %+v", checked)
		}
	})

	t.Run("globally expired exception", func(t *testing.T) {
		manifest := strings.Replace(
			mixedGoCapabilityManifest,
			"limits: {max_findings: 10}\n",
			"exceptions:\n"+
				"  - id: legacy-import\n"+
				"    source: frontend\n"+
				"    dependency: example.com/legacy\n"+
				"    reason: Legacy migration.\n"+
				"    owner: platform-team\n"+
				"    reference: MIX-2\n"+
				"    expires_on: \"2025-01-01\"\n"+
				"limits: {max_findings: 10}\n",
			1,
		)
		root := mixedRepository(t, manifest)
		for _, adapter := range []string{"typescript", "go"} {
			status, stdout, stderr := runProduct(t, environment,
				"config", "check", root, "--adapter", adapter, "--format", "json")
			if status != 1 || stderr != "" {
				t.Fatalf("%s status=%d stderr=%q stdout=%s", adapter, status, stderr, stdout)
			}
			result := verifyConfigCheckWithStatus(t, stdout)
			if result.Result != "invalid-policy" || len(result.Findings) != 1 ||
				result.Findings[0].Code != "exception-expired" {
				t.Fatalf("%s expired exception result = %+v", adapter, result)
			}
		}
	})

	t.Run("incomplete TypeScript project", func(t *testing.T) {
		root := mixedRepository(t, mixedGoCapabilityManifest)
		writeProductFile(t, root, "frontend/src/main.ts",
			"import { missing } from \"./missing.js\";\n\nexport const value = missing;\n")
		status, stdout, stderr := runProduct(t, environment,
			"config", "check", root, "--adapter", "typescript", "--format", "json")
		if status != 1 || stderr != "" {
			t.Fatalf("config check status=%d stderr=%q stdout=%s", status, stderr, stdout)
		}
		configResult := verifyConfigCheckWithStatus(t, stdout)
		if configResult.Result != "incomplete" || len(configResult.Findings) == 0 {
			t.Fatalf("incomplete config result = %+v", configResult)
		}
		status, stdout, stderr = runProduct(t, environment,
			"check", root, "--adapter", "typescript", "--format", "json")
		if status != 1 || stderr != "" {
			t.Fatalf("check status=%d stderr=%q stdout=%s", status, stderr, stdout)
		}
		checked := decodeProductResult(t, stdout)
		if checked.Result != "incomplete" || len(checked.Findings) == 0 {
			t.Fatalf("incomplete check result = %+v", checked)
		}
	})
}
