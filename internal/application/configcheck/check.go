package configcheck

import (
	"context"
	"errors"
	"fmt"

	appanalysis "github.com/soulcodex/valado/internal/application/analysis"
	"github.com/soulcodex/valado/internal/application/port"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	"github.com/soulcodex/valado/internal/domain/policy"
)

const verifierQueueLimit = 4096

// ErrInvalidInvocation reports a target invocation that cannot be represented
// as a policy result.
var ErrInvalidInvocation = errors.New("invalid invocation")

// Dependencies are the application-owned ports consumed by a configuration
// check.
type Dependencies struct {
	Targets   TargetResolver
	Manifests ManifestCompiler
	Adapter   port.Adapter
}

// ConfigCheck orchestrates baseline policy compilation and stream-verified
// analysis without evaluating ordinary dependency policy.
type ConfigCheck struct {
	targets   TargetResolver
	manifests ManifestCompiler
	adapter   port.Adapter
}

// New constructs the baseline configuration-check use case.
func New(dependencies Dependencies) (*ConfigCheck, error) {
	if dependencies.Targets == nil {
		return nil, fmt.Errorf("config check target resolver must be set")
	}
	if dependencies.Manifests == nil {
		return nil, fmt.Errorf("config check manifest compiler must be set")
	}
	if dependencies.Adapter == nil {
		return nil, fmt.Errorf("config check analysis adapter must be set")
	}
	return &ConfigCheck{
		targets:   dependencies.Targets,
		manifests: dependencies.Manifests,
		adapter:   dependencies.Adapter,
	}, nil
}

// Check completes one read-only baseline policy and adapter-compatibility
// check. Ordinary dependency permissions are never evaluated.
func (c *ConfigCheck) Check(ctx context.Context, request Request) (Result, error) {
	target, failure := c.targets.ResolveRead(ctx, TargetRequest{
		Root:   request.Root,
		Config: request.Config,
	})
	if failure != nil {
		return c.resultForFailure(*failure)
	}

	plan, failure := c.manifests.Compile(ctx, target)
	if failure != nil {
		return c.resultForFailure(*failure)
	}
	if err := ctx.Err(); err != nil {
		return c.analysisIncomplete(target, plan)
	}

	if len(plan.Capabilities()) > 0 {
		capabilities := c.adapter.Describe(ctx)
		if !capabilities.CapabilityResolution() {
			return c.capabilityUnavailable(target, plan)
		}
	}

	requests, err := capabilityRequests(plan)
	if err != nil {
		return Result{}, err
	}
	analysisRequest, err := domainanalysis.NewAnalysisRequest(target, plan.Hash(), requests)
	if err != nil {
		return c.analysisIncomplete(target, plan)
	}
	collector := &diagnosticCollector{limit: plan.Limits().MaxFindings()}
	verifier, err := appanalysis.NewVerifier(
		appanalysis.Options{QueueLimit: verifierQueueLimit},
		collector.consume,
	)
	if err != nil {
		return c.analysisIncomplete(target, plan)
	}
	summary, err := verifier.Verify(ctx, c.adapter, analysisRequest)
	if err != nil {
		return c.analysisIncomplete(target, plan)
	}
	return c.verifiedResult(target, plan, summary, collector.diagnostics)
}

func (c *ConfigCheck) resultForFailure(failure Failure) (Result, error) {
	switch failure.class {
	case FailureInvalidInvocation:
		return Result{}, fmt.Errorf("resolve configuration target: %w", ErrInvalidInvocation)
	case FailureIncomplete, FailureInvalidPolicy:
	default:
		failure.class = FailureIncomplete
	}

	state := domainanalysis.StateIncomplete
	counts := domainanalysis.ResultCounts{Incomplete: 1}
	if failure.class == FailureInvalidPolicy {
		state = domainanalysis.StateInvalidPolicy
		counts = domainanalysis.ResultCounts{InvalidPolicy: 1}
	}
	var location *Location
	if !failure.configPath.IsZero() && failure.line > 0 {
		column := failure.column
		if column < 0 {
			column = 0
		}
		value, err := NewLocation(failure.configPath, failure.line, column)
		if err != nil {
			return Result{}, err
		}
		location = &value
	}
	finding, err := safeFinding(state, failure.code.String(), failureMessage(failure), location)
	if err != nil {
		return Result{}, err
	}
	summary, err := domainanalysis.NewResultSummary(counts, false)
	if err != nil {
		return Result{}, err
	}
	return NewResult(ResultInput{
		State:    state,
		Config:   failure.configPath,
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
	summary domainanalysis.AnalysisSummary,
	diagnostics []domainanalysis.Diagnostic,
) (Result, error) {
	counts := summary.Counts()
	if counts.Diagnostics() == 0 {
		resultSummary, err := domainanalysis.NewResultSummary(
			domainanalysis.ResultCounts{
				Units: counts.Units(),
				Edges: counts.DependencyEdges(),
			},
			false,
		)
		if err != nil {
			return Result{}, err
		}
		return NewResult(ResultInput{
			State:      domainanalysis.StatePass,
			PolicyHash: plan.Hash(),
			Config:     target.ConfigProvenance(),
			Summary:    resultSummary,
			Findings:   []Finding{},
		})
	}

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

func capabilityRequests(plan policy.PolicyPlan) ([]domainanalysis.CapabilityRequest, error) {
	capabilities := plan.Capabilities()
	requests := make([]domainanalysis.CapabilityRequest, 0, len(capabilities))
	for _, capability := range capabilities {
		request, err := domainanalysis.NewCapabilityRequest(
			capability.Name(),
			capability.Target(),
			capability.Package(),
			capability.Functions(),
		)
		if err != nil {
			return nil, err
		}
		requests = append(requests, request)
	}
	return requests, nil
}

type diagnosticCollector struct {
	limit       int
	diagnostics []domainanalysis.Diagnostic
}

func (c *diagnosticCollector) consume(ctx context.Context, record domainanalysis.AnalysisRecord) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if len(c.diagnostics) >= c.limit {
		return nil
	}
	if diagnostic, ok := record.Diagnostic(); ok {
		c.diagnostics = append(c.diagnostics, diagnostic)
	}
	return nil
}
