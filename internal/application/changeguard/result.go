package changeguard

import (
	"fmt"
	"sort"

	applicationcheck "github.com/soulcodex/valado/internal/application/check"
	applicationconfigcheck "github.com/soulcodex/valado/internal/application/configcheck"
	applicationpolicydiff "github.com/soulcodex/valado/internal/application/policydiff"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	domainchangeguard "github.com/soulcodex/valado/internal/domain/changeguard"
)

type RevisionKind string

const (
	RevisionCommit RevisionKind = "commit"
	RevisionStaged RevisionKind = "staged"
)

type Revision struct {
	Kind        RevisionKind
	OID         string
	IndexDigest string
}

type PathSet struct {
	Count     int
	Truncated bool
	Paths     []string
}

func (s PathSet) validate() error {
	if s.Count < len(s.Paths) {
		return fmt.Errorf("path count is smaller than retained paths")
	}
	if s.Truncated != (s.Count > len(s.Paths)) {
		return fmt.Errorf("path truncation is inconsistent")
	}
	return nil
}

type PolicyComparison struct {
	Path       string
	Comparable bool
	Equivalent bool
	Count      int
	Truncated  bool
	Changes    []applicationpolicydiff.Change
}

func (p PolicyComparison) validate() error {
	if p.Comparable && p.Equivalent && p.Count != 0 {
		return fmt.Errorf("equivalent policy must not report changes")
	}
	if p.Comparable && !p.Equivalent && p.Count == 0 {
		return fmt.Errorf("non-equivalent policy must report changes")
	}
	if !p.Comparable && (p.Count != 0 || len(p.Changes) != 0) {
		return fmt.Errorf("uncompared policy must not report changes")
	}
	if p.Count < len(p.Changes) {
		return fmt.Errorf("policy change count is smaller than retained changes")
	}
	if p.Truncated != (p.Count > len(p.Changes)) {
		return fmt.Errorf("policy change truncation is inconsistent")
	}
	return nil
}

func (p PolicyComparison) normalized() PolicyComparison {
	changes := append([]applicationpolicydiff.Change{}, p.Changes...)
	sort.SliceStable(changes, func(i, j int) bool {
		left, right := changes[i], changes[j]
		if left.Entity != right.Entity {
			return left.Entity < right.Entity
		}
		if left.Identity != right.Identity {
			return left.Identity < right.Identity
		}
		return left.Action < right.Action
	})
	p.Changes = changes
	return p
}

type Impact struct {
	ConfigAvailable bool
	ConfigState     domainanalysis.ResultState
	ConfigSummary   domainanalysis.ResultSummary
	ConfigFindings  []applicationconfigcheck.Finding
	CheckAvailable  bool
	CheckState      domainanalysis.ResultState
	CheckSummary    domainanalysis.ResultSummary
	CheckFindings   []applicationcheck.Finding
}

type Finding struct {
	State   domainanalysis.ResultState
	Code    domainanalysis.Code
	Message domainanalysis.Message
}

type revisionEvidence struct {
	base      Revision
	candidate Revision
}

type contextEvidence struct {
	expected ExpectedContext
	observed ObservedContext
	verified bool
}

type assessment struct {
	decision     domainchangeguard.Decision
	revisions    revisionEvidence
	context      contextEvidence
	policy       policyEvidence
	controls     controlEvidence
	changedPaths PathSet
}

type Result struct {
	decision        domainchangeguard.Decision
	base            Revision
	candidate       Revision
	expected        ExpectedContext
	observed        ObservedContext
	contextVerified bool
	policy          PolicyComparison
	changedPaths    PathSet
	changedControls PathSet
	impact          Impact
	findings        []Finding
}

func (a assessment) result() (Result, error) {
	if err := a.validateRevisions(); err != nil {
		return Result{}, err
	}
	if err := a.policy.comparison.validate(); err != nil {
		return Result{}, err
	}
	if err := a.changedPaths.validate(); err != nil {
		return Result{}, err
	}
	if err := a.controls.changed.validate(); err != nil {
		return Result{}, err
	}
	findings, err := findingsFor(a.decision.Issues())
	if err != nil {
		return Result{}, err
	}
	return Result{
		decision:        a.decision,
		base:            a.revisions.base,
		candidate:       a.revisions.candidate,
		expected:        a.context.expected,
		observed:        a.context.observed,
		contextVerified: a.context.verified,
		policy:          a.policy.comparison.normalized(),
		changedPaths:    a.changedPaths,
		changedControls: a.controls.changed,
		impact:          a.policy.impact,
		findings:        findings,
	}, nil
}

func (a assessment) validateRevisions() error {
	if a.revisions.base.Kind != RevisionCommit {
		return fmt.Errorf("guard base revision must be a commit")
	}
	if a.revisions.base.OID == "" && a.decision.Classification() != domainchangeguard.Unknown {
		return fmt.Errorf("guard base object id must be set")
	}
	if a.revisions.candidate.OID == "" {
		if a.decision.Classification() != domainchangeguard.Unknown {
			return fmt.Errorf("guard candidate object id must be set")
		}
		return nil
	}
	if a.revisions.candidate.Kind != RevisionCommit && a.revisions.candidate.Kind != RevisionStaged {
		return fmt.Errorf("guard candidate revision kind is invalid")
	}
	return nil
}

func (r Result) State() domainanalysis.ResultState { return r.decision.State() }

func (r Result) Classification() domainchangeguard.Classification {
	return r.decision.Classification()
}

func (r Result) Base() Revision { return r.base }

func (r Result) Candidate() Revision { return r.candidate }

func (r Result) Expected() ExpectedContext { return r.expected }

func (r Result) Observed() ObservedContext { return r.observed }

func (r Result) ContextVerified() bool { return r.contextVerified }

func (r Result) Policy() PolicyComparison {
	comparison := r.policy
	comparison.Changes = applicationpolicydiff.CloneChanges(r.policy.Changes)
	return comparison
}

func (r Result) ChangedPaths() PathSet { return clonePathSet(r.changedPaths) }

func (r Result) ChangedControls() PathSet { return clonePathSet(r.changedControls) }

func (r Result) Impact() Impact {
	impact := r.impact
	impact.ConfigFindings = append([]applicationconfigcheck.Finding{}, r.impact.ConfigFindings...)
	impact.CheckFindings = append([]applicationcheck.Finding{}, r.impact.CheckFindings...)
	return impact
}

func (r Result) Findings() []Finding { return append([]Finding{}, r.findings...) }

func (r Result) TechnicalReady() bool { return r.decision.TechnicalReady() }

func (r Result) ProposalReviewable() bool { return r.decision.ProposalReviewable() }

func (r Result) ReviewRequired() bool { return r.decision.ReviewRequired() }

func (r Result) LocalSubmissionPermitted() bool { return r.decision.LocalSubmissionPermitted() }

func clonePathSet(set PathSet) PathSet {
	return PathSet{
		Count:     set.Count,
		Truncated: set.Truncated,
		Paths:     append([]string{}, set.Paths...),
	}
}
