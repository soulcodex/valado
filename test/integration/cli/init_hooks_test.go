package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInitHooksGuidanceDefersInstallation(t *testing.T) {
	root := t.TempDir()
	status, stdout, stderr := run(t, "init", root, "--hooks")
	if status != 0 {
		t.Fatalf("status = %d, stderr=%s stdout=%s", status, stderr, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	files := repositoryFiles(t, root)
	if strings.Join(files, "\n") != "valado.yaml" {
		t.Fatalf("created files = %v, want only valado.yaml", files)
	}
	for _, fragment := range []string{
		"not installed yet",
		"hooks setup --base <commit OID>",
		"review and commit",
	} {
		if !strings.Contains(strings.ToLower(stdout), strings.ToLower(fragment)) {
			t.Fatalf("stdout = %q, want deferred hook guidance %q", stdout, fragment)
		}
	}
	if _, err := os.Stat(filepath.Join(root, ".git")); err == nil {
		t.Fatal("init --hooks must not create Git metadata")
	}
}

func TestInitHooksRefusesExistingPolicyWithoutWriting(t *testing.T) {
	root := t.TempDir()
	destination := filepath.Join(root, "valado.yaml")
	writeFile(t, destination, "existing: true\n")
	status, stdout, stderr := run(t, "init", root, "--hooks")
	if status != 2 || stdout != "" || stderr != "valado: invalid invocation\n" {
		t.Fatalf("status=%d stdout=%q stderr=%q", status, stdout, stderr)
	}
	data, err := os.ReadFile(destination)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if string(data) != "existing: true\n" {
		t.Fatalf("existing policy was modified: %q", data)
	}
}
