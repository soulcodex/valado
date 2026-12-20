//go:build integration

package typescript_test

import (
	"testing"
)

const externalSubpathPolicy = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  app:
    paths: ["src/**"]
  subpath-kit:
    imports:
      exact: subpath-kit
rules:
  - id: app-deps
    from: app
    allow:
      components: [subpath-kit]
      kinds: [external]
limits: {max_findings: 10}
`

const externalSubpathAllowed = `import { feature } from "subpath-kit/feature";
export const value = feature;
`

const externalSubpathDenied = `import { feature } from "subpath-kit/feature";
import { other } from "@fixture/other/feature";
export const value = feature + other;
`

func externalSubpathRepository(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	writeProductFile(t, root, "package.json", "{\"type\":\"module\"}\n")
	writeProductFile(t, root, "tsconfig.json",
		"{\"compilerOptions\":{\"module\":\"node16\",\"moduleResolution\":\"node16\"},"+
			"\"include\":[\"src/**/*.ts\"]}\n")
	writeProductFile(t, root, "valado.yaml", externalSubpathPolicy)
	writeProductFile(t, root, "src/main.ts", externalSubpathAllowed)
	writeProductFile(t, root, "node_modules/subpath-kit/package.json",
		"{\"name\":\"subpath-kit\",\"version\":\"0.0.0\",\"type\":\"module\","+
			"\"exports\":{\".\":\"./index.js\",\"./feature\":\"./dist/feature.js\"}}\n")
	writeProductFile(t, root, "node_modules/subpath-kit/index.js", "export const root = 1;\n")
	writeProductFile(t, root, "node_modules/subpath-kit/dist/feature.js", "export const feature = 1;\n")
	writeProductFile(t, root, "node_modules/@fixture/other/package.json",
		"{\"name\":\"@fixture/other\",\"version\":\"0.0.0\",\"type\":\"module\","+
			"\"exports\":{\".\":\"./index.js\",\"./feature\":\"./dist/feature.js\"}}\n")
	writeProductFile(t, root, "node_modules/@fixture/other/index.js", "export const root = 1;\n")
	writeProductFile(t, root, "node_modules/@fixture/other/dist/feature.js", "export const other = 1;\n")
	return root
}

func TestProductExternalPackageSubpathUsesPackageIdentity(t *testing.T) {
	family := prepareDevFamily(t)
	root := externalSubpathRepository(t)
	environment := productEnvironment(t, family.xdg)
	selection := []string{"--adapter", "typescript", "--format", "json"}

	status, stdout, stderr := runProduct(t, environment, append([]string{"check", root}, selection...)...)
	if status != 0 || stderr != "" {
		t.Fatalf("allowed status=%d stderr=%q stdout=%s", status, stderr, stdout)
	}
	allowed := decodeProductResult(t, stdout)
	if allowed.Result != "pass" || allowed.Summary.Units != 1 || allowed.Summary.Edges != 1 ||
		allowed.Summary.Violations != 0 || allowed.Summary.Incomplete != 0 ||
		len(allowed.Findings) != 0 {
		t.Fatalf("allowed result = %+v", allowed)
	}

	writeProductFile(t, root, "src/main.ts", externalSubpathDenied)
	status, stdout, stderr = runProduct(t, environment, append([]string{"check", root}, selection...)...)
	if status != 1 || stderr != "" {
		t.Fatalf("denied status=%d stderr=%q stdout=%s", status, stderr, stdout)
	}
	denied := decodeProductResult(t, stdout)
	if denied.Result != "violation" || denied.Summary.Units != 1 || denied.Summary.Edges != 2 ||
		denied.Summary.Violations != 1 || denied.Summary.Incomplete != 0 ||
		len(denied.Findings) != 1 {
		t.Fatalf("denied result = %+v", denied)
	}
	finding := denied.Findings[0]
	if finding.Code != "dependency-not-allowed" || finding.Rule != "app-deps" ||
		finding.Source == nil || finding.Source.Unit != "src/main.ts" ||
		finding.Dependency == nil || finding.Dependency.ID != "@fixture/other" ||
		finding.Dependency.Kind != "external" ||
		finding.Location == nil || finding.Location.Path != "src/main.ts" ||
		finding.Location.Line != 2 {
		t.Fatalf("denied finding = %+v source=%+v dependency=%+v location=%+v",
			finding, finding.Source, finding.Dependency, finding.Location)
	}
}
