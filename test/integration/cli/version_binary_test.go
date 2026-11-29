package cli_test

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestVersionFlagReportsBuildIdentity(t *testing.T) {
	repoRoot := repositoryRoot(t)
	tests := []struct {
		name    string
		ldflags string
		want    string
	}{
		{name: "development", want: "valado version dev\n"},
		{name: "release", ldflags: "-X main.version=0.1.0", want: "valado version v0.1.0\n"},
		{name: "release with prefix", ldflags: "-X main.version=v0.1.0", want: "valado version v0.1.0\n"},
		{
			name:    "snapshot",
			ldflags: "-X main.version=0.0.0-SNAPSHOT-abc1234",
			want:    "valado version 0.0.0-SNAPSHOT-abc1234\n",
		},
		{
			name:    "prerelease",
			ldflags: "-X main.version=v1.2.3-rc.1",
			want:    "valado version v1.2.3-rc.1\n",
		},
		{
			name:    "pseudo-version",
			ldflags: "-X main.version=v0.0.0-20261128000000-abcdef123456",
			want:    "valado version v0.0.0-20261128000000-abcdef123456\n",
		},
		{
			name:    "build metadata",
			ldflags: "-X main.version=v1.2.3+build.5",
			want:    "valado version v1.2.3+build.5\n",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			binary := buildBinary(t, repoRoot, test.ldflags)
			status, stdout, stderr := runBinary(t, binary, t.TempDir(), "--version")
			if status != 0 {
				t.Fatalf("status = %d, want 0; stderr=%s", status, stderr)
			}
			if stdout != test.want {
				t.Fatalf("stdout = %q, want %q", stdout, test.want)
			}
			if stderr != "" {
				t.Fatalf("stderr = %q, want empty", stderr)
			}
		})
	}
}

func TestMalformedBuildIdentityFailsEveryCommand(t *testing.T) {
	repoRoot := repositoryRoot(t)
	const malformed = "not-a-version-SECRET"
	binary := buildBinary(t, repoRoot, "-X main.version="+malformed)

	tests := []struct {
		name       string
		args       []string
		sideEffect bool
	}{
		{name: "version flag", args: []string{"--version"}},
		{name: "help flag", args: []string{"--help"}},
		{name: "root command", args: nil},
		{name: "ordinary command", args: []string{"check"}},
		{name: "init command", args: []string{"init", "."}, sideEffect: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			dir := t.TempDir()
			status, stdout, stderr := runBinary(t, binary, dir, test.args...)
			if status != 2 {
				t.Fatalf("status = %d, want 2", status)
			}
			if stdout != "" {
				t.Fatalf("stdout = %q, want empty", stdout)
			}
			if stderr != "valado: invalid build version\n" {
				t.Fatalf("stderr = %q, want safe build version error", stderr)
			}
			if strings.Contains(stderr, malformed) {
				t.Fatalf("stderr exposed the raw identity: %q", stderr)
			}
			if test.sideEffect {
				entries, err := os.ReadDir(dir)
				if err != nil {
					t.Fatalf("read command directory: %v", err)
				}
				if len(entries) != 0 {
					t.Fatalf("malformed version created files: %v", entries)
				}
			}
		})
	}
}

func repositoryRoot(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go toolchain is unavailable")
	}
	repoRoot, err := filepath.Abs("../../..")
	if err != nil {
		t.Fatalf("repository root: %v", err)
	}
	return repoRoot
}

func buildBinary(t *testing.T, repoRoot, ldflags string) string {
	t.Helper()
	binary := filepath.Join(t.TempDir(), "valado")
	args := []string{"build", "-o", binary}
	if ldflags != "" {
		args = append(args, "-ldflags", ldflags)
	}
	args = append(args, "./cmd/valado")
	build := exec.CommandContext(t.Context(), "go", args...)
	build.Dir = repoRoot
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build binary: %v\n%s", err, output)
	}
	return binary
}

func runBinary(t *testing.T, binary, dir string, args ...string) (int, string, string) {
	t.Helper()
	command := exec.CommandContext(t.Context(), binary, args...)
	command.Dir = dir
	command.Env = []string{"PATH="}
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	command.Stdout = &stdout
	command.Stderr = &stderr
	err := command.Run()
	if command.ProcessState == nil {
		t.Fatalf("run binary: %v; stderr=%s", err, stderr.String())
	}
	return command.ProcessState.ExitCode(), stdout.String(), stderr.String()
}
