//go:build valado_dev

package typescript_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestInstalledSubjectOverlapIsRefusedBeforeExecution(t *testing.T) {
	checkout := productCheckout(t)
	prepareCollector(t, checkout)
	core := buildNormalCore(t, checkout)

	t.Run("direct check", func(t *testing.T) {
		root, _ := guardHooksRepository(t, "export const value = 1;\n", guardRosterPolicy)
		xdg, marker := subjectInstalledFamily(t, root)
		status, stdout, stderr := runInstalled(t, core, t.TempDir(), installedEnvironment(xdg),
			"check", root, "--adapter", "typescript", "--project", "tsconfig.json", "--format", "json")
		requireSubjectRefusal(t, status, stdout, stderr, marker)
	})

	t.Run("guard original root", func(t *testing.T) {
		root, base := guardHooksRepository(t, "export const value = 1;\n", guardRosterPolicy)
		xdg, marker := subjectInstalledFamily(t, root)
		status, stdout, stderr := runInstalled(t, core, t.TempDir(), installedEnvironment(xdg),
			"guard", root, "--base", base, "--staged",
			"--adapter", "typescript", "--project", "tsconfig.json", "--format", "json")
		requireSubjectRefusal(t, status, stdout, stderr, marker)
	})

	t.Run("policy diff family under base root", func(t *testing.T) {
		requirePolicyDiffSubjectRefusal(t, core, true)
	})

	t.Run("policy diff family under candidate root", func(t *testing.T) {
		requirePolicyDiffSubjectRefusal(t, core, false)
	})

	t.Run("hooks setup original root", func(t *testing.T) {
		root, base := guardHooksRepository(t, "export const value = 1;\n", guardRosterPolicy)
		xdg, marker := subjectInstalledFamily(t, root)
		status, _, stderr := runInstalled(t, core, t.TempDir(), installedEnvironment(xdg),
			"hooks", "setup", root, "--base", base,
			"--adapter", "typescript", "--project", "tsconfig.json", "--yes")
		if status != 1 || !strings.Contains(stderr, "no changes were made") {
			t.Fatalf("hooks setup status=%d stderr=%q", status, stderr)
		}
		if _, err := os.Stat(marker); !os.IsNotExist(err) {
			t.Fatalf("subject installed collector executed during hooks setup: %v", err)
		}
		if _, err := os.Stat(filepath.Join(root, ".git", "hooks", "valado-pre-commit.json")); !os.IsNotExist(err) {
			t.Fatalf("subject installed family enrolled a receipt: %v", err)
		}
	})
}

func requirePolicyDiffSubjectRefusal(t *testing.T, core string, underBase bool) {
	t.Helper()
	baseRoot, _ := guardHooksRepository(t, "export const value = 1;\n", guardRosterPolicy)
	candidateRoot, _ := guardHooksRepository(t, "export const value = 1;\n", guardRosterPolicy)
	owner := candidateRoot
	if underBase {
		owner = baseRoot
	}
	xdg, marker := subjectInstalledFamily(t, owner)
	status, stdout, stderr := runInstalled(t, core, t.TempDir(), installedEnvironment(xdg),
		"policy", "diff", baseRoot, candidateRoot,
		"--adapter", "typescript", "--project", "tsconfig.json", "--format", "json")
	requireSubjectRefusal(t, status, stdout, stderr, marker)
}

func requireSubjectRefusal(t *testing.T, status int, stdout, stderr, marker string) {
	t.Helper()
	if status != 1 || stderr != "" || !strings.Contains(stdout, `"result":"incomplete"`) {
		t.Fatalf("subject installed family status=%d stderr=%q stdout=%s", status, stderr, stdout)
	}
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatalf("subject installed collector executed: %v", err)
	}
}

func subjectInstalledFamily(t *testing.T, root string) (string, string) {
	t.Helper()
	marker := filepath.Join(t.TempDir(), "collector-started")
	xdg := filepath.Join(root, ".subject-xdg")
	family := filepath.Join(xdg, "valado", "tools", "typescript", "oxc-static-v1")
	if err := os.MkdirAll(filepath.Join(family, "bin"), 0o755); err != nil {
		t.Fatalf("create subject family: %v", err)
	}
	script := "#!/bin/sh\nprintf started > " + shellQuote(marker) + "\nexit 1\n"
	executable := filepath.Join(family, "bin", "valado-typescript-collector")
	if err := os.WriteFile(executable, []byte(script), 0o755); err != nil {
		t.Fatalf("write subject collector: %v", err)
	}
	profile := map[string]any{
		"schema": "valado-typescript-profile/v1", "protocol": "valado-typescript-facts/v1",
		"profile": "oxc-static-v1", "coreVersion": "v0.1.0",
		"buildID":          "valado-typescript-collector/0.1.0",
		"lockSHA256":       strings.Repeat("b", 64),
		"target":           map[string]string{"os": runtime.GOOS, "arch": runtime.GOARCH},
		"executableSHA256": sha256Hex([]byte(script)),
	}
	encoded, err := json.Marshal(profile)
	if err != nil {
		t.Fatalf("encode subject profile: %v", err)
	}
	if err := os.WriteFile(filepath.Join(family, "profile.json"), encoded, 0o600); err != nil {
		t.Fatalf("write subject profile: %v", err)
	}
	return xdg, marker
}
