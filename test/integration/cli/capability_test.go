package cli_test

import (
	"path/filepath"
	"strings"
	"testing"
)

const checkCapabilityManifest = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  app:
    paths: ["internal/app/**"]
  cmd:
    paths: ["cmd/**"]
capabilities:
  run-entrypoint:
    target: app
    go:
      package: example.com/app/internal/app
      functions: [Run]
    reason: Invoke the contained entrypoint.
    owner: platform-team
    reference: ARCH-123
rules:
  - id: cmd-run
    from: cmd
    allow:
      capabilities: [run-entrypoint]
      kinds: [project]
  - id: app-internal
    from: app
    allow:
      kinds: [standard-library]
limits: {max_findings: 10}
`

func capabilityCheckRepository(t *testing.T, manifest string) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "go.mod"), "module example.com/app\n\ngo 1.27.4\n")
	writeFile(t, filepath.Join(root, "internal", "app", "app.go"), `package app

func Run() string { return "run" }

func Other() string { return "other" }
`)
	writeFile(t, filepath.Join(root, "cmd", "main.go"), `package main

import "example.com/app/internal/app"

func main() { _ = app.Run() }
`)
	writeFile(t, filepath.Join(root, "valado.yaml"), manifest)
	return root
}

func TestCheckCapabilityAllowsExactFunctionUse(t *testing.T) {
	root := capabilityCheckRepository(t, checkCapabilityManifest)
	status, stdout, stderr := run(t, "check", root, "--format", "json")
	if status != 0 {
		t.Fatalf("status = %d, want 0; stderr=%s stdout=%s", status, stderr, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	result := decodeResult(t, stdout)
	if result.Result != "pass" || result.Summary.Units != 2 || result.Summary.Edges != 1 ||
		result.Summary.Violations != 0 || result.Summary.InvalidPolicy != 0 {
		t.Fatalf("result = %+v", result)
	}
	if len(result.Findings) != 0 {
		t.Fatalf("findings = %+v", result.Findings)
	}
}

func TestCheckCapabilityRejectsUndeclaredFunction(t *testing.T) {
	root := capabilityCheckRepository(t, checkCapabilityManifest)
	writeFile(t, filepath.Join(root, "cmd", "main.go"), `package main

import "example.com/app/internal/app"

func main() { _ = app.Other() }
`)
	status, stdout, stderr := run(t, "check", root, "--format", "json")
	if status != 1 {
		t.Fatalf("status = %d, want 1; stderr=%s stdout=%s", status, stderr, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	result := decodeResult(t, stdout)
	if result.Result != "violation" || result.Summary.Violations != 1 ||
		result.Summary.Units != 2 || result.Summary.Edges != 1 {
		t.Fatalf("result = %+v", result)
	}
	if len(result.Findings) != 1 || result.Findings[0].Code != "dependency-not-allowed" {
		t.Fatalf("findings = %+v, want dependency-not-allowed", result.Findings)
	}
	if !strings.HasPrefix(result.Findings[0].ID, "f1_") {
		t.Fatalf("capability finding has no ID: %+v", result.Findings[0])
	}
}

func TestExplainCapabilityEvidenceOmitsFreeText(t *testing.T) {
	manifest := strings.Replace(checkCapabilityManifest,
		"reason: Invoke the contained entrypoint.", "reason: Private /Users/example/secret note.", 1)
	manifest = strings.Replace(manifest, "owner: platform-team", "owner: platform-/Users/example/secret", 1)
	root := capabilityCheckRepository(t, manifest)
	writeFile(t, filepath.Join(root, "cmd", "main.go"), `package main

import "example.com/app/internal/app"

func main() { _ = app.Other() }
`)
	_, checkOutput, _ := run(t, "check", root, "--format", "json")
	targetID := explainFindingID(t, checkOutput)
	status, stdout, stderr := run(t, "explain", targetID, root, "--format", "json")
	if status != 1 || stderr != "" {
		t.Fatalf("status = %d, stderr = %q, stdout = %s", status, stderr, stdout)
	}
	result := decodeResult(t, stdout)
	if result.Explanation == nil || result.Explanation.Decision == nil ||
		result.Explanation.Decision.Capability == nil {
		t.Fatalf("capability evidence = %+v", result.Explanation)
	}
	capability := result.Explanation.Decision.Capability
	if capability.Name != "run-entrypoint" ||
		capability.Package != "example.com/app/internal/app" ||
		len(capability.Functions) != 1 || capability.Functions[0] != "Run" {
		t.Fatalf("capability = %+v", capability)
	}
	for _, forbidden := range []string{"/Users/example/secret", "Private", "platform-"} {
		if strings.Contains(stdout, forbidden) {
			t.Fatalf("capability explanation exposed free text %q: %s", forbidden, stdout)
		}
	}
}
