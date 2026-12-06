package cli_test

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/soulcodex/valado/cmd/di"
)

func runVersion(t *testing.T, version string, args ...string) (int, string, string) {
	t.Helper()
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	status := di.Run(t.Context(), args, bytes.NewReader(nil), &stdout, &stderr, version)
	return status, stdout.String(), stderr.String()
}

func TestVersionFlagNormalizesReleaseVersion(t *testing.T) {
	for _, version := range []string{"0.1.0", "v0.1.0"} {
		t.Run(version, func(t *testing.T) {
			status, stdout, stderr := runVersion(t, version, "--version")
			require.Equal(t, 0, status, "stderr=%q", stderr)
			assert.Equal(t, "valado version v0.1.0\n", stdout)
			assert.Empty(t, stderr)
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
			require.Equal(t, 0, status, "stderr=%q", stderr)
			assert.Equal(t, test.want, stdout)
			assert.Empty(t, stderr)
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
			require.Equal(t, 0, status, "stderr=%q", stderr)
			assert.Equal(t, test.want, stdout)
			assert.Empty(t, stderr)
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
			assert.Equal(t, 2, status)
			assert.Empty(t, stdout)
			assert.Equal(t, "valado: invalid build version\n", stderr)
			assert.NotContains(t, stderr, malformed)
		})
	}
}

func TestMalformedVersionFailsBeforeFilesystemSideEffects(t *testing.T) {
	root := t.TempDir()
	status, stdout, stderr := runVersion(t, "not-a-version", "init", root)
	assert.Equal(t, 2, status)
	assert.Empty(t, stdout)
	assert.Equal(t, "valado: invalid build version\n", stderr)
	assert.Empty(t, repositoryFiles(t, root))
}

func TestVersionFlagOutputWriteFailureIsSafeStatusTwo(t *testing.T) {
	var stderr bytes.Buffer
	status := di.Run(t.Context(), []string{"--version"}, bytes.NewReader(nil), failingWriter{}, &stderr, testVersion)
	assert.Equal(t, 2, status)
	assert.Equal(t, "valado: output could not be written\n", stderr.String())
}

func TestVersionFlagKeepsExistingHelpAndUsage(t *testing.T) {
	status, stdout, stderr := runVersion(t, testVersion, "--help")
	require.Equal(t, 0, status)
	require.Empty(t, stderr)
	for _, want := range []string{"--help", "--version", "check", "config", "policy"} {
		assert.Contains(t, stdout, want)
	}

	status, stdout, stderr = runVersion(t, testVersion, "check", "--help")
	require.Equal(t, 0, status)
	require.Empty(t, stderr)
	for _, want := range []string{"--config", "--format", "Check verified direct dependencies"} {
		assert.Contains(t, stdout, want)
	}
}
