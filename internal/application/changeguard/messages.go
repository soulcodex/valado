package changeguard

import (
	"fmt"

	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	domainchangeguard "github.com/soulcodex/valado/internal/domain/changeguard"
)

const (
	codeSnapshotUnavailable   = "guard-snapshot-unavailable"
	codeSnapshotRejected      = "guard-snapshot-rejected"
	codeBaselineNotReady      = "guard-baseline-not-ready"
	codeCandidateNotReady     = "guard-candidate-not-ready"
	codeProposalImpact        = "guard-proposal-impact"
	codeControlChangeNotReady = "guard-control-change-not-ready"
	codeMixedChange           = "guard-mixed-change"
	codeContextMismatch       = "guard-context-mismatch"
	codeControlIncomplete     = "guard-control-incomplete"
	codeCandidateIncomplete   = "guard-candidate-incomplete"
)

const (
	messageSnapshotUnavailable   = "the exact revision snapshot could not be completed"
	messageSnapshotRejected      = "the repository revision or index state is not supported"
	messageBaselineNotReady      = "the baseline policy and analysis are not fully valid"
	messageCandidateNotReady     = "the candidate does not fully pass the current policy"
	messageProposalImpact        = "the proposed policy has complete but nonconforming current-code impact"
	messageControlChangeNotReady = "the reached control change does not fully pass the current policy"
	messageMixedChange           = "a semantic policy change is combined with other changed paths"
	messageContextMismatch       = "the observed native context does not match the trusted expected context"
	messageControlIncomplete     = "the reached control inputs could not be verified completely"
	messageCandidateIncomplete   = "the candidate impact is incomplete"
)

type issueContent struct {
	code    string
	message string
}

var issueCatalog = map[domainchangeguard.IssueKind]issueContent{
	domainchangeguard.IssueBaselineNotReady:       {codeBaselineNotReady, messageBaselineNotReady},
	domainchangeguard.IssueCandidatePolicyInvalid: {codeCandidateNotReady, messageCandidateNotReady},
	domainchangeguard.IssueContextUnverified:      {codeContextMismatch, messageContextMismatch},
	domainchangeguard.IssueControlsIncomplete:     {codeControlIncomplete, messageControlIncomplete},
	domainchangeguard.IssueCandidateIncomplete:    {codeCandidateIncomplete, messageCandidateIncomplete},
	domainchangeguard.IssueMixedChange:            {codeMixedChange, messageMixedChange},
	domainchangeguard.IssuePolicyProposalNotReady: {codeProposalImpact, messageProposalImpact},
	domainchangeguard.IssueControlChangeNotReady:  {codeControlChangeNotReady, messageControlChangeNotReady},
	domainchangeguard.IssueImplementationNotReady: {codeCandidateNotReady, messageCandidateNotReady},
	domainchangeguard.IssueEvidenceUnavailable:    {codeSnapshotUnavailable, messageSnapshotUnavailable},
	domainchangeguard.IssueEvidenceRejected:       {codeSnapshotRejected, messageSnapshotRejected},
}

func findingsFor(issues []domainchangeguard.Issue) ([]Finding, error) {
	findings := make([]Finding, 0, len(issues))
	for _, issue := range issues {
		content, ok := issueCatalog[issue.Kind()]
		if !ok {
			return nil, fmt.Errorf("unsupported guard issue kind %q", issue.Kind())
		}
		finding, err := safeFinding(issue.State(), content.code, content.message)
		if err != nil {
			return nil, err
		}
		findings = append(findings, finding)
	}
	return findings, nil
}

func safeFinding(state domainanalysis.ResultState, code, message string) (Finding, error) {
	codeValue, err := domainanalysis.NewCode(code)
	if err != nil {
		return Finding{}, err
	}
	messageValue, err := domainanalysis.NewMessage(message)
	if err != nil {
		return Finding{}, err
	}
	return Finding{State: state, Code: codeValue, Message: messageValue}, nil
}
