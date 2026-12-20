//go:build integration

package typescript_test

import (
	"encoding/json"
	"testing"
)

const mixedGoCapabilityManifest = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  backend:
    paths: ["backend", "backend/**"]
  frontend:
    paths: ["frontend/src/**"]
  shared:
    paths: ["frontend/src/shared/**"]
capabilities:
  backend-api:
    target: backend
    go:
      package: example.com/mixed/backend
      functions: [Run]
    reason: Use the backend entrypoint.
    owner: platform-team
    reference: MIX-1
rules:
  - id: backend-run
    from: backend
    allow:
      capabilities: [backend-api]
      kinds: [project]
  - id: frontend-deps
    from: frontend
    allow:
      components: [shared]
      kinds: [project]
limits: {max_findings: 10}
`

const mixedActiveCapabilityManifest = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  backend:
    paths: ["backend", "backend/**"]
  frontend:
    paths: ["frontend/src/**"]
  shared:
    paths: ["frontend/src/shared/**"]
capabilities:
  backend-api:
    target: backend
    go:
      package: example.com/mixed/backend
      functions: [Run]
    reason: Use the backend entrypoint.
    owner: platform-team
    reference: MIX-1
rules:
  - id: backend-run
    from: backend
    allow:
      capabilities: [backend-api]
      kinds: [project]
  - id: frontend-deps
    from: frontend
    allow:
      capabilities: [backend-api]
      kinds: [project]
limits: {max_findings: 10}
`

const mixedMainAllowed = `import { shared } from "./shared/util.js";

export const value = shared;
`

const mixedMainDenied = `import { shared } from "./shared/util.js";
import { forbidden } from "./forbidden.js";

export const value = shared + forbidden;
`

type mixedConfigResult struct {
	Result     string           `json:"result"`
	PolicyHash string           `json:"policyHash"`
	Summary    productSummary   `json:"summary"`
	Findings   []productFinding `json:"findings"`
	Report     *mixedReport     `json:"report"`
}

type mixedReport struct {
	Components []struct {
		Name         string `json:"name"`
		SelectedRule string `json:"selectedRule"`
	} `json:"components"`
}

func mixedRepository(t *testing.T, manifest string) string {
	t.Helper()
	root := t.TempDir()
	writeProductFile(t, root, "package.json", "{\"type\":\"module\"}\n")
	writeProductFile(t, root, "tsconfig.json",
		"{\"compilerOptions\":{\"module\":\"node16\",\"moduleResolution\":\"node16\"},\"include\":[\"frontend/src/**/*.ts\"]}\n")
	writeProductFile(t, root, "go.mod", "module example.com/mixed\n\ngo 1.27.4\n")
	writeProductFile(t, root, "backend/backend.go",
		"package backend\n\nfunc Run() string { return \"run\" }\n")
	writeProductFile(t, root, "frontend/src/main.ts", mixedMainAllowed)
	writeProductFile(t, root, "frontend/src/shared/util.ts", "export const shared = 1;\n")
	writeProductFile(t, root, "frontend/src/forbidden.ts", "export const forbidden = 1;\n")
	writeProductFile(t, root, "valado.yaml", manifest)
	return root
}

func verifyConfigCheck(t *testing.T, environment []string, root, adapter string) mixedConfigResult {
	t.Helper()
	status, stdout, stderr := runProduct(t, environment,
		"config", "check", root, "--adapter", adapter, "--format", "json")
	if status != 0 || stderr != "" {
		t.Fatalf("%s config check status=%d stderr=%q stdout=%s", adapter, status, stderr, stdout)
	}
	var result mixedConfigResult
	if err := json.Unmarshal([]byte(stdout), &result); err != nil {
		t.Fatalf("decode %s config result: %v\n%s", adapter, err, stdout)
	}
	return result
}

func verifyCheckPass(t *testing.T, environment []string, root, adapter string) productResult {
	t.Helper()
	status, stdout, stderr := runProduct(t, environment,
		"check", root, "--adapter", adapter, "--format", "json")
	if status != 0 || stderr != "" {
		t.Fatalf("%s check status=%d stderr=%q stdout=%s", adapter, status, stderr, stdout)
	}
	return decodeProductResult(t, stdout)
}

func verifyConfigCheckWithStatus(t *testing.T, stdout string) mixedConfigResult {
	t.Helper()
	var result mixedConfigResult
	if err := json.Unmarshal([]byte(stdout), &result); err != nil {
		t.Fatalf("decode config result: %v\n%s", err, stdout)
	}
	return result
}
