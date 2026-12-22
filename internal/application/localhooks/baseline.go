package localhooks

import (
	"context"
	"errors"
	"time"

	applicationchangeguard "github.com/soulcodex/valado/internal/application/changeguard"
	applicationpolicy "github.com/soulcodex/valado/internal/application/port"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
)

func (h *Hooks) initialExpected(
	ctx context.Context,
	root string,
	selection applicationpolicy.AnalysisSelection,
	selected Selected,
) (applicationchangeguard.ExpectedContext, error) {
	if selection.Language() == applicationpolicy.AnalysisLanguageGo {
		observed, err := selected.Context.ObserveContext(ctx, root, root)
		if err != nil {
			return applicationchangeguard.ExpectedContext{}, err
		}
		return observed.Expected(), nil
	}
	return applicationchangeguard.NewTypeScriptExpectedContext(applicationchangeguard.TypeScriptContext{
		Protocol: applicationchangeguard.TypeScriptProtocol,
		Profile:  applicationchangeguard.TypeScriptProfile,
		Projects: selection.Projects(),
	})
}

func (h *Hooks) validateBaseline(
	ctx context.Context,
	request applicationchangeguard.Request,
	selected Selected,
	initial applicationchangeguard.ExpectedContext,
) (applicationchangeguard.ExpectedContext, error) {
	pair, err := h.snapshots.Snapshots(ctx, applicationchangeguard.SnapshotRequest{
		Root:      request.Root(),
		Base:      request.Base(),
		Candidate: "HEAD",
	})
	if err != nil {
		return applicationchangeguard.ExpectedContext{}, baselineFailure(err)
	}
	if pair.Cleanup != nil {
		defer pair.Cleanup()
	}
	validation, err := selected.ConfigChecks.ValidateAt(ctx, applicationpolicy.Request{
		Root:   pair.Base.Directory,
		Config: request.Config(),
	}, time.Now())
	if err != nil || validation.Result().State() != domainanalysis.StatePass {
		return applicationchangeguard.ExpectedContext{}, ErrBaselineInvalid
	}
	expected := initial
	if initial.Language() == applicationchangeguard.ContextLanguageTypeScript {
		observed, err := selected.Context.ObserveContext(ctx, pair.Base.Directory, pair.Base.Directory)
		if err != nil {
			return applicationchangeguard.ExpectedContext{}, ErrBaselineInvalid
		}
		expected = observed.Expected()
	}
	if pair.Verify != nil {
		if err := pair.Verify(); err != nil {
			return applicationchangeguard.ExpectedContext{}, ErrBaselineInvalid
		}
	}
	return expected, nil
}

func receiptSelection(context applicationchangeguard.ExpectedContext) (applicationpolicy.AnalysisSelection, error) {
	switch context.Language() {
	case applicationchangeguard.ContextLanguageGo:
		return applicationpolicy.NewAnalysisSelection(applicationpolicy.AnalysisLanguageGo, nil)
	case applicationchangeguard.ContextLanguageTypeScript:
		typeScript, ok := context.TypeScript()
		if !ok {
			return applicationpolicy.AnalysisSelection{}, ErrInstallationInvalid
		}
		return applicationpolicy.NewAnalysisSelection(applicationpolicy.AnalysisLanguageTypeScript, typeScript.Projects)
	default:
		return applicationpolicy.AnalysisSelection{}, ErrInstallationInvalid
	}
}

func baselineFailure(err error) error {
	if errors.Is(err, applicationchangeguard.ErrInvalidInvocation) {
		return ErrInvalidInvocation
	}
	return ErrBaselineInvalid
}
