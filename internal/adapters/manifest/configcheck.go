package manifest

import (
	"context"
	"errors"
	"time"

	applicationpolicy "github.com/soulcodex/valado/internal/application/port"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

// ConfigCompiler adapts strict manifest compilation to the shared read
// application port.
type ConfigCompiler struct{}

func (ConfigCompiler) Compile(
	ctx context.Context,
	target domainpolicy.RepositoryTarget,
	at time.Time,
) (domainpolicy.PolicyPlan, *applicationpolicy.Failure) {
	plan, err := Compile(ctx, target, at)
	if err == nil {
		return plan, nil
	}
	var failure *Failure
	if !errors.As(err, &failure) {
		value := applicationpolicy.NewFailure(
			applicationpolicy.FailureIncomplete,
			safeManifestCode("manifest-unavailable", "manifest-unavailable"),
			target.ConfigProvenance(),
			0,
			0,
		)
		return domainpolicy.PolicyPlan{}, &value
	}
	diagnostic := failure.Diagnostic()
	class := applicationpolicy.FailureInvalidPolicy
	switch diagnostic.Code {
	case "cancelled", "schema-unavailable":
		class = applicationpolicy.FailureIncomplete
	}
	value := applicationpolicy.NewFailure(
		class,
		safeManifestCode(diagnostic.Code, "manifest-unavailable"),
		diagnostic.Provenance,
		diagnostic.Line,
		diagnostic.Column,
	)
	return domainpolicy.PolicyPlan{}, &value
}

func safeManifestCode(value, fallback string) domainanalysis.Code {
	code, err := domainanalysis.NewCode(value)
	if err == nil {
		return code
	}
	safe, err := domainanalysis.NewCode(fallback)
	if err != nil {
		return domainanalysis.Code{}
	}
	return safe
}
