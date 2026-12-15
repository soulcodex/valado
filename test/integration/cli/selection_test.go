package cli_test

import (
	"strings"
	"testing"
)

func TestSelectionRejectsInvalidInvocations(t *testing.T) {
	root := rootCheckRepository(t, rootCoverageManifest)
	validID := "f1_" + strings.Repeat("0", 64)
	cases := map[string][]string{
		"project-without-typescript": {"check", root, "--project", "tsconfig.json"},
		"unknown-adapter":            {"check", root, "--adapter", "python"},
		"empty-adapter":              {"check", root, "--adapter", ""},
		"empty-project":              {"check", root, "--adapter", "typescript", "--project", ""},
		"escaping-project":           {"check", root, "--adapter", "typescript", "--project", "../tsconfig.json"},
		"absolute-project":           {"check", root, "--adapter", "typescript", "--project", "/tsconfig.json"},
		"duplicate-project": {"check", root, "--adapter", "typescript",
			"--project", "tsconfig.json", "--project", "tsconfig.json"},
		"config-check-project": {"config", "check", root, "--project", "tsconfig.json"},
		"explain-project":      {"explain", validID, root, "--project", "tsconfig.json"},
		"diff-project":         {"policy", "diff", root, root, "--project", "tsconfig.json"},
	}
	for name, args := range cases {
		t.Run(name, func(t *testing.T) {
			status, stdout, stderr := run(t, args...)
			if status != 2 || stdout != "" || stderr != "valado: invalid invocation\n" {
				t.Fatalf("status=%d stdout=%q stderr=%q", status, stdout, stderr)
			}
		})
	}
}

func TestTypeScriptSelectionWithoutPreparedInputsIsIncomplete(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	root := rootCheckRepository(t, rootCoverageManifest)
	status, stdout, stderr := run(t, "check", root, "--adapter", "typescript", "--format", "json")
	if status != 1 {
		t.Fatalf("status = %d, want 1, stderr=%s stdout=%s", status, stderr, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	result := decodeResult(t, stdout)
	if result.Result != "incomplete" {
		t.Fatalf("result = %+v, want incomplete", result)
	}
	if strings.Contains(stdout, root) || strings.Contains(stdout, "XDG_DATA_HOME") {
		t.Fatalf("output exposed host evidence: %s", stdout)
	}
}
