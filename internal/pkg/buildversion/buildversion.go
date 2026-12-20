// Package buildversion validates the build identity selected at process start.
package buildversion

import (
	"errors"
	"strings"

	"golang.org/x/mod/semver"
)

// ErrInvalid reports build metadata that is not a complete semantic version.
var ErrInvalid = errors.New("invalid build version")

// Development is the identity for locally built binaries without a release stamp.
const Development = "dev"

// Version is a validated build identity.
type Version struct {
	display string
}

// Parse validates a build identity selected from linker injection or Go build
// metadata. The empty value is the development identity.
func Parse(raw string) (Version, error) {
	if raw == "" {
		return Version{display: Development}, nil
	}
	normalized := raw
	if !strings.HasPrefix(normalized, "v") {
		normalized = "v" + normalized
	}
	if !semver.IsValid(normalized) || !hasFullCore(normalized) {
		return Version{}, ErrInvalid
	}
	if strings.Contains(semver.Prerelease(normalized), "SNAPSHOT") {
		return Version{display: raw}, nil
	}
	return Version{display: normalized}, nil
}

// Display returns the stable one-word identity shown by the CLI.
func (v Version) Display() string {
	return v.display
}

// hasFullCore rejects the shorthand forms that semver.IsValid accepts.
func hasFullCore(version string) bool {
	core := strings.TrimPrefix(version, "v")
	if i := strings.IndexAny(core, "-+"); i >= 0 {
		core = core[:i]
	}
	return strings.Count(core, ".") == 2
}
