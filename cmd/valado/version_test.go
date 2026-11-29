package main

import (
	"runtime/debug"
	"testing"
)

func TestBuildVersionPrefersBuildMetadataOnlyWhenMeaningful(t *testing.T) {
	tests := []struct {
		name          string
		linkerVersion string
		info          *debug.BuildInfo
		ok            bool
		want          string
	}{
		{
			name:          "linker injection wins",
			linkerVersion: "0.1.0",
			info:          &debug.BuildInfo{Main: debug.Module{Version: "v9.9.9"}},
			ok:            true,
			want:          "0.1.0",
		},
		{
			name: "tagged go install",
			info: &debug.BuildInfo{Main: debug.Module{Version: "v0.2.0"}},
			ok:   true,
			want: "v0.2.0",
		},
		{
			name: "commit go install",
			info: &debug.BuildInfo{Main: debug.Module{Version: "v0.0.0-20261128000000-abcdef123456"}},
			ok:   true,
			want: "v0.0.0-20261128000000-abcdef123456",
		},
		{
			name: "local build",
			info: &debug.BuildInfo{Main: debug.Module{Version: "(devel)"}},
			ok:   true,
			want: "",
		},
		{
			name: "local vcs build",
			info: &debug.BuildInfo{
				Main:     debug.Module{Version: "v0.0.0-20261128000000-abcdef123456"},
				Settings: []debug.BuildSetting{{Key: "vcs", Value: "git"}},
			},
			ok:   true,
			want: "",
		},
		{
			name: "dirty local vcs build",
			info: &debug.BuildInfo{
				Main: debug.Module{Version: "v0.1.0+dirty"},
				Settings: []debug.BuildSetting{
					{Key: "vcs", Value: "git"},
					{Key: "vcs.modified", Value: "true"},
				},
			},
			ok:   true,
			want: "",
		},
		{
			name: "missing build info",
			want: "",
		},
		{
			name: "empty module version",
			info: &debug.BuildInfo{},
			ok:   true,
			want: "",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := buildVersion(test.linkerVersion, test.info, test.ok); got != test.want {
				t.Fatalf("buildVersion = %q, want %q", got, test.want)
			}
		})
	}
}
