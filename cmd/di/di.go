package di

import (
	"context"
	"io"

	goadapter "github.com/soulcodex/valado/internal/adapters/analysis/go"
	cobracli "github.com/soulcodex/valado/internal/adapters/cli/cobra"
	githooks "github.com/soulcodex/valado/internal/adapters/hooks/git"
	jsonoutput "github.com/soulcodex/valado/internal/adapters/output/json"
	textoutput "github.com/soulcodex/valado/internal/adapters/output/text"
	gitrevision "github.com/soulcodex/valado/internal/adapters/revision/git"
	"github.com/soulcodex/valado/internal/adapters/target"
	initapp "github.com/soulcodex/valado/internal/application/init"
	"github.com/soulcodex/valado/internal/application/localhooks"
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
	goConsumers, err := selectionConsumers(goadapter.Adapter{})
	if err != nil {
		writeCompositionFailure(stderr)
		return 2
	}
	policyInitializer, err := initapp.New(initapp.Dependencies{Creator: target.Initializer{}})
	if err != nil {
		writeCompositionFailure(stderr)
		return 2
	}
	factory := selectionFactory{ctx: ctx, goConsumers: goConsumers, version: version}
	hookAdapter := githooks.Hooks{}
	managedHooks, err := localhooks.New(localhooks.Dependencies{
		Repository: hookAdapter,
		Snapshots:  gitrevision.Snapshotter{},
		Selector:   factory,
		Store:      hookAdapter,
		Executable: hookAdapter,
	})
	if err != nil {
		writeCompositionFailure(stderr)
		return 2
	}
	command := cobracli.New(
		factory,
		policyInitializer,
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
