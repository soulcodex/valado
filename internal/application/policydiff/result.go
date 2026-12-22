package policydiff

import (
	"fmt"
	"sort"

	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

// Side identifies which compared root produced a finding.
type Side string

const (
	SideBase      Side = "base"
	SideCandidate Side = "candidate"
)

// Action identifies how a semantic entity changed.
type Action string

const (
	ActionAdded   Action = "added"
	ActionRemoved Action = "removed"
	ActionChanged Action = "changed"
)

// EntityType identifies the canonical policy entity that changed.
type EntityType string

const (
	EntityLimits     EntityType = "limits"
	EntityContexts   EntityType = "contexts"
	EntityComponent  EntityType = "component"
	EntityRule       EntityType = "rule"
	EntityAllowEntry EntityType = "allow-entry"
	EntityCapability EntityType = "capability"
	EntityException  EntityType = "exception"
)

// Fragment carries the safe semantic shape of one side of a change. Exactly one
// field is set, matching the change entity type.
type Fragment struct {
	Component  *ComponentFragment
	Rule       *RuleFragment
	AllowEntry *AllowEntryFragment
	Capability *CapabilityFragment
	Exception  *ExceptionFragment
	Contexts   *ContextsFragment
	Limits     *LimitsFragment
}

type ComponentFragment struct {
	Name    string
	Paths   []string
	Imports *ImportFragment
}

type ImportFragment struct {
	Exact string
}

type RuleFragment struct {
	From string
	Kind string
}

type AllowEntryFragment struct {
	Target     *TargetFragment
	Capability string
	Kind       string
}

type TargetFragment struct {
	Same          string
	Component     string
	AllFirstParty bool
}

type CapabilityFragment struct {
	Name          string
	Target        string
	Package       string
	Functions     []string
	ReasonHash    string
	OwnerHash     string
	ReferenceHash string
}

type ExceptionFragment struct {
	ID            string
	Source        string
	Dependency    string
	ReasonHash    string
	OwnerHash     string
	ReferenceHash string
	ExpiresOn     string
}

type ContextsFragment struct {
	Mode   string
	Values []string
}

type LimitsFragment struct {
	MaxFindings int
}

// Change records one deterministic semantic difference.
type Change struct {
	Action   Action
	Entity   EntityType
	Identity string
	Before   *Fragment
	After    *Fragment
}

// Location is safe repository-relative finding provenance.
type Location struct {
	Path   domainpolicy.LogicalPath
	Line   int
	Column int
}

// Finding is one safe non-pass finding attributed to one compared side.
type Finding struct {
	Side     Side
	State    domainanalysis.ResultState
	Code     domainanalysis.Code
	Message  domainanalysis.Message
	Location *Location
}

// Summary carries the exact semantic change count and bounded-output state.
type Summary struct {
	changes   int
	truncated bool
}

// Changes returns the exact number of semantic changes before bounding.
func (s Summary) Changes() int { return s.changes }

// Truncated reports whether the retained change prefix omits changes.
func (s Summary) Truncated() bool { return s.truncated }

// ResultInput describes one completed PolicyDiffResult envelope.
type ResultInput struct {
	State         domainanalysis.ResultState
	BaseHash      domainpolicy.PolicyHash
	CandidateHash domainpolicy.PolicyHash
	Equivalent    *bool
	Changes       []Change
	ChangeCount   int
	Findings      []Finding
}

// Result is the typed PolicyDiffResult envelope. Equivalent is present only
// when both sides completed validation and comparison.
type Result struct {
	state         domainanalysis.ResultState
	baseHash      domainpolicy.PolicyHash
	candidateHash domainpolicy.PolicyHash
	equivalent    *bool
	summary       Summary
	changes       []Change
	findings      []Finding
}

// NewResult constructs a validated policy-diff result.
func NewResult(input ResultInput) (Result, error) {
	switch input.State {
	case domainanalysis.StatePass, domainanalysis.StateIncomplete, domainanalysis.StateInvalidPolicy:
	default:
		return Result{}, fmt.Errorf("policy diff result state %q is not supported", input.State)
	}
	if input.ChangeCount < len(input.Changes) {
		return Result{}, fmt.Errorf("policy diff change count is smaller than retained changes")
	}
	changes := CloneChanges(input.Changes)
	if err := validateChanges(changes); err != nil {
		return Result{}, err
	}
	findings := cloneFindings(input.Findings)
	if err := validateFindings(findings); err != nil {
		return Result{}, err
	}

	result := Result{
		state:         input.State,
		baseHash:      input.BaseHash,
		candidateHash: input.CandidateHash,
		summary: Summary{
			changes:   input.ChangeCount,
			truncated: input.ChangeCount > len(changes),
		},
		changes:  changes,
		findings: findings,
	}
	if input.State != domainanalysis.StatePass {
		if input.Equivalent != nil {
			return Result{}, fmt.Errorf("non-pass policy diff must not claim equivalence")
		}
		if input.ChangeCount != 0 || len(changes) != 0 {
			return Result{}, fmt.Errorf("non-pass policy diff must not claim semantic changes")
		}
		if len(findings) == 0 {
			return Result{}, fmt.Errorf("non-pass policy diff must carry a finding")
		}
		return result, nil
	}

	if input.Equivalent == nil {
		return Result{}, fmt.Errorf("pass policy diff must set equivalence")
	}
	if input.BaseHash.IsZero() || input.CandidateHash.IsZero() {
		return Result{}, fmt.Errorf("pass policy diff must carry both policy hashes")
	}
	if len(findings) != 0 {
		return Result{}, fmt.Errorf("pass policy diff must not carry findings")
	}
	if *input.Equivalent && input.ChangeCount != 0 {
		return Result{}, fmt.Errorf("equivalent policy diff must not report changes")
	}
	if !*input.Equivalent && input.ChangeCount == 0 {
		return Result{}, fmt.Errorf("non-equivalent policy diff must report at least one change")
	}
	equivalent := *input.Equivalent
	result.equivalent = &equivalent
	sort.Slice(result.changes, func(i, j int) bool {
		return changeLess(result.changes[i], result.changes[j])
	})
	return result, nil
}

func (r Result) State() domainanalysis.ResultState { return r.state }

// Equivalent reports semantic equality only for a completed comparison.
func (r Result) Equivalent() (bool, bool) {
	if r.equivalent == nil {
		return false, false
	}
	return *r.equivalent, true
}

func (r Result) BasePolicyHash() (domainpolicy.PolicyHash, bool) {
	return r.baseHash, !r.baseHash.IsZero()
}

func (r Result) CandidatePolicyHash() (domainpolicy.PolicyHash, bool) {
	return r.candidateHash, !r.candidateHash.IsZero()
}

func (r Result) Summary() Summary { return r.summary }

func (r Result) Changes() []Change { return CloneChanges(r.changes) }

func (r Result) Findings() []Finding { return cloneFindings(r.findings) }
