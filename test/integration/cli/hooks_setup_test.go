package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestHooksSetupRequiresExplicitNoninteractiveAuthority(t *testing.T) {
	root, base := hooksRepository(t)
	before := hookNames(t, root)

	status, stdout, stderr := run(t, "hooks", "setup", root, "--base", base)
	require.Equal(t, 2, status)
	require.Empty(t, stdout)
	require.Contains(t, stderr, "--yes")
	require.Equal(t, before, hookNames(t, root))
	requireHookAbsent(t, root)

	status, stdout, stderr = run(t, "hooks", "remove", root)
	require.Equal(t, 2, status)
	require.Empty(t, stdout)
	require.Contains(t, stderr, "--yes")
	require.Equal(t, before, hookNames(t, root))
}

func TestHooksSetupRepeatAndOwnedOnlyRemoval(t *testing.T) {
	root, base := hooksRepository(t)
	require.Empty(t, git(t, root, "status", "--porcelain"))

	status, stdout, stderr := run(t, "hooks", "setup", root, "--base", base, "--yes")
	require.Equal(t, 0, status, "stderr=%s", stderr)
	require.Empty(t, stderr)
	require.Contains(t, stdout, "hooks: installed")
	require.Contains(t, stdout, "linked worktree")

	receiptPath := filepath.Join(hooksDirectory(t, root), "valado-pre-commit.json")
	launcherPath := filepath.Join(hooksDirectory(t, root), "pre-commit")
	receiptBefore, err := os.ReadFile(receiptPath)
	require.NoError(t, err)
	launcherBefore, err := os.ReadFile(launcherPath)
	require.NoError(t, err)
	receiptInfo, err := os.Stat(receiptPath)
	require.NoError(t, err)
	require.Equal(t, os.FileMode(0o600), receiptInfo.Mode().Perm())
	launcherInfo, err := os.Stat(launcherPath)
	require.NoError(t, err)
	require.Equal(t, os.FileMode(0o755), launcherInfo.Mode().Perm())

	status, stdout, stderr = run(t, "hooks", "setup", root, "--base", base, "--yes")
	require.Equal(t, 0, status, "stderr=%s", stderr)
	require.Contains(t, stdout, "already installed")
	receiptAfter, err := os.ReadFile(receiptPath)
	require.NoError(t, err)
	launcherAfter, err := os.ReadFile(launcherPath)
	require.NoError(t, err)
	require.Equal(t, receiptBefore, receiptAfter)
	require.Equal(t, launcherBefore, launcherAfter)

	status, stdout, stderr = run(
		t, "hooks", "setup", root, "--base", base, "--control", "go.mod", "--yes",
	)
	require.Equal(t, 1, status)
	require.Empty(t, stdout)
	require.Contains(t, stderr, "changed or ambiguous")
	receiptAfter, err = os.ReadFile(receiptPath)
	require.NoError(t, err)
	require.Equal(t, receiptBefore, receiptAfter, "changed requests must not overwrite owned files")

	unrelated := filepath.Join(hooksDirectory(t, root), "post-commit")
	writeFile(t, unrelated, "#!/bin/sh\nexit 0\n")
	require.NoError(t, os.Chmod(unrelated, 0o755))

	status, stdout, stderr = run(t, "hooks", "remove", root, "--yes")
	require.Equal(t, 0, status, "stderr=%s", stderr)
	require.Contains(t, stdout, "hooks: removed")
	requireHookAbsent(t, root)
	_, err = os.Stat(unrelated)
	require.NoError(t, err, "unrelated hooks must survive removal")
	require.Empty(t, git(t, root, "status", "--porcelain"))

	status, stdout, stderr = run(t, "hooks", "remove", root, "--yes")
	require.Equal(t, 0, status, "stderr=%s", stderr)
	require.Contains(t, stdout, "nothing to remove")
}

