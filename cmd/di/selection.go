package di

import (
	"context"
	"fmt"

	adaptergoanalysis "github.com/soulcodex/valado/internal/adapters/analysis/go"
	adaptercli "github.com/soulcodex/valado/internal/adapters/cli/cobra"
	adaptermanifest "github.com/soulcodex/valado/internal/adapters/manifest"
	adaptergitrevision "github.com/soulcodex/valado/internal/adapters/revision/git"
	adaptertarget "github.com/soulcodex/valado/internal/adapters/target"
	applicationchangeguard "github.com/soulcodex/valado/internal/application/changeguard"
	applicationcheck "github.com/soulcodex/valado/internal/application/check"
	applicationconfigcheck "github.com/soulcodex/valado/internal/application/configcheck"
	applicationexplain "github.com/soulcodex/valado/internal/application/explain"
	applicationlocalhooks "github.com/soulcodex/valado/internal/application/localhooks"
	applicationpolicydiff "github.com/soulcodex/valado/internal/application/policydiff"
	applicationanalysisport "github.com/soulcodex/valado/internal/application/port"
	"github.com/soulcodex/valado/internal/pkg/buildversion"
)

type guardAdapter interface {
	applicationanalysisport.Adapter
	applicationchangeguard.ContextObserver
	applicationchangeguard.ControlInspector
}

type selectionFactory struct {
	ctx         context.Context
	goConsumers adaptercli.SelectionConsumers
	version     buildversion.Version
}

func (f selectionFactory) Select(
	selection applicationanalysisport.AnalysisSelection,
	subjectRoots []string,
) (adaptercli.SelectionConsumers, error) {
	switch selection.Language() {
	case applicationanalysisport.AnalysisLanguageGo:
		return f.goConsumers, nil
	case applicationanalysisport.AnalysisLanguageTypeScript:
		adapter, err := typeScriptAdapter(f.ctx, f.version, selection, subjectRoots)
		if err != nil {
			return adaptercli.SelectionConsumers{}, err
		}
		return selectionConsumers(adapter)
	default:
		return adaptercli.SelectionConsumers{}, fmt.Errorf("unsupported analysis language")
	}
}

func selectionConsumers(adapter guardAdapter) (adaptercli.SelectionConsumers, error) {
	checker, err := applicationconfigcheck.New(applicationconfigcheck.Dependencies{
		Targets:   adaptertarget.ConfigResolver{},
		Manifests: adaptermanifest.ConfigCompiler{},
		Adapter:   adapter,
	})
	if err != nil {
		return adaptercli.SelectionConsumers{}, err
	}
	dependencyCheck, err := applicationcheck.New(applicationcheck.Dependencies{
		Targets:   adaptertarget.ConfigResolver{},
		Manifests: adaptermanifest.ConfigCompiler{},
		Adapter:   adapter,
	})
	if err != nil {
		return adaptercli.SelectionConsumers{}, err
	}
	policyDiff, err := applicationpolicydiff.New(applicationpolicydiff.Dependencies{Checks: checker})
	if err != nil {
		return adaptercli.SelectionConsumers{}, err
	}
	findingExplain, err := applicationexplain.New(applicationexplain.Dependencies{Check: dependencyCheck})
	if err != nil {
		return adaptercli.SelectionConsumers{}, err
	}
	guard, err := applicationchangeguard.New(applicationchangeguard.Dependencies{
		Snapshots:    adaptergitrevision.Snapshotter{},
		Context:      adapter,
		Controls:     adapter,
		ConfigChecks: checker,
		Checks:       dependencyCheck,
		Targets:      adaptertarget.ConfigResolver{},
		Manifests:    adaptermanifest.ConfigCompiler{},
	})
	if err != nil {
		return adaptercli.SelectionConsumers{}, err
	}
	expected := applicationchangeguard.ExpectedContext{}
	if provider, ok := adapter.(interface {
		ExpectedContext() (applicationchangeguard.ExpectedContext, error)
	}); ok {
		expected, err = provider.ExpectedContext()
		if err != nil {
			return adaptercli.SelectionConsumers{}, err
		}
	}
	return adaptercli.SelectionConsumers{
		ConfigCheck: checker,
		Check:       dependencyCheck,
		PolicyDiff:  policyDiff,
		Explain:     findingExplain,
		Guard:       guard,
		Expected:    expected,
	}, nil
}

func (f selectionFactory) SelectHooks(
	selection applicationanalysisport.AnalysisSelection,
	subjectRoots []string,
) (applicationlocalhooks.Selected, error) {
	switch selection.Language() {
	case applicationanalysisport.AnalysisLanguageGo:
		return applicationlocalhooks.Selected{
			Context:      adaptergoanalysis.Adapter{},
			ConfigChecks: f.goConsumers.ConfigCheck,
			Submission:   f.goConsumers.Guard,
		}, nil
	case applicationanalysisport.AnalysisLanguageTypeScript:
		adapter, err := typeScriptAdapter(f.ctx, f.version, selection, subjectRoots)
		if err != nil {
			return applicationlocalhooks.Selected{}, err
		}
		consumers, err := selectionConsumers(adapter)
		if err != nil {
			return applicationlocalhooks.Selected{}, err
		}
		return applicationlocalhooks.Selected{
			Context:      adapter,
			ConfigChecks: consumers.ConfigCheck,
			Submission:   consumers.Guard,
		}, nil
	default:
		return applicationlocalhooks.Selected{}, applicationlocalhooks.ErrHooksUnsupported
	}
}

var (
	_ adaptercli.SelectionFactory    = selectionFactory{}
	_ applicationlocalhooks.Selector = selectionFactory{}
)
