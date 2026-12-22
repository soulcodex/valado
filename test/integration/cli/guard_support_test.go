package cli_test

import (
	"bytes"
	"encoding/json"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	adapterjsonoutput "github.com/soulcodex/valado/internal/adapters/output/json"
)

const guardManifest = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  a: { paths: ["internal/a/**"] }
  b: { paths: ["internal/b/**"] }
  c: { paths: ["internal/c/**"] }
rules:
  - id: a-deps
    from: a
    allow: { components: [b], kinds: [project] }
  - id: b-leaf
    from: b
    allow: { kinds: [project] }
  - id: c-leaf
    from: c
    allow: { kinds: [project] }
limits: { max_findings: 10 }
`

const guardAllowedA = `package a

import "example.com/guard/internal/b"

func A() string { return b.B() }
`

const guardForbiddenA = `package a

import (
	"example.com/guard/internal/b"
	_ "example.com/guard/internal/c"
)

func A() string { return b.B() }
`

func guardRepository(t *testing.T) (string, string) {
	t.Helper()
	root := t.TempDir()
	git(t, root, "init", "-q", "-b", "main")
	git(t, root, "config", "user.email", "guard@example.com")
	git(t, root, "config", "user.name", "Guard Test")
	writeFile(t, filepath.Join(root, "go.mod"), "module example.com/guard\n\ngo 1.27.4\n")
	writeFile(t, filepath.Join(root, "internal", "a", "a.go"), guardAllowedA)
	writeFile(t, filepath.Join(root, "internal", "b", "b.go"), "package b\n\nfunc B() string { return \"b\" }\n")
	writeFile(t, filepath.Join(root, "internal", "c", "c.go"), "package c\n\nfunc C() string { return \"c\" }\n")
	writeFile(t, filepath.Join(root, "valado.yaml"), guardManifest)
	return root, commitAll(t, root, "base")
}

func git(t *testing.T, root string, args ...string) string {
	t.Helper()
	command := exec.CommandContext(t.Context(), "git", args...)
	command.Dir = root
	var stdout, stderr bytes.Buffer
	command.Stdout = &stdout
	command.Stderr = &stderr
	require.NoError(t, command.Run(), "git %v: %s", args, stderr.String())
	return strings.TrimSpace(stdout.String())
}

func commitAll(t *testing.T, root, message string) string {
	t.Helper()
	git(t, root, "add", "-A")
	git(t, root, "commit", "-q", "-m", message)
	return git(t, root, "rev-parse", "HEAD")
}

func nativeExpectation(t *testing.T) (string, string, string, string) {
	t.Helper()
	command := exec.CommandContext(t.Context(), "go", "env", "-json",
		"GOVERSION", "GOOS", "GOARCH", "CGO_ENABLED")
	output, err := command.Output()
	require.NoError(t, err)
	var values struct {
		GoVersion  string `json:"GOVERSION"`
		GOOS       string `json:"GOOS"`
		GOARCH     string `json:"GOARCH"`
		CGOEnabled string `json:"CGO_ENABLED"`
	}
	require.NoError(t, json.Unmarshal(output, &values))
	return values.GoVersion, values.GOOS, values.GOARCH, values.CGOEnabled
}

func runGuard(t *testing.T, root, base string, extra ...string) (int, string, string) {
	t.Helper()
	version, goos, goarch, cgo := nativeExpectation(t)
	args := []string{
		"guard", root,
		"--base", base,
		"--go-version", version,
		"--goos", goos,
		"--goarch", goarch,
		"--cgo", cgo,
		"--format", "json",
	}
	args = append(args, extra...)
	return run(t, args...)
}

func decodeGuard(t *testing.T, output string) adapterjsonoutput.GuardResult {
	t.Helper()
	var result adapterjsonoutput.GuardResult
	require.NoError(t, json.Unmarshal([]byte(output), &result), "decode guard JSON:\n%s", output)
	return result
}

func requireGuardPass(t *testing.T, status int, stdout, stderr string, classification string) adapterjsonoutput.GuardResult {
	t.Helper()
	require.Equal(t, 0, status, "stderr=%s stdout=%s", stderr, stdout)
	require.Empty(t, stderr)
	result := decodeGuard(t, stdout)
	require.Equal(t, "GuardResult", result.Kind)
	require.Equal(t, "pass", result.Result, "result = %+v", result)
	require.Equal(t, classification, result.Classification)
	require.True(t, result.TechnicalReady)
	return result
}
