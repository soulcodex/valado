package localhooks

import (
	"context"
	"errors"
	"time"

	applicationchangeguard "github.com/soulcodex/valado/internal/application/changeguard"
	applicationconfigcheck "github.com/soulcodex/valado/internal/application/configcheck"
	applicationpolicy "github.com/soulcodex/valado/internal/application/port"
)

var (
	ErrInvalidInvocation     = errors.New("invalid hooks invocation")
	ErrHooksUnavailable      = errors.New("native hooks configuration is unavailable")
	ErrHooksUnsupported      = errors.New("managed hooks location is unsupported")
	ErrBaselineInvalid       = errors.New("trusted hook baseline is invalid")
	ErrInstallationChanged   = errors.New("managed hook installation is changed or ambiguous")
	ErrInstallationInvalid   = errors.New("managed hook installation is invalid")
	ErrInstallationFailed    = errors.New("managed hook installation operation failed")
	ErrExecutableUnavailable = errors.New("running executable cannot be bound")
	ErrCheckFailed           = errors.New("managed hook check failed")
)

// Layout is the read-only native Git hook context discovered for one worktree.
type Layout struct {
	Root                string
	CommonDirectory     string
	HooksDirectory      string
	DefaultHooks        bool
	HooksPathConfigured bool
	ConfiguredPreCommit bool
	HooksDirectoryKind  string
	PreCommitKind       string
	ReceiptKind         string
}

type InstallationState string

const (
	InstallationAbsent  InstallationState = "absent"
	InstallationOwned   InstallationState = "owned"
	InstallationChanged InstallationState = "changed"
)

// Installation is the observed owned-file state. Receipt and Digest are set
// only for an exact unchanged owned installation.
type Installation struct {
	State   InstallationState
	Receipt Receipt
	Digest  string
}

// Repository discovers native Git hook context without executing hooks.
type Repository interface {
	Discover(context.Context, string) (Layout, error)
}

// Store owns the strict receipt and launcher lifecycle inside the discovered
// hooks directory.
type Store interface {
	Inspect(context.Context, Layout) (Installation, error)
	Install(context.Context, Layout, Receipt) (bool, error)
	Remove(context.Context, Layout, Receipt) (bool, error)
}

// Executable resolves the currently invoking Valado executable.
type Executable interface {
	Resolve() (string, error)
}

// BaselineChecker validates the selected policy in a committed snapshot.
type BaselineChecker interface {
	ValidateAt(context.Context, applicationpolicy.Request, time.Time) (applicationconfigcheck.Validation, error)
}

// Submission runs the shared typed guard for the local staged snapshot.
type Submission interface {
	Guard(context.Context, applicationchangeguard.Request) (applicationchangeguard.Result, error)
}

// Selected binds one analysis selection to its own observation, baseline
// validation and guard submission.
type Selected struct {
	Context      applicationchangeguard.ContextObserver
	ConfigChecks BaselineChecker
	Submission   Submission
}

type Selector interface {
	SelectHooks(applicationpolicy.AnalysisSelection, []string) (Selected, error)
}
