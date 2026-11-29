package analysis_test

import (
	"testing"

	"github.com/soulcodex/valado/internal/domain/analysis"
	"github.com/soulcodex/valado/internal/domain/policy"
)

func TestEvaluatorRootTargetMatchingIsAdditive(t *testing.T) {
	root := policy.NewRootLogicalPath()
	plan := mustPlan(t,
		[]policy.Component{
			mustPathComponent(t, "app", "app/**"),
			mustPathComponent(t, "all", "**"),
			mustPathComponent(t, "root", "."),
		},
		[]policy.Rule{
			mustRule(t, "app-deps", "app", 10, policy.RuleKindStandard,
				[]policy.TargetRef{policy.NewComponentTargetRef(mustComponentName(t, "root"))}, nil),
		},
		nil,
	)
	evaluator := analysis.NewEvaluator(plan, evaluatorNow)
	source := evaluator.SelectSource(mustLogicalPath(t, "app"))
	targets := evaluator.TargetComponents(root)
	if len(targets) != 2 || targets[0].String() != "all" || targets[1].String() != "root" {
		t.Fatalf("root target components = %v, want [all root]", targets)
	}
	edge, err := analysis.NewDependencyEdge(
		mustLogicalPath(t, "app"),
		mustDependency(t, "example.com/module", analysis.DependencyProject),
		root,
		mustLocation(t, "app/app.go", 5),
	)
	if err != nil {
		t.Fatalf("NewDependencyEdge: %v", err)
	}
	decision := evaluator.DecideWithCapability(source, edge, nil)
	if decision.Verdict() != analysis.EdgeAllowed {
		t.Fatalf("additive root target verdict = %v", decision.Verdict())
	}
	if matched := decision.MatchedTargets(); len(matched) != 2 ||
		matched[0].String() != "all" || matched[1].String() != "root" {
		t.Fatalf("matched root targets = %v", matched)
	}
}

func TestEvaluatorProjectTargetMatching(t *testing.T) {
	evaluator := analysis.NewEvaluator(evaluatorPlan(t), evaluatorNow)
	source := evaluator.SelectSource(mustLogicalPath(t, "internal/app/service"))

	allowed := mustEdge(t, "internal/app/service", analysis.DependencyProject,
		"example.com/module/internal/domain", "internal/domain")
	if verdict := evaluator.Evaluate(source, allowed); verdict != analysis.EdgeAllowed {
		t.Fatalf("allowed project verdict = %v", verdict)
	}

	denied := mustEdge(t, "internal/app/service", analysis.DependencyProject,
		"example.com/module/internal/other", "internal/other")
	if verdict := evaluator.Evaluate(source, denied); verdict != analysis.EdgeUnclassifiedTarget {
		t.Fatalf("undeclared project target verdict = %v", verdict)
	}

	declaredButDenied := mustEdge(t, "internal/app/service", analysis.DependencyProject,
		"example.com/module/internal/app/infra/db", "internal/app/infra/db")
	if verdict := evaluator.Evaluate(source, declaredButDenied); verdict != analysis.EdgeDenied {
		t.Fatalf("declared but unallowed project target verdict = %v", verdict)
	}
}

func TestEvaluatorKindFilterNarrowsComponentMatches(t *testing.T) {
	plan := mustPlan(t,
		[]policy.Component{
			mustPathComponent(t, "app", "internal/app/**"),
			mustPathComponent(t, "domain", "internal/domain/**"),
			mustExactComponent(t, "criteria", "example.com/criteria"),
		},
		[]policy.Rule{
			mustRule(t, "app-deps", "app", 0, policy.RuleKindStandard,
				[]policy.TargetRef{
					policy.NewComponentTargetRef(mustComponentName(t, "domain")),
					policy.NewComponentTargetRef(mustComponentName(t, "criteria")),
				},
				[]policy.AllowedKind{policy.AllowedKindStandardLibrary}),
		},
		nil,
	)
	evaluator := analysis.NewEvaluator(plan, evaluatorNow)
	source := evaluator.SelectSource(mustLogicalPath(t, "internal/app/service"))

	project := mustEdge(t, "internal/app/service", analysis.DependencyProject,
		"example.com/module/internal/domain", "internal/domain")
	if verdict := evaluator.Evaluate(source, project); verdict != analysis.EdgeDenied {
		t.Fatalf("project edge passed a standard-library-only kind filter: %v", verdict)
	}
	external := mustEdge(t, "internal/app/service", analysis.DependencyExternal,
		"example.com/criteria", "")
	if verdict := evaluator.Evaluate(source, external); verdict != analysis.EdgeDenied {
		t.Fatalf("external edge passed a standard-library-only kind filter: %v", verdict)
	}
	standard := mustEdge(t, "internal/app/service", analysis.DependencyStandardLibrary, "fmt", "")
	if verdict := evaluator.Evaluate(source, standard); verdict != analysis.EdgeAllowed {
		t.Fatalf("standard-library edge denied: %v", verdict)
	}
}

