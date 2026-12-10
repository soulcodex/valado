package typescript

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/soulcodex/valado/internal/application/port"
	"github.com/soulcodex/valado/internal/pkg/buildversion"
)

const testBuildID = "valado-typescript-collector/0.1.0"

func testSelection(t *testing.T) port.AnalysisSelection {
	t.Helper()
	selection, err := port.NewAnalysisSelection(port.AnalysisLanguageTypeScript, nil)
	if err != nil {
		t.Fatalf("analysis selection: %v", err)
	}
	return selection
}

func testCoreVersion(t *testing.T) buildversion.Version {
	t.Helper()
	version, err := buildversion.Parse("0.1.0")
	if err != nil {
		t.Fatalf("build version: %v", err)
	}
	return version
}

func installedFamily(t *testing.T, body string) (string, string) {
	t.Helper()
	family := t.TempDir()
	executable := filepath.Join(family, "bin", "valado-typescript-collector")
	writeFile(t, executable, []byte("collector-bytes"))
	descriptor := map[string]any{
		"schema": profileSchema, "protocol": protocolName, "profile": profileName,
		"coreVersion": "v0.1.0", "buildID": testBuildID, "lockSHA256": strings.Repeat("b", 64),
		"target": currentTarget(t), "executableSHA256": digest([]byte("collector-bytes")),
	}
	if body != "" {
		if err := os.WriteFile(filepath.Join(family, "profile.json"), []byte(body), 0o600); err != nil {
			t.Fatalf("write raw profile: %v", err)
		}
		return family, executable
	}
	encoded, err := json.Marshal(descriptor)
	if err != nil {
		t.Fatalf("encode profile: %v", err)
	}
	if err := os.WriteFile(filepath.Join(family, "profile.json"), encoded, 0o600); err != nil {
		t.Fatalf("write profile: %v", err)
	}
	return family, executable
}

func TestInstalledAdmissionAcceptsAnExactProfile(t *testing.T) {
	family, _ := installedFamily(t, "")
	adapter, err := NewInstalled(family, testCoreVersion(t), testSelection(t))
	if err != nil {
		t.Fatalf("NewInstalled: %v", err)
	}
	capabilities, err := adapter.Describe(context.Background())
	if err != nil {
		t.Fatalf("Describe: %v", err)
	}
	if capabilities.CapabilityResolution() || capabilities.Identity().ID() != "typescript" {
		t.Fatalf("unexpected capabilities: %s", capabilities.Identity().ID())
	}
}

func TestInstalledAdmissionRejectsIncompatibleProfiles(t *testing.T) {
	valid := `"schema":"valado-typescript-profile/v1","protocol":"valado-typescript-facts/v1",` +
		`"profile":"oxc-static-v1","coreVersion":"v0.1.0","buildID":"valado-typescript-collector/0.1.0",` +
		`"lockSHA256":"` + strings.Repeat("b", 64) + `","target":{"os":"darwin","arch":"arm64"},` +
		`"executableSHA256":"` + digest([]byte("collector-bytes")) + `"`
	target, err := hostTargetForCurrentHost()
	if err != nil {
		t.Fatalf("host target: %v", err)
	}
	host := `{"os":"` + target.OS + `","arch":"` + target.Arch + `"}`
	valid = strings.Replace(valid, `{"os":"darwin","arch":"arm64"}`, host, 1)
	cases := map[string]string{
		"missing-field":    `{` + strings.Replace(valid, `,"buildID":"`+testBuildID+`"`, "", 1) + `}`,
		"unknown-field":    `{` + valid + `,"extra":0}`,
		"duplicate-key":    `{` + valid + `,"profile":"oxc-static-v1"}`,
		"wrong-schema":     strings.Replace(valid, "valado-typescript-profile/v1", "valado-typescript-profile/v2", 1),
		"wrong-protocol":   strings.Replace(valid, protocolName, "valado-typescript-facts/v2", 1),
		"wrong-profile":    strings.Replace(valid, profileName, "oxc-static-v2", 1),
		"wrong-core":       strings.Replace(valid, `"v0.1.0"`, `"v9.9.9"`, 1),
		"wrong-build":      strings.Replace(valid, testBuildID, "valado-typescript-collector/0.2.0", 1),
		"wrong-lock":       strings.Replace(valid, strings.Repeat("b", 64), strings.Repeat("c", 64), 1),
		"wrong-target":     strings.Replace(valid, host, `{"os":"plan9","arch":"mips"}`, 1),
		"wrong-executable": strings.Replace(valid, digest([]byte("collector-bytes")), strings.Repeat("d", 64), 1),
		"invalid-utf8":     "{\"schema\":\"\xff\"}",
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			family, _ := installedFamily(t, body)
			adapter, err := NewInstalled(family, testCoreVersion(t), testSelection(t))
			if err != nil {
				t.Fatalf("NewInstalled: %v", err)
			}
			if _, err := adapter.Describe(context.Background()); err == nil {
				t.Fatal("Describe accepted an incompatible profile")
			}
		})
	}
}

func TestInstalledAdmissionRejectsOversizedProfile(t *testing.T) {
	family, _ := installedFamily(t, strings.Repeat(" ", maxProfileBytes+1))
	adapter, err := NewInstalled(family, testCoreVersion(t), testSelection(t))
	if err != nil {
		t.Fatalf("NewInstalled: %v", err)
	}
	if _, err := adapter.Describe(context.Background()); err == nil {
		t.Fatal("Describe accepted an oversized profile")
	}
}

func TestInstalledAdmissionRejectsRelativeFamily(t *testing.T) {
	adapter, err := NewInstalled("relative/path", testCoreVersion(t), testSelection(t))
	if err != nil {
		t.Fatalf("NewInstalled: %v", err)
	}
	if _, err := adapter.Describe(context.Background()); err == nil {
		t.Fatal("Describe accepted a relative family")
	}
}

func TestCheckoutAdmissionUsesTheFixedLockAndOutputOnly(t *testing.T) {
	checkout := t.TempDir()
	lock := filepath.Join(checkout, checkoutLock)
	writeFile(t, lock, []byte("lock-bytes"))
	executable := filepath.Join(checkout, checkoutExecutable)
	writeFile(t, executable, []byte("collector-bytes"))
	adapter, err := NewCheckout(checkout, testSelection(t))
	if err != nil {
		t.Fatalf("NewCheckout: %v", err)
	}
	capabilities, err := adapter.Describe(context.Background())
	if err != nil {
		t.Fatalf("Describe: %v", err)
	}
	if capabilities.Identity().ID() != "typescript" {
		t.Fatalf("identity = %s, want typescript", capabilities.Identity().ID())
	}
}

func TestCheckoutAdmissionRequiresPreparedOutput(t *testing.T) {
	checkout := t.TempDir()
	writeFile(t, filepath.Join(checkout, checkoutLock), []byte("lock-bytes"))
	adapter, err := NewCheckout(checkout, testSelection(t))
	if err != nil {
		t.Fatalf("NewCheckout: %v", err)
	}
	if _, err := adapter.Describe(context.Background()); err == nil {
		t.Fatal("Describe accepted a missing prepared output")
	}
}
