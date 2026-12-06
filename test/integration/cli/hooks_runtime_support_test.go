package cli_test

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func runtimeRepository(t *testing.T) (string, string) {
	t.Helper()
	hooksEnvironment(t)
	root := t.TempDir()
	git(t, root, "init", "-q", "-b", "main")
	git(t, root, "config", "user.email", "runtime@example.com")
	git(t, root, "config", "user.name", "Runtime Test")
	writeFile(t, filepath.Join(root, "go.mod"), "module example.com/runtime\n\ngo 1.27.4\n")
	writeFile(t, filepath.Join(root, "internal", "b", "b.go"),
		"package b\n\nfunc B() string { return \"b\" }\n")
	writeFile(t, filepath.Join(root, "internal", "c", "c.go"),
		"package c\n\nfunc C() string { return \"c\" }\n")
	writeFile(t, filepath.Join(root, "internal", "a", "a.go"),
		"package a\n\nimport \"example.com/runtime/internal/b\"\n\nfunc A() string { return b.B() }\n")
	writeFile(t, filepath.Join(root, "valado.yaml"), guardManifest)
	return root, commitAll(t, root, "base")
}

func runHookBinary(t *testing.T, binary, dir string, args ...string) (int, string, string) {
	t.Helper()
	command := exec.CommandContext(t.Context(), binary, args...)
	command.Dir = dir
	command.Env = os.Environ()
	var stdout, stderr bytes.Buffer
	command.Stdout = &stdout
	command.Stderr = &stderr
	err := command.Run()
	if command.ProcessState == nil {
		t.Fatalf("run %s: %v", binary, err)
	}
	return command.ProcessState.ExitCode(), stdout.String(), stderr.String()
}

func tryCommit(t *testing.T, dir, message string) (int, string, string) {
	t.Helper()
	return runGitCommand(t, dir, "commit", "-m", message)
}

func runGitCommand(t *testing.T, dir string, args ...string) (int, string, string) {
	t.Helper()
	command := exec.CommandContext(t.Context(), "git", args...)
	command.Dir = dir
	command.Env = os.Environ()
	var stdout, stderr bytes.Buffer
	command.Stdout = &stdout
	command.Stderr = &stderr
	err := command.Run()
	if command.ProcessState == nil {
		t.Fatalf("git %v: %v", args, err)
	}
	return command.ProcessState.ExitCode(), stdout.String(), stderr.String()
}

func requireSetup(t *testing.T, binary, root, base string) {
	t.Helper()
	status, stdout, stderr := runHookBinary(
		t, binary, root, "hooks", "setup", "--base", base, "--yes",
	)
	require.Equal(t, 0, status, "stdout=%s stderr=%s", stdout, stderr)
	require.Contains(t, stdout, "hooks: installed")
}
