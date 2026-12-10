package localhooks

import (
	"context"
	"errors"
	"time"

	"github.com/soulcodex/valado/internal/application/changeguard"
	"github.com/soulcodex/valado/internal/application/port"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
)

func (h *Hooks) initialExpected(
	ctx context.Context,
	root string,
	selection port.AnalysisSelection,
	selected Selected,
) (changeguard.ExpectedContext, error) {
	if selection.Language() == port.AnalysisLanguageGo {
		observed, err := selected.Context.ObserveContext(ctx, root, root)
		if err != nil {
			return changeguard.ExpectedContext{}, err
		}
		return observed.Expected(), nil
	}
	return changeguard.NewTypeScriptExpectedContext(changeguard.TypeScriptContext{
		Protocol: changeguard.TypeScriptProtocol,
		Profile:  changeguard.TypeScriptProfile,
		Projects: selection.Projects(),
	})
}

func (h *Hooks) validateBaseline(
	ctx context.Context,
	request changeguard.Request,
	selected Selected,
	initial changeguard.ExpectedContext,
) (changeguard.ExpectedContext, error) {
	pair, err := h.snapshots.Snapshots(ctx, changeguard.SnapshotRequest{
		Root:      request.Root(),
		Base:      request.Base(),
		Candidate: "HEAD",
	})
	if err != nil {
		return changeguard.ExpectedContext{}, baselineFailure(err)
	}
	if pair.Cleanup != nil {
		defer pair.Cleanup()
	}
	validation, err := selected.ConfigChecks.ValidateAt(ctx, port.Request{
		Root:   pair.Base.Directory,
		Config: request.Config(),
	}, time.Now())
	if err != nil || validation.Result().State() != domainanalysis.StatePass {
		return changeguard.ExpectedContext{}, ErrBaselineInvalid
	}
	expected := initial
	if initial.Language() == changeguard.ContextLanguageTypeScript {
		observed, err := selected.Context.ObserveContext(ctx, pair.Base.Directory, pair.Base.Directory)
		if err != nil {
			return changeguard.ExpectedContext{}, ErrBaselineInvalid
		}
		expected = observed.Expected()
	}
	if pair.Verify != nil {
		if err := pair.Verify(); err != nil {
			return changeguard.ExpectedContext{}, ErrBaselineInvalid
		}
	}
	return expected, nil
}

func receiptSelection(context changeguard.ExpectedContext) (port.AnalysisSelection, error) {
	switch context.Language() {
	case changeguard.ContextLanguageGo:
		return port.NewAnalysisSelection(port.AnalysisLanguageGo, nil)
	case changeguard.ContextLanguageTypeScript:
		typeScript, ok := context.TypeScript()
		if !ok {
			return port.AnalysisSelection{}, ErrInstallationInvalid
		}
		return port.NewAnalysisSelection(port.AnalysisLanguageTypeScript, typeScript.Projects)
	default:
		return port.AnalysisSelection{}, ErrInstallationInvalid
	}
}

func baselineFailure(err error) error {
	if errors.Is(err, changeguard.ErrInvalidInvocation) {
		return ErrInvalidInvocation
	}
	return ErrBaselineInvalid
}
