package buildversion_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/soulcodex/valado/internal/pkg/buildversion"
)

func TestParseReturnsDisplayIdentity(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want string
	}{
		{name: "development", want: "dev"},
		{name: "release without prefix", raw: "0.1.0", want: "v0.1.0"},
		{name: "release with prefix", raw: "v0.1.0", want: "v0.1.0"},
		{name: "full release", raw: "1.2.3", want: "v1.2.3"},
		{name: "prerelease without prefix", raw: "1.2.3-rc.1", want: "v1.2.3-rc.1"},
		{name: "prerelease with prefix", raw: "v1.2.3-rc.1", want: "v1.2.3-rc.1"},
		{name: "numeric prerelease", raw: "v1.2.3-0", want: "v1.2.3-0"},
		{
			name: "pseudo-version without prefix",
			raw:  "0.0.0-20261128000000-abcdef123456",
			want: "v0.0.0-20261128000000-abcdef123456",
		},
		{
			name: "pseudo-version with prefix",
			raw:  "v0.0.0-20261128000000-abcdef123456",
			want: "v0.0.0-20261128000000-abcdef123456",
		},
		{name: "build metadata without prefix", raw: "1.2.3+build.5", want: "v1.2.3+build.5"},
		{name: "build metadata with prefix", raw: "v1.2.3+build.5", want: "v1.2.3+build.5"},
		{
			name: "prerelease and build metadata",
			raw:  "v1.2.3-rc.1+build.5",
			want: "v1.2.3-rc.1+build.5",
		},
		{name: "snapshot", raw: "0.0.1-SNAPSHOT-abc1234", want: "0.0.1-SNAPSHOT-abc1234"},
		{name: "snapshot with prefix", raw: "v0.0.1-SNAPSHOT-abc1234", want: "v0.0.1-SNAPSHOT-abc1234"},
		{name: "snapshot pseudo base", raw: "0.0.0-SNAPSHOT-abc1234", want: "0.0.0-SNAPSHOT-abc1234"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			version, err := buildversion.Parse(test.raw)
			if err != nil {
				t.Fatalf("Parse(%q): %v", test.raw, err)
			}
			if got := version.Display(); got != test.want {
				t.Fatalf("Display() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestParseRejectsIncompleteAndMalformedIdentities(t *testing.T) {
	tests := []struct {
		name string
		raw  string
	}{
		{name: "major only", raw: "v1"},
		{name: "major only without prefix", raw: "1"},
		{name: "major and minor", raw: "v1.2"},
		{name: "major and minor without prefix", raw: "1.2"},
		{name: "four components", raw: "v1.2.3.4"},
		{name: "leading zero", raw: "v01.2.3"},
		{name: "numeric prerelease leading zero", raw: "v1.2.3-01"},
		{name: "empty prerelease", raw: "v1.2.3-"},
		{name: "empty build metadata", raw: "v1.2.3+"},
		{name: "double prefix", raw: "vv1.2.3"},
		{name: "not a version", raw: "not-a-version"},
		{name: "snapshot word only", raw: "SNAPSHOT"},
		{name: "leading space", raw: " 1.2.3"},
		{name: "trailing newline", raw: "1.2.3\n"},
		{name: "path traversal", raw: "v1.2.3/../evil"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			version, err := buildversion.Parse(test.raw)
			if !errors.Is(err, buildversion.ErrInvalid) {
				t.Fatalf("Parse(%q) error = %v, want ErrInvalid", test.raw, err)
			}
			if got := version.Display(); got != "" {
				t.Fatalf("Display() = %q, want empty", got)
			}
			if strings.Contains(err.Error(), test.raw) {
				t.Fatalf("error %q exposes raw identity %q", err, test.raw)
			}
		})
	}
}
