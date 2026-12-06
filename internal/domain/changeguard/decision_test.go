package changeguard_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	domain "github.com/soulcodex/valado/internal/domain/changeguard"
)

func TestEvidenceDecision(t *testing.T) {
	base := evidenceSpec{
		baseline:         domainanalysis.StatePass,
		compiled:         true,
		impact:           domainanalysis.StatePass,
		impactComplete:   true,
		contextVerified:  true,
		controlsComplete: true,
		change:           mustChange(t, false, 0, 0),
	}
	tests := []struct {
		name               string
		mutate             func(*evidenceSpec)
		wantClassification domain.Classification
		wantState          domainanalysis.ResultState
		wantTechnical      bool
		wantReviewable     bool
		wantReview         bool
		wantKinds          []domain.IssueKind
		wantStates         []domainanalysis.ResultState
	}{
		{
			name: "baseline invalid",
			mutate: func(spec *evidenceSpec) {
				spec.baseline = domainanalysis.StateInvalidPolicy
			},
			wantClassification: domain.Unknown,
			wantState:          domainanalysis.StateInvalidPolicy,
			wantKinds:          []domain.IssueKind{domain.IssueBaselineNotReady},
			wantStates:         []domainanalysis.ResultState{domainanalysis.StateInvalidPolicy},
		},
		{
			name: "baseline incomplete",
			mutate: func(spec *evidenceSpec) {
				spec.baseline = domainanalysis.StateIncomplete
			},
			wantClassification: domain.Unknown,
			wantState:          domainanalysis.StateIncomplete,
			wantKinds:          []domain.IssueKind{domain.IssueBaselineNotReady},
			wantStates:         []domainanalysis.ResultState{domainanalysis.StateIncomplete},
		},
		{
			name: "baseline invalid keeps incomplete candidate evidence",
			mutate: func(spec *evidenceSpec) {
				spec.baseline = domainanalysis.StateInvalidPolicy
				spec.impactComplete = false
				spec.impact = domainanalysis.StateIncomplete
			},
			wantClassification: domain.Unknown,
			wantState:          domainanalysis.StateInvalidPolicy,
			wantKinds:          []domain.IssueKind{domain.IssueBaselineNotReady, domain.IssueCandidateIncomplete},
			wantStates:         []domainanalysis.ResultState{domainanalysis.StateInvalidPolicy, domainanalysis.StateIncomplete},
		},
		{
			name: "baseline invalid keeps candidate policy evidence",
			mutate: func(spec *evidenceSpec) {
				spec.baseline = domainanalysis.StateInvalidPolicy
				spec.compiled = false
				spec.impact = domainanalysis.StateInvalidPolicy
			},
			wantClassification: domain.Unknown,
			wantState:          domainanalysis.StateInvalidPolicy,
			wantKinds: []domain.IssueKind{
				domain.IssueBaselineNotReady,
				domain.IssueCandidatePolicyInvalid,
			},
			wantStates: []domainanalysis.ResultState{domainanalysis.StateInvalidPolicy, domainanalysis.StateInvalidPolicy},
		},
		{
			name: "candidate policy invalid",
			mutate: func(spec *evidenceSpec) {
				spec.compiled = false
				spec.impact = domainanalysis.StateInvalidPolicy
			},
			wantClassification: domain.Unknown,
			wantState:          domainanalysis.StateInvalidPolicy,
			wantKinds:          []domain.IssueKind{domain.IssueCandidatePolicyInvalid},
			wantStates:         []domainanalysis.ResultState{domainanalysis.StateInvalidPolicy},
		},
		{
			name: "candidate policy invalid keeps incomplete impact",
			mutate: func(spec *evidenceSpec) {
				spec.compiled = false
				spec.impact = domainanalysis.StateInvalidPolicy
				spec.impactComplete = false
			},
			wantClassification: domain.Unknown,
			wantState:          domainanalysis.StateInvalidPolicy,
			wantKinds:          []domain.IssueKind{domain.IssueCandidatePolicyInvalid, domain.IssueCandidateIncomplete},
			wantStates:         []domainanalysis.ResultState{domainanalysis.StateInvalidPolicy, domainanalysis.StateIncomplete},
		},
		{
			name: "policy proposal with incomplete impact",
			mutate: func(spec *evidenceSpec) {
				spec.change = mustChange(t, true, 0, 0)
				spec.impact = domainanalysis.StateIncomplete
				spec.impactComplete = false
			},
			wantClassification: domain.PolicyProposal,
			wantState:          domainanalysis.StateIncomplete,
			wantReview:         true,
			wantKinds:          []domain.IssueKind{domain.IssueCandidateIncomplete},
			wantStates:         []domainanalysis.ResultState{domainanalysis.StateIncomplete},
		},
		{
			name: "context unverified",
			mutate: func(spec *evidenceSpec) {
				spec.change = mustChange(t, true, 0, 0)
				spec.contextVerified = false
			},
			wantClassification: domain.PolicyProposal,
			wantState:          domainanalysis.StateIncomplete,
			wantReview:         true,
			wantKinds:          []domain.IssueKind{domain.IssueContextUnverified},
			wantStates:         []domainanalysis.ResultState{domainanalysis.StateIncomplete},
		},
		{
			name: "controls incomplete",
			mutate: func(spec *evidenceSpec) {
				spec.change = mustChange(t, true, 0, 0)
				spec.controlsComplete = false
			},
			wantClassification: domain.PolicyProposal,
			wantState:          domainanalysis.StateIncomplete,
			wantReview:         true,
			wantKinds:          []domain.IssueKind{domain.IssueControlsIncomplete},
			wantStates:         []domainanalysis.ResultState{domainanalysis.StateIncomplete},
		},
		{
			name: "mixed change with passing candidate",
			mutate: func(spec *evidenceSpec) {
				spec.change = mustChange(t, true, 1, 0)
			},
			wantClassification: domain.MixedChange,
			wantState:          domainanalysis.StateViolation,
			wantKinds:          []domain.IssueKind{domain.IssueMixedChange},
			wantStates:         []domainanalysis.ResultState{domainanalysis.StateViolation},
		},
		{
			name: "mixed change keeps incomplete evidence",
			mutate: func(spec *evidenceSpec) {
				spec.change = mustChange(t, true, 1, 0)
				spec.impact = domainanalysis.StateIncomplete
				spec.impactComplete = false
			},
			wantClassification: domain.MixedChange,
			wantState:          domainanalysis.StateIncomplete,
			wantKinds:          []domain.IssueKind{domain.IssueCandidateIncomplete, domain.IssueMixedChange},
			wantStates:         []domainanalysis.ResultState{domainanalysis.StateIncomplete, domainanalysis.StateViolation},
		},
		{
			name: "policy proposal ready",
			mutate: func(spec *evidenceSpec) {
				spec.change = mustChange(t, true, 0, 0)
			},
			wantClassification: domain.PolicyProposal,
			wantState:          domainanalysis.StatePass,
			wantTechnical:      true,
			wantReviewable:     true,
			wantReview:         true,
		},
		{
			name: "policy proposal with violating current code",
			mutate: func(spec *evidenceSpec) {
				spec.change = mustChange(t, true, 0, 0)
				spec.impact = domainanalysis.StateViolation
			},
			wantClassification: domain.PolicyProposal,
			wantState:          domainanalysis.StateViolation,
			wantReviewable:     true,
			wantReview:         true,
			wantKinds:          []domain.IssueKind{domain.IssuePolicyProposalNotReady},
			wantStates:         []domainanalysis.ResultState{domainanalysis.StateViolation},
		},
		{
			name: "policy proposal with invalid current code",
			mutate: func(spec *evidenceSpec) {
				spec.change = mustChange(t, true, 0, 0)
				spec.impact = domainanalysis.StateInvalidPolicy
			},
			wantClassification: domain.PolicyProposal,
			wantState:          domainanalysis.StateInvalidPolicy,
			wantReviewable:     true,
			wantReview:         true,
			wantKinds:          []domain.IssueKind{domain.IssuePolicyProposalNotReady},
			wantStates:         []domainanalysis.ResultState{domainanalysis.StateInvalidPolicy},
		},
		{
			name: "control change ready",
			mutate: func(spec *evidenceSpec) {
				spec.change = mustChange(t, false, 0, 1)
			},
			wantClassification: domain.ControlChange,
			wantState:          domainanalysis.StatePass,
			wantTechnical:      true,
			wantReview:         true,
		},
		{
			name: "control change with violating current code",
			mutate: func(spec *evidenceSpec) {
				spec.change = mustChange(t, false, 0, 1)
				spec.impact = domainanalysis.StateViolation
			},
			wantClassification: domain.ControlChange,
			wantState:          domainanalysis.StateViolation,
			wantReview:         true,
			wantKinds:          []domain.IssueKind{domain.IssueControlChangeNotReady},
			wantStates:         []domainanalysis.ResultState{domainanalysis.StateViolation},
		},
		{
			name:               "implementation ready",
			wantClassification: domain.Implementation,
			wantState:          domainanalysis.StatePass,
			wantTechnical:      true,
		},
		{
			name: "implementation with violating current code",
			mutate: func(spec *evidenceSpec) {
				spec.impact = domainanalysis.StateViolation
			},
			wantClassification: domain.Implementation,
			wantState:          domainanalysis.StateViolation,
			wantKinds:          []domain.IssueKind{domain.IssueImplementationNotReady},
			wantStates:         []domainanalysis.ResultState{domainanalysis.StateViolation},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			spec := base
			if test.mutate != nil {
				test.mutate(&spec)
			}
			decision := evidenceFor(t, spec).Decision()
			require.Equal(t, test.wantClassification, decision.Classification())
			require.Equal(t, test.wantState, decision.State())
			require.Equal(t, test.wantTechnical, decision.TechnicalReady())
			require.Equal(t, test.wantReviewable, decision.ProposalReviewable())
			require.Equal(t, test.wantReview, decision.ReviewRequired())
			require.Equal(t, test.wantKinds, issueKinds(decision))
			require.Equal(t, test.wantStates, issueStates(decision))
		})
	}
}
