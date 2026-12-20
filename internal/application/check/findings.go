package check

import (
	"github.com/soulcodex/valado/internal/application/capabilitycompat"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	"github.com/soulcodex/valado/internal/domain/policy"
)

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
	if decision.Ambiguous() {
		sourceUnit := unit
		finding, err := e.semantic(
			domainanalysis.StateInvalidPolicy,
			codeAmbiguousSourceRule,
			messageAmbiguousSourceRule,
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
	if !e.capabilityResolution && capabilitycompat.RequiresResolution(decision) {
		if err := e.recordCapabilityUnavailable(); err != nil {
			return domainanalysis.SourceDecision{}, err
		}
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
	if !e.capabilityResolution && capabilitycompat.RequiresResolution(source) {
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
