package policydiff

import (
	"fmt"
	"sort"

	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	"github.com/soulcodex/valado/internal/domain/policy"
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
	From     string
	Priority int
	Kind     string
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
	Path   policy.LogicalPath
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
	BaseHash      policy.PolicyHash
	CandidateHash policy.PolicyHash
	Equivalent    *bool
	Changes       []Change
	ChangeCount   int
	Findings      []Finding
}

// Result is the typed PolicyDiffResult envelope. Equivalent is present only
// when both sides completed validation and comparison.
type Result struct {
	state         domainanalysis.ResultState
	baseHash      policy.PolicyHash
	candidateHash policy.PolicyHash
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
	changes := cloneChanges(input.Changes)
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

func (r Result) BasePolicyHash() (policy.PolicyHash, bool) {
	return r.baseHash, !r.baseHash.IsZero()
}

func (r Result) CandidatePolicyHash() (policy.PolicyHash, bool) {
	return r.candidateHash, !r.candidateHash.IsZero()
}

func (r Result) Summary() Summary { return r.summary }

func (r Result) Changes() []Change { return cloneChanges(r.changes) }

func (r Result) Findings() []Finding { return cloneFindings(r.findings) }

func validateChanges(changes []Change) error {
	for _, change := range changes {
		switch change.Action {
		case ActionAdded, ActionRemoved, ActionChanged:
		default:
			return fmt.Errorf("unsupported change action %q", change.Action)
		}
		if change.Identity == "" {
			return fmt.Errorf("change identity must not be empty")
		}
		if err := validateFragment(change.Entity, change.Before); err != nil {
			return fmt.Errorf("change %q before: %w", change.Identity, err)
		}
		if err := validateFragment(change.Entity, change.After); err != nil {
			return fmt.Errorf("change %q after: %w", change.Identity, err)
		}
		switch change.Action {
		case ActionAdded:
			if change.Before != nil || change.After == nil {
				return fmt.Errorf("added change %q must carry only an after fragment", change.Identity)
			}
		case ActionRemoved:
			if change.Before == nil || change.After != nil {
				return fmt.Errorf("removed change %q must carry only a before fragment", change.Identity)
			}
		case ActionChanged:
			if change.Before == nil || change.After == nil {
				return fmt.Errorf("changed change %q must carry before and after fragments", change.Identity)
			}
		}
	}
	return nil
}

func validateFragment(entity EntityType, fragment *Fragment) error {
	if fragment == nil {
		return nil
	}
	fields := 0
	if fragment.Component != nil {
		fields++
	}
	if fragment.Rule != nil {
		fields++
	}
	if fragment.AllowEntry != nil {
		fields++
	}
	if fragment.Capability != nil {
		fields++
	}
	if fragment.Exception != nil {
		fields++
	}
	if fragment.Contexts != nil {
		fields++
	}
	if fragment.Limits != nil {
		fields++
	}
	if fields != 1 || !fragmentMatchesEntity(entity, fragment) {
		return fmt.Errorf("fragment does not match entity %q", entity)
	}
	return nil
}

func fragmentMatchesEntity(entity EntityType, fragment *Fragment) bool {
	switch entity {
	case EntityComponent:
		return fragment.Component != nil
	case EntityRule:
		return fragment.Rule != nil
	case EntityAllowEntry:
		return fragment.AllowEntry != nil
	case EntityCapability:
		return fragment.Capability != nil
	case EntityException:
		return fragment.Exception != nil
	case EntityContexts:
		return fragment.Contexts != nil
	case EntityLimits:
		return fragment.Limits != nil
	default:
		return false
	}
}

func validateFindings(findings []Finding) error {
	for _, finding := range findings {
		if finding.Side != SideBase && finding.Side != SideCandidate {
			return fmt.Errorf("unsupported finding side %q", finding.Side)
		}
		if finding.State != domainanalysis.StateIncomplete &&
			finding.State != domainanalysis.StateInvalidPolicy {
			return fmt.Errorf("policy diff finding state %q is not supported", finding.State)
		}
		if finding.Code.IsZero() || finding.Message.IsZero() {
			return fmt.Errorf("policy diff finding must carry a code and message")
		}
		if finding.Location != nil && finding.Location.Path.IsZero() {
			return fmt.Errorf("policy diff finding location must carry a path")
		}
	}
	sort.Slice(findings, func(i, j int) bool {
		return findingLess(findings[i], findings[j])
	})
	return nil
}

func findingLess(left, right Finding) bool {
	if left.Side != right.Side {
		return left.Side == SideBase
	}
	if left.Code.String() != right.Code.String() {
		return left.Code.String() < right.Code.String()
	}
	leftPath, leftLine, leftColumn := findingLocationKey(left)
	rightPath, rightLine, rightColumn := findingLocationKey(right)
	if leftPath != rightPath {
		return leftPath < rightPath
	}
	if leftLine != rightLine {
		return leftLine < rightLine
	}
	if leftColumn != rightColumn {
		return leftColumn < rightColumn
	}
	return left.Message.String() < right.Message.String()
}

func findingLocationKey(finding Finding) (string, int, int) {
	if finding.Location == nil {
		return "", 0, 0
	}
	return finding.Location.Path.String(), finding.Location.Line, finding.Location.Column
}

func changeLess(left, right Change) bool {
	if entityRank(left.Entity) != entityRank(right.Entity) {
		return entityRank(left.Entity) < entityRank(right.Entity)
	}
	if left.Identity != right.Identity {
		return left.Identity < right.Identity
	}
	return left.Action < right.Action
}

func entityRank(entity EntityType) int {
	switch entity {
	case EntityLimits:
		return 0
	case EntityContexts:
		return 1
	case EntityComponent:
		return 2
	case EntityRule:
		return 3
	case EntityAllowEntry:
		return 4
	case EntityCapability:
		return 5
	case EntityException:
		return 6
	default:
		return 7
	}
}

func cloneChanges(changes []Change) []Change {
	cloned := make([]Change, 0, len(changes))
	for _, change := range changes {
		entry := change
		entry.Before = cloneFragment(change.Before)
		entry.After = cloneFragment(change.After)
		cloned = append(cloned, entry)
	}
	return cloned
}

func cloneFragment(fragment *Fragment) *Fragment {
	if fragment == nil {
		return nil
	}
	cloned := *fragment
	if fragment.Component != nil {
		component := *fragment.Component
		component.Paths = append([]string(nil), fragment.Component.Paths...)
		if fragment.Component.Imports != nil {
			exact := *fragment.Component.Imports
			component.Imports = &exact
		}
		cloned.Component = &component
	}
	if fragment.Rule != nil {
		rule := *fragment.Rule
		cloned.Rule = &rule
	}
	if fragment.AllowEntry != nil {
		allowEntry := *fragment.AllowEntry
		if fragment.AllowEntry.Target != nil {
			target := *fragment.AllowEntry.Target
			allowEntry.Target = &target
		}
		cloned.AllowEntry = &allowEntry
	}
	if fragment.Capability != nil {
		capability := *fragment.Capability
		capability.Functions = append([]string(nil), fragment.Capability.Functions...)
		cloned.Capability = &capability
	}
	if fragment.Exception != nil {
		exception := *fragment.Exception
		cloned.Exception = &exception
	}
	if fragment.Contexts != nil {
		contexts := *fragment.Contexts
		contexts.Values = append([]string(nil), fragment.Contexts.Values...)
		cloned.Contexts = &contexts
	}
	if fragment.Limits != nil {
		limits := *fragment.Limits
		cloned.Limits = &limits
	}
	return &cloned
}

func cloneFindings(findings []Finding) []Finding {
	cloned := make([]Finding, 0, len(findings))
	for _, finding := range findings {
		entry := finding
		if finding.Location != nil {
			location := *finding.Location
			entry.Location = &location
		}
		cloned = append(cloned, entry)
	}
	return cloned
}
