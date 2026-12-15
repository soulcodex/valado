package cli_test

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/soulcodex/valado/cmd/di"
)

const testVersion = "v0.1.0"

func run(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	status := di.Run(t.Context(), args, bytes.NewReader(nil), &stdout, &stderr, testVersion)
	return status, stdout.String(), stderr.String()
}

func repositoryFiles(t *testing.T, root string) []string {
	t.Helper()
	var files []string
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if path != root && entry.Name() == ".git" {
			if entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if entry.IsDir() {
			return nil
		}
		relative, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		files = append(files, filepath.ToSlash(relative))
		return nil
	})
	if err != nil {
		t.Fatalf("walk %q: %v", root, err)
	}
	sort.Strings(files)
	return files
}

func writeFile(t *testing.T, name, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
		t.Fatalf("MkdirAll(%q): %v", filepath.Dir(name), err)
	}
	if err := os.WriteFile(name, []byte(content), 0o600); err != nil {
		t.Fatalf("WriteFile(%q): %v", name, err)
	}
}

func TestInitPreservesExistingFile(t *testing.T) {
	root := t.TempDir()
	destination := filepath.Join(root, "valado.yaml")
	writeFile(t, destination, "existing: true\n")

	status, stdout, stderr := run(t, "init", root)
	if status != 2 {
		t.Fatalf("status = %d, want 2, stderr=%s stdout=%s", status, stderr, stdout)
	}
	if stdout != "" {
		t.Fatalf("stdout = %q, want empty", stdout)
	}
	if stderr != "valado: invalid invocation\n" {
		t.Fatalf("stderr = %q, want safe invocation error", stderr)
	}
	data, err := os.ReadFile(destination)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if string(data) != "existing: true\n" {
		t.Fatalf("existing file was modified: %q", data)
	}
}

func TestInitRefusesContainedDanglingAndEscapingSymlinks(t *testing.T) {
	t.Run("contained", func(t *testing.T) {
		root := t.TempDir()
		target := filepath.Join(root, "real.yaml")
		writeFile(t, target, "existing: true\n")
		if err := os.Symlink("real.yaml", filepath.Join(root, "valado.yaml")); err != nil {
			t.Fatalf("Symlink: %v", err)
		}

		status, stdout, stderr := run(t, "init", root)
		if status != 2 || stdout != "" || stderr != "valado: invalid invocation\n" {
			t.Fatalf("status=%d stdout=%q stderr=%q", status, stdout, stderr)
		}
		data, err := os.ReadFile(target)
		if err != nil {
			t.Fatalf("ReadFile: %v", err)
		}
		if string(data) != "existing: true\n" {
			t.Fatalf("symlink target was modified: %q", data)
		}
	})

	t.Run("dangling", func(t *testing.T) {
		root := t.TempDir()
		destination := filepath.Join(root, "valado.yaml")
		if err := os.Symlink("missing.yaml", destination); err != nil {
			t.Fatalf("Symlink: %v", err)
		}

		status, stdout, stderr := run(t, "init", root)
		if status != 2 || stdout != "" || stderr != "valado: invalid invocation\n" {
			t.Fatalf("status=%d stdout=%q stderr=%q", status, stdout, stderr)
		}
		info, err := os.Lstat(destination)
		if err != nil {
			t.Fatalf("Lstat: %v", err)
		}
		if info.Mode()&os.ModeSymlink == 0 {
			t.Fatal("dangling symlink was replaced")
		}
		if _, err := os.Stat(destination); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("dangling symlink target exists: %v", err)
		}
	})

	t.Run("escaping", func(t *testing.T) {
		root := t.TempDir()
		outside := t.TempDir()
		outsideFile := filepath.Join(outside, "outside.yaml")
		writeFile(t, outsideFile, "outside: true\n")
		if err := os.Symlink(outsideFile, filepath.Join(root, "valado.yaml")); err != nil {
			t.Fatalf("Symlink: %v", err)
		}

		status, stdout, stderr := run(t, "init", root)
		if status != 2 || stdout != "" || stderr != "valado: invalid invocation\n" {
			t.Fatalf("status=%d stdout=%q stderr=%q", status, stdout, stderr)
		}
		if strings.Contains(stdout, outside) || strings.Contains(stderr, outside) {
			t.Fatalf("init output exposed an outside path: stdout=%s stderr=%s", stdout, stderr)
		}
		data, err := os.ReadFile(outsideFile)
		if err != nil {
			t.Fatalf("ReadFile: %v", err)
		}
		if string(data) != "outside: true\n" {
			t.Fatalf("outside file was modified: %q", data)
		}
	})
}

func TestInitRejectsMissingParentAndOutsideRoot(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	for _, config := range []string{
		"missing/valado.yaml",
		filepath.Join(outside, "valado.yaml"),
		"../outside.yaml",
	} {
		status, stdout, stderr := run(t, "init", root, "--config", config)
		if status != 2 {
			t.Fatalf("%q status = %d, want 2, stderr=%s stdout=%s", config, status, stderr, stdout)
		}
		if stdout != "" || stderr != "valado: invalid invocation\n" {
			t.Fatalf("%q stdout=%q stderr=%q", config, stdout, stderr)
		}
	}
	if files := repositoryFiles(t, root); len(files) != 0 {
		t.Fatalf("failed init created files: %v", files)
	}
	if _, err := os.Stat(filepath.Join(outside, "valado.yaml")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("init wrote outside the root: %v", err)
	}
}

func TestInitInvalidInvocationIsSafeStatusTwo(t *testing.T) {
	root := t.TempDir()
	for _, args := range [][]string{
		{"init", root, root},
		{"init", ""},
		{"init", root, "--config", "."},
		{"init", root, "--unknown=/Users/example/secret"},
	} {
		status, stdout, stderr := run(t, args...)
		if status != 2 {
			t.Fatalf("%v status = %d, want 2, stdout=%s stderr=%s", args, status, stdout, stderr)
		}
		if stdout != "" {
			t.Fatalf("%v stdout = %q, want empty", args, stdout)
		}
		if stderr != "valado: invalid invocation\n" {
			t.Fatalf("%v stderr = %q, want safe invocation error", args, stderr)
		}
		if strings.Contains(stderr, "/Users/example") {
			t.Fatalf("%v stderr echoed user input: %q", args, stderr)
		}
	}
	if files := repositoryFiles(t, root); len(files) != 0 {
		t.Fatalf("invalid invocation created files: %v", files)
	}
}
