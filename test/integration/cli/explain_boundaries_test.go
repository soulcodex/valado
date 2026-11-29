package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExplainPreservesBlockingInvalidAndIncompleteEvidence(t *testing.T) {
	valid := "f1_" + strings.Repeat("0", 64)

	t.Run("invalid policy", func(t *testing.T) {
		root := containedRepository(t, absoluteSelectorManifest)
		status, stdout, stderr := run(t, "explain", valid, root, "--format", "json")
		if status != 1 {
			t.Fatalf("status = %d, want 1; stderr=%s stdout=%s", status, stderr, stdout)
		}
		result := decodeResult(t, stdout)
		if result.Result != "invalid-policy" || result.Explanation != nil {
			t.Fatalf("result = %+v, want invalid-policy without explanation", result)
		}
		if len(result.Findings) != 1 || result.Findings[0].Code != "invalid-selector" {
			t.Fatalf("findings = %+v, want blocking invalid-selector", result.Findings)
		}
		if strings.Contains(stdout, "/absolute/private/root") || strings.Contains(stdout, root) {
			t.Fatalf("JSON exposed unsafe policy evidence: %s", stdout)
		}
	})

	t.Run("incomplete analysis", func(t *testing.T) {
		root := t.TempDir()
		writeFile(t, filepath.Join(root, "README.md"), "# Service\n")
		writeFile(t, filepath.Join(root, "valado.yaml"), validManifest)
		status, stdout, stderr := run(t, "explain", valid, root, "--format", "json")
		if status != 1 {
			t.Fatalf("status = %d, want 1; stderr=%s stdout=%s", status, stderr, stdout)
		}
		result := decodeResult(t, stdout)
		if result.Result != "incomplete" || result.Explanation != nil {
			t.Fatalf("result = %+v, want incomplete without explanation", result)
		}
		if len(result.Findings) == 0 {
			t.Fatal("incomplete run emitted no blocking evidence")
		}
		for _, finding := range result.Findings {
			if finding.Code == "finding-not-observed" {
				t.Fatal("blocked run was misreported as a missing finding")
			}
		}
	})
}

func TestExplainLineMoveRetainsIDAndSemanticChangeDoesNot(t *testing.T) {
	root := checkRepository(t, checkViolationManifest)
	_, checkOutput, _ := run(t, "check", root, "--format", "json")
	original := decodeResult(t, checkOutput)
	if len(original.Findings) != 1 {
		t.Fatalf("findings = %+v", original.Findings)
	}
	targetID := original.Findings[0].ID
	originalLine := original.Findings[0].Location.Line

	source := filepath.Join(root, "internal", "app", "app.go")
	data, err := os.ReadFile(source)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	writeFile(t, source, "\n\n"+string(data))

	_, movedOutput, _ := run(t, "check", root, "--format", "json")
	moved := decodeResult(t, movedOutput)
	if len(moved.Findings) != 1 || moved.Findings[0].ID != targetID {
		t.Fatalf("line move changed the finding ID: %+v", moved.Findings)
	}
	if moved.Findings[0].Location.Line != originalLine+2 {
		t.Fatalf("line = %d, want %d", moved.Findings[0].Location.Line, originalLine+2)
	}
	status, stdout, stderr := run(t, "explain", targetID, root, "--format", "json")
	if status != 1 || stderr != "" {
		t.Fatalf("explain after line move status = %d, stderr = %q, stdout = %s", status, stderr, stdout)
	}
	if result := decodeResult(t, stdout); result.Result != "violation" ||
		result.Findings[0].ID != targetID || result.Explanation == nil {
		t.Fatalf("result after line move = %+v", result)
	}

	writeFile(t, filepath.Join(root, "valado.yaml"),
		strings.Replace(checkViolationManifest, "id: app-deps", "id: app-deps-v2", 1))
	_, changedOutput, _ := run(t, "check", root, "--format", "json")
	changed := decodeResult(t, changedOutput)
	if len(changed.Findings) != 1 || changed.Findings[0].ID == targetID {
		t.Fatalf("semantic policy change did not change the finding ID: %+v", changed.Findings)
	}
	status, stdout, stderr = run(t, "explain", targetID, root, "--format", "json")
	if status != 1 || stderr != "" {
		t.Fatalf("stale explain status = %d, stderr = %q, stdout = %s", status, stderr, stdout)
	}
	stale := decodeResult(t, stdout)
	if stale.Result != "incomplete" || stale.Explanation != nil ||
		len(stale.Findings) != 1 || stale.Findings[0].Code != "finding-not-observed" {
		t.Fatalf("stale result = %+v, want finding-not-observed", stale)
	}

	writeFile(t, filepath.Join(root, "internal", "app", "app.go"),
		"package app\n\nfunc Run() string { return \"app\" }\n")
	_, removedOutput, _ := run(t, "check", root, "--format", "json")
	if removed := decodeResult(t, removedOutput); removed.Result != "pass" {
		t.Fatalf("removed source did not pass: %+v", removed)
	}
	status, stdout, stderr = run(t, "explain", targetID, root, "--format", "json")
	if status != 1 || stderr != "" {
		t.Fatalf("removed explain status = %d, stderr = %q, stdout = %s", status, stderr, stdout)
	}
	if removed := decodeResult(t, stdout); removed.Result != "incomplete" ||
		len(removed.Findings) != 1 || removed.Findings[0].Code != "finding-not-observed" {
		t.Fatalf("removed result = %+v, want finding-not-observed", removed)
	}
}

