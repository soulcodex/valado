package target

import (
	"context"

	"github.com/soulcodex/valado/internal/application/port"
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
	if err != nil {
		return policy.RepositoryTarget{}, portFailure(err, "target-unavailable")
	}
	return target, nil
}
