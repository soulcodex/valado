package configcheck

import (
	"context"

	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	"github.com/soulcodex/valado/internal/domain/policy"
)

// Request identifies the optional repository root and config override for one
// configuration check.
type Request struct {
	Root   string
	Config string
}

// TargetRequest is the resolved read-target request accepted by TargetResolver.
type TargetRequest = Request

// FailureClass identifies how a safe adapter failure participates in a result
// or invocation outcome.
type FailureClass string

const (
	FailureIncomplete        FailureClass = "incomplete"
	FailureInvalidPolicy     FailureClass = "invalid-policy"
	FailureInvalidInvocation FailureClass = "invalid-invocation"
)

// Failure carries only safe stable failure data across an adapter boundary.
// Adapter messages, causes, and raw external text never cross inward.
type Failure struct {
	class      FailureClass
	code       domainanalysis.Code
	configPath policy.LogicalPath
	line       int
	column     int
}

// NewFailure constructs a safe adapter failure from a validated code and
// optional logical config provenance.
func NewFailure(
	class FailureClass,
	code domainanalysis.Code,
	configPath policy.LogicalPath,
	line, column int,
) Failure {
	return Failure{
		class:      class,
		code:       code,
		configPath: configPath,
		line:       line,
		column:     column,
	}
}

// TargetResolver resolves a contained read target without exposing target
// adapter failures.
type TargetResolver interface {
	ResolveRead(context.Context, TargetRequest) (policy.RepositoryTarget, *Failure)
}

// ManifestCompiler compiles a resolved target without exposing manifest adapter
// failures or messages.
type ManifestCompiler interface {
	Compile(context.Context, policy.RepositoryTarget) (policy.PolicyPlan, *Failure)
}
