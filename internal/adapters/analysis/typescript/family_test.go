package typescript

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestFamilyDirectoryPrefersHomebrewCellar(t *testing.T) {
	root := canonicalTempDir(t)
	executable := filepath.Join(root, "Cellar", "valado", "1.2.3", "bin", "valado")
	writeExecutable(t, executable)
	xdg := t.TempDir()

	got := FamilyDirectory(context.Background(), FamilyConfig{
		Executable:  executable,
		XDGDataHome: xdg,
		Home:        t.TempDir(),
	})
	want := filepath.Join(root, "opt", "valado-typescript", "libexec")
	if got != want {
		t.Fatalf("family = %q, want Homebrew %q", got, want)
	}
}

func TestFamilyDirectoryResolvesSymlinksBeforeSelection(t *testing.T) {
	root := canonicalTempDir(t)
	executable := filepath.Join(root, "Cellar", "valado", "1.2.3", "bin", "valado")
	writeExecutable(t, executable)
	link := filepath.Join(root, "bin", "valado")
	if err := os.MkdirAll(filepath.Dir(link), 0o755); err != nil {
		t.Fatalf("create link directory: %v", err)
	}
	if err := os.Symlink(executable, link); err != nil {
		t.Fatalf("create executable symlink: %v", err)
	}

	got := FamilyDirectory(context.Background(), FamilyConfig{Executable: link, XDGDataHome: t.TempDir()})
	want := filepath.Join(root, "opt", "valado-typescript", "libexec")
	if got != want {
		t.Fatalf("family = %q, want resolved Homebrew %q", got, want)
	}
}

func TestFamilyDirectoryUsesXDGThenHome(t *testing.T) {
	executable := filepath.Join(t.TempDir(), "bin", "valado")
	writeExecutable(t, executable)
	xdg := t.TempDir()
	home := t.TempDir()

	got := FamilyDirectory(context.Background(), FamilyConfig{Executable: executable, XDGDataHome: xdg, Home: home})
	want := filepath.Join(xdg, "valado", "tools", "typescript", "oxc-static")
	if got != want {
		t.Fatalf("XDG family = %q, want %q", got, want)
	}

	got = FamilyDirectory(context.Background(), FamilyConfig{Executable: executable, Home: home})
	want = filepath.Join(home, ".local", "share", "valado", "tools", "typescript", "oxc-static")
	if got != want {
		t.Fatalf("home fallback family = %q, want %q", got, want)
	}

	if got := FamilyDirectory(context.Background(), FamilyConfig{Executable: executable}); got != "" {
		t.Fatalf("family without XDG or home = %q, want unavailable", got)
	}
}

func TestFamilyDirectoryRejectsRelativeLocations(t *testing.T) {
	executable := filepath.Join(t.TempDir(), "bin", "valado")
	writeExecutable(t, executable)

	if got := FamilyDirectory(context.Background(), FamilyConfig{Executable: executable, XDGDataHome: "relative"}); got != "" {
		t.Fatalf("relative XDG family = %q, want unavailable", got)
	}
	if got := FamilyDirectory(context.Background(), FamilyConfig{Executable: executable, Home: "relative"}); got != "" {
		t.Fatalf("relative home family = %q, want unavailable", got)
	}
}

func TestFamilyDirectoryDoesNotTreatRelativeExecutableAsHomebrew(t *testing.T) {
	t.Chdir(t.TempDir())
	relative := filepath.Join("Cellar", "valado", "1.2.3", "bin", "valado")
	writeExecutable(t, relative)
	xdg := t.TempDir()

	got := FamilyDirectory(context.Background(), FamilyConfig{Executable: relative, XDGDataHome: xdg})
	want := filepath.Join(xdg, "valado", "tools", "typescript", "oxc-static")
	if got != want {
		t.Fatalf("relative executable family = %q, want XDG %q", got, want)
	}
}

func TestFamilyDirectoryIgnoresPreviousProfileDirectory(t *testing.T) {
	executable := filepath.Join(t.TempDir(), "bin", "valado")
	writeExecutable(t, executable)
	xdg := t.TempDir()
	previous := filepath.Join(xdg, "valado", "tools", "typescript", "oxc-static-v2")
	if err := os.MkdirAll(previous, 0o755); err != nil {
		t.Fatalf("create previous profile directory: %v", err)
	}
	sentinel := filepath.Join(previous, "previous-sentinel")
	if err := os.WriteFile(sentinel, []byte("previous profile\n"), 0o600); err != nil {
		t.Fatalf("write previous profile sentinel: %v", err)
	}

	got := FamilyDirectory(context.Background(), FamilyConfig{Executable: executable, XDGDataHome: xdg})
	want := filepath.Join(xdg, "valado", "tools", "typescript", "oxc-static")
	if got != want {
		t.Fatalf("family = %q, want stable profile %q, not the previous directory", got, want)
	}
	data, err := os.ReadFile(sentinel)
	if err != nil || string(data) != "previous profile\n" {
		t.Fatalf("previous profile directory changed: data=%q err=%v", data, err)
	}
}

func TestFamilyDirectoryUnavailableWithoutExecutable(t *testing.T) {
	xdg := t.TempDir()
	home := t.TempDir()
	if got := FamilyDirectory(context.Background(), FamilyConfig{XDGDataHome: xdg, Home: home}); got != "" {
		t.Fatalf("family without executable = %q, want unavailable", got)
	}
	if got := FamilyDirectory(context.Background(), FamilyConfig{}); got != "" {
		t.Fatalf("zero family config = %q, want unavailable", got)
	}
}

func TestFamilyDirectoryCanceledLookupDoesNotDiscover(t *testing.T) {
	executable := filepath.Join(t.TempDir(), "bin", "valado")
	writeExecutable(t, executable)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	got := FamilyDirectory(ctx, FamilyConfig{Executable: executable, XDGDataHome: t.TempDir()})
	if got != "" {
		t.Fatalf("canceled lookup = %q, want unavailable", got)
	}
}

func TestFamilyDirectoryUnavailableWhenExecutableCannotBeResolved(t *testing.T) {
	xdg := t.TempDir()
	missing := filepath.Join(t.TempDir(), "missing", "valado")
	if got := FamilyDirectory(context.Background(), FamilyConfig{Executable: missing, XDGDataHome: xdg}); got != "" {
		t.Fatalf("missing executable family = %q, want unavailable", got)
	}
	broken := filepath.Join(t.TempDir(), "broken")
	if err := os.Symlink(filepath.Join(t.TempDir(), "absent"), broken); err != nil {
		t.Fatalf("create broken symlink: %v", err)
	}
	if got := FamilyDirectory(context.Background(), FamilyConfig{Executable: broken, XDGDataHome: xdg}); got != "" {
		t.Fatalf("broken symlink family = %q, want unavailable", got)
	}
}

func canonicalTempDir(t *testing.T) string {
	t.Helper()
	resolved, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatalf("canonicalize temporary directory: %v", err)
	}
	return resolved
}

func writeExecutable(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("create executable directory: %v", err)
	}
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"), 0o700); err != nil {
		t.Fatalf("write executable: %v", err)
	}
}
