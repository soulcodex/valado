package analysis_test

import (
	"testing"

	"github.com/soulcodex/valado/internal/domain/analysis"
	"github.com/soulcodex/valado/internal/domain/policy"
)

func TestEvaluatorSelectsDeterministicSourceRule(t *testing.T) {
	evaluator := analysis.NewEvaluator(evaluatorPlan(t), evaluatorNow)

	app := evaluator.SelectSource(mustLogicalPath(t, "internal/app/service"))
	rule, ok := app.Rule()
	if !ok || rule.ID().String() != "app-deps" {
		t.Fatalf("app source = %v, %v", rule.ID(), ok)
	}
	domain := evaluator.SelectSource(mustLogicalPath(t, "internal/domain/model"))
	rule, ok = domain.Rule()
	if !ok || rule.ID().String() != "domain-pure" {
		t.Fatalf("domain source = %v, %v", rule.ID(), ok)
	}

	unclassified := evaluator.SelectSource(mustLogicalPath(t, "internal/other/service"))
	if _, ok := unclassified.Rule(); ok || unclassified.Tied() {
		t.Fatal("unmatched unit selected a rule")
	}
}

func TestEvaluatorReportsCrossComponentPriorityTie(t *testing.T) {
	plan := mustPlan(t,
		[]policy.Component{
			mustPathComponent(t, "app", "internal/**"),
			mustPathComponent(t, "infra", "internal/app/**"),
		},
		[]policy.Rule{
			mustRule(t, "app-deps", "app", 10, policy.RuleKindStandard, nil, nil),
			mustRule(t, "infra-deps", "infra", 10, policy.RuleKindStandard, nil, nil),
		},
		nil,
	)
	decision := analysis.NewEvaluator(plan, evaluatorNow).SelectSource(mustLogicalPath(t, "internal/app/service"))
	if !decision.Tied() {
		t.Fatal("cross-component top-priority tie was not reported")
	}
	if _, ok := decision.Rule(); ok {
		t.Fatal("tied source selection returned a rule")
	}
}

func TestEvaluatorRootOverlapUsesNormalPriorityAndTie(t *testing.T) {
	root := policy.NewRootLogicalPath()
	components := []policy.Component{
		mustPathComponent(t, "all", "**"),
		mustPathComponent(t, "root", "."),
	}
	prioritized := mustPlan(t, components,
		[]policy.Rule{
			mustRule(t, "all-deps", "all", 10, policy.RuleKindStandard, nil, nil),
			mustRule(t, "root-deps", "root", 20, policy.RuleKindStandard, nil, nil),
		},
		nil,
	)
	evaluator := analysis.NewEvaluator(prioritized, evaluatorNow)
	decision := evaluator.SelectSource(root)
	rule, ok := decision.Rule()
	if !ok || rule.ID().String() != "root-deps" {
		t.Fatalf("root source rule = %v, %v; want root-deps", rule.ID(), ok)
	}
	sources := evaluator.SourceComponents(root)
	if len(sources) != 2 || sources[0].String() != "all" || sources[1].String() != "root" {
		t.Fatalf("root source components = %v, want [all root]", sources)
	}

	tied := mustPlan(t, components,
		[]policy.Rule{
			mustRule(t, "all-deps", "all", 10, policy.RuleKindStandard, nil, nil),
			mustRule(t, "root-deps", "root", 10, policy.RuleKindStandard, nil, nil),
		},
		nil,
	)
	if decision := analysis.NewEvaluator(tied, evaluatorNow).SelectSource(root); !decision.Tied() {
		t.Fatal("root overlap tie was not reported")
	}
}

func TestEvaluatorRootOverlapInventsNoContext(t *testing.T) {
	root := policy.NewRootLogicalPath()
	plan := mustPlan(t,
		[]policy.Component{
			mustPathComponent(t, "root", ".", "{context}/**"),
			mustPathComponent(t, "all", "**"),
		},
		[]policy.Rule{
			mustRule(t, "root-deps", "root", 10, policy.RuleKindStandard, nil, nil),
			mustRule(t, "all-deps", "all", 0, policy.RuleKindStandard, nil, nil),
		},
		nil,
	)
	decision := analysis.NewEvaluator(plan, evaluatorNow).SelectSource(root)
	if _, ok := decision.Rule(); !ok {
		t.Fatal("root source did not select a rule")
	}
	if context, ok := decision.Context(); ok {
		t.Fatalf("root source invented context %q", context)
	}
}

func TestEvaluatorCapturesWinningSourceContext(t *testing.T) {
	plan := mustPlan(t,
		[]policy.Component{
			mustPathComponent(t, "app", "internal/**", "internal/{context}/app/**"),
		},
		[]policy.Rule{
			mustRule(t, "app-deps", "app", 0, policy.RuleKindStandard, nil, nil),
		},
		nil,
	)
	decision := analysis.NewEvaluator(plan, evaluatorNow).SelectSource(
		mustLogicalPath(t, "internal/Accounts/app"),
	)
	context, ok := decision.Context()
	if !ok || context.String() != "Accounts" {
		t.Fatalf("context = %q, %v; want Accounts, true", context, ok)
	}
}

