package localhooks

import (
	"github.com/soulcodex/valado/internal/application/changeguard"
	"github.com/soulcodex/valado/internal/application/port"
)

// SetupRequest identifies one explicit existing-policy hook enrollment.
type SetupRequest struct {
	Root      string
	Base      string
	Config    string
	Controls  []string
	Selection port.AnalysisSelection
}

// RemovalRequest identifies one managed hook removal.
type RemovalRequest struct {
	Root string
}

// CheckRequest is the generated Git hook's runtime invocation.
type CheckRequest struct {
	Root   string
	Digest string
}

// PreparedSetup is immutable trusted data validated before consent and before
// any write.
type PreparedSetup struct {
	layout  Layout
	receipt Receipt
	already bool
}

// Base returns the selected frozen baseline commit.
func (p PreparedSetup) Base() string { return p.receipt.Base }

// Policy returns the selected repository-relative policy path.
func (p PreparedSetup) Policy() string { return p.receipt.Policy }

// Controls returns a copy of the explicit trusted controls.
func (p PreparedSetup) Controls() []string { return append([]string{}, p.receipt.Controls...) }

// Context returns the frozen trusted native context.
func (p PreparedSetup) Context() changeguard.ExpectedContext { return p.receipt.Context }

// AlreadyInstalled reports an identical unchanged installation that needs no
// consent or write.
func (p PreparedSetup) AlreadyInstalled() bool { return p.already }

// SetupState is the completed setup outcome.
type SetupState string

const (
	SetupInstalled        SetupState = "installed"
	SetupAlreadyInstalled SetupState = "already-installed"
)

// SetupResult is one completed setup outcome.
type SetupResult struct {
	state   SetupState
	receipt Receipt
}

// State returns the completed setup state.
func (r SetupResult) State() SetupState { return r.state }

// Base returns the frozen baseline commit.
func (r SetupResult) Base() string { return r.receipt.Base }

// Policy returns the repository-relative policy path.
func (r SetupResult) Policy() string { return r.receipt.Policy }

// Controls returns the explicit trusted controls.
func (r SetupResult) Controls() []string { return append([]string{}, r.receipt.Controls...) }

// Context returns the frozen native context.
func (r SetupResult) Context() changeguard.ExpectedContext { return r.receipt.Context }

// PreparedRemoval is immutable trusted data validated before consent and before
// any removal.
type PreparedRemoval struct {
	layout  Layout
	receipt Receipt
	absent  bool
}

// NothingToRemove reports an idempotent absent-pair outcome.
func (p PreparedRemoval) NothingToRemove() bool { return p.absent }

// RemovalState is the completed removal outcome.
type RemovalState string

const (
	RemovalRemoved RemovalState = "removed"
	RemovalNothing RemovalState = "nothing-to-remove"
)

// RemovalResult is one completed removal outcome.
type RemovalResult struct {
	state RemovalState
}

// State returns the completed removal state.
func (r RemovalResult) State() RemovalState { return r.state }

// CheckResult carries the shared typed guard result for local submission.
type CheckResult struct {
	result changeguard.Result
}

// Guard returns the complete typed guard result for existing rendering.
func (r CheckResult) Guard() changeguard.Result { return r.result }

// Permitted reports the domain-owned local submission decision.
func (r CheckResult) Permitted() bool { return r.result.LocalSubmissionPermitted() }
