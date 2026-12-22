package analysis_test

import (
	"testing"

	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

func TestEvaluatorRootTargetMatchingIsAdditive(t *testing.T) {
	root := domainpolicy.NewRootLogicalPath()
	plan := mustPlan(t,
		[]domainpolicy.Component{
			mustPathComponent(t, "app", "app/**"),
			mustPathComponent(t, "all", "**"),
			mustPathComponent(t, "root", "."),
		},
		[]domainpolicy.Rule{
			mustRule(t, "app-deps", "app", domainpolicy.RuleKindStandard,
				[]domainpolicy.TargetRef{domainpolicy.NewComponentTargetRef(mustComponentName(t, "root"))}, nil),
		},
		nil,
	)
	evaluator := domainanalysis.NewEvaluator(plan, evaluatorNow)
	source := evaluator.SelectSource(mustLogicalPath(t, "app"))
	targets := evaluator.TargetComponents(root)
	if len(targets) != 2 || targets[0].String() != "all" || targets[1].String() != "root" {
		t.Fatalf("root target components = %v, want [all root]", targets)
	}
	edge, err := domainanalysis.NewDependencyEdge(
		mustLogicalPath(t, "app"),
		mustDependency(t, "example.com/module", domainanalysis.DependencyProject),
		root,
		mustLocation(t, "app/app.go", 5),
	)
	if err != nil {
		t.Fatalf("NewDependencyEdge: %v", err)
	}
	decision := evaluator.DecideWithCapability(source, edge, nil)
	if decision.Verdict() != domainanalysis.EdgeAllowed {
		t.Fatalf("additive root target verdict = %v", decision.Verdict())
	}
	if matched := decision.MatchedTargets(); len(matched) != 2 ||
		matched[0].String() != "all" || matched[1].String() != "root" {
		t.Fatalf("matched root targets = %v", matched)
	}
}

func TestEvaluatorProjectTargetMatching(t *testing.T) {
	evaluator := domainanalysis.NewEvaluator(evaluatorPlan(t), evaluatorNow)
	source := evaluator.SelectSource(mustLogicalPath(t, "internal/app/service"))

	allowed := mustEdge(t, "internal/app/service", domainanalysis.DependencyProject,
		"example.com/module/internal/domain", "internal/domain")
	if verdict := evaluator.Evaluate(source, allowed); verdict != domainanalysis.EdgeAllowed {
		t.Fatalf("allowed project verdict = %v", verdict)
	}

	denied := mustEdge(t, "internal/app/service", domainanalysis.DependencyProject,
		"example.com/module/internal/other", "internal/other")
	if verdict := evaluator.Evaluate(source, denied); verdict != domainanalysis.EdgeUnclassifiedTarget {
		t.Fatalf("undeclared project target verdict = %v", verdict)
	}

	declaredButDenied := mustEdge(t, "internal/app/service", domainanalysis.DependencyProject,
		"example.com/module/internal/app/infra/db", "internal/app/infra/db")
	if verdict := evaluator.Evaluate(source, declaredButDenied); verdict != domainanalysis.EdgeDenied {
		t.Fatalf("declared but unallowed project target verdict = %v", verdict)
	}
}

func TestEvaluatorKindFilterNarrowsComponentMatches(t *testing.T) {
	plan := mustPlan(t,
		[]domainpolicy.Component{
			mustPathComponent(t, "app", "internal/app/**"),
			mustPathComponent(t, "domain", "internal/domain/**"),
			mustExactComponent(t, "criteria", "example.com/criteria"),
		},
		[]domainpolicy.Rule{
			mustRule(t, "app-deps", "app", domainpolicy.RuleKindStandard,
				[]domainpolicy.TargetRef{
					domainpolicy.NewComponentTargetRef(mustComponentName(t, "domain")),
					domainpolicy.NewComponentTargetRef(mustComponentName(t, "criteria")),
				},
				[]domainpolicy.AllowedKind{domainpolicy.AllowedKindStandardLibrary}),
		},
		nil,
	)
	evaluator := domainanalysis.NewEvaluator(plan, evaluatorNow)
	source := evaluator.SelectSource(mustLogicalPath(t, "internal/app/service"))

	project := mustEdge(t, "internal/app/service", domainanalysis.DependencyProject,
		"example.com/module/internal/domain", "internal/domain")
	if verdict := evaluator.Evaluate(source, project); verdict != domainanalysis.EdgeDenied {
		t.Fatalf("project edge passed a standard-library-only kind filter: %v", verdict)
	}
	external := mustEdge(t, "internal/app/service", domainanalysis.DependencyExternal,
		"example.com/criteria", "")
	if verdict := evaluator.Evaluate(source, external); verdict != domainanalysis.EdgeDenied {
		t.Fatalf("external edge passed a standard-library-only kind filter: %v", verdict)
	}
	standard := mustEdge(t, "internal/app/service", domainanalysis.DependencyStandardLibrary, "fmt", "")
	if verdict := evaluator.Evaluate(source, standard); verdict != domainanalysis.EdgeAllowed {
		t.Fatalf("standard-library edge denied: %v", verdict)
	}
}

func TestEvaluatorStandardLibraryNeedsExplicitGrant(t *testing.T) {
	evaluator := domainanalysis.NewEvaluator(evaluatorPlan(t), evaluatorNow)
	app := evaluator.SelectSource(mustLogicalPath(t, "internal/app/service"))
	granted := mustEdge(t, "internal/app/service", domainanalysis.DependencyStandardLibrary, "fmt", "")
	if verdict := evaluator.Evaluate(app, granted); verdict != domainanalysis.EdgeAllowed {
		t.Fatalf("app standard-library verdict = %v", verdict)
	}
	domain := evaluator.SelectSource(mustLogicalPath(t, "internal/domain/model"))
	denied := mustEdge(t, "internal/domain/model", domainanalysis.DependencyStandardLibrary, "fmt", "")
	if verdict := evaluator.Evaluate(domain, denied); verdict != domainanalysis.EdgeDenied {
		t.Fatalf("domain standard-library verdict = %v", verdict)
	}
}

func TestEvaluatorExactExternalNeverCoversSibling(t *testing.T) {
	plan := mustPlan(t,
		[]domainpolicy.Component{
			mustPathComponent(t, "app", "internal/app/**"),
			mustExactComponent(t, "criteria", "example.com/criteria"),
		},
		[]domainpolicy.Rule{
			mustRule(t, "app-deps", "app", domainpolicy.RuleKindStandard,
				[]domainpolicy.TargetRef{domainpolicy.NewComponentTargetRef(mustComponentName(t, "criteria"))},
				nil),
		},
		nil,
	)
	evaluator := domainanalysis.NewEvaluator(plan, evaluatorNow)
	source := evaluator.SelectSource(mustLogicalPath(t, "internal/app/service"))

	exact := mustEdge(t, "internal/app/service", domainanalysis.DependencyExternal, "example.com/criteria", "")
	if verdict := evaluator.Evaluate(source, exact); verdict != domainanalysis.EdgeAllowed {
		t.Fatalf("exact external verdict = %v", verdict)
	}
	sibling := mustEdge(t, "internal/app/service", domainanalysis.DependencyExternal, "example.com/criteria/sql", "")
	if verdict := evaluator.Evaluate(source, sibling); verdict != domainanalysis.EdgeDenied {
		t.Fatalf("exact external approved sibling: %v", verdict)
	}
	other := mustEdge(t, "internal/app/service", domainanalysis.DependencyExternal, "example.com/other", "")
	if verdict := evaluator.Evaluate(source, other); verdict != domainanalysis.EdgeDenied {
		t.Fatalf("unlisted external verdict = %v", verdict)
	}
}

func TestEvaluatorSameAndWildcardTargets(t *testing.T) {
	samePlan := mustPlan(t,
		[]domainpolicy.Component{
			mustPathComponent(t, "app", "internal/app/**"),
			mustPathComponent(t, "domain", "internal/domain/**"),
		},
		[]domainpolicy.Rule{
			mustRule(t, "app-same", "app", domainpolicy.RuleKindStandard,
				[]domainpolicy.TargetRef{domainpolicy.NewSameTargetRef(mustComponentName(t, "app"))}, nil),
		},
		nil,
	)
	sameEvaluator := domainanalysis.NewEvaluator(samePlan, evaluatorNow)
	sameSource := sameEvaluator.SelectSource(mustLogicalPath(t, "internal/app/infra/db"))
	same := mustEdge(t, "internal/app/infra/db", domainanalysis.DependencyProject,
		"example.com/module/internal/app/repo", "internal/app/repo")
	if verdict := sameEvaluator.Evaluate(sameSource, same); verdict != domainanalysis.EdgeAllowed {
		t.Fatalf("same target verdict = %v", verdict)
	}

	wildcardPlan := mustPlan(t,
		[]domainpolicy.Component{
			mustPathComponent(t, "app", "internal/app/**"),
			mustPathComponent(t, "domain", "internal/domain/**"),
			mustExactComponent(t, "criteria", "example.com/criteria"),
		},
		[]domainpolicy.Rule{
			mustRule(t, "app-composes", "app", domainpolicy.RuleKindComposition,
				[]domainpolicy.TargetRef{domainpolicy.NewAllFirstPartyTargetRef()}, nil),
		},
		nil,
	)
	wildcardEvaluator := domainanalysis.NewEvaluator(wildcardPlan, evaluatorNow)
	wildcardSource := wildcardEvaluator.SelectSource(mustLogicalPath(t, "internal/app/service"))
	wildcard := mustEdge(t, "internal/app/service", domainanalysis.DependencyProject,
		"example.com/module/internal/domain", "internal/domain")
	if verdict := wildcardEvaluator.Evaluate(wildcardSource, wildcard); verdict != domainanalysis.EdgeAllowed {
		t.Fatalf("wildcard project verdict = %v", verdict)
	}
	exactNotExpanded := mustEdge(t, "internal/app/service", domainanalysis.DependencyExternal,
		"example.com/criteria", "")
	if verdict := wildcardEvaluator.Evaluate(wildcardSource, exactNotExpanded); verdict != domainanalysis.EdgeDenied {
		t.Fatalf("wildcard expanded to an exact-import component: %v", verdict)
	}
}
