package target

import (
	"context"

	applicationpolicy "github.com/soulcodex/valado/internal/application/port"
	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

// ConfigResolver adapts read-target resolution to the shared read application
// port.
type ConfigResolver struct{}

func (ConfigResolver) ResolveRead(
	ctx context.Context,
	request applicationpolicy.TargetRequest,
) (domainpolicy.RepositoryTarget, *applicationpolicy.Failure) {
	target, err := ReadTarget(ctx, Request{Root: request.Root, Config: request.Config})
	if err != nil {
		return domainpolicy.RepositoryTarget{}, portFailure(err, "target-unavailable")
	}
	return target, nil
}
