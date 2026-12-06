package di

import (
	"context"
	"io"

	goadapter "github.com/soulcodex/valado/internal/adapters/analysis/go"
	cobracli "github.com/soulcodex/valado/internal/adapters/cli/cobra"
	githooks "github.com/soulcodex/valado/internal/adapters/hooks/git"
	"github.com/soulcodex/valado/internal/adapters/manifest"
	jsonoutput "github.com/soulcodex/valado/internal/adapters/output/json"
	textoutput "github.com/soulcodex/valado/internal/adapters/output/text"
	gitrevision "github.com/soulcodex/valado/internal/adapters/revision/git"
	"github.com/soulcodex/valado/internal/adapters/target"
	"github.com/soulcodex/valado/internal/application/changeguard"
	checkapp "github.com/soulcodex/valado/internal/application/check"
	"github.com/soulcodex/valado/internal/application/configcheck"
	"github.com/soulcodex/valado/internal/application/explain"
	initapp "github.com/soulcodex/valado/internal/application/init"
	"github.com/soulcodex/valado/internal/application/localhooks"
	"github.com/soulcodex/valado/internal/application/policydiff"
	"github.com/soulcodex/valado/internal/pkg/buildversion"
)

const (
	buildVersionFailure = "valado: invalid build version\n"
	compositionFailure  = "valado: command could not be completed\n"
)

// Run composes the CLI and executes one invocation.
func Run(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer, rawVersion string) int {
	version, err := buildversion.Parse(rawVersion)
	if err != nil {
		writeSafe(stderr, buildVersionFailure)
		return 2
	}
	checker, err := configcheck.New(configcheck.Dependencies{
		Targets:   target.ConfigResolver{},
		Manifests: manifest.ConfigCompiler{},
		Adapter:   goadapter.Adapter{},
	})
	if err != nil {
		writeCompositionFailure(stderr)
		return 2
	}
	dependencyCheck, err := checkapp.New(checkapp.Dependencies{
		Targets:   target.ConfigResolver{},
		Manifests: manifest.ConfigCompiler{},
		Adapter:   goadapter.Adapter{},
	})
	if err != nil {
		writeCompositionFailure(stderr)
		return 2
	}
	policyDiff, err := policydiff.New(policydiff.Dependencies{Checks: checker})
	if err != nil {
		writeCompositionFailure(stderr)
		return 2
	}
	findingExplain, err := explain.New(explain.Dependencies{Check: dependencyCheck})
	if err != nil {
		writeCompositionFailure(stderr)
		return 2
	}
	policyInitializer, err := initapp.New(initapp.Dependencies{Creator: target.Initializer{}})
	if err != nil {
		writeCompositionFailure(stderr)
		return 2
	}
	guard, err := changeguard.New(changeguard.Dependencies{
		Snapshots:    gitrevision.Snapshotter{},
		Context:      goadapter.Adapter{},
		Controls:     goadapter.Adapter{},
		ConfigChecks: checker,
		Checks:       dependencyCheck,
		Targets:      target.ConfigResolver{},
		Manifests:    manifest.ConfigCompiler{},
	})
	if err != nil {
		writeCompositionFailure(stderr)
		return 2
	}
	hookAdapter := githooks.Hooks{}
	managedHooks, err := localhooks.New(localhooks.Dependencies{
		Repository:   hookAdapter,
		Snapshots:    gitrevision.Snapshotter{},
		Context:      goadapter.Adapter{},
		ConfigChecks: checker,
		Store:        hookAdapter,
		Executable:   hookAdapter,
		Submission:   guard,
	})
	if err != nil {
		writeCompositionFailure(stderr)
		return 2
	}
	command := cobracli.New(
		checker,
		dependencyCheck,
		policyDiff,
		findingExplain,
		policyInitializer,
		guard,
		managedHooks,
		textoutput.Renderer{},
		jsonoutput.Renderer{},
		textoutput.Renderer{},
		jsonoutput.Renderer{},
		textoutput.Renderer{},
		jsonoutput.Renderer{},
		textoutput.Renderer{},
		jsonoutput.Renderer{},
		textoutput.Renderer{},
		jsonoutput.Renderer{},
		version,
	)
	return command.Execute(ctx, args, stdin, stdout, stderr)
}

func writeSafe(stderr io.Writer, message string) {
	if _, err := io.WriteString(stderr, message); err != nil {
		return
	}
}

func writeCompositionFailure(stderr io.Writer) {
	writeSafe(stderr, compositionFailure)
}
