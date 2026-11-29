package cli_test

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestConfigCheckInvalidManifestNeverEchoesSelectorText(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "policy", "bad.yaml"), absoluteSelectorManifest)
	for _, format := range []string{"json", "text"} {
		t.Run(format, func(t *testing.T) {
			status, stdout, stderr := run(t, "config", "check", root, "--config", "policy/bad.yaml", "--format", format)
			if status != 1 {
				t.Fatalf("status = %d, want 1; stderr=%s stdout=%s", status, stderr, stdout)
			}
			if stderr != "" {
				t.Fatalf("stderr = %q, want empty", stderr)
			}
			if strings.Contains(stdout, "/absolute/private/root") {
				t.Fatalf("%s output echoed the invalid selector: %s", format, stdout)
			}
			if strings.Contains(stdout, root) {
				t.Fatalf("%s output exposed the absolute repository root: %s", format, stdout)
			}
			if format == "json" {
				result := decodeResult(t, stdout)
				if result.Result != "invalid-policy" || result.Config == nil ||
					result.Config.Path != "policy/bad.yaml" || result.PolicyHash != "" {
					t.Fatalf("result = %+v, want invalid-policy without a policy hash", result)
				}
				if len(result.Findings) != 1 || result.Findings[0].Code != "invalid-selector" {
					t.Fatalf("findings = %+v, want one invalid-selector finding", result.Findings)
				}
				location := result.Findings[0].Location
				if location == nil || location.Path != "policy/bad.yaml" || location.Line < 1 {
					t.Fatalf("location = %+v, want safe logical provenance", location)
				}
			}
		})
	}
}

func TestConfigCheckMissingConfigUsesSafeTargetFailure(t *testing.T) {
	root := t.TempDir()
	status, stdout, stderr := run(t, "config", "check", root, "--format", "json")
	if status != 1 {
		t.Fatalf("status = %d, want 1; stderr=%s stdout=%s", status, stderr, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	result := decodeResult(t, stdout)
	if result.Result != "invalid-policy" || result.Summary.InvalidPolicy != 1 ||
		result.Config != nil || result.PolicyHash != "" {
		t.Fatalf("result = %+v, want invalid-policy without config provenance", result)
	}
	if len(result.Findings) != 1 || result.Findings[0].Code != "config-missing" {
		t.Fatalf("findings = %+v, want config-missing", result.Findings)
	}
	if strings.Contains(stdout, root) {
		t.Fatalf("JSON exposed the absolute repository root: %s", stdout)
	}
}

func TestConfigCheckInvalidInvocationIsSafeStatusTwo(t *testing.T) {
	for _, args := range [][]string{
		{"config", "check", "--format", "/Users/example/secret"},
		{"config", "check", "/Users/example/one", "/Users/example/two"},
		{"config", "check", "--unknown=/Users/example/secret"},
	} {
		status, stdout, stderr := run(t, args...)
		if status != 2 {
			t.Fatalf("%v status = %d, want 2; stdout=%s stderr=%s", args, status, stdout, stderr)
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
}
