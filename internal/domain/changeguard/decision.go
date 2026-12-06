package changeguard

import (
	"fmt"

	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
)

type IssueKind string

const (
	IssueBaselineNotReady       IssueKind = "baseline-not-ready"
	IssueCandidatePolicyInvalid IssueKind = "candidate-policy-invalid"
	IssueContextUnverified      IssueKind = "context-unverified"
	IssueControlsIncomplete     IssueKind = "controls-incomplete"
	IssueCandidateIncomplete    IssueKind = "candidate-incomplete"
	IssueMixedChange            IssueKind = "mixed-change"
	IssuePolicyProposalNotReady IssueKind = "policy-proposal-not-ready"
	IssueControlChangeNotReady  IssueKind = "control-change-not-ready"
	IssueImplementationNotReady IssueKind = "implementation-not-ready"
	IssueEvidenceUnavailable    IssueKind = "evidence-unavailable"
	IssueEvidenceRejected       IssueKind = "evidence-rejected"
)

type Issue struct {
	kind  IssueKind
	state domainanalysis.ResultState
}

func (i Issue) Kind() IssueKind { return i.kind }

func (i Issue) State() domainanalysis.ResultState { return i.state }

type Baseline struct {
	state domainanalysis.ResultState
}

func NewBaseline(state domainanalysis.ResultState) Baseline {
	return Baseline{state: state}
}

func (b Baseline) State() domainanalysis.ResultState { return b.state }

func (b Baseline) Ready() bool { return b.state == domainanalysis.StatePass }

type CandidateImpact struct {
	state    domainanalysis.ResultState
	complete bool
}

func NewCandidateImpact(state domainanalysis.ResultState, complete bool) (CandidateImpact, error) {
	if complete && state == domainanalysis.StateIncomplete {
		return CandidateImpact{}, fmt.Errorf("%w: complete impact cannot be incomplete", ErrInvalidEvidence)
	}
	return CandidateImpact{state: state, complete: complete}, nil
}

func (c CandidateImpact) State() domainanalysis.ResultState { return c.state }

func (c CandidateImpact) Complete() bool { return c.complete }

type Candidate struct {
	compiled bool
	impact   CandidateImpact
}

func NewCandidate(compiled bool, impact CandidateImpact) Candidate {
	return Candidate{compiled: compiled, impact: impact}
}

func (c Candidate) Compiled() bool { return c.compiled }

func (c Candidate) Impact() CandidateImpact { return c.impact }

type Verification struct {
	contextVerified  bool
	controlsComplete bool
}

func NewVerification(contextVerified, controlsComplete bool) Verification {
	return Verification{contextVerified: contextVerified, controlsComplete: controlsComplete}
}

func (v Verification) ContextVerified() bool { return v.contextVerified }

func (v Verification) ControlsComplete() bool { return v.controlsComplete }

func (v Verification) Complete() bool { return v.contextVerified && v.controlsComplete }

type Evidence struct {
	baseline     Baseline
	candidate    Candidate
	verification Verification
	change       Change
}

func NewEvidence(
	baseline Baseline,
	candidate Candidate,
	verification Verification,
	change Change,
) Evidence {
	return Evidence{
		baseline:     baseline,
		candidate:    candidate,
		verification: verification,
		change:       change,
	}
}

func (e Evidence) Decision() Decision {
	if !e.baseline.Ready() {
		issues := []Issue{{
			kind:  IssueBaselineNotReady,
			state: e.baseline.State(),
		}}
		if !e.candidate.Compiled() {
			issues = append(issues, Issue{kind: IssueCandidatePolicyInvalid, state: domainanalysis.StateInvalidPolicy})
		}
		issues = append(issues, e.incompleteIssues()...)
		return newDecision(Unknown, e.baseline.State(), issues...)
	}
	if !e.candidate.Compiled() {
		issues := []Issue{{
			kind:  IssueCandidatePolicyInvalid,
			state: domainanalysis.StateInvalidPolicy,
		}}
		issues = append(issues, e.incompleteIssues()...)
		return newDecision(Unknown, domainanalysis.StateInvalidPolicy, issues...)
	}

	classification := e.change.Classification()
	if !e.candidate.Impact().Complete() || !e.verification.Complete() {
		issues := e.incompleteIssues()
		issues = append(issues, e.incompleteClassificationIssues(classification)...)
		return newDecision(classification, domainanalysis.StateIncomplete, issues...)
	}
	if classification == MixedChange {
		return newDecision(
			MixedChange, domainanalysis.StateViolation,
			Issue{kind: IssueMixedChange, state: domainanalysis.StateViolation},
		)
	}

	ready := e.candidate.Impact().State() == domainanalysis.StatePass
	if classification == PolicyProposal {
		decision := newDecision(PolicyProposal, e.candidate.Impact().State())
		if !ready {
			decision.issues = []Issue{{
				kind:  IssuePolicyProposalNotReady,
				state: e.candidate.Impact().State(),
			}}
		}
		return decision
	}
	if classification == ControlChange {
		decision := newDecision(ControlChange, e.candidate.Impact().State())
		if !ready {
			decision.issues = []Issue{{
				kind:  IssueControlChangeNotReady,
				state: e.candidate.Impact().State(),
			}}
		}
		return decision
	}
	decision := newDecision(Implementation, e.candidate.Impact().State())
	if !ready {
		decision.issues = []Issue{{
			kind:  IssueImplementationNotReady,
			state: e.candidate.Impact().State(),
		}}
	}
	return decision
}

