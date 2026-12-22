package manifest

import (
	"fmt"

	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

// Diagnostic describes one policy compilation problem in logical config terms.
// Provenance is always the repository-relative config path. It never contains a
// host path. Line and Column are one-based when known.
type Diagnostic struct {
	Code       string
	Message    string
	Provenance domainpolicy.LogicalPath
	Line       int
	Column     int
}

// Failure is a path-safe manifest compilation failure.
type Failure struct {
	diagnostic Diagnostic
	cause      error
}

// Diagnostic returns the safe, structured problem description.
func (f *Failure) Diagnostic() Diagnostic { return f.diagnostic }

// Error returns path-safe text suitable for user rendering.
func (f *Failure) Error() string {
	provenance := f.diagnostic.Provenance.String()
	if provenance == "" {
		provenance = "manifest"
	}
	if f.diagnostic.Line > 0 {
		return fmt.Sprintf("%s:%d:%d: %s",
			provenance, f.diagnostic.Line, f.diagnostic.Column, f.diagnostic.Message)
	}
	return fmt.Sprintf("%s: %s", provenance, f.diagnostic.Message)
}

// Unwrap returns the underlying cause for programmatic inspection.
func (f *Failure) Unwrap() error { return f.cause }
