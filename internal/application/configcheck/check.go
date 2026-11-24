package configcheck

import (
	"context"
	"fmt"
	"time"

	appanalysis "github.com/soulcodex/valado/internal/application/analysis"
	"github.com/soulcodex/valado/internal/application/port"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	"github.com/soulcodex/valado/internal/domain/policy"
)

const verifierQueueLimit = 4096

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
	target, failure := c.targets.ResolveRead(ctx, Request{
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
		capabilities, err := c.adapter.Describe(ctx)
		if err != nil {
			return c.analysisIncomplete(target, plan)
		}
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
	collector := &evidenceCollector{limit: plan.Limits().MaxFindings()}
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
	return c.verifiedResult(target, plan, summary, collector)
}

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
	summary domainanalysis.AnalysisSummary,
	collector *evidenceCollector,
) (Result, error) {
	counts := summary.Counts()
	diagnostics := collector.diagnostics
	if counts.Diagnostics() == 0 {
		evaluator := domainanalysis.NewEvaluator(plan, time.Now())
		issues := evaluator.AssessCapabilities(collector.capabilityPackages)
		if len(issues) != 0 {
			return c.capabilityInvalid(target, plan, summary, issues)
		}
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

func (c *ConfigCheck) capabilityInvalid(
	target policy.RepositoryTarget,
	plan policy.PolicyPlan,
	summary domainanalysis.AnalysisSummary,
	issues []domainanalysis.CapabilityIssue,
) (Result, error) {
	findings := make([]Finding, 0, len(issues))
	for _, issue := range issues {
		code, message := capabilityIssueContent(issue.Kind())
		finding, err := safeFinding(domainanalysis.StateInvalidPolicy, code, message, nil)
		if err != nil {
			return Result{}, err
		}
		findings = append(findings, finding)
	}
	resultSummary, err := domainanalysis.NewResultSummary(
		domainanalysis.ResultCounts{
			Units:         summary.Counts().Units(),
			Edges:         summary.Counts().DependencyEdges(),
			InvalidPolicy: len(issues),
		},
		false,
	)
	if err != nil {
		return Result{}, err
	}
	return NewResult(ResultInput{
		State:      domainanalysis.StateInvalidPolicy,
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

type evidenceCollector struct {
	limit              int
	diagnostics        []domainanalysis.Diagnostic
	capabilityPackages []domainanalysis.CapabilityPackage
}

func (c *evidenceCollector) consume(ctx context.Context, record domainanalysis.AnalysisRecord) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	switch record.Kind() {
	case domainanalysis.RecordDiagnostic:
		if len(c.diagnostics) >= c.limit {
			return nil
		}
		diagnostic, ok := record.Diagnostic()
		if !ok {
			return nil
		}
		c.diagnostics = append(c.diagnostics, diagnostic)
	case domainanalysis.RecordCapabilityPackage:
		capabilityPackage, ok := record.CapabilityPackage()
		if !ok {
			return nil
		}
		c.capabilityPackages = append(c.capabilityPackages, capabilityPackage)
	}
	return nil
}
