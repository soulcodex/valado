package cli_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGuardCommittedModeIgnoresCallerIndexEnvironment(t *testing.T) {
	root, base := guardRepository(t)
	writeFile(t, filepath.Join(root, "internal", "a", "a.go"),
		"package a\n\nimport \"example.com/guard/internal/b\"\n\nfunc A() string { return b.B() + \"!\" }\n")
	candidate := commitAll(t, root, "candidate")

	writeFile(t, filepath.Join(root, "internal", "a", "a.go"), guardForbiddenA)
	git(t, root, "add", "internal/a/a.go")

	unsetGuardEnvironment(t, "GIT_INDEX_FILE")
	status, stdout, stderr := runGuard(t, root, base, "--candidate", candidate)
	require.Equal(t, 0, status, "stderr=%s stdout=%s", stderr, stdout)
	baseline := decodeGuard(t, stdout)
	require.Equal(t, "pass", baseline.Result)
	require.Equal(t, "implementation", baseline.Classification)
	require.Empty(t, baseline.Candidate.IndexDigest)
	require.Equal(t, []string{"internal/a/a.go"}, baseline.Paths.Paths)

	cases := []struct {
		name  string
		value string
	}{
		{name: "inherited subject index", value: filepath.Join(root, ".git", "index")},
		{name: "empty", value: ""},
		{name: "irrelevant", value: filepath.Join(t.TempDir(), "irrelevant-index")},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv("GIT_INDEX_FILE", test.value)
			status, stdout, stderr := runGuard(t, root, base, "--candidate", candidate)
			require.Equal(t, 0, status, "stderr=%s stdout=%s", stderr, stdout)
			require.Equal(t, baseline, decodeGuard(t, stdout))
		})
	}
}

func unsetGuardEnvironment(t *testing.T, key string) {
	t.Helper()
	value, present := os.LookupEnv(key)
	require.NoError(t, os.Unsetenv(key))
	t.Cleanup(func() {
		if present {
			require.NoError(t, os.Setenv(key, value))
			return
		}
		require.NoError(t, os.Unsetenv(key))
	})
}