func (e Evidence) incompleteIssues() []Issue {
	issues := make([]Issue, 0, 3)
	if !e.verification.ContextVerified() {
		issues = append(issues, Issue{kind: IssueContextUnverified, state: domainanalysis.StateIncomplete})
	}
	if !e.verification.ControlsComplete() {
		issues = append(issues, Issue{kind: IssueControlsIncomplete, state: domainanalysis.StateIncomplete})
	}
	if !e.candidate.Impact().Complete() {
		issues = append(issues, Issue{kind: IssueCandidateIncomplete, state: domainanalysis.StateIncomplete})
	}
	return issues
}

func (e Evidence) incompleteClassificationIssues(classification Classification) []Issue {
	switch classification {
	case MixedChange:
		return []Issue{{kind: IssueMixedChange, state: domainanalysis.StateViolation}}
	case ControlChange:
		return []Issue{{kind: IssueControlChangeNotReady, state: e.candidate.Impact().State()}}
	case Implementation:
		if e.candidate.Impact().State() != domainanalysis.StatePass {
			return []Issue{{kind: IssueImplementationNotReady, state: e.candidate.Impact().State()}}
		}
	}
	return nil
}

type Decision struct {
	classification Classification
	state          domainanalysis.ResultState
	issues         []Issue
}

func newDecision(
	classification Classification,
	state domainanalysis.ResultState,
	issues ...Issue,
) Decision {
	return Decision{
		classification: classification,
		state:          state,
		issues:         issues,
	}
}

func (d Decision) Classification() Classification { return d.classification }

func (d Decision) State() domainanalysis.ResultState { return d.state }

func (d Decision) TechnicalReady() bool {
	return d.state == domainanalysis.StatePass
}

func (d Decision) ProposalReviewable() bool {
	return d.classification == PolicyProposal && d.state != domainanalysis.StateIncomplete
}

func (d Decision) ReviewRequired() bool {
	return d.classification == PolicyProposal || d.classification == ControlChange
}

// LocalSubmissionPermitted reports whether a local submit operation may
// proceed: technically ready work, or exactly a complete reviewable policy
// proposal submitted for review rather than activation.
func (d Decision) LocalSubmissionPermitted() bool {
	return d.TechnicalReady() || (d.classification == PolicyProposal && d.ProposalReviewable())
}

func (d Decision) Issues() []Issue {
	if len(d.issues) == 0 {
		return nil
	}
	return append([]Issue{}, d.issues...)
}

func EvidenceUnavailable() Decision {
	return newDecision(
		Unknown, domainanalysis.StateIncomplete,
		Issue{kind: IssueEvidenceUnavailable, state: domainanalysis.StateIncomplete},
	)
}

func EvidenceRejected() Decision {
	return newDecision(
		Unknown, domainanalysis.StateIncomplete,
		Issue{kind: IssueEvidenceRejected, state: domainanalysis.StateIncomplete},
	)
}

func CandidateOutcome(
	config, check domainanalysis.ResultState,
) domainanalysis.ResultState {
	if config == domainanalysis.StateInvalidPolicy || check == domainanalysis.StateInvalidPolicy {
		return domainanalysis.StateInvalidPolicy
	}
	if config == domainanalysis.StateIncomplete || check == domainanalysis.StateIncomplete {
		return domainanalysis.StateIncomplete
	}
	if config == domainanalysis.StateViolation || check == domainanalysis.StateViolation {
		return domainanalysis.StateViolation
	}
	return domainanalysis.StatePass
}
