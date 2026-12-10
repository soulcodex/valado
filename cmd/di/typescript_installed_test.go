//go:build !valado_dev

package di

import (
	"path/filepath"
	"testing"
)

func TestHomebrewFamilyUsesTheCellarPrefix(t *testing.T) {
	family, ok := homebrewTypeScriptFamily("/opt/homebrew/Cellar/valado/1.2.3/bin/valado")
	if !ok || family != "/opt/homebrew/opt/valado-typescript/libexec" {
		t.Fatalf("family = %q, %t", family, ok)
	}
	if _, ok := homebrewTypeScriptFamily("/usr/local/bin/valado"); ok {
		t.Fatal("non-Cellar path selected the Homebrew family")
	}
	if _, ok := homebrewTypeScriptFamily("relative/Cellar/valado/1.2.3/bin/valado"); ok {
		t.Fatal("relative path selected the Homebrew family")
	}
}

func TestStandaloneFamilyUsesXDGDataHome(t *testing.T) {
	base := t.TempDir()
	t.Setenv("XDG_DATA_HOME", base)
	want := filepath.Join(base, "valado", "tools", "typescript", "oxc-static-v1")
	if family := xdgTypeScriptFamily(); family != want {
		t.Fatalf("family = %q, want %q", family, want)
	}
	t.Setenv("XDG_DATA_HOME", "relative")
	if family := xdgTypeScriptFamily(); family != "" {
		t.Fatalf("relative XDG_DATA_HOME produced %q", family)
	}
}

func TestFamilyUnavailableWhenExecutableCannotBeCanonicalized(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	missing := filepath.Join(t.TempDir(), "missing", "valado")
	if family := typeScriptFamilyForExecutable(missing); family != "" {
		t.Fatalf("family = %q, want unavailable", family)
	}
}
