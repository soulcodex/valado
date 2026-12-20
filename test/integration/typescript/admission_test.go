//go:build integration

package typescript_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const capabilityPolicy = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  src:
    paths: ["src/**"]
capabilities:
  fs-access:
    target: src
    go:
      package: os
      functions: [ReadFile]
    reason: Read a configured file.
    owner: platform-team
    reference: TS-123
rules:
  - id: src-deps
    from: src
    allow:
      capabilities: [fs-access]
      kinds: [project]
limits: {max_findings: 10}
`

const applicabilityPolicy = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  app:
    paths: ["app/**"]
rules:
  - id: app-deps
    from: app
    allow:
      kinds: [project]
limits: {max_findings: 10}
`

func TestProductUnavailablePreparedInputsStayHonestNonPass(t *testing.T) {
	root := productRepository(t)
	selection := []string{"check", root, "--adapter", "typescript", "--format", "json"}
	xdg := t.TempDir()

	status, stdout, stderr := runProduct(t, productEnvironment(t, xdg), selection...)
	if status != 1 || stderr != "" {
		t.Fatalf("missing family status=%d stderr=%q stdout=%s", status, stderr, stdout)
	}
	if result := decodeProductResult(t, stdout); result.Result != "incomplete" {
		t.Fatalf("missing family result = %+v", result)
	}
	if strings.Contains(stdout, xdg) {
		t.Fatalf("output exposed the family path: %s", stdout)
	}
}

func TestProductPreviousProfileFamilyIsNotDiscoveredOrRepaired(t *testing.T) {
	root := productRepository(t)
	xdg := t.TempDir()
	previous := filepath.Join(xdg, "valado", "tools", "typescript", "oxc-static-v2")
	if err := os.MkdirAll(previous, 0o755); err != nil {
		t.Fatalf("create previous profile family: %v", err)
	}
	sentinel := filepath.Join(previous, "previous-sentinel")
	if err := os.WriteFile(sentinel, []byte("previous profile\n"), 0o600); err != nil {
		t.Fatalf("write previous profile sentinel: %v", err)
	}

	status, stdout, stderr := runProduct(t, productEnvironment(t, xdg),
		"check", root, "--adapter", "typescript", "--format", "json")
	if status != 1 || stderr != "" {
		t.Fatalf("previous profile status=%d stderr=%q stdout=%s", status, stderr, stdout)
	}
	if result := decodeProductResult(t, stdout); result.Result != "incomplete" {
		t.Fatalf("previous profile result = %+v", result)
	}
	if strings.Contains(stdout, xdg) {
		t.Fatalf("output exposed the family path: %s", stdout)
	}
	if data, err := os.ReadFile(sentinel); err != nil || string(data) != "previous profile\n" {
		t.Fatalf("previous profile directory changed: data=%q err=%v", data, err)
	}
	stable := filepath.Join(xdg, "valado", "tools", "typescript", "oxc-static")
	if _, err := os.Stat(stable); !os.IsNotExist(err) {
		t.Fatalf("check created a stable family directory: %v", err)
	}
}

func TestProductCapabilityAndApplicabilityAreHonestNonPass(t *testing.T) {
	family := prepareDevFamily(t)
	environment := productEnvironment(t, family.xdg)
	root := productRepository(t)

	writeProductFile(t, root, "valado.yaml", capabilityPolicy)
	status, stdout, stderr := runProduct(t, environment,
		"config", "check", root, "--adapter", "typescript", "--format", "json")
	if status != 1 || stderr != "" {
		t.Fatalf("capability status=%d stderr=%q stdout=%s", status, stderr, stdout)
	}
	capability := decodeProductResult(t, stdout)
	if capability.Result != "invalid-policy" || len(capability.Findings) != 1 ||
		capability.Findings[0].Code != "adapter-capability-unavailable" {
		t.Fatalf("capability result = %+v", capability)
	}

	writeProductFile(t, root, "valado.yaml", applicabilityPolicy)
	status, stdout, stderr = runProduct(t, environment,
		"config", "check", root, "--adapter", "typescript", "--format", "json")
	if status != 1 || stderr != "" {
		t.Fatalf("applicability status=%d stderr=%q stdout=%s", status, stderr, stdout)
	}
	applicability := decodeProductResult(t, stdout)
	if applicability.Result == "pass" || len(applicability.Findings) == 0 {
		t.Fatalf("applicability result = %+v", applicability)
	}
	foundUnit := false
	for _, finding := range applicability.Findings {
		if finding.Code == "unclassified-first-party-unit" {
			foundUnit = true
		}
	}
	if !foundUnit {
		t.Fatalf("applicability findings = %+v", applicability.Findings)
	}
}
