package changeguard

import "errors"

var ErrInvalidEvidence = errors.New("invalid change evidence")

type Classification string

const (
	Implementation Classification = "implementation"
	PolicyProposal Classification = "policy-proposal"
	ControlChange  Classification = "control-change"
	MixedChange    Classification = "mixed-change"
	Unknown        Classification = "unknown"
)

type Change struct {
	semantic   bool
	otherPaths int
	controls   int
}

func NewChange(semantic bool, otherPaths, controlChanges int) Change {
	return Change{semantic: semantic, otherPaths: otherPaths, controls: controlChanges}
}

func (c Change) Classification() Classification {
	if c.semantic {
		if c.otherPaths > 0 {
			return MixedChange
		}
		return PolicyProposal
	}
	if c.controls > 0 {
		return ControlChange
	}
	return Implementation
}
