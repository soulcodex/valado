package manifest

import (
	"context"
	"errors"
	"time"

	"github.com/soulcodex/valado/internal/application/configcheck"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	"github.com/soulcodex/valado/internal/domain/policy"
)

// ConfigCompiler adapts strict manifest compilation to the configuration-check
// application port.
type ConfigCompiler struct{}

func (ConfigCompiler) Compile(
	ctx context.Context,
	target policy.RepositoryTarget,
) (policy.PolicyPlan, *configcheck.Failure) {
	plan, err := Compile(ctx, target, time.Now())
	if err == nil {
		return plan, nil
	}
	var failure *Failure
	if !errors.As(err, &failure) {
		value := configcheck.NewFailure(
			configcheck.FailureIncomplete,
			safeManifestCode("manifest-unavailable", "manifest-unavailable"),
			target.ConfigProvenance(),
			0,
			0,
		)
		return policy.PolicyPlan{}, &value
	}
	diagnostic := failure.Diagnostic()
	class := configcheck.FailureInvalidPolicy
	switch diagnostic.Code {
	case "cancelled", "schema-unavailable":
		class = configcheck.FailureIncomplete
	}
	value := configcheck.NewFailure(
		class,
		safeManifestCode(diagnostic.Code, "manifest-unavailable"),
		diagnostic.Provenance,
		diagnostic.Line,
		diagnostic.Column,
	)
	return policy.PolicyPlan{}, &value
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