func TestExplainResolvesRootAndConfigOverridesLikeCheck(t *testing.T) {
	requireGit(t)
	root := checkRepository(t, checkViolationManifest)
	initGitRepository(t, root)
	writeFile(t, filepath.Join(root, "policies", "custom.yaml"), checkViolationManifest)

	_, checkOutput, _ := run(t, "check", root, "--config", "policies/custom.yaml", "--format", "json")
	targetID := explainFindingID(t, checkOutput)
	status, stdout, stderr := run(
		t, "explain", targetID, root, "--config", "policies/custom.yaml", "--format", "json",
	)
	if status != 1 || stderr != "" {
		t.Fatalf("explicit root status = %d, stderr = %q, stdout = %s", status, stderr, stdout)
	}
	result := decodeResult(t, stdout)
	if result.Config == nil || result.Config.Path != "policies/custom.yaml" {
		t.Fatalf("explicit config = %+v", result.Config)
	}

	t.Chdir(filepath.Join(root, "internal"))
	status, stdout, stderr = run(
		t, "explain", targetID, "--config", "../policies/custom.yaml", "--format", "json",
	)
	if status != 1 || stderr != "" {
		t.Fatalf("discovered root status = %d, stderr = %q, stdout = %s", status, stderr, stdout)
	}
	result = decodeResult(t, stdout)
	if result.Config == nil || result.Config.Path != "policies/custom.yaml" {
		t.Fatalf("discovered config = %+v", result.Config)
	}
	if result.Explanation == nil {
		t.Fatal("non-root config discovery lost the explanation")
	}

	outside := t.TempDir()
	outsideConfig := filepath.Join(outside, "outside.yaml")
	writeFile(t, outsideConfig, checkViolationManifest)
	relative, err := filepath.Rel(root, outsideConfig)
	if err != nil {
		t.Fatalf("Rel: %v", err)
	}
	status, stdout, stderr = run(
		t, "explain", targetID, root, "--config", relative, "--format", "json",
	)
	if status != 1 || stderr != "" {
		t.Fatalf("escaping config status = %d, stderr = %q, stdout = %s", status, stderr, stdout)
	}
	escaped := decodeResult(t, stdout)
	if escaped.Result != "incomplete" || escaped.Explanation != nil {
		t.Fatalf("escaping config result = %+v, want incomplete without explanation", escaped)
	}
	if len(escaped.Findings) == 0 || escaped.Findings[0].Code != "config-outside-root" {
		t.Fatalf("escaping findings = %+v", escaped.Findings)
	}
	if strings.Contains(stdout, outside) || strings.Contains(stdout, root) {
		t.Fatalf("JSON exposed an absolute path: %s", stdout)
	}
}
