package configcheck

import (
	"fmt"

	applicationpolicy "github.com/soulcodex/valado/internal/application/port"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

func (c *ConfigCheck) resultForFailure(failure applicationpolicy.Failure) (Result, error) {
	class := failure.Class()
	switch class {
	case applicationpolicy.FailureInvalidInvocation:
		return Result{}, fmt.Errorf("resolve configuration target: %w", applicationpolicy.ErrInvalidInvocation)
	case applicationpolicy.FailureIncomplete, applicationpolicy.FailureInvalidPolicy:
	default:
		class = applicationpolicy.FailureIncomplete
	}

	state := domainanalysis.StateIncomplete
	counts := domainanalysis.ResultCounts{Incomplete: 1}
	if class == applicationpolicy.FailureInvalidPolicy {
		state = domainanalysis.StateInvalidPolicy
		counts = domainanalysis.ResultCounts{InvalidPolicy: 1}
	}
	var location *Location
	configPath := failure.ConfigPath()
	if !configPath.IsZero() && failure.Line() > 0 {
		column := failure.Column()
		if column < 0 {
			column = 0
		}
		value, err := NewLocation(configPath, failure.Line(), column)
		if err != nil {
			return Result{}, err
		}
		location = &value
	}
	finding, err := safeFinding(state, failure.Code().String(), applicationpolicy.FailureMessage(failure), location)
	if err != nil {
		return Result{}, err
	}
	summary, err := domainanalysis.NewResultSummary(counts, false)
	if err != nil {
		return Result{}, err
	}
	return NewResult(ResultInput{
		State:    state,
		Config:   failure.ConfigPath(),
		Summary:  summary,
		Findings: []Finding{finding},
	})
}

func (c *ConfigCheck) analysisIncomplete(target domainpolicy.RepositoryTarget, plan domainpolicy.PolicyPlan) (Result, error) {
	finding, err := safeFinding(
		domainanalysis.StateIncomplete,
		"analysis-incomplete",
		"the analysis evidence is incomplete",
		nil,
	)
	if err != nil {
		return Result{}, err
	}
	summary, err := domainanalysis.NewResultSummary(
		domainanalysis.ResultCounts{Incomplete: 1},
		false,
	)
	if err != nil {
		return Result{}, err
	}
	return NewResult(ResultInput{
		State:      domainanalysis.StateIncomplete,
		PolicyHash: plan.Hash(),
		Config:     target.ConfigProvenance(),
		Summary:    summary,
		Findings:   []Finding{finding},
	})
}

func (c *ConfigCheck) verifiedResult(
	target domainpolicy.RepositoryTarget,
	plan domainpolicy.PolicyPlan,
	summary domainanalysis.AnalysisSummary,
	evaluator *domainanalysis.Evaluator,
	collector *evidenceCollector,
	capabilities capabilityAssessment,
) (Result, error) {
	counts := summary.Counts()
	limit := plan.Limits().MaxFindings()
	retained := newRetainedFindings(limit)
	addIssue := func(code, message string) error {
		finding, err := safeFinding(domainanalysis.StateInvalidPolicy, code, message, nil)
		if err != nil {
			return err
		}
		retained.add(finding)
		return nil
	}

	capabilityIssueCount := len(capabilities.issues)
	for _, issue := range capabilities.issues {
		if err := addIssue(issue.code, issue.message); err != nil {
			return Result{}, err
		}
	}
	assessment, err := assessApplicability(
		plan,
		evaluator,
		sortedSourceUnits(collector.sourceUnits),
		sortedSourceUnits(collector.targetUnits),
		sortedDependencyIDs(collector.imports),
		limit,
		addIssue,
	)
	if err != nil {
		return Result{}, err
	}
	findings, findingTruncated := retained.final()
	invalidPolicy := capabilityIssueCount + assessment.issueCount
	truncated := assessment.truncated || findingTruncated

	state := domainanalysis.StatePass
	if invalidPolicy > 0 {
		state = domainanalysis.StateInvalidPolicy
	}
	resultSummary, err := domainanalysis.NewResultSummary(
		domainanalysis.ResultCounts{
			Units:         counts.Units(),
			Edges:         counts.DependencyEdges(),
			InvalidPolicy: invalidPolicy,
		},
		truncated,
	)
	if err != nil {
		return Result{}, err
	}
	return NewResult(ResultInput{
		State:      state,
		PolicyHash: plan.Hash(),
		Config:     target.ConfigProvenance(),
		Summary:    resultSummary,
		Findings:   findings,
		Report:     &assessment.report,
	})
}

func (c *ConfigCheck) diagnosticsResult(
	target domainpolicy.RepositoryTarget,
	plan domainpolicy.PolicyPlan,
	summary domainanalysis.AnalysisSummary,
	diagnostics []domainanalysis.Diagnostic,
) (Result, error) {
	counts := summary.Counts()
	findings := make([]Finding, 0, len(diagnostics))
	for _, diagnostic := range diagnostics {
		var location *Location
		if value, ok := diagnostic.Location(); ok {
			column := 0
			candidate, err := NewLocation(value.Path(), value.Line(), column)
			if err != nil {
				return Result{}, err
			}
			location = &candidate
		}
		finding, err := NewFinding(FindingInput{
			State:    domainanalysis.StateIncomplete,
			Code:     diagnostic.Code(),
			Message:  diagnostic.Message(),
			Location: location,
		})
		if err != nil {
			return Result{}, err
		}
		findings = append(findings, finding)
	}
	resultSummary, err := domainanalysis.NewResultSummary(
		domainanalysis.ResultCounts{
			Units:      counts.Units(),
			Edges:      counts.DependencyEdges(),
			Incomplete: counts.Diagnostics(),
		},
		counts.Diagnostics() > len(findings),
	)
	if err != nil {
		return Result{}, err
	}
	return NewResult(ResultInput{
		State:      domainanalysis.StateIncomplete,
		PolicyHash: plan.Hash(),
		Config:     target.ConfigProvenance(),
		Summary:    resultSummary,
		Findings:   findings,
	})
}
