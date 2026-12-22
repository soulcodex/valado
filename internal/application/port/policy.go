package port

import (
	"context"
	"errors"
	"time"

	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

// ErrInvalidInvocation reports a command invocation that cannot be represented
// as a policy result.
var ErrInvalidInvocation = errors.New("invalid invocation")

// Request identifies the optional repository root and config override for one
// read-target command.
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
	configPath domainpolicy.LogicalPath
	line       int
	column     int
}

// NewFailure constructs a safe adapter failure from a validated code and
// optional logical config provenance.
func NewFailure(
	class FailureClass,
	code domainanalysis.Code,
	configPath domainpolicy.LogicalPath,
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

// Class reports how the failure participates in the result state.
func (f Failure) Class() FailureClass { return f.class }

// Code returns the stable safe failure code.
func (f Failure) Code() domainanalysis.Code { return f.code }

// ConfigPath returns the repository-relative config provenance when known.
func (f Failure) ConfigPath() domainpolicy.LogicalPath { return f.configPath }

// Line returns the one-based logical config line when known.
func (f Failure) Line() int { return f.line }

// Column returns the one-based logical config column when known.
func (f Failure) Column() int { return f.column }

// TargetResolver resolves a contained read target without exposing target
// adapter failures.
type TargetResolver interface {
	ResolveRead(context.Context, TargetRequest) (domainpolicy.RepositoryTarget, *Failure)
}

// PolicyCreator resolves a contained create target and exclusively writes its
// policy file without exposing target adapter failures.
type PolicyCreator interface {
	Create(context.Context, TargetRequest, []byte) (domainpolicy.RepositoryTarget, *Failure)
}

// ManifestCompiler compiles a resolved target at one explicit evaluation
// instant without exposing manifest adapter failures or messages.
type ManifestCompiler interface {
	Compile(context.Context, domainpolicy.RepositoryTarget, time.Time) (domainpolicy.PolicyPlan, *Failure)
}
