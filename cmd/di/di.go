package di

import (
	"context"
	"io"

	adaptergoanalysis "github.com/soulcodex/valado/internal/adapters/analysis/go"
	adaptercli "github.com/soulcodex/valado/internal/adapters/cli/cobra"
	adaptergithooks "github.com/soulcodex/valado/internal/adapters/hooks/git"
	adapterjsonoutput "github.com/soulcodex/valado/internal/adapters/output/json"
	adaptertextoutput "github.com/soulcodex/valado/internal/adapters/output/text"
	adaptergitrevision "github.com/soulcodex/valado/internal/adapters/revision/git"
	adaptertarget "github.com/soulcodex/valado/internal/adapters/target"
	applicationinit "github.com/soulcodex/valado/internal/application/init"
	applicationlocalhooks "github.com/soulcodex/valado/internal/application/localhooks"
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
	goConsumers, err := selectionConsumers(adaptergoanalysis.Adapter{})
	if err != nil {
		writeCompositionFailure(stderr)
		return 2
	}
	policyInitializer, err := applicationinit.New(applicationinit.Dependencies{Creator: adaptertarget.Initializer{}})
	if err != nil {
		writeCompositionFailure(stderr)
		return 2
	}
	factory := selectionFactory{ctx: ctx, goConsumers: goConsumers, version: version}
	hookAdapter := adaptergithooks.Hooks{}
	managedHooks, err := applicationlocalhooks.New(applicationlocalhooks.Dependencies{
		Repository: hookAdapter,
		Snapshots:  adaptergitrevision.Snapshotter{},
		Selector:   factory,
		Store:      hookAdapter,
		Executable: hookAdapter,
	})
	if err != nil {
		writeCompositionFailure(stderr)
		return 2
	}
	command := adaptercli.New(
		factory,
		policyInitializer,
		managedHooks,
		adaptertextoutput.Renderer{},
		adapterjsonoutput.Renderer{},
		adaptertextoutput.Renderer{},
		adapterjsonoutput.Renderer{},
		adaptertextoutput.Renderer{},
		adapterjsonoutput.Renderer{},
		adaptertextoutput.Renderer{},
		adapterjsonoutput.Renderer{},
		adaptertextoutput.Renderer{},
		adapterjsonoutput.Renderer{},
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
