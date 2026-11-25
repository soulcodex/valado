package di

import (
	"context"
	"io"

	goadapter "github.com/soulcodex/valado/internal/adapters/analysis/go"
	cobracli "github.com/soulcodex/valado/internal/adapters/cli/cobra"
	"github.com/soulcodex/valado/internal/adapters/manifest"
	jsonoutput "github.com/soulcodex/valado/internal/adapters/output/json"
	textoutput "github.com/soulcodex/valado/internal/adapters/output/text"
	"github.com/soulcodex/valado/internal/adapters/target"
	checkapp "github.com/soulcodex/valado/internal/application/check"
	"github.com/soulcodex/valado/internal/application/configcheck"
	"github.com/soulcodex/valado/internal/application/explain"
	initapp "github.com/soulcodex/valado/internal/application/init"
	"github.com/soulcodex/valado/internal/application/policydiff"
)

// Run composes the CLI and executes one invocation.
func Run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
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
	command := cobracli.New(
		checker,
		dependencyCheck,
		policyDiff,
		findingExplain,
		policyInitializer,
		textoutput.Renderer{},
		jsonoutput.Renderer{},
		textoutput.Renderer{},
		jsonoutput.Renderer{},
		textoutput.Renderer{},
		jsonoutput.Renderer{},
		textoutput.Renderer{},
		jsonoutput.Renderer{},
	)
	return command.Execute(ctx, args, stdout, stderr)
}

func writeCompositionFailure(stderr io.Writer) {
	if _, err := io.WriteString(stderr, "valado: command could not be completed\n"); err != nil {
		return
	}
}
