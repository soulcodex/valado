package check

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

// Dependencies are the application-owned ports consumed by a dependency check.
type Dependencies struct {
	Targets   port.TargetResolver
	Manifests port.ManifestCompiler
	Adapter   port.Adapter
}

// Check evaluates verified direct dependency evidence against one policy plan.
type Check struct {
	targets   port.TargetResolver
	manifests port.ManifestCompiler
	adapter   port.Adapter
}

// New constructs the dependency-check use case.
func New(dependencies Dependencies) (*Check, error) {
	if dependencies.Targets == nil {
		return nil, fmt.Errorf("check target resolver must be set")
	}
	if dependencies.Manifests == nil {
		return nil, fmt.Errorf("check manifest compiler must be set")
	}
	if dependencies.Adapter == nil {
		return nil, fmt.Errorf("check analysis adapter must be set")
	}
	return &Check{
		targets:   dependencies.Targets,
		manifests: dependencies.Manifests,
		adapter:   dependencies.Adapter,
	}, nil
}

// Check completes one read-only dependency policy evaluation.
func (c *Check) Check(ctx context.Context, request port.Request) (Result, error) {
	execution, err := c.execute(ctx, request, nil)
	return execution.Result(), err
}

// Observe completes the same full dependency policy evaluation as Check and
// retains the canonical observation for one requested finding ID. The finding ID
// never narrows the target, analysis request, adapter scope, or verifier run.
func (c *Check) Observe(
	ctx context.Context,
	request port.Request,
	target domainanalysis.FindingID,
) (Execution, error) {
	if target.IsZero() {
		return Execution{}, fmt.Errorf("observed finding id must not be zero")
	}
	return c.execute(ctx, request, &target)
}

func (c *Check) execute(
	ctx context.Context,
	request port.Request,
	target *domainanalysis.FindingID,
) (Execution, error) {
	at := time.Now()
	repositoryTarget, failure := c.targets.ResolveRead(ctx, request)
	if failure != nil {
		return executionForResult(baselineForFailure(*failure))
	}

	plan, failure := c.manifests.Compile(ctx, repositoryTarget, at)
	if failure != nil {
		return executionForResult(baselineForFailure(*failure))
	}

	capabilities, err := c.adapter.Describe(ctx)
	if err != nil {
		return executionForResult(c.descriptionIncomplete(repositoryTarget))
	}
	identity := capabilities.Identity()

	if err := ctx.Err(); err != nil {
		return executionForResult(c.analysisIncomplete(repositoryTarget, plan, identity))
	}
	if len(plan.Capabilities()) > 0 && !capabilities.CapabilityResolution() {
		return executionForResult(c.capabilityUnavailable(repositoryTarget, plan, identity))
	}

	requests, err := capabilityRequests(plan)
	if err != nil {
		return executionForResult(c.analysisIncomplete(repositoryTarget, plan, identity))
	}
	analysisRequest, err := domainanalysis.NewAnalysisRequest(repositoryTarget, plan.Hash(), requests)
	if err != nil {
		return executionForResult(c.analysisIncomplete(repositoryTarget, plan, identity))
	}
	evaluator := domainanalysis.NewEvaluator(plan, at)
	evaluation := newEvaluation(plan, identity, target)
	verifier, err := appanalysis.NewVerifier(
		appanalysis.Options{QueueLimit: verifierQueueLimit},
		evaluation.consume(evaluator),
	)
	if err != nil {
		return executionForResult(c.analysisIncomplete(repositoryTarget, plan, identity))
	}
	summary, err := verifier.Verify(ctx, c.adapter, analysisRequest)
	if err != nil {
		return executionForResult(c.analysisIncomplete(repositoryTarget, plan, identity))
	}
	if err := evaluation.assessCapabilities(evaluator); err != nil {
		return executionForResult(c.analysisIncomplete(repositoryTarget, plan, identity))
	}
	result, err := evaluation.finish(repositoryTarget, plan, summary)
	if err != nil {
		return Execution{}, err
	}
	return Execution{result: result, observation: evaluation.observation}, nil
}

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

type evaluation struct {
	plan               policy.PolicyPlan
	identity           domainanalysis.AdapterIdentity
	decisions          map[string]domainanalysis.SourceDecision
	observedContexts   map[string]struct{}
	capabilityPackages []domainanalysis.CapabilityPackage
	capabilityUses     map[string][]domainanalysis.CapabilityUse
	retained           *retainedFindings
	counts             domainanalysis.ResultCounts
	target             *domainanalysis.FindingID
	observation        *Observation
}

func newEvaluation(
	plan policy.PolicyPlan,
	identity domainanalysis.AdapterIdentity,
	target *domainanalysis.FindingID,
) *evaluation {
	return &evaluation{
		plan:             plan,
		identity:         identity,
		decisions:        make(map[string]domainanalysis.SourceDecision),
		observedContexts: make(map[string]struct{}),
		capabilityUses:   make(map[string][]domainanalysis.CapabilityUse),
		retained:         newRetainedFindings(plan.Limits().MaxFindings()),
		target:           target,
	}
}

