package cli_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

type policyDiffResult struct {
	APIVersion string `json:"apiVersion"`
	Kind       string `json:"kind"`
	Result     string `json:"result"`
	Equivalent *bool  `json:"equivalent"`
	Base       *struct {
		PolicyHash string `json:"policyHash"`
	} `json:"base"`
	Candidate *struct {
		PolicyHash string `json:"policyHash"`
	} `json:"candidate"`
	Summary struct {
		Changes   int  `json:"changes"`
		Truncated bool `json:"truncated"`
	} `json:"summary"`
	Changes []struct {
		Action   string `json:"action"`
		Entity   string `json:"entity"`
		Identity string `json:"identity"`
	} `json:"changes"`
	Findings []struct {
		Side    string `json:"side"`
		State   string `json:"state"`
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"findings"`
}

func decodePolicyDiff(t *testing.T, output string) policyDiffResult {
	t.Helper()
	var result policyDiffResult
	require.NoError(t, json.Unmarshal([]byte(output), &result), "decode policy diff JSON:\n%s", output)
	return result
}

func TestPolicyDiffInvalidInvocationIsSafeStatusTwo(t *testing.T) {
	root := t.TempDir()
	for _, args := range [][]string{
		{"policy", "diff"},
		{"policy", "diff", root},
		{"policy", "diff", root, root, root},
		{"policy", "diff", "", root},
		{"policy", "diff", root, root, "--format", "yaml"},
		{"policy", "diff", root, root, "--unknown=/Users/example/secret"},
	} {
		status, stdout, stderr := run(t, args...)
		require.Equal(t, 2, status, "%v status; stdout=%s stderr=%s", args, stdout, stderr)
		require.Empty(t, stdout, "%v stdout", args)
		require.Equal(t, "valado: invalid invocation\n", stderr, "%v stderr", args)
		require.NotContains(t, stderr, "/Users/example", "%v stderr echoed user input", args)
	}
}

func TestPolicyDiffRejectsEscapingAndSymlinkConfigs(t *testing.T) {
	base := containedRepository(t, validManifest)
	candidate := containedRepository(t, validManifest)
	outside := t.TempDir()
	outsideConfig := filepath.Join(outside, "outside.yaml")
	writeFile(t, outsideConfig, validManifest)
	relative, err := filepath.Rel(base, outsideConfig)
	require.NoError(t, err)
	symlink := filepath.Join(base, "linked.yaml")
	require.NoError(t, os.Symlink(outsideConfig, symlink))

	for _, config := range []string{relative, "linked.yaml"} {
		status, stdout, stderr := run(
			t,
			"policy", "diff", base, candidate,
			"--base-config", config,
			"--format", "json",
		)
		require.Equal(t, 1, status, "%s status; stderr=%s stdout=%s", config, stderr, stdout)
		require.Empty(t, stderr, "%s stderr", config)
		result := decodePolicyDiff(t, stdout)
		require.Equal(t, "incomplete", result.Result, "%s result", config)
		require.NotEmpty(t, result.Findings, "%s findings", config)
		require.Equal(t, "config-outside-root", result.Findings[0].Code, "%s findings", config)
		require.NotContains(t, stdout, outside, "%s JSON exposed an absolute path", config)
		require.NotContains(t, stdout, base, "%s JSON exposed an absolute path", config)
	}
}

func TestPolicyDiffDoesNotInvokeGitForExplicitRoots(t *testing.T) {
	base := containedRepository(t, validManifest)
	candidate := containedRepository(t, validManifest)
	bin := t.TempDir()
	marker := filepath.Join(t.TempDir(), "git-invoked")
	script := filepath.Join(bin, "git")
	require.NoError(t, os.WriteFile(script, []byte("#!/bin/sh\nprintf invoked > \"$VALADO_GIT_MARKER\"\nexit 1\n"), 0o700))
	t.Setenv("VALADO_GIT_MARKER", marker)
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	status, stdout, stderr := run(t, "policy", "diff", base, candidate, "--format", "json")
	require.Equal(t, 0, status, "status; stderr=%s stdout=%s", stderr, stdout)
	_, err := os.Stat(marker)
	require.True(t, os.IsNotExist(err), "explicit-root policy diff invoked Git: marker err=%v", err)
}