func TestHooksSetupPreservesUnsupportedLocations(t *testing.T) {
	t.Run("custom hooks path", func(t *testing.T) {
		root, base := hooksRepository(t)
		git(t, root, "config", "core.hooksPath", ".githooks")
		before := hookNames(t, root)
		status, stdout, stderr := run(t, "hooks", "setup", root, "--base", base, "--yes")
		require.Equal(t, 1, status)
		require.Empty(t, stdout)
		require.Contains(t, stderr, "no changes were made")
		require.Equal(t, before, hookNames(t, root))
		requireHookAbsent(t, root)
	})

	t.Run("configured native hook", func(t *testing.T) {
		root, base := hooksRepository(t)
		git(t, root, "config", "hook.managed.command", "true")
		git(t, root, "config", "hook.managed.event", "pre-commit")
		status, _, stderr := run(t, "hooks", "setup", root, "--base", base, "--yes")
		require.Equal(t, 1, status)
		require.Contains(t, stderr, "no changes were made")
		requireHookAbsent(t, root)
	})

	t.Run("configured native hook name collides with hookdir label", func(t *testing.T) {
		root, base := hooksRepository(t)
		sentinel := filepath.Join(t.TempDir(), "configured-hook-sentinel")
		git(t, root, "config", "hook.hook from hookdir.command", "printf executed > "+sentinel)
		git(t, root, "config", "hook.hook from hookdir.event", "pre-commit")
		beforeConfig := git(t, root, "config", "--local", "--list")
		beforeHooks := hookNames(t, root)
		status, stdout, stderr := run(t, "hooks", "setup", root, "--base", base, "--yes")
		require.Equal(t, 1, status)
		require.NotContains(t, stdout, "hooks: installed")
		require.Contains(t, stderr, "no changes were made")
		require.Equal(t, beforeConfig, git(t, root, "config", "--local", "--list"))
		require.Equal(t, beforeHooks, hookNames(t, root))
		requireHookAbsent(t, root)
		_, err := os.Stat(sentinel)
		require.True(t, os.IsNotExist(err), "setup must not execute configured hooks")
	})

	t.Run("disabled hooks path", func(t *testing.T) {
		root, base := hooksRepository(t)
		git(t, root, "config", "core.hooksPath", "/dev/null")
		status, _, stderr := run(t, "hooks", "setup", root, "--base", base, "--yes")
		require.Equal(t, 1, status)
		require.Contains(t, stderr, "no changes were made")
		requireHookAbsent(t, root)
	})

	t.Run("existing user hook is not executed", func(t *testing.T) {
		root, base := hooksRepository(t)
		sentinel := filepath.Join(t.TempDir(), "sentinel")
		hook := filepath.Join(hooksDirectory(t, root), "pre-commit")
		content := "#!/bin/sh\n: > " + sentinel + "\n"
		writeFile(t, hook, content)
		require.NoError(t, os.Chmod(hook, 0o755))
		status, _, stderr := run(t, "hooks", "setup", root, "--base", base, "--yes")
		require.Equal(t, 1, status)
		require.Contains(t, stderr, "no changes were made")
		data, err := os.ReadFile(hook)
		require.NoError(t, err)
		require.Equal(t, content, string(data))
		_, err = os.Stat(sentinel)
		require.True(t, os.IsNotExist(err), "setup must not execute user hooks")
	})
}

func TestHooksMalformedInvocationsAreSafeStatusTwo(t *testing.T) {
	root, _ := hooksRepository(t)
	t.Chdir(root)
	for _, args := range [][]string{
		{"hooks", "setup", root, "--base", "not-an-oid", "--yes"},
		{"hooks", "setup", root, "--yes"},
		{"hooks", "check", "--receipt-sha256", "zzz"},
		{"hooks", "check", "--receipt-sha256", strings.Repeat("a", 64), "--format", "xml"},
		{"hooks", "setup", root, "--unknown"},
	} {
		status, stdout, stderr := run(t, args...)
		require.Equal(t, 2, status, "%v stdout=%s stderr=%s", args, stdout, stderr)
		require.Empty(t, stdout)
		require.Contains(t, stderr, "valado:")
	}
	requireHookAbsent(t, root)
}

