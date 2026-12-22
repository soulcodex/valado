package check_test

import (
	"testing"

	applicationpolicy "github.com/soulcodex/valado/internal/application/port"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

func expectedFindingID(
	t *testing.T,
	plan domainpolicy.PolicyPlan,
	state domainanalysis.ResultState,
	codeValue string,
	subject domainanalysis.Subject,
) domainanalysis.FindingID {
	t.Helper()
	message, err := domainanalysis.NewMessage("test message")
	if err != nil {
		t.Fatalf("NewMessage: %v", err)
	}
	finding, err := domainanalysis.NewFinding(domainanalysis.FindingInput{
		Adapter:    adapterIdentity(),
		PolicyHash: plan.Hash(),
		State:      state,
		Code:       mustCode(t, codeValue),
		Subject:    subject,
		Message:    &message,
	})
	if err != nil {
		t.Fatalf("NewFinding: %v", err)
	}
	return finding.ID()
}

func expectedEdgeFindingID(
	t *testing.T,
	plan domainpolicy.PolicyPlan,
	sourceUnit, sourceComponent, dependencyID string,
	kind domainanalysis.DependencyKind,
	ruleID, codeValue string,
) domainanalysis.FindingID {
	t.Helper()
	unit := mustLogicalPath(t, sourceUnit)
	component := mustComponentName(t, sourceComponent)
	dependency := mustDependency(t, dependencyID, kind)
	rule := mustRuleID(t, ruleID)
	subject := domainanalysis.NewSubject(domainanalysis.SubjectInput{
		SourceUnit:      &unit,
		SourceComponent: &component,
		Dependency:      &dependency,
		Rule:            &rule,
	})
	return expectedFindingID(t, plan, domainanalysis.StateViolation, codeValue, subject)
}

func edgeRecordAt(
	t *testing.T,
	sequence domainanalysis.RecordSequence,
	source, dependencyID string,
	kind domainanalysis.DependencyKind,
	target, locationPath string,
	line int,
) domainanalysis.AnalysisRecord {
	t.Helper()
	dependency := mustDependency(t, dependencyID, kind)
	targetUnit := domainpolicy.LogicalPath{}
	if target != "" {
		targetUnit = mustLogicalPath(t, target)
	}
	location, err := domainanalysis.NewLocation(mustLogicalPath(t, locationPath), line)
	if err != nil {
		t.Fatalf("NewLocation: %v", err)
	}
	edge, err := domainanalysis.NewDependencyEdge(
		mustLogicalPath(t, source),
		dependency,
		targetUnit,
		location,
	)
	if err != nil {
		t.Fatalf("NewDependencyEdge: %v", err)
	}
	record, err := domainanalysis.NewDependencyEdgeRecord(sequence, edge)
	if err != nil {
		t.Fatalf("NewDependencyEdgeRecord: %v", err)
	}
	return record
}

func TestCheckObserveFindsTargetBeyondRetentionLimit(t *testing.T) {
	target := repositoryTarget(t)
	plan := denyPlan(t, 1)
	body := []domainanalysis.AnalysisRecord{
		domainanalysis.NewAnalysisStartRecord(0),
		mustUnitRecord(t, 1, "internal/app"),
		edgeRecord(t, 2, "internal/app", "example.com/module/internal/domain",
			domainanalysis.DependencyProject, "internal/domain"),
		edgeRecord(t, 3, "internal/app", "example.com/module/internal/third",
			domainanalysis.DependencyProject, "internal/domain"),
	}
	first := expectedEdgeFindingID(t, plan, "internal/app", "app",
		"example.com/module/internal/domain", domainanalysis.DependencyProject,
		"app-deps", "dependency-not-allowed")
	second := expectedEdgeFindingID(t, plan, "internal/app", "app",
		"example.com/module/internal/third", domainanalysis.DependencyProject,
		"app-deps", "dependency-not-allowed")
	// The retained set keeps the smallest ID, so requesting the larger one
	// proves observation happens before bounded retention.
	targetID := first
	if second.String() > first.String() {
		targetID = second
	}

	checker := newCheck(t, targetStub{target: target}, manifestStub{plan: plan}, staticAdapter(body))
	result, err := checker.Check(t.Context(), applicationpolicy.Request{})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if len(result.Findings()) != 1 || findingID(t, result.Findings()[0]) == targetID {
		t.Fatalf("retained findings = %+v, want the other ID", result.Findings())
	}
	if !result.Summary().Truncated() || result.Summary().Counts().Violations != 2 {
		t.Fatalf("summary = %+v, want exact two violations and truncation", result.Summary())
	}

	execution, err := checker.Observe(t.Context(), applicationpolicy.Request{}, targetID)
	if err != nil {
		t.Fatalf("Observe: %v", err)
	}
	observation, ok := execution.Observation()
	if !ok {
		t.Fatal("target beyond the retention limit was not observed")
	}
	if id := findingID(t, observation.Finding()); id != targetID {
		t.Fatalf("observed id = %s, want %s", id, targetID)
	}
	explanation := observation.Explanation()
	rule, ok := explanation.Rule()
	if !ok || rule.ID().String() != "app-deps" || rule.Component().String() != "app" {
		t.Fatalf("rule = %+v, %v", rule, ok)
	}
	targetExplanation, ok := explanation.Target()
	if !ok || targetExplanation.Kind() != domainanalysis.DependencyProject {
		t.Fatalf("target = %+v, %v", targetExplanation, ok)
	}
	if components := targetExplanation.Components(); len(components) != 1 || components[0].String() != "domain" {
		t.Fatalf("target components = %v", components)
	}
	decision, ok := explanation.Decision()
	if !ok || decision.Verdict() != domainanalysis.EdgeDenied {
		t.Fatalf("decision = %+v, %v", decision, ok)
	}
}

func TestCheckObserveUsesCanonicalEarliestDuplicateLocation(t *testing.T) {
	target := repositoryTarget(t)
	plan := denyPlan(t, 10)
	firstBody := []domainanalysis.AnalysisRecord{
		domainanalysis.NewAnalysisStartRecord(0),
		mustUnitRecord(t, 1, "internal/app"),
		edgeRecordAt(t, 2, "internal/app", "example.com/module/internal/domain",
			domainanalysis.DependencyProject, "internal/domain", "internal/app/z.go", 9),
		edgeRecordAt(t, 3, "internal/app", "example.com/module/internal/domain",
			domainanalysis.DependencyProject, "internal/domain", "internal/app/a.go", 3),
	}
	checker := newCheck(t, targetStub{target: target}, manifestStub{plan: plan}, staticAdapter(firstBody))
	result, err := checker.Check(t.Context(), applicationpolicy.Request{})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if len(result.Findings()) != 1 {
		t.Fatalf("findings = %+v", result.Findings())
	}
	targetID := findingID(t, result.Findings()[0])

	for _, body := range [][]domainanalysis.AnalysisRecord{
		firstBody,
		{
			domainanalysis.NewAnalysisStartRecord(0),
			mustUnitRecord(t, 1, "internal/app"),
			edgeRecordAt(t, 2, "internal/app", "example.com/module/internal/domain",
				domainanalysis.DependencyProject, "internal/domain", "internal/app/a.go", 3),
			edgeRecordAt(t, 3, "internal/app", "example.com/module/internal/domain",
				domainanalysis.DependencyProject, "internal/domain", "internal/app/z.go", 9),
		},
	} {
		execution, err := newCheck(t, targetStub{target: target}, manifestStub{plan: plan},
			staticAdapter(body)).Observe(t.Context(), applicationpolicy.Request{}, targetID)
		if err != nil {
			t.Fatalf("Observe: %v", err)
		}
		observation, ok := execution.Observation()
		if !ok {
			t.Fatal("duplicate target was not observed")
		}
		location, ok := observation.Finding().Location()
		if !ok || location.Path().String() != "internal/app/a.go" || location.Line() != 3 {
			t.Fatalf("location = %+v, %v, want internal/app/a.go:3", location, ok)
		}
	}
}

func TestCheckObserveExplainsUnclassifiedTarget(t *testing.T) {
	target := repositoryTarget(t)
	plan := denyPlan(t, 10)
	body := []domainanalysis.AnalysisRecord{
		domainanalysis.NewAnalysisStartRecord(0),
		mustUnitRecord(t, 1, "internal/app"),
		edgeRecord(t, 2, "internal/app", "example.com/module/internal/other",
			domainanalysis.DependencyProject, "internal/other"),
	}
	checker := newCheck(t, targetStub{target: target}, manifestStub{plan: plan}, staticAdapter(body))
	result, err := checker.Check(t.Context(), applicationpolicy.Request{})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if len(result.Findings()) != 1 {
		t.Fatalf("findings = %+v", result.Findings())
	}
	execution, err := checker.Observe(t.Context(), applicationpolicy.Request{}, findingID(t, result.Findings()[0]))
	if err != nil {
		t.Fatalf("Observe: %v", err)
	}
	observation, ok := execution.Observation()
	if !ok {
		t.Fatal("unclassified target was not observed")
	}
	explanation := observation.Explanation()
	rule, ok := explanation.Rule()
	if !ok || rule.ID().String() != "app-deps" {
		t.Fatalf("rule = %+v, %v", rule, ok)
	}
	targetExplanation, ok := explanation.Target()
	if !ok || targetExplanation.Kind() != domainanalysis.DependencyProject {
		t.Fatalf("target = %+v, %v", targetExplanation, ok)
	}
	if components := targetExplanation.Components(); len(components) != 0 {
		t.Fatalf("target components = %v, want none", components)
	}
	decision, ok := explanation.Decision()
	if !ok || decision.Verdict() != domainanalysis.EdgeUnclassifiedTarget {
		t.Fatalf("decision = %+v, %v", decision, ok)
	}
}
