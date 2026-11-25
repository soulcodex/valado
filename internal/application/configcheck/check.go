package configcheck

import (
	"context"
	"fmt"
	"sort"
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
	collector := &evidenceCollector{
		limit:       plan.Limits().MaxFindings(),
		sourceUnits: make(map[string]policy.LogicalPath),
		targetUnits: make(map[string]policy.LogicalPath),
		imports:     make(map[string]domainanalysis.DependencyID),
	}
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
	if counts.Diagnostics() != 0 {
		return c.diagnosticsResult(target, plan, summary, collector.diagnostics)
	}

	evaluator := domainanalysis.NewEvaluator(plan, time.Now())
	capabilityIssues := evaluator.AssessCapabilities(collector.capabilityPackages)
	assessment := assessApplicability(
		plan,
		evaluator,
		sortedSourceUnits(collector.sourceUnits),
		sortedSourceUnits(collector.targetUnits),
		sortedDependencyIDs(collector.imports),
		plan.Limits().MaxFindings(),
	)

	findings := make([]Finding, 0, len(capabilityIssues)+len(assessment.issues))
	for _, issue := range capabilityIssues {
		code, message := capabilityIssueContent(issue.Kind())
		finding, err := safeFinding(domainanalysis.StateInvalidPolicy, code, message, nil)
		if err != nil {
			return Result{}, err
		}
		findings = append(findings, finding)
	}
	for _, issue := range assessment.issues {
		finding, err := safeFinding(domainanalysis.StateInvalidPolicy, issue.code, issue.message, nil)
		if err != nil {
			return Result{}, err
		}
		findings = append(findings, finding)
	}
	sort.Slice(findings, func(i, j int) bool {
		return findingLess(findings[i], findings[j])
	})
	invalidPolicy := len(findings)
	truncated := assessment.truncated
	if limit := plan.Limits().MaxFindings(); len(findings) > limit {
		findings = findings[:limit]
		truncated = true
	}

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
	sourceUnits        map[string]policy.LogicalPath
	targetUnits        map[string]policy.LogicalPath
	imports            map[string]domainanalysis.DependencyID
}

func (c *evidenceCollector) consume(ctx context.Context, record domainanalysis.AnalysisRecord) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	switch record.Kind() {
	case domainanalysis.RecordUnit:
		unit, ok := record.Unit()
		if !ok {
			return nil
		}
		c.sourceUnits[unit.LogicalPath().String()] = unit.LogicalPath()
	case domainanalysis.RecordDependencyEdge:
		edge, ok := record.DependencyEdge()
		if !ok {
			return nil
		}
		if target, ok := edge.TargetUnit(); ok {
			c.targetUnits[target.String()] = target
		}
		if edge.Dependency().Kind() == domainanalysis.DependencyExternal {
			id := edge.Dependency().ID()
			c.imports[id.String()] = id
		}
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