func TestEvaluatorUsesFirstCanonicalContextSelector(t *testing.T) {
	plan := mustPlan(t,
		[]policy.Component{
			mustPathComponent(t, "app", "**/{context}/service", "internal/{context}/app/**"),
		},
		[]policy.Rule{
			mustRule(t, "app-deps", "app", 0, policy.RuleKindStandard, nil, nil),
		},
		nil,
	)
	decision := analysis.NewEvaluator(plan, evaluatorNow).SelectSource(
		mustLogicalPath(t, "internal/accounts/app/service"),
	)
	context, ok := decision.Context()
	if !ok || context.String() != "app" {
		t.Fatalf("context = %q, %v; want app, true", context, ok)
	}
}

func TestEvaluatorContextRequiresWinningSourceComponent(t *testing.T) {
	plan := mustPlan(t,
		[]policy.Component{
			mustPathComponent(t, "contextual", "internal/{context}/**"),
			mustPathComponent(t, "unscoped", "internal/**"),
		},
		[]policy.Rule{
			mustRule(t, "contextual-deps", "contextual", 10, policy.RuleKindStandard, nil, nil),
			mustRule(t, "unscoped-deps", "unscoped", 20, policy.RuleKindStandard, nil, nil),
		},
		nil,
	)
	decision := analysis.NewEvaluator(plan, evaluatorNow).SelectSource(
		mustLogicalPath(t, "internal/billing/app"),
	)
	rule, ok := decision.Rule()
	if !ok || rule.ID().String() != "unscoped-deps" {
		t.Fatalf("rule = %v, %v; want unscoped-deps", rule.ID(), ok)
	}
	if context, ok := decision.Context(); ok {
		t.Fatalf("non-winning component supplied context %q", context)
	}
}

func TestEvaluatorTieSuppliesNoContext(t *testing.T) {
	plan := mustPlan(t,
		[]policy.Component{
			mustPathComponent(t, "alpha", "internal/{context}/**"),
			mustPathComponent(t, "beta", "internal/**"),
		},
		[]policy.Rule{
			mustRule(t, "alpha-deps", "alpha", 10, policy.RuleKindStandard, nil, nil),
			mustRule(t, "beta-deps", "beta", 10, policy.RuleKindStandard, nil, nil),
		},
		nil,
	)
	decision := analysis.NewEvaluator(plan, evaluatorNow).SelectSource(
		mustLogicalPath(t, "internal/billing/app"),
	)
	if !decision.Tied() {
		t.Fatal("tie was not reported")
	}
	if context, ok := decision.Context(); ok {
		t.Fatalf("tied source supplied context %q", context)
	}
}

func TestEvaluatorMatchesComponentsDeterministically(t *testing.T) {
	plan := mustPlan(t,
		[]policy.Component{
			mustPathComponent(t, "z-app", "internal/**"),
			mustPathComponent(t, "a-app", "internal/app/**"),
			mustExactComponent(t, "library", "example.com/library"),
		},
		[]policy.Rule{
			mustRule(t, "a-deps", "a-app", 0, policy.RuleKindStandard, nil, nil),
			mustRule(t, "z-deps", "z-app", 0, policy.RuleKindStandard, nil, nil),
		},
		nil,
	)
	evaluator := analysis.NewEvaluator(plan, evaluatorNow)
	unit := mustLogicalPath(t, "internal/app")

	sources := evaluator.SourceComponents(unit)
	if len(sources) != 2 || sources[0].String() != "a-app" || sources[1].String() != "z-app" {
		t.Fatalf("source components = %v, want [a-app z-app]", sources)
	}
	targets := evaluator.TargetComponents(unit)
	if len(targets) != 2 || targets[0].String() != "a-app" || targets[1].String() != "z-app" {
		t.Fatalf("target components = %v, want [a-app z-app]", targets)
	}
	id, err := analysis.NewDependencyID("example.com/library")
	if err != nil {
		t.Fatalf("NewDependencyID: %v", err)
	}
	if component, ok := evaluator.ImportComponent(id); !ok || component.String() != "library" {
		t.Fatalf("import component = %q, %v", component, ok)
	}
	rule, ok := evaluator.SourceRule(mustComponentName(t, "a-app"))
	if !ok || rule.ID().String() != "a-deps" {
		t.Fatalf("source rule = %v, %v", rule.ID(), ok)
	}
}

func TestEvaluatorHigherPriorityBeatsTie(t *testing.T) {
	plan := mustPlan(t,
		[]policy.Component{
			mustPathComponent(t, "app", "internal/**"),
			mustPathComponent(t, "infra", "internal/app/**"),
		},
		[]policy.Rule{
			mustRule(t, "app-deps", "app", 10, policy.RuleKindStandard, nil, nil),
			mustRule(t, "infra-deps", "infra", 30, policy.RuleKindStandard, nil, nil),
		},
		nil,
	)
	decision := analysis.NewEvaluator(plan, evaluatorNow).SelectSource(mustLogicalPath(t, "internal/app/service"))
	rule, ok := decision.Rule()
	if !ok || rule.ID().String() != "infra-deps" {
		t.Fatalf("source rule = %v, %v, want infra-deps", rule.ID(), ok)
	}
}
