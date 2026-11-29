package check

import (
	"fmt"

	"github.com/soulcodex/valado/internal/application/port"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	"github.com/soulcodex/valado/internal/domain/policy"
)

func executionForResult(result Result, err error) (Execution, error) {
	if err != nil {
		return Execution{}, err
	}
	return Execution{result: result}, nil
}

func baselineForFailure(failure port.Failure) (Result, error) {
	class := failure.Class()
	switch class {
	case port.FailureInvalidInvocation:
		return Result{}, fmt.Errorf("resolve check target: %w", port.ErrInvalidInvocation)
	case port.FailureIncomplete, port.FailureInvalidPolicy:
	default:
		class = port.FailureIncomplete
	}

	state := domainanalysis.StateIncomplete
	counts := domainanalysis.ResultCounts{Incomplete: 1}
	if class == port.FailureInvalidPolicy {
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
	finding, err := baselineFinding(state, failure.Code().String(), port.FailureMessage(failure), location)
	if err != nil {
		return Result{}, err
	}
	summary, err := domainanalysis.NewResultSummary(counts, false)
	if err != nil {
		return Result{}, err
	}
	return NewBaselineResult(ResultInput{
		State:    state,
		Config:   configPath,
		Summary:  summary,
		Findings: []Finding{finding},
	})
}

func (c *Check) descriptionIncomplete(target policy.RepositoryTarget) (Result, error) {
	finding, err := baselineFinding(
		domainanalysis.StateIncomplete,
		codeAnalysisIncomplete,
		messageAnalysisIncomplete,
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
	return NewBaselineResult(ResultInput{
		State:    domainanalysis.StateIncomplete,
		Config:   target.ConfigProvenance(),
		Summary:  summary,
		Findings: []Finding{finding},
	})
}

func (c *Check) analysisIncomplete(
	target policy.RepositoryTarget,
	plan policy.PolicyPlan,
	identity domainanalysis.AdapterIdentity,
) (Result, error) {
	finding, err := semanticFinding(
		identity,
		plan.Hash(),
		domainanalysis.StateIncomplete,
		codeAnalysisIncomplete,
		messageAnalysisIncomplete,
		domainanalysis.Subject{},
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

func (c *Check) capabilityUnavailable(
	target policy.RepositoryTarget,
	plan policy.PolicyPlan,
	identity domainanalysis.AdapterIdentity,
) (Result, error) {
	finding, err := semanticFinding(
		identity,
		plan.Hash(),
		domainanalysis.StateInvalidPolicy,
		codeAdapterCapabilityUnavailable,
		messageAdapterCapabilityUnavailable,
		domainanalysis.Subject{},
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
