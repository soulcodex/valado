package configcheck

import (
	"github.com/soulcodex/valado/internal/application/port"
)

// Request identifies the optional repository root and config override for one
// configuration check.
type Request = port.Request

// TargetRequest is the resolved read-target request accepted by TargetResolver.
type TargetRequest = port.TargetRequest

// FailureClass identifies how a safe adapter failure participates in a result
// or invocation outcome.
type FailureClass = port.FailureClass

const (
	FailureIncomplete        = port.FailureIncomplete
	FailureInvalidPolicy     = port.FailureInvalidPolicy
	FailureInvalidInvocation = port.FailureInvalidInvocation
)

// Failure carries only safe stable failure data across an adapter boundary.
type Failure = port.Failure

// TargetResolver resolves a contained read target.
type TargetResolver = port.TargetResolver

// ManifestCompiler compiles a resolved target.
type ManifestCompiler = port.ManifestCompiler

// ErrInvalidInvocation reports a target invocation that cannot be represented
// as a policy result.
var ErrInvalidInvocation = port.ErrInvalidInvocation
