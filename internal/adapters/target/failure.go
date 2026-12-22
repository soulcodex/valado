package target

import (
	"errors"

	applicationpolicy "github.com/soulcodex/valado/internal/application/port"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

func portFailure(err error, fallback string) *applicationpolicy.Failure {
	var failure *Failure
	if !errors.As(err, &failure) {
		value := applicationpolicy.NewFailure(
			applicationpolicy.FailureIncomplete,
			safeTargetCode(fallback, "target-unavailable"),
			domainpolicy.LogicalPath{},
			0,
			0,
		)
		return &value
	}
	class := applicationpolicy.FailureIncomplete
	switch failure.Class() {
	case ClassInvalidPolicy:
		class = applicationpolicy.FailureInvalidPolicy
	case ClassInvalidInvocation:
		class = applicationpolicy.FailureInvalidInvocation
	}
	value := applicationpolicy.NewFailure(
		class,
		safeTargetCode(failure.Code(), fallback),
		domainpolicy.LogicalPath{},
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
