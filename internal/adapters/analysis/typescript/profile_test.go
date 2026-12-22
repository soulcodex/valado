package typescript

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	applicationanalysisport "github.com/soulcodex/valado/internal/application/port"
	"github.com/soulcodex/valado/internal/pkg/buildversion"
)

const testBuildID = "valado-typescript-collector/0.1.0"

func testSelection(t *testing.T) applicationanalysisport.AnalysisSelection {
	t.Helper()
	selection, err := applicationanalysisport.NewAnalysisSelection(applicationanalysisport.AnalysisLanguageTypeScript, nil)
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

func testDevVersion(t *testing.T) buildversion.Version {
	t.Helper()
	version, err := buildversion.Parse("")
	if err != nil {
		t.Fatalf("development build version: %v", err)
	}
	return version
}

func installedFamily(t *testing.T, body string) (string, string) {
	t.Helper()
	return installedFamilyFor(t, "v0.1.0", body)
}

func installedFamilyFor(t *testing.T, coreVersion, body string) (string, string) {
	t.Helper()
	family := t.TempDir()
	executable := filepath.Join(family, "bin", "valado-typescript-collector")
	writeFile(t, executable, []byte("collector-bytes"))
	if body == "" {
		encoded, err := json.Marshal(map[string]any{
			"schema": profileSchema, "protocol": protocolName, "profile": profileName,
			"coreVersion": coreVersion, "buildID": testBuildID,
			"lockSHA256": strings.Repeat("b", 64), "target": currentTarget(t),
			"executableSHA256": digest([]byte("collector-bytes")),
		})
		if err != nil {
			t.Fatalf("encode profile: %v", err)
		}
		body = string(encoded)
	}
	if err := os.WriteFile(filepath.Join(family, "profile.json"), []byte(body), 0o600); err != nil {
		t.Fatalf("write profile: %v", err)
	}
	return family, executable
}

func validProfileJSON(t *testing.T, coreVersion string) string {
	t.Helper()
	target, err := hostTargetForCurrentHost()
	if err != nil {
		t.Fatalf("host target: %v", err)
	}
	return fmt.Sprintf(
		`{"schema":%q,"protocol":%q,"profile":%q,"coreVersion":%q,"buildID":%q,`+
			`"lockSHA256":%q,"target":{"os":%q,"arch":%q},"executableSHA256":%q}`,
		profileSchema, protocolName, profileName, coreVersion, testBuildID,
		strings.Repeat("b", 64), target.OS, target.Arch, digest([]byte("collector-bytes")),
	)
}

func withField(object, field string) string {
	return object[:len(object)-1] + "," + field + "}"
}

func TestReleasedCoreAdmissionAcceptsAnExactProfile(t *testing.T) {
	family, _ := installedFamilyFor(t, "v0.1.0", "")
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

func TestDevCoreAdmissionAcceptsMatchingDevProfile(t *testing.T) {
	family, _ := installedFamilyFor(t, "dev", "")
	adapter, err := NewInstalled(family, testDevVersion(t), testSelection(t))
	if err != nil {
		t.Fatalf("NewInstalled: %v", err)
	}
	if _, err := adapter.Describe(context.Background()); err != nil {
		t.Fatalf("Describe rejected the ordinary development identity: %v", err)
	}
}

func TestReleasedCoreAdmissionRejectsDevProfile(t *testing.T) {
	family, _ := installedFamilyFor(t, "dev", "")
	adapter, err := NewInstalled(family, testCoreVersion(t), testSelection(t))
	if err != nil {
		t.Fatalf("NewInstalled: %v", err)
	}
	if _, err := adapter.Describe(context.Background()); err == nil {
		t.Fatal("a released core accepted a development profile")
	}
}

func TestDevCoreAdmissionRejectsReleasedProfile(t *testing.T) {
	family, _ := installedFamilyFor(t, "v0.1.0", "")
	adapter, err := NewInstalled(family, testDevVersion(t), testSelection(t))
	if err != nil {
		t.Fatalf("NewInstalled: %v", err)
	}
	if _, err := adapter.Describe(context.Background()); err == nil {
		t.Fatal("a development core accepted a released profile")
	}
}

func TestReleasedCoreAdmissionRejectsIncompatibleProfiles(t *testing.T) {
	valid := validProfileJSON(t, "v0.1.0")
	target, err := hostTargetForCurrentHost()
	if err != nil {
		t.Fatalf("host target: %v", err)
	}
	host := fmt.Sprintf(`{"os":%q,"arch":%q}`, target.OS, target.Arch)
	cases := map[string]string{
		"missing-field":    strings.Replace(valid, `,"buildID":"`+testBuildID+`"`, "", 1),
		"unknown-field":    withField(valid, `"extra":0`),
		"duplicate-key":    withField(valid, `"profile":`+fmt.Sprintf("%q", profileName)),
		"wrong-schema":     strings.Replace(valid, profileSchema, "valado-typescript-profile/v2", 1),
		"wrong-protocol":   strings.Replace(valid, protocolName, "valado-typescript-facts/v2", 1),
		"old-profile":      strings.Replace(valid, profileName, "oxc-static-v2", 1),
		"wrong-core":       strings.Replace(valid, `"coreVersion":"v0.1.0"`, `"coreVersion":"v9.9.9"`, 1),
		"dev-core":         strings.Replace(valid, `"coreVersion":"v0.1.0"`, `"coreVersion":"dev"`, 1),
		"wrong-target":     strings.Replace(valid, host, `{"os":"plan9","arch":"mips"}`, 1),
		"wrong-executable": strings.Replace(valid, digest([]byte("collector-bytes")), strings.Repeat("d", 64), 1),
		"invalid-utf8":     "{\"schema\":\"\xff\"}",
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			family, _ := installedFamilyFor(t, "v0.1.0", body)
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

func TestReleasedCoreAdmissionRejectsCollectorFromAnotherRelease(t *testing.T) {
	body := strings.Replace(validProfileJSON(t, "v0.1.0"), testBuildID, "valado-typescript-collector/0.2.0", 1)
	family, _ := installedFamilyFor(t, "v0.1.0", body)
	adapter, err := NewInstalled(family, testCoreVersion(t), testSelection(t))
	if err != nil {
		t.Fatalf("NewInstalled: %v", err)
	}
	if _, err := adapter.Describe(context.Background()); err == nil {
		t.Fatal("a released core accepted a collector from another release")
	}
}

func TestDevCoreAdmissionRejectsChangedExecutable(t *testing.T) {
	family, executable := installedFamilyFor(t, "dev", "")
	adapter, err := NewInstalled(family, testDevVersion(t), testSelection(t))
	if err != nil {
		t.Fatalf("NewInstalled: %v", err)
	}
	if _, err := adapter.Describe(context.Background()); err != nil {
		t.Fatalf("Describe: %v", err)
	}
	writeFile(t, executable, []byte("changed-collector-bytes"))
	if _, err := adapter.Describe(context.Background()); err == nil {
		t.Fatal("Describe accepted an executable changed after admission")
	}
}

func TestInstalledAdmissionRequiresPreparedFamily(t *testing.T) {
	adapter, err := NewInstalled(t.TempDir(), testDevVersion(t), testSelection(t))
	if err != nil {
		t.Fatalf("NewInstalled: %v", err)
	}
	if _, err := adapter.Describe(context.Background()); err == nil {
		t.Fatal("Describe accepted a family without a profile")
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

func TestAdmissionRejectsMismatchedCollectorStartIdentity(t *testing.T) {
	target, err := hostTargetForCurrentHost()
	if err != nil {
		t.Fatalf("host target: %v", err)
	}
	lock := strings.Repeat("b", 64)
	admission := profileAdmission{lockSHA256: lock, buildID: testBuildID, target: target}
	start := collectorStart{
		Schema: protocolName, Profile: profileName, BuildID: testBuildID,
		LockSHA256: lock, target: target, Projects: []string{"tsconfig.json"},
	}
	projects := []string{"tsconfig.json"}
	cases := map[string]func(*collectorStart){
		"protocol":     func(value *collectorStart) { value.Schema = "valado-typescript-facts/v2" },
		"profile":      func(value *collectorStart) { value.Profile = "oxc-static-v2" },
		"lock":         func(value *collectorStart) { value.LockSHA256 = strings.Repeat("c", 64) },
		"build":        func(value *collectorStart) { value.BuildID = "valado-typescript-collector/0.2.0" },
		"target":       func(value *collectorStart) { value.target = hostTarget{OS: "plan9", Arch: "mips"} },
		"projects":     func(value *collectorStart) { value.Projects = []string{"other.json"} },
		"source-limit": func(value *collectorStart) { value.RequiredSources = maxRequiredSources + 1 },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			value := start
			value.Projects = append([]string{}, start.Projects...)
			mutate(&value)
			if err := admission.acceptsStart(value, projects); err == nil {
				t.Fatal("admission accepted a mismatched collector start")
			}
		})
	}
	if err := admission.acceptsStart(start, projects); err != nil {
		t.Fatalf("admission rejected the matching collector start: %v", err)
	}
}
