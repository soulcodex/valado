package target

import (
	"context"
	"errors"

	"github.com/soulcodex/valado/internal/application/configcheck"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	"github.com/soulcodex/valado/internal/domain/policy"
)

// ConfigResolver adapts read-target resolution to the configuration-check
// application port.
type ConfigResolver struct{}

func (ConfigResolver) ResolveRead(
	ctx context.Context,
	request configcheck.TargetRequest,
) (policy.RepositoryTarget, *configcheck.Failure) {
	target, err := ReadTarget(ctx, Request{Root: request.Root, Config: request.Config})
	if err == nil {
		return target, nil
	}
	var failure *Failure
	if !errors.As(err, &failure) {
		value := configcheck.NewFailure(
			configcheck.FailureIncomplete,
			safeTargetCode("target-unavailable", "target-unavailable"),
			policy.LogicalPath{},
			0,
			0,
		)
		return policy.RepositoryTarget{}, &value
	}
	class := configcheck.FailureIncomplete
	switch failure.Class() {
	case ClassInvalidPolicy:
		class = configcheck.FailureInvalidPolicy
	case ClassInvalidInvocation:
		class = configcheck.FailureInvalidInvocation
	}
	value := configcheck.NewFailure(
		class,
		safeTargetCode(failure.Code(), "target-unavailable"),
		policy.LogicalPath{},
		0,
		0,
	)
	return policy.RepositoryTarget{}, &value
}

func safeTargetCode(value, fallback string) domainanalysis.Code {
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
