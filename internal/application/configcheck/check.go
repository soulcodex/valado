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
	validation, err := c.ValidateAt(ctx, request, time.Now())
	if err != nil {
		return Result{}, err
	}
	return validation.Result(), nil
}

// Validation couples the exact policy plan that passed the full baseline
// pipeline with its result. The plan is absent unless the result is a pass.
type Validation struct {
	result Result
	plan   policy.PolicyPlan
}

// Result returns the completed baseline result.
func (v Validation) Result() Result { return v.result }

// Plan returns the exact validated plan when the baseline result passed.
func (v Validation) Plan() (policy.PolicyPlan, bool) {
	return v.plan, !v.plan.Hash().IsZero()
}

// ValidateAt completes the baseline pipeline once at the supplied evaluation
// instant. It is the single operation that owns target, manifest, adapter, and
// applicability validation for a baseline result.
func (c *ConfigCheck) ValidateAt(ctx context.Context, request Request, at time.Time) (Validation, error) {
	target, failure := c.targets.ResolveRead(ctx, Request{
		Root:   request.Root,
		Config: request.Config,
	})
	if failure != nil {
		result, err := c.resultForFailure(*failure)
		return Validation{result: result}, err
	}

	plan, failure := c.manifests.Compile(ctx, target, at)
	if failure != nil {
		result, err := c.resultForFailure(*failure)
		return Validation{result: result}, err
	}
	if err := ctx.Err(); err != nil {
		result, err := c.analysisIncomplete(target, plan)
		return Validation{result: result}, err
	}

	if len(plan.Capabilities()) > 0 {
		capabilities, err := c.adapter.Describe(ctx)
		if err != nil {
			result, err := c.analysisIncomplete(target, plan)
			return Validation{result: result}, err
		}
		if !capabilities.CapabilityResolution() {
			result, err := c.capabilityUnavailable(target, plan)
			return Validation{result: result}, err
		}
	}

	requests, err := capabilityRequests(plan)
	if err != nil {
		return Validation{}, err
	}
	analysisRequest, err := domainanalysis.NewAnalysisRequest(target, plan.Hash(), requests)
	if err != nil {
		result, err := c.analysisIncomplete(target, plan)
		return Validation{result: result}, err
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
		result, err := c.analysisIncomplete(target, plan)
		return Validation{result: result}, err
	}
	summary, err := verifier.Verify(ctx, c.adapter, analysisRequest)
	if err != nil {
		result, err := c.analysisIncomplete(target, plan)
		return Validation{result: result}, err
	}
	result, err := c.verifiedResult(target, plan, at, summary, collector)
	if err != nil {
		return Validation{}, err
	}
	if result.State() != domainanalysis.StatePass {
		return Validation{result: result}, nil
	}
	return Validation{result: result, plan: plan}, nil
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
