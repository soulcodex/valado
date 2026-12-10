package typescript

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInstalledFamilyInsideAnalysisRootIsNotStarted(t *testing.T) {
	subject := t.TempDir()
	marker := filepath.Join(subject, "collector-started")
	family := markerInstalledFamily(t, subject, marker)
	adapter, err := NewInstalled(family, testCoreVersion(t), testSelection(t))
	if err != nil {
		t.Fatalf("NewInstalled: %v", err)
	}
	if _, err := adapter.Analyze(
		context.Background(), analysisRequest(t, subject), &collectingSink{},
	); err == nil {
		t.Fatal("installed collector inside analysis root was accepted")
	}
	if _, err := os.Stat(marker); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("installed collector started before subject exclusion: %v", err)
	}
}

func TestInstalledAdmissionRejectsSubjectRootsBeforeReading(t *testing.T) {
	subject := t.TempDir()
	marker := filepath.Join(t.TempDir(), "collector-started")
	family := markerInstalledFamily(t, subject, marker)
	adapter, err := NewInstalled(family, testCoreVersion(t), testSelection(t), subject)
	if err != nil {
		t.Fatalf("NewInstalled: %v", err)
	}
	if _, err := adapter.Describe(context.Background()); err == nil {
		t.Fatal("installed family inside subject root was admitted")
	}
	if _, err := os.Stat(marker); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("installed collector started: %v", err)
	}
}

func TestInstalledAdmissionRejectsSymlinkTargetsInsideSubject(t *testing.T) {
	t.Run("executable", func(t *testing.T) {
		subject := t.TempDir()
		marker := filepath.Join(t.TempDir(), "collector-started")
		target := filepath.Join(subject, "owned-collector")
		script := "#!/bin/sh\nprintf started > " + shellQuoteTest(marker) + "\nexit 1\n"
		writeFile(t, target, []byte(script))
		if err := os.Chmod(target, 0o755); err != nil {
			t.Fatalf("make target executable: %v", err)
		}
		family := t.TempDir()
		executable := filepath.Join(family, "bin", "valado-typescript-collector")
		if err := os.MkdirAll(filepath.Dir(executable), 0o755); err != nil {
			t.Fatalf("create family bin: %v", err)
		}
		if err := os.Symlink(target, executable); err != nil {
			t.Fatalf("create executable symlink: %v", err)
		}
		writeProfile(t, family, digest([]byte(script)))
		adapter, err := NewInstalled(family, testCoreVersion(t), testSelection(t), subject)
		if err != nil {
			t.Fatalf("NewInstalled: %v", err)
		}
		if _, err := adapter.Describe(context.Background()); err == nil {
			t.Fatal("symlinked subject executable was admitted")
		}
		if _, err := os.Stat(marker); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("symlinked subject executable started: %v", err)
		}
	})

	t.Run("profile", func(t *testing.T) {
		subject := t.TempDir()
		profile := filepath.Join(subject, "profile.json")
		writeValidProfile(t, profile, digest([]byte("collector-bytes")))
		family := t.TempDir()
		if err := os.MkdirAll(filepath.Join(family, "bin"), 0o755); err != nil {
			t.Fatalf("create family bin: %v", err)
		}
		writeFile(t, filepath.Join(family, "bin", "valado-typescript-collector"), []byte("collector-bytes"))
		if err := os.Symlink(profile, filepath.Join(family, "profile.json")); err != nil {
			t.Fatalf("create profile symlink: %v", err)
		}
		adapter, err := NewInstalled(family, testCoreVersion(t), testSelection(t), subject)
		if err != nil {
			t.Fatalf("NewInstalled: %v", err)
		}
		if _, err := adapter.Describe(context.Background()); err == nil {
			t.Fatal("symlinked subject profile was admitted")
		}
	})
}

func TestInstalledAdmissionAcceptsExternalFamily(t *testing.T) {
	family, _ := installedFamily(t, "")
	adapter, err := NewInstalled(family, testCoreVersion(t), testSelection(t), t.TempDir())
	if err != nil {
		t.Fatalf("NewInstalled: %v", err)
	}
	if _, err := adapter.Describe(context.Background()); err != nil {
		t.Fatalf("external installed family was rejected: %v", err)
	}
}

func writeProfile(t *testing.T, family, executableSHA string) {
	t.Helper()
	descriptor := map[string]any{
		"schema": profileSchema, "protocol": protocolName, "profile": profileName,
		"coreVersion": "v0.1.0", "buildID": testBuildID,
		"lockSHA256": strings.Repeat("b", 64), "target": currentTarget(t),
		"executableSHA256": executableSHA,
	}
	encoded, err := json.Marshal(descriptor)
	if err != nil {
		t.Fatalf("encode profile: %v", err)
	}
	writeFile(t, filepath.Join(family, "profile.json"), encoded)
}

func writeValidProfile(t *testing.T, path, executableSHA string) {
	t.Helper()
	descriptor := map[string]any{
		"schema": profileSchema, "protocol": protocolName, "profile": profileName,
		"coreVersion": "v0.1.0", "buildID": testBuildID,
		"lockSHA256": strings.Repeat("b", 64), "target": currentTarget(t),
		"executableSHA256": executableSHA,
	}
	encoded, err := json.Marshal(descriptor)
	if err != nil {
		t.Fatalf("encode profile: %v", err)
	}
	writeFile(t, path, encoded)
}

func markerInstalledFamily(t *testing.T, subject, marker string) string {
	t.Helper()
	family := filepath.Join(subject, "installed-family")
	executable := filepath.Join(family, "bin", "valado-typescript-collector")
	script := "#!/bin/sh\nprintf started > " + shellQuoteTest(marker) + "\nexit 1\n"
	writeFile(t, executable, []byte(script))
	if err := os.Chmod(executable, 0o755); err != nil {
		t.Fatalf("make marker collector executable: %v", err)
	}
	descriptor := map[string]any{
		"schema": profileSchema, "protocol": protocolName, "profile": profileName,
		"coreVersion": "v0.1.0", "buildID": testBuildID,
		"lockSHA256": strings.Repeat("b", 64), "target": currentTarget(t),
		"executableSHA256": digest([]byte(script)),
	}
	encoded, err := json.Marshal(descriptor)
	if err != nil {
		t.Fatalf("encode profile: %v", err)
	}
	writeFile(t, filepath.Join(family, "profile.json"), encoded)
	return family
}

func shellQuoteTest(value string) string {
	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}
