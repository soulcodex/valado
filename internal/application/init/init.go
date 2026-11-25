package init

import (
	"context"
	"fmt"

	"github.com/soulcodex/valado/internal/application/port"
	"github.com/soulcodex/valado/internal/domain/policy"
)

const starterSchemaURL = "https://raw.githubusercontent.com/soulcodex/valado/v0.1.0/schemas/valado.schema.json" // x-release-please-version

const starterManifest = "# yaml-language-server: $schema=" + starterSchemaURL + `
apiVersion: valado.soulcodex.link/v1alpha1
components: {}
rules: []
limits:
  max_findings: 100
`

// Dependencies are the application-owned ports consumed by policy initialization.
type Dependencies struct {
	Creator port.PolicyCreator
}

// Init creates one contained starter policy without overwriting an existing
// path.
type Init struct {
	creator port.PolicyCreator
}

// New constructs the policy-initialization use case.
func New(dependencies Dependencies) (*Init, error) {
	if dependencies.Creator == nil {
		return nil, fmt.Errorf("init policy creator must be set")
	}
	return &Init{creator: dependencies.Creator}, nil
}

// Request identifies the optional repository root and config override for one
// policy initialization.
type Request = port.Request

// Result identifies the repository-relative config path that was created.
type Result struct {
	config policy.LogicalPath
}

// Config returns the safe repository-relative path of the created policy file.
func (r Result) Config() policy.LogicalPath { return r.config }

// Run creates the selected starter policy file.
func (i *Init) Run(ctx context.Context, request Request) (Result, error) {
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}
	target, failure := i.creator.Create(ctx, request, []byte(starterManifest))
	if failure != nil {
		if err := ctx.Err(); err != nil {
			return Result{}, err
		}
		return Result{}, fmt.Errorf("create policy file: %w", port.ErrInvalidInvocation)
	}
	return Result{config: target.ConfigProvenance()}, nil
}
