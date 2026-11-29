package configcheck

import (
	"fmt"
	"time"

	"github.com/soulcodex/valado/internal/application/port"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	"github.com/soulcodex/valado/internal/domain/policy"
)

func (c *ConfigCheck) resultForFailure(failure Failure) (Result, error) {
	class := failure.Class()
	switch class {
	case FailureInvalidInvocation:
		return Result{}, fmt.Errorf("resolve configuration target: %w", ErrInvalidInvocation)
	case FailureIncomplete, FailureInvalidPolicy:
	default:
		class = FailureIncomplete
	}

	state := domainanalysis.StateIncomplete
	counts := domainanalysis.ResultCounts{Incomplete: 1}
	if class == FailureInvalidPolicy {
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
	finding, err := safeFinding(state, failure.Code().String(), port.FailureMessage(failure), location)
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

func (c *ConfigCheck) capabilityUnavailable(target policy.RepositoryTarget, plan policy.PolicyPlan) (Result, error) {
	finding, err := safeFinding(
		domainanalysis.StateInvalidPolicy,
		"adapter-capability-unavailable",
		"the analysis adapter does not support declared capabilities",
		nil,
	)
	if err != nil {
		return Result{}, err
	}
	summary, err := domainanalysis.NewResultSummary(
		domainanalysis.ResultCounts{InvalidPolicy: 1},
		false,
	)
	if err != nil {
		return Result{}, err
	}
	return NewResult(ResultInput{
		State:      domainanalysis.StateInvalidPolicy,
		PolicyHash: plan.Hash(),
		Config:     target.ConfigProvenance(),
		Summary:    summary,
		Findings:   []Finding{finding},
	})
}

func (c *ConfigCheck) analysisIncomplete(target policy.RepositoryTarget, plan policy.PolicyPlan) (Result, error) {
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
	target policy.RepositoryTarget,
	plan policy.PolicyPlan,
	at time.Time,
	summary domainanalysis.AnalysisSummary,
	collector *evidenceCollector,
) (Result, error) {
	counts := summary.Counts()
	if counts.Diagnostics() != 0 {
		return c.diagnosticsResult(target, plan, summary, collector.diagnostics)
	}

	evaluator := domainanalysis.NewEvaluator(plan, at)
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

	capabilityIssues := evaluator.AssessCapabilities(collector.capabilityPackages)
	for _, issue := range capabilityIssues {
		code, message := capabilityIssueContent(issue.Kind())
		if err := addIssue(code, message); err != nil {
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
	invalidPolicy := len(capabilityIssues) + assessment.issueCount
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
	target policy.RepositoryTarget,
	plan policy.PolicyPlan,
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
