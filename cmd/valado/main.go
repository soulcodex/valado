package main

import (
	"context"
	"os"
	"os/signal"
	"runtime/debug"
	"syscall"

	"github.com/soulcodex/valado/cmd/di"
)

// version is injected by GoReleaser for release builds.
var version string

func main() {
	context, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	info, ok := debug.ReadBuildInfo()
	os.Exit(di.Run(
		context,
		os.Args[1:],
		os.Stdin,
		os.Stdout,
		os.Stderr,
		buildVersion(version, info, ok),
	))
}

func buildVersion(linkerVersion string, info *debug.BuildInfo, ok bool) string {
	if linkerVersion != "" {
		return linkerVersion
	}
	if !ok || vcsStamped(info) {
		return ""
	}
	if info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return ""
}

// vcsStamped reports a build from a local working tree rather than a module version.
func vcsStamped(info *debug.BuildInfo) bool {
	for _, setting := range info.Settings {
		if setting.Key == "vcs" {
			return true
		}
	}
	return false
}