func (e *evaluation) consume(evaluator *domainanalysis.Evaluator) appanalysis.RecordConsumer {
	return func(ctx context.Context, record domainanalysis.AnalysisRecord) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		switch record.Kind() {
		case domainanalysis.RecordUnit:
			unit, ok := record.Unit()
			if !ok {
				return fmt.Errorf("unit record payload is missing")
			}
			_, err := e.sourceDecision(evaluator, unit.LogicalPath())
			return err
		case domainanalysis.RecordDependencyEdge:
			edge, ok := record.DependencyEdge()
			if !ok {
				return fmt.Errorf("dependency edge record payload is missing")
			}
			return e.evaluateEdge(evaluator, edge)
		case domainanalysis.RecordCapabilityPackage:
			capabilityPackage, ok := record.CapabilityPackage()
			if !ok {
				return fmt.Errorf("capability package record payload is missing")
			}
			e.capabilityPackages = append(e.capabilityPackages, capabilityPackage)
			return nil
		case domainanalysis.RecordCapabilityUse:
			capabilityUse, ok := record.CapabilityUse()
			if !ok {
				return fmt.Errorf("capability use record payload is missing")
			}
			key := capabilityUseKey(capabilityUse.SourceUnit(), capabilityUse.Package().String())
			e.capabilityUses[key] = append(e.capabilityUses[key], capabilityUse)
			return nil
		case domainanalysis.RecordDiagnostic:
			diagnostic, ok := record.Diagnostic()
			if !ok {
				return fmt.Errorf("diagnostic record payload is missing")
			}
			return e.evaluateDiagnostic(diagnostic)
		default:
			return nil
		}
	}
}

func (e *evaluation) sourceDecision(
	evaluator *domainanalysis.Evaluator,
	unit policy.LogicalPath,
) (domainanalysis.SourceDecision, error) {
	key := unit.String()
	if decision, ok := e.decisions[key]; ok {
		return decision, nil
	}
	decision := evaluator.SelectSource(unit)
	e.decisions[key] = decision
	explanation := e.sourceExplanation(evaluator, unit, decision)
	if decision.Tied() {
		sourceUnit := unit
		finding, err := e.semantic(
			domainanalysis.StateInvalidPolicy,
			codePriorityTie,
			messagePriorityTie,
			domainanalysis.NewSubject(domainanalysis.SubjectInput{SourceUnit: &sourceUnit}),
			nil,
		)
		if err != nil {
			return domainanalysis.SourceDecision{}, err
		}
		e.counts.InvalidPolicy++
		e.add(finding, explanation)
		return decision, nil
	}
	if _, ok := decision.Rule(); !ok {
		sourceUnit := unit
		finding, err := e.violation(
			codeUnclassifiedFirstPartyUnit,
			messageUnclassifiedFirstPartyUnit,
			domainanalysis.NewSubject(domainanalysis.SubjectInput{SourceUnit: &sourceUnit}),
			nil,
		)
		if err != nil {
			return domainanalysis.SourceDecision{}, err
		}
		e.counts.Violations++
		e.add(finding, explanation)
		return decision, nil
	}
	if err := e.observeContext(evaluator, unit, decision); err != nil {
		return domainanalysis.SourceDecision{}, err
	}
	return decision, nil
}

func (e *evaluation) observeContext(
	evaluator *domainanalysis.Evaluator,
	unit policy.LogicalPath,
	decision domainanalysis.SourceDecision,
) error {
	value, ok := decision.Context()
	if !ok {
		return nil
	}
	key := value.String()
	if _, observed := e.observedContexts[key]; observed {
		return nil
	}
	e.observedContexts[key] = struct{}{}
	contexts := e.plan.Contexts()
	if !contexts.IsDeclared() || contexts.Declares(value) {
		return nil
	}
	finding, err := e.violation(
		codeUndeclaredContext,
		messageUndeclaredContext,
		domainanalysis.NewSubject(domainanalysis.SubjectInput{Context: &value}),
		nil,
	)
	if err != nil {
		return err
	}
	explanation := e.sourceExplanation(evaluator, unit, decision)
	context := contextExplanation(e.plan, value)
	explanation.context = &context
	e.counts.Violations++
	e.add(finding, explanation)
	return nil
}

