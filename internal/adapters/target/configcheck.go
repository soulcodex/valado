package target

import (
	"context"
	"errors"

	"github.com/soulcodex/valado/internal/application/port"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	"github.com/soulcodex/valado/internal/domain/policy"
)

// ConfigResolver adapts read-target resolution to the shared read application
// port.
type ConfigResolver struct{}

func (ConfigResolver) ResolveRead(
	ctx context.Context,
	request port.TargetRequest,
) (policy.RepositoryTarget, *port.Failure) {
	target, err := ReadTarget(ctx, Request{Root: request.Root, Config: request.Config})
	if err == nil {
		return target, nil
	}
	var failure *Failure
	if !errors.As(err, &failure) {
		value := port.NewFailure(
			port.FailureIncomplete,
			safeTargetCode("target-unavailable", "target-unavailable"),
			policy.LogicalPath{},
			0,
			0,
		)
		return policy.RepositoryTarget{}, &value
	}
	class := port.FailureIncomplete
	switch failure.Class() {
	case ClassInvalidPolicy:
		class = port.FailureInvalidPolicy
	case ClassInvalidInvocation:
		class = port.FailureInvalidInvocation
	}
	value := port.NewFailure(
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
