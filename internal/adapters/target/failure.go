package target

import (
	"errors"

	"github.com/soulcodex/valado/internal/application/port"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	"github.com/soulcodex/valado/internal/domain/policy"
)

func portFailure(err error, fallback string) *port.Failure {
	var failure *Failure
	if !errors.As(err, &failure) {
		value := port.NewFailure(
			port.FailureIncomplete,
			safeTargetCode(fallback, "target-unavailable"),
			policy.LogicalPath{},
			0,
			0,
		)
		return &value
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
		safeTargetCode(failure.Code(), fallback),
		policy.LogicalPath{},
		0,
		0,
	)
	return &value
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
