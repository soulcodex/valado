package analysis_test

import (
	"testing"

	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

func TestEvaluatorExceptionIsExactAndSourceScoped(t *testing.T) {
	plan := mustPlan(t,
		[]domainpolicy.Component{
			mustPathComponent(t, "app", "internal/app/**"),
			mustPathComponent(t, "domain", "internal/domain/**"),
			mustExactComponent(t, "legacy", "example.com/legacy"),
		},
		[]domainpolicy.Rule{
			mustRule(t, "app-deps", "app", domainpolicy.RuleKindStandard, nil, nil),
			mustRule(t, "domain-deps", "domain", domainpolicy.RuleKindStandard, nil, nil),
		},
		[]domainpolicy.Exception{
			mustExceptionWithID(t, "app-legacy", "app", "example.com/legacy", "2027-01-31"),
			mustExceptionWithID(t, "domain-legacy", "domain", "example.com/legacy", "2027-01-31"),
		},
	)
	evaluator := domainanalysis.NewEvaluator(plan, evaluatorNow)
	app := evaluator.SelectSource(mustLogicalPath(t, "internal/app/service"))
	domain := evaluator.SelectSource(mustLogicalPath(t, "internal/domain/model"))

	exact := mustEdge(t, "internal/app/service", domainanalysis.DependencyExternal, "example.com/legacy", "")
	if verdict := evaluator.Evaluate(app, exact); verdict != domainanalysis.EdgeAllowed {
		t.Fatalf("exact exception verdict = %v", verdict)
	}
	sibling := mustEdge(t, "internal/app/service", domainanalysis.DependencyExternal, "example.com/legacy/sql", "")
	if verdict := evaluator.Evaluate(app, sibling); verdict != domainanalysis.EdgeDenied {
		t.Fatalf("exception approved sibling: %v", verdict)
	}
	// The domain exception is scoped to the domain source component.
	domainExact := mustEdge(t, "internal/domain/model", domainanalysis.DependencyExternal, "example.com/legacy", "")
	if verdict := evaluator.Evaluate(domain, domainExact); verdict != domainanalysis.EdgeAllowed {
		t.Fatalf("domain exception verdict = %v", verdict)
	}

	denied := mustEdge(t, "internal/app/service", domainanalysis.DependencyExternal, "example.com/other", "")
	if verdict := evaluator.Evaluate(app, denied); verdict != domainanalysis.EdgeDenied {
		t.Fatalf("unrelated external verdict = %v", verdict)
	}
}

func TestEvaluatorExpiredExceptionIsIgnored(t *testing.T) {
	plan := mustPlan(t,
		[]domainpolicy.Component{mustPathComponent(t, "app", "internal/app/**")},
		[]domainpolicy.Rule{mustRule(t, "app-deps", "app", domainpolicy.RuleKindStandard, nil, nil)},
		[]domainpolicy.Exception{mustExceptionWithID(t, "expired", "app", "example.com/legacy", "2026-01-01")},
	)
	evaluator := domainanalysis.NewEvaluator(plan, evaluatorNow)
	source := evaluator.SelectSource(mustLogicalPath(t, "internal/app/service"))
	edge := mustEdge(t, "internal/app/service", domainanalysis.DependencyExternal, "example.com/legacy", "")
	if verdict := evaluator.Evaluate(source, edge); verdict != domainanalysis.EdgeDenied {
		t.Fatalf("expired exception granted the edge: %v", verdict)
	}
}

func TestEvaluatorPermutationsProduceSameVerdicts(t *testing.T) {
	plan := evaluatorPlan(t)
	units := []domainpolicy.LogicalPath{
		mustLogicalPath(t, "internal/app/service"),
		mustLogicalPath(t, "internal/domain/model"),
		mustLogicalPath(t, "internal/other/service"),
	}
	edges := []domainanalysis.DependencyEdge{
		mustEdge(t, "internal/app/service", domainanalysis.DependencyProject,
			"example.com/module/internal/domain", "internal/domain"),
		mustEdge(t, "internal/app/service", domainanalysis.DependencyExternal, "example.com/criteria", ""),
		mustEdge(t, "internal/domain/model", domainanalysis.DependencyStandardLibrary, "fmt", ""),
	}
	verdicts := func(evaluator *domainanalysis.Evaluator) []domainanalysis.EdgeVerdict {
		result := make([]domainanalysis.EdgeVerdict, 0, len(edges))
		for _, unit := range units {
			decision := evaluator.SelectSource(unit)
			for _, edge := range edges {
				result = append(result, evaluator.Evaluate(decision, edge))
			}
		}
		return result
	}
	first := verdicts(domainanalysis.NewEvaluator(plan, evaluatorNow))
	reversed := make([]domainpolicy.Component, 0)
	components := plan.Components()
	for index := len(components) - 1; index >= 0; index-- {
		reversed = append(reversed, components[index])
	}
	reorderedPlan, err := domainpolicy.NewPolicyPlan(domainpolicy.PolicyPlanInput{
		Components: reversed,
		Rules:      plan.Rules(),
		Exceptions: plan.Exceptions(),
		Limits:     plan.Limits(),
	})
	if err != nil {
		t.Fatalf("NewPolicyPlan(reordered): %v", err)
	}
	second := verdicts(domainanalysis.NewEvaluator(reorderedPlan, evaluatorNow))
	if len(first) != len(second) {
		t.Fatalf("verdict lengths = %d, %d", len(first), len(second))
	}
	for index := range first {
		if first[index] != second[index] {
			t.Fatalf("verdict %d = %v, want %v", index, second[index], first[index])
		}
	}
}

func TestEvaluatorDecisionCarriesFactsUsed(t *testing.T) {
	plan := mustPlan(t,
		[]domainpolicy.Component{
			mustPathComponent(t, "app", "internal/app/**"),
			mustPathComponent(t, "domain", "internal/domain/**"),
			mustPathComponent(t, "infra", "internal/app/infra/**"),
			mustExactComponent(t, "legacy", "example.com/legacy"),
		},
		[]domainpolicy.Rule{
			mustRule(t, "app-deps", "app", domainpolicy.RuleKindStandard, nil, nil),
		},
		[]domainpolicy.Exception{
			mustExceptionWithID(t, "app-legacy", "app", "example.com/legacy", "2027-01-31"),
		},
	)
	evaluator := domainanalysis.NewEvaluator(plan, evaluatorNow)
	source := evaluator.SelectSource(mustLogicalPath(t, "internal/app/service"))

	denied := evaluator.DecideWithCapability(source, mustEdge(t,
		"internal/app/service", domainanalysis.DependencyProject,
		"example.com/module/internal/app/infra/db", "internal/app/infra/db"), nil)
	if denied.Verdict() != domainanalysis.EdgeDenied {
		t.Fatalf("denied verdict = %v", denied.Verdict())
	}
	targets := denied.MatchedTargets()
	if len(targets) != 2 || targets[0].String() != "app" || targets[1].String() != "infra" {
		t.Fatalf("matched targets = %v, want [app infra]", targets)
	}
	if _, ok := denied.Exception(); ok {
		t.Fatal("denied decision reported an exception")
	}
	if _, ok := denied.Capability(); ok {
		t.Fatal("ordinary decision reported a capability")
	}

	excepted := evaluator.DecideWithCapability(source, mustEdge(t,
		"internal/app/service", domainanalysis.DependencyExternal, "example.com/legacy", ""), nil)
	if excepted.Verdict() != domainanalysis.EdgeAllowed {
		t.Fatalf("exception verdict = %v", excepted.Verdict())
	}
	exception, ok := excepted.Exception()
	if !ok || exception.ID().String() != "app-legacy" || exception.ExpiresOn() != "2027-01-31" {
		t.Fatalf("exception = %+v, %v", exception, ok)
	}
	unclassified := evaluator.DecideWithCapability(source, mustEdge(t,
		"internal/app/service", domainanalysis.DependencyProject,
		"example.com/module/internal/other", "internal/other"), nil)
	if unclassified.Verdict() != domainanalysis.EdgeUnclassifiedTarget {
		t.Fatalf("unclassified verdict = %v", unclassified.Verdict())
	}
	if targets := unclassified.MatchedTargets(); len(targets) != 0 {
		t.Fatalf("unclassified targets = %v, want none", targets)
	}
}
