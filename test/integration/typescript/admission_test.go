//go:build valado_dev

package typescript_test

import (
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
      package: node/fs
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

	status, stdout, stderr := runProduct(t, []string{}, selection...)
	if status != 1 || stderr != "" {
		t.Fatalf("unset checkout status=%d stderr=%q stdout=%s", status, stderr, stdout)
	}
	if result := decodeProductResult(t, stdout); result.Result != "incomplete" {
		t.Fatalf("unset checkout result = %+v", result)
	}

	missing := t.TempDir()
	status, stdout, stderr = runProduct(t, developmentEnvironment(missing), selection...)
	if status != 1 || stderr != "" {
		t.Fatalf("missing output status=%d stderr=%q stdout=%s", status, stderr, stdout)
	}
	if result := decodeProductResult(t, stdout); result.Result != "incomplete" {
		t.Fatalf("missing output result = %+v", result)
	}
	if strings.Contains(stdout, missing) {
		t.Fatalf("output exposed the checkout path: %s", stdout)
	}
}

func TestProductCapabilityAndApplicabilityAreHonestNonPass(t *testing.T) {
	checkout := productCheckout(t)
	environment := developmentEnvironment(checkout)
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