func TestHooksSetupRejectsInvalidBaselines(t *testing.T) {
	t.Run("non-ancestor baseline", func(t *testing.T) {
		root, _ := hooksRepository(t)
		git(t, root, "checkout", "-q", "--orphan", "other")
		git(t, root, "commit", "-q", "--allow-empty", "-m", "unrelated")
		other := git(t, root, "rev-parse", "HEAD")
		git(t, root, "checkout", "-q", "main")
		status, stdout, stderr := run(t, "hooks", "setup", root, "--base", other, "--yes")
		require.Equal(t, 1, status)
		require.Empty(t, stdout)
		require.Contains(t, stderr, "not a committed ancestor")
		requireHookAbsent(t, root)
	})

	t.Run("invalid committed policy", func(t *testing.T) {
		root, _ := hooksRepository(t)
		writeFile(t, filepath.Join(root, "valado.yaml"), "components: [\n")
		invalid := commitAll(t, root, "invalid policy")
		status, stdout, stderr := run(t, "hooks", "setup", root, "--base", invalid, "--yes")
		require.Equal(t, 1, status)
		require.Empty(t, stdout)
		require.Contains(t, stderr, "valid applicable policy")
		requireHookAbsent(t, root)
	})
}

func TestHooksSetupInstallsDespiteCurrentViolations(t *testing.T) {
	root, _ := hooksRepository(t)
	writeFile(t, filepath.Join(root, "internal", "a", "a.go"), guardForbiddenA)
	base := commitAll(t, root, "known violation")
	status, stdout, stderr := run(t, "hooks", "setup", root, "--base", base, "--yes")
	require.Equal(t, 0, status, "stderr=%s stdout=%s", stderr, stdout)
	require.Contains(t, stdout, "hooks: installed")
	_, err := os.Stat(filepath.Join(hooksDirectory(t, root), "pre-commit"))
	require.NoError(t, err)
}

func TestHooksCheckRejectsChangedInstallation(t *testing.T) {
	tests := []struct {
		name   string
		tamper func(t *testing.T, root string)
	}{
		{name: "receipt", tamper: func(t *testing.T, root string) {
			name := filepath.Join(hooksDirectory(t, root), "valado-pre-commit.json")
			data, err := os.ReadFile(name)
			require.NoError(t, err)
			require.NoError(t, os.WriteFile(name, append(data, '\n'), 0o600))
		}},
		{name: "launcher", tamper: func(t *testing.T, root string) {
			name := filepath.Join(hooksDirectory(t, root), "pre-commit")
			data, err := os.ReadFile(name)
			require.NoError(t, err)
			require.NoError(t, os.WriteFile(name, append(data, []byte("# changed\n")...), 0o755))
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			root, base := hooksRepository(t)
			status, _, stderr := run(t, "hooks", "setup", root, "--base", base, "--yes")
			require.Equal(t, 0, status, "stderr=%s", stderr)
			digest := digestFile(t, filepath.Join(hooksDirectory(t, root), "valado-pre-commit.json"))
			test.tamper(t, root)
			t.Chdir(root)
			status, stdout, stderr := run(t, "hooks", "check", "--receipt-sha256", digest)
			require.Equal(t, 1, status)
			require.Empty(t, stdout)
			require.Contains(t, stderr, "managed hook installation is invalid")
		})
	}
}

func TestHooksCheckPolicyProposalLaneVersusGuardExit(t *testing.T) {
	root, base := hooksRepository(t)
	status, _, stderr := run(t, "hooks", "setup", root, "--base", base, "--yes")
	require.Equal(t, 0, status, "stderr=%s", stderr)
	digest := digestFile(t, filepath.Join(hooksDirectory(t, root), "valado-pre-commit.json"))

	writeFile(t, filepath.Join(root, "valado.yaml"), strings.Replace(
		guardManifest,
		"allow: { components: [b], kinds: [project] }",
		"allow: { kinds: [standard-library] }",
		1,
	))
	git(t, root, "add", "valado.yaml")
	t.Chdir(root)

	status, stdout, stderr := run(t, "hooks", "check", "--receipt-sha256", digest)
	require.Equal(t, 0, status, "stderr=%s stdout=%s", stderr, stdout)
	require.Contains(t, stdout, "classification: policy-proposal")
	require.Contains(t, stdout, "technical-ready: false")
	require.Contains(t, stdout, "proposal-reviewable: true")

	version, goos, goarch, cgo := nativeExpectation(t)
	status, stdout, stderr = run(t, "guard", root,
		"--base", base, "--staged", "--format", "json",
		"--go-version", version, "--goos", goos, "--goarch", goarch, "--cgo", cgo,
	)
	require.Equal(t, 1, status, "stderr=%s stdout=%s", stderr, stdout)
	require.Contains(t, stdout, "\"classification\":\"policy-proposal\"")
	require.Contains(t, stdout, "\"technicalReady\":false")
}
