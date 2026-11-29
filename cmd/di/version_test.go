package di_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/soulcodex/valado/cmd/di"
)

func runVersion(t *testing.T, version string, args ...string) (int, string, string) {
	t.Helper()
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	status := di.Run(t.Context(), args, &stdout, &stderr, version)
	return status, stdout.String(), stderr.String()
}

func TestVersionFlagNormalizesReleaseVersion(t *testing.T) {
	for _, version := range []string{"0.1.0", "v0.1.0"} {
		t.Run(version, func(t *testing.T) {
			status, stdout, stderr := runVersion(t, version, "--version")
			if status != 0 {
				t.Fatalf("status = %d, want 0; stderr=%q", status, stderr)
			}
			if stdout != "valado version v0.1.0\n" {
				t.Fatalf("stdout = %q, want one release line", stdout)
			}
			if stderr != "" {
				t.Fatalf("stderr = %q, want empty", stderr)
			}
		})
	}
}

func TestVersionFlagReportsDevelopmentAndSnapshotBuilds(t *testing.T) {
	tests := []struct {
		name    string
		version string
		want    string
	}{
		{name: "development", want: "valado version dev\n"},
		{
			name:    "snapshot",
			version: "0.0.1-SNAPSHOT-abc1234",
			want:    "valado version 0.0.1-SNAPSHOT-abc1234\n",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			status, stdout, stderr := runVersion(t, test.version, "--version")
			if status != 0 {
				t.Fatalf("status = %d, want 0; stderr=%q", status, stderr)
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

func TestVersionFlagPreservesSemverIdentity(t *testing.T) {
	tests := []struct {
		name    string
		version string
		want    string
	}{
		{
			name:    "prerelease",
			version: "v1.2.3-rc.1",
			want:    "valado version v1.2.3-rc.1\n",
		},
		{
			name:    "pseudo-version",
			version: "v0.0.0-20261128000000-abcdef123456",
			want:    "valado version v0.0.0-20261128000000-abcdef123456\n",
		},
		{
			name:    "build metadata",
			version: "v1.2.3+build.5",
			want:    "valado version v1.2.3+build.5\n",
		},
		{
			name:    "prerelease and build metadata",
			version: "1.2.3-rc.1+build.5",
			want:    "valado version v1.2.3-rc.1+build.5\n",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			status, stdout, stderr := runVersion(t, test.version, "--version")
			if status != 0 {
				t.Fatalf("status = %d, want 0; stderr=%q", status, stderr)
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

func TestMalformedVersionFailsEveryCommandSafely(t *testing.T) {
	const malformed = "not-a-version-SECRET"
	tests := []struct {
		name string
		args []string
	}{
		{name: "version flag", args: []string{"--version"}},
		{name: "help flag", args: []string{"--help"}},
		{name: "root command", args: nil},
		{name: "ordinary command", args: []string{"check"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			status, stdout, stderr := runVersion(t, malformed, test.args...)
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
		})
	}
}

func TestMalformedVersionFailsBeforeFilesystemSideEffects(t *testing.T) {
	root := t.TempDir()
	status, stdout, stderr := runVersion(t, "not-a-version", "init", root)
	if status != 2 {
		t.Fatalf("status = %d, want 2", status)
	}
	if stdout != "" {
		t.Fatalf("stdout = %q, want empty", stdout)
	}
	if stderr != "valado: invalid build version\n" {
		t.Fatalf("stderr = %q, want safe build version error", stderr)
	}
	if files := repositoryFiles(t, root); len(files) != 0 {
		t.Fatalf("malformed version created files: %v", files)
	}
}

func TestVersionFlagOutputWriteFailureIsSafeStatusTwo(t *testing.T) {
	var stderr bytes.Buffer
	status := di.Run(t.Context(), []string{"--version"}, failingWriter{}, &stderr, testVersion)
	if status != 2 {
		t.Fatalf("status = %d, want 2", status)
	}
	if stderr.String() != "valado: output could not be written\n" {
		t.Fatalf("stderr = %q, want safe output error", stderr.String())
	}
}

func TestVersionFlagKeepsExistingHelpAndUsage(t *testing.T) {
	status, stdout, stderr := runVersion(t, testVersion, "--help")
	if status != 0 || stderr != "" {
		t.Fatalf("help status = %d, stderr = %q", status, stderr)
	}
	for _, want := range []string{"--help", "--version", "check", "config", "policy"} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("root help lacks %q:\n%s", want, stdout)
		}
	}

	status, stdout, stderr = runVersion(t, testVersion, "check", "--help")
	if status != 0 || stderr != "" {
		t.Fatalf("check help status = %d, stderr = %q", status, stderr)
	}
	for _, want := range []string{"--config", "--format", "Check verified direct dependencies"} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("check help lacks %q:\n%s", want, stdout)
		}
	}
}
