//go:build !valado_dev

package di

import (
	"os"
	"path/filepath"
	"strings"

	typescript "github.com/soulcodex/valado/internal/adapters/analysis/typescript"
	"github.com/soulcodex/valado/internal/application/port"
	"github.com/soulcodex/valado/internal/pkg/buildversion"
)

func typeScriptAdapter(
	version buildversion.Version,
	selection port.AnalysisSelection,
	subjectRoots []string,
) (*typescript.Adapter, error) {
	return typescript.NewInstalled(installedTypeScriptFamily(), version, selection, subjectRoots...)
}

func hooksTypeScriptAllowed() error { return nil }

func installedTypeScriptFamily() string {
	executable, err := os.Executable()
	if err != nil {
		return ""
	}
	return typeScriptFamilyForExecutable(executable)
}

func typeScriptFamilyForExecutable(executable string) string {
	resolved, err := filepath.EvalSymlinks(executable)
	if err != nil {
		return ""
	}
	if family, ok := homebrewTypeScriptFamily(resolved); ok {
		return family
	}
	return xdgTypeScriptFamily()
}

func homebrewTypeScriptFamily(executable string) (string, bool) {
	if !filepath.IsAbs(executable) {
		return "", false
	}
	segments := strings.Split(executable, string(filepath.Separator))
	for index := 1; index+4 < len(segments); index++ {
		if segments[index] != "Cellar" || segments[index+1] != "valado" ||
			segments[index+2] == "" || segments[index+3] != "bin" ||
			segments[index+4] != "valado" {
			continue
		}
		prefix := strings.Join(segments[:index], string(filepath.Separator))
		if prefix == "" {
			return "", false
		}
		return filepath.Join(prefix, "opt", "valado-typescript", "libexec"), true
	}
	return "", false
}

func xdgTypeScriptFamily() string {
	base := os.Getenv("XDG_DATA_HOME")
	if base == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return ""
		}
		base = filepath.Join(home, ".local", "share")
	}
	if !filepath.IsAbs(base) {
		return ""
	}
	return filepath.Join(base, "valado", "tools", "typescript", typescript.ProfileID)
}
