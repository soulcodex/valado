package typescript

import (
	"context"
	"path/filepath"
	"strings"
)

// FamilyConfig captures the raw process startup locations that select one
// installed native collector family.
type FamilyConfig struct {
	Executable  string
	XDGDataHome string
	Home        string
}

// FamilyDirectory returns the installed family for these startup locations.
// An empty result means no supported layout was identified.
func FamilyDirectory(ctx context.Context, config FamilyConfig) string {
	// EvalSymlinks treats an empty path as the current directory, so an
	// unavailable executable must fail closed before discovery.
	if ctx.Err() != nil || config.Executable == "" {
		return ""
	}
	resolved, err := filepath.EvalSymlinks(config.Executable)
	if err != nil {
		return ""
	}
	if family, ok := homebrewFamily(resolved); ok {
		return family
	}
	return xdgFamily(config)
}

func homebrewFamily(executable string) (string, bool) {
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

func xdgFamily(config FamilyConfig) string {
	base := config.XDGDataHome
	if base == "" {
		if config.Home == "" {
			return ""
		}
		base = filepath.Join(config.Home, ".local", "share")
	}
	if !filepath.IsAbs(base) {
		return ""
	}
	return filepath.Join(base, "valado", "tools", "typescript", ProfileID)
}