func TestEvaluatorStandardLibraryNeedsExplicitGrant(t *testing.T) {
	evaluator := analysis.NewEvaluator(evaluatorPlan(t), evaluatorNow)
	app := evaluator.SelectSource(mustLogicalPath(t, "internal/app/service"))
	granted := mustEdge(t, "internal/app/service", analysis.DependencyStandardLibrary, "fmt", "")
	if verdict := evaluator.Evaluate(app, granted); verdict != analysis.EdgeAllowed {
		t.Fatalf("app standard-library verdict = %v", verdict)
	}
	domain := evaluator.SelectSource(mustLogicalPath(t, "internal/domain/model"))
	denied := mustEdge(t, "internal/domain/model", analysis.DependencyStandardLibrary, "fmt", "")
	if verdict := evaluator.Evaluate(domain, denied); verdict != analysis.EdgeDenied {
		t.Fatalf("domain standard-library verdict = %v", verdict)
	}
}

func TestEvaluatorExactExternalNeverCoversSibling(t *testing.T) {
	plan := mustPlan(t,
		[]policy.Component{
			mustPathComponent(t, "app", "internal/app/**"),
			mustExactComponent(t, "criteria", "example.com/criteria"),
		},
		[]policy.Rule{
			mustRule(t, "app-deps", "app", 0, policy.RuleKindStandard,
				[]policy.TargetRef{policy.NewComponentTargetRef(mustComponentName(t, "criteria"))},
				nil),
		},
		nil,
	)
	evaluator := analysis.NewEvaluator(plan, evaluatorNow)
	source := evaluator.SelectSource(mustLogicalPath(t, "internal/app/service"))

	exact := mustEdge(t, "internal/app/service", analysis.DependencyExternal, "example.com/criteria", "")
	if verdict := evaluator.Evaluate(source, exact); verdict != analysis.EdgeAllowed {
		t.Fatalf("exact external verdict = %v", verdict)
	}
	sibling := mustEdge(t, "internal/app/service", analysis.DependencyExternal, "example.com/criteria/sql", "")
	if verdict := evaluator.Evaluate(source, sibling); verdict != analysis.EdgeDenied {
		t.Fatalf("exact external approved sibling: %v", verdict)
	}
	other := mustEdge(t, "internal/app/service", analysis.DependencyExternal, "example.com/other", "")
	if verdict := evaluator.Evaluate(source, other); verdict != analysis.EdgeDenied {
		t.Fatalf("unlisted external verdict = %v", verdict)
	}
}

func TestEvaluatorSameAndWildcardTargets(t *testing.T) {
	samePlan := mustPlan(t,
		[]policy.Component{
			mustPathComponent(t, "app", "internal/app/**"),
			mustPathComponent(t, "domain", "internal/domain/**"),
		},
		[]policy.Rule{
			mustRule(t, "app-same", "app", 0, policy.RuleKindStandard,
				[]policy.TargetRef{policy.NewSameTargetRef(mustComponentName(t, "app"))}, nil),
		},
		nil,
	)
	sameEvaluator := analysis.NewEvaluator(samePlan, evaluatorNow)
	sameSource := sameEvaluator.SelectSource(mustLogicalPath(t, "internal/app/infra/db"))
	same := mustEdge(t, "internal/app/infra/db", analysis.DependencyProject,
		"example.com/module/internal/app/repo", "internal/app/repo")
	if verdict := sameEvaluator.Evaluate(sameSource, same); verdict != analysis.EdgeAllowed {
		t.Fatalf("same target verdict = %v", verdict)
	}

	wildcardPlan := mustPlan(t,
		[]policy.Component{
			mustPathComponent(t, "app", "internal/app/**"),
			mustPathComponent(t, "domain", "internal/domain/**"),
			mustExactComponent(t, "criteria", "example.com/criteria"),
		},
		[]policy.Rule{
			mustRule(t, "app-composes", "app", 0, policy.RuleKindComposition,
				[]policy.TargetRef{policy.NewAllFirstPartyTargetRef()}, nil),
		},
		nil,
	)
	wildcardEvaluator := analysis.NewEvaluator(wildcardPlan, evaluatorNow)
	wildcardSource := wildcardEvaluator.SelectSource(mustLogicalPath(t, "internal/app/service"))
	wildcard := mustEdge(t, "internal/app/service", analysis.DependencyProject,
		"example.com/module/internal/domain", "internal/domain")
	if verdict := wildcardEvaluator.Evaluate(wildcardSource, wildcard); verdict != analysis.EdgeAllowed {
		t.Fatalf("wildcard project verdict = %v", verdict)
	}
	exactNotExpanded := mustEdge(t, "internal/app/service", analysis.DependencyExternal,
		"example.com/criteria", "")
	if verdict := wildcardEvaluator.Evaluate(wildcardSource, exactNotExpanded); verdict != analysis.EdgeDenied {
		t.Fatalf("wildcard expanded to an exact-import component: %v", verdict)
	}
}
