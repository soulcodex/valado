package di

import (
	"fmt"

	goadapter "github.com/soulcodex/valado/internal/adapters/analysis/go"
	cobracli "github.com/soulcodex/valado/internal/adapters/cli/cobra"
	"github.com/soulcodex/valado/internal/adapters/manifest"
	gitrevision "github.com/soulcodex/valado/internal/adapters/revision/git"
	"github.com/soulcodex/valado/internal/adapters/target"
	"github.com/soulcodex/valado/internal/application/changeguard"
	checkapp "github.com/soulcodex/valado/internal/application/check"
	"github.com/soulcodex/valado/internal/application/configcheck"
	"github.com/soulcodex/valado/internal/application/explain"
	"github.com/soulcodex/valado/internal/application/localhooks"
	"github.com/soulcodex/valado/internal/application/policydiff"
	"github.com/soulcodex/valado/internal/application/port"
	"github.com/soulcodex/valado/internal/pkg/buildversion"
)

type guardAdapter interface {
	port.Adapter
	changeguard.ContextObserver
	changeguard.ControlInspector
}

type selectionFactory struct {
	goConsumers cobracli.SelectionConsumers
	version     buildversion.Version
}

func (f selectionFactory) Select(
	selection port.AnalysisSelection,
	subjectRoots []string,
) (cobracli.SelectionConsumers, error) {
	switch selection.Language() {
	case port.AnalysisLanguageGo:
		return f.goConsumers, nil
	case port.AnalysisLanguageTypeScript:
		adapter, err := typeScriptAdapter(f.version, selection, subjectRoots)
		if err != nil {
			return cobracli.SelectionConsumers{}, err
		}
		return selectionConsumers(adapter)
	default:
		return cobracli.SelectionConsumers{}, fmt.Errorf("unsupported analysis language")
	}
}

func selectionConsumers(adapter guardAdapter) (cobracli.SelectionConsumers, error) {
	checker, err := configcheck.New(configcheck.Dependencies{
		Targets:   target.ConfigResolver{},
		Manifests: manifest.ConfigCompiler{},
		Adapter:   adapter,
	})
	if err != nil {
		return cobracli.SelectionConsumers{}, err
	}
	dependencyCheck, err := checkapp.New(checkapp.Dependencies{
		Targets:   target.ConfigResolver{},
		Manifests: manifest.ConfigCompiler{},
		Adapter:   adapter,
	})
	if err != nil {
		return cobracli.SelectionConsumers{}, err
	}
	policyDiff, err := policydiff.New(policydiff.Dependencies{Checks: checker})
	if err != nil {
		return cobracli.SelectionConsumers{}, err
	}
	findingExplain, err := explain.New(explain.Dependencies{Check: dependencyCheck})
	if err != nil {
		return cobracli.SelectionConsumers{}, err
	}
	guard, err := changeguard.New(changeguard.Dependencies{
		Snapshots:    gitrevision.Snapshotter{},
		Context:      adapter,
		Controls:     adapter,
		ConfigChecks: checker,
		Checks:       dependencyCheck,
		Targets:      target.ConfigResolver{},
		Manifests:    manifest.ConfigCompiler{},
	})
	if err != nil {
		return cobracli.SelectionConsumers{}, err
	}
	expected := changeguard.ExpectedContext{}
	if provider, ok := adapter.(interface {
		ExpectedContext() (changeguard.ExpectedContext, error)
	}); ok {
		expected, err = provider.ExpectedContext()
		if err != nil {
			return cobracli.SelectionConsumers{}, err
		}
	}
	return cobracli.SelectionConsumers{
		ConfigCheck: checker,
		Check:       dependencyCheck,
		PolicyDiff:  policyDiff,
		Explain:     findingExplain,
		Guard:       guard,
		Expected:    expected,
	}, nil
}

func (f selectionFactory) SelectHooks(
	selection port.AnalysisSelection,
	subjectRoots []string,
) (localhooks.Selected, error) {
	switch selection.Language() {
	case port.AnalysisLanguageGo:
		return localhooks.Selected{
			Context:      goadapter.Adapter{},
			ConfigChecks: f.goConsumers.ConfigCheck,
			Submission:   f.goConsumers.Guard,
		}, nil
	case port.AnalysisLanguageTypeScript:
		if err := hooksTypeScriptAllowed(); err != nil {
			return localhooks.Selected{}, localhooks.ErrHooksUnsupported
		}
		adapter, err := typeScriptAdapter(f.version, selection, subjectRoots)
		if err != nil {
			return localhooks.Selected{}, err
		}
		consumers, err := selectionConsumers(adapter)
		if err != nil {
			return localhooks.Selected{}, err
		}
		return localhooks.Selected{
			Context:      adapter,
			ConfigChecks: consumers.ConfigCheck,
			Submission:   consumers.Guard,
		}, nil
	default:
		return localhooks.Selected{}, localhooks.ErrHooksUnsupported
	}
}

var (
	_ cobracli.SelectionFactory = selectionFactory{}
	_ localhooks.Selector       = selectionFactory{}
)
