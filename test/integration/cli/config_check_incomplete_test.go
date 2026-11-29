package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestConfigCheckMissingModuleIsIncompleteWithoutRawToolText(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "internal", "app", "app.go"), "package app\n")
	writeFile(t, filepath.Join(root, "valado.yaml"), validManifest)
	status, stdout, stderr := run(t, "config", "check", root, "--format", "json")
	if status != 1 {
		t.Fatalf("status = %d, want 1; stderr=%s stdout=%s", status, stderr, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	result := decodeResult(t, stdout)
	if result.Result != "incomplete" || result.Summary.Incomplete != 1 ||
		result.Summary.Units != 0 || result.Summary.Edges != 0 {
		t.Fatalf("result = %+v, want one incomplete diagnostic", result)
	}
	if len(result.Findings) != 1 || result.Findings[0].Code != "root-module-missing" {
		t.Fatalf("findings = %+v, want root-module-missing", result.Findings)
	}
	if strings.Contains(stdout, root) {
		t.Fatalf("JSON exposed the absolute repository root: %s", stdout)
	}
}

func TestConfigCheckNonGoNonemptyMissingModuleIsIncomplete(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "src", "main.ts"), "export const value = 1;\n")
	writeFile(t, filepath.Join(root, "valado.yaml"), validManifest)

	status, stdout, stderr := run(t, "config", "check", root, "--format", "json")
	if status != 1 {
		t.Fatalf("status = %d, want 1; stderr=%s stdout=%s", status, stderr, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	result := decodeResult(t, stdout)
	if result.Result != "incomplete" || result.Summary.Incomplete != 1 ||
		result.Summary.Units != 0 || result.Summary.Edges != 0 {
		t.Fatalf("result = %+v, want one incomplete diagnostic", result)
	}
	if len(result.Findings) != 1 || result.Findings[0].Code != "root-module-missing" {
		t.Fatalf("findings = %+v, want root-module-missing", result.Findings)
	}
}

func TestConfigCheckUnreadableRepositoryContentFailsClosed(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "valado.yaml"), validManifest)
	hidden := filepath.Join(root, "hidden")
	if err := os.Mkdir(hidden, 0o755); err != nil {
		t.Fatalf("Mkdir: %v", err)
	}
	if err := os.Chmod(hidden, 0o000); err != nil {
		t.Fatalf("Chmod: %v", err)
	}
	t.Cleanup(func() {
		if err := os.Chmod(hidden, 0o755); err != nil {
			t.Errorf("Chmod cleanup: %v", err)
		}
	})
	if _, err := os.ReadDir(hidden); err == nil {
		t.Skip("file permissions do not prevent reads in this environment")
	}

	status, stdout, stderr := run(t, "config", "check", root, "--format", "json")
	if status != 1 {
		t.Fatalf("status = %d, want 1; stderr=%s stdout=%s", status, stderr, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	result := decodeResult(t, stdout)
	if result.Result != "incomplete" || result.Summary.Incomplete != 1 ||
		result.Summary.Units != 0 || result.Summary.Edges != 0 {
		t.Fatalf("result = %+v, want a fail-closed incomplete result", result)
	}
	if len(result.Findings) != 1 || result.Findings[0].Code != "root-module-missing" {
		t.Fatalf("findings = %+v, want root-module-missing", result.Findings)
	}
}