func (e *evaluation) evaluateEdge(
	evaluator *domainanalysis.Evaluator,
	edge domainanalysis.DependencyEdge,
) error {
	source, err := e.sourceDecision(evaluator, edge.SourceUnit())
	if err != nil {
		return err
	}
	rule, ok := source.Rule()
	if !ok {
		return nil
	}
	location, err := locationForEdge(edge)
	if err != nil {
		return err
	}
	sourceUnit := edge.SourceUnit()
	sourceComponent := rule.From()
	dependency := edge.Dependency()
	ruleID := rule.ID()
	subjectInput := domainanalysis.SubjectInput{
		SourceUnit:      &sourceUnit,
		SourceComponent: &sourceComponent,
		Dependency:      &dependency,
		Rule:            &ruleID,
	}
	if context, ok := source.Context(); ok {
		subjectInput.Context = &context
	}
	uses := e.capabilityUses[capabilityUseKey(edge.SourceUnit(), edge.Dependency().ID().String())]
	decision := evaluator.DecideWithCapability(source, edge, uses)
	if capability, ok := decision.Capability(); ok {
		name := capability.Name()
		subjectInput.Capability = &name
	}
	subject := domainanalysis.NewSubject(subjectInput)

	if decision.Verdict() == domainanalysis.EdgeAllowed {
		return nil
	}
	code, message := codeDependencyNotAllowed, messageDependencyNotAllowed
	if decision.Verdict() == domainanalysis.EdgeUnclassifiedTarget {
		code, message = codeUnclassifiedFirstPartyTarget, messageUnclassifiedFirstPartyTarget
	}
	finding, err := e.violation(code, message, subject, location)
	if err != nil {
		return err
	}
	e.counts.Violations++
	e.add(finding, e.edgeExplanation(evaluator, source, edge, decision))
	return nil
}

func (e *evaluation) evaluateDiagnostic(diagnostic domainanalysis.Diagnostic) error {
	location, err := locationForDiagnostic(diagnostic)
	if err != nil {
		return err
	}
	finding, err := e.semantic(
		domainanalysis.StateIncomplete,
		diagnostic.Code().String(),
		diagnostic.Message().String(),
		domainanalysis.Subject{},
		location,
	)
	if err != nil {
		return err
	}
	e.counts.Incomplete++
	e.add(finding, Explanation{})
	return nil
}

func (e *evaluation) semantic(
	state domainanalysis.ResultState,
	code, message string,
	subject domainanalysis.Subject,
	location *Location,
) (domainanalysis.Finding, error) {
	codeValue, err := domainanalysis.NewCode(code)
	if err != nil {
		return domainanalysis.Finding{}, err
	}
	messageValue, err := domainanalysis.NewMessage(message)
	if err != nil {
		return domainanalysis.Finding{}, err
	}
	var domainLocation *domainanalysis.Location
	if location != nil {
		value, err := domainanalysis.NewLocation(location.Path(), location.Line())
		if err != nil {
			return domainanalysis.Finding{}, err
		}
		domainLocation = &value
	}
	return domainanalysis.NewFinding(domainanalysis.FindingInput{
		Adapter:    e.identity,
		PolicyHash: e.plan.Hash(),
		State:      state,
		Code:       codeValue,
		Subject:    subject,
		Location:   domainLocation,
		Message:    &messageValue,
	})
}

func (e *evaluation) violation(
	code, message string,
	subject domainanalysis.Subject,
	location *Location,
) (domainanalysis.Finding, error) {
	return e.semantic(domainanalysis.StateViolation, code, message, subject, location)
}

func (e *evaluation) add(finding domainanalysis.Finding, explanation Explanation) {
	e.retained.add(finding)
	e.observe(finding, explanation)
}

func (e *evaluation) assessCapabilities(evaluator *domainanalysis.Evaluator) error {
	if len(e.plan.Capabilities()) == 0 || e.counts.Incomplete != 0 {
		return nil
	}
	for _, issue := range evaluator.AssessCapabilities(e.capabilityPackages) {
		code, message := capabilityIssueContent(issue.Kind())
		capability := issue.Capability().Name()
		finding, err := e.semantic(
			domainanalysis.StateInvalidPolicy,
			code,
			message,
			domainanalysis.NewSubject(domainanalysis.SubjectInput{Capability: &capability}),
			nil,
		)
		if err != nil {
			return err
		}
		e.counts.InvalidPolicy++
		e.add(finding, Explanation{})
	}
	return nil
}

func capabilityUseKey(sourceUnit policy.LogicalPath, packageID string) string {
	return sourceUnit.String() + "\x00" + packageID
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

func (e *evaluation) finish(
	target policy.RepositoryTarget,
	plan policy.PolicyPlan,
	summary domainanalysis.AnalysisSummary,
) (Result, error) {
	counts := e.counts
	counts.Units = summary.Counts().Units()
	counts.Edges = summary.Counts().DependencyEdges()
	findings, truncated := e.retained.final()
	state := stateFor(counts)
	resultSummary, err := domainanalysis.NewResultSummary(counts, truncated)
	if err != nil {
		return Result{}, err
	}
	if state == domainanalysis.StatePass {
		findings = []Finding{}
	}
	return NewResult(ResultInput{
		State:      state,
		PolicyHash: plan.Hash(),
		Config:     target.ConfigProvenance(),
		Summary:    resultSummary,
		Findings:   findings,
	})
}

func stateFor(counts domainanalysis.ResultCounts) domainanalysis.ResultState {
	switch {
	case counts.InvalidPolicy > 0:
		return domainanalysis.StateInvalidPolicy
	case counts.Incomplete > 0:
		return domainanalysis.StateIncomplete
	case counts.Violations > 0:
		return domainanalysis.StateViolation
	default:
		return domainanalysis.StatePass
	}
}
