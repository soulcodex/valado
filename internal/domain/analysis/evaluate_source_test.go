package analysis_test

import (
	"testing"

	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

func TestEvaluatorSelectsDeterministicSourceRule(t *testing.T) {
	evaluator := domainanalysis.NewEvaluator(evaluatorPlan(t), evaluatorNow)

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
	if _, ok := unclassified.Rule(); ok || unclassified.Ambiguous() {
		t.Fatal("unmatched unit selected a rule")
	}
}

func TestEvaluatorReportsCrossComponentAmbiguity(t *testing.T) {
	plan := mustPlan(t,
		[]domainpolicy.Component{
			mustPathComponent(t, "app", "internal/**"),
			mustPathComponent(t, "infra", "internal/app/**"),
		},
		[]domainpolicy.Rule{
			mustRule(t, "app-deps", "app", domainpolicy.RuleKindStandard, nil, nil),
			mustRule(t, "infra-deps", "infra", domainpolicy.RuleKindStandard, nil, nil),
		},
		nil,
	)
	decision := domainanalysis.NewEvaluator(plan, evaluatorNow).SelectSource(mustLogicalPath(t, "internal/app/service"))
	if !decision.Ambiguous() {
		t.Fatal("cross-component ambiguity was not reported")
	}
	if _, ok := decision.Rule(); ok {
		t.Fatal("ambiguous source selection returned a rule")
	}
}

func TestEvaluatorRootOverlapSelectsSingleRuleAndReportsAmbiguity(t *testing.T) {
	root := domainpolicy.NewRootLogicalPath()
	components := []domainpolicy.Component{
		mustPathComponent(t, "all", "**"),
		mustPathComponent(t, "root", "."),
	}
	single := mustPlan(t, components,
		[]domainpolicy.Rule{
			mustRule(t, "root-deps", "root", domainpolicy.RuleKindStandard, nil, nil),
		},
		nil,
	)
	evaluator := domainanalysis.NewEvaluator(single, evaluatorNow)
	decision := evaluator.SelectSource(root)
	rule, ok := decision.Rule()
	if !ok || rule.ID().String() != "root-deps" {
		t.Fatalf("root source rule = %v, %v, want root-deps", rule.ID(), ok)
	}
	sources := evaluator.SourceComponents(root)
	if len(sources) != 2 || sources[0].String() != "all" || sources[1].String() != "root" {
		t.Fatalf("root source components = %v, want [all root]", sources)
	}

	ambiguous := mustPlan(t, components,
		[]domainpolicy.Rule{
			mustRule(t, "all-deps", "all", domainpolicy.RuleKindStandard, nil, nil),
			mustRule(t, "root-deps", "root", domainpolicy.RuleKindStandard, nil, nil),
		},
		nil,
	)
	if decision := domainanalysis.NewEvaluator(ambiguous, evaluatorNow).SelectSource(root); !decision.Ambiguous() {
		t.Fatal("root overlap ambiguity was not reported")
	}
}

func TestEvaluatorRootOverlapInventsNoContext(t *testing.T) {
	root := domainpolicy.NewRootLogicalPath()
	plan := mustPlan(t,
		[]domainpolicy.Component{
			mustPathComponent(t, "root", ".", "{context}/**"),
			mustPathComponent(t, "all", "**"),
		},
		[]domainpolicy.Rule{
			mustRule(t, "root-deps", "root", domainpolicy.RuleKindStandard, nil, nil),
		},
		nil,
	)
	decision := domainanalysis.NewEvaluator(plan, evaluatorNow).SelectSource(root)
	if _, ok := decision.Rule(); !ok {
		t.Fatal("root source did not select a rule")
	}
	if context, ok := decision.Context(); ok {
		t.Fatalf("root source invented context %q", context)
	}
}

func TestEvaluatorCapturesWinningSourceContext(t *testing.T) {
	plan := mustPlan(t,
		[]domainpolicy.Component{
			mustPathComponent(t, "app", "internal/**", "internal/{context}/app/**"),
		},
		[]domainpolicy.Rule{
			mustRule(t, "app-deps", "app", domainpolicy.RuleKindStandard, nil, nil),
		},
		nil,
	)
	decision := domainanalysis.NewEvaluator(plan, evaluatorNow).SelectSource(
		mustLogicalPath(t, "internal/Accounts/app"),
	)
	context, ok := decision.Context()
	if !ok || context.String() != "Accounts" {
		t.Fatalf("context = %q, %v, want Accounts, true", context, ok)
	}
}

func TestEvaluatorUsesFirstCanonicalContextSelector(t *testing.T) {
	plan := mustPlan(t,
		[]domainpolicy.Component{
			mustPathComponent(t, "app", "**/{context}/service", "internal/{context}/app/**"),
		},
		[]domainpolicy.Rule{
			mustRule(t, "app-deps", "app", domainpolicy.RuleKindStandard, nil, nil),
		},
		nil,
	)
	decision := domainanalysis.NewEvaluator(plan, evaluatorNow).SelectSource(
		mustLogicalPath(t, "internal/accounts/app/service"),
	)
	context, ok := decision.Context()
	if !ok || context.String() != "app" {
		t.Fatalf("context = %q, %v, want app, true", context, ok)
	}
}

func TestEvaluatorContextRequiresWinningSourceComponent(t *testing.T) {
	plan := mustPlan(t,
		[]domainpolicy.Component{
			mustPathComponent(t, "contextual", "internal/{context}/**"),
			mustPathComponent(t, "unscoped", "internal/**"),
		},
		[]domainpolicy.Rule{
			mustRule(t, "unscoped-deps", "unscoped", domainpolicy.RuleKindStandard, nil, nil),
		},
		nil,
	)
	decision := domainanalysis.NewEvaluator(plan, evaluatorNow).SelectSource(
		mustLogicalPath(t, "internal/billing/app"),
	)
	rule, ok := decision.Rule()
	if !ok || rule.ID().String() != "unscoped-deps" {
		t.Fatalf("rule = %v, %v, want unscoped-deps", rule.ID(), ok)
	}
	if context, ok := decision.Context(); ok {
		t.Fatalf("non-winning component supplied context %q", context)
	}
}

func TestEvaluatorAmbiguitySuppliesNoContext(t *testing.T) {
	plan := mustPlan(t,
		[]domainpolicy.Component{
			mustPathComponent(t, "alpha", "internal/{context}/**"),
			mustPathComponent(t, "beta", "internal/**"),
		},
		[]domainpolicy.Rule{
			mustRule(t, "alpha-deps", "alpha", domainpolicy.RuleKindStandard, nil, nil),
			mustRule(t, "beta-deps", "beta", domainpolicy.RuleKindStandard, nil, nil),
		},
		nil,
	)
	decision := domainanalysis.NewEvaluator(plan, evaluatorNow).SelectSource(
		mustLogicalPath(t, "internal/billing/app"),
	)
	if !decision.Ambiguous() {
		t.Fatal("ambiguity was not reported")
	}
	if context, ok := decision.Context(); ok {
		t.Fatalf("ambiguous source supplied context %q", context)
	}
}

func TestEvaluatorMatchesComponentsDeterministically(t *testing.T) {
	plan := mustPlan(t,
		[]domainpolicy.Component{
			mustPathComponent(t, "z-app", "internal/**"),
			mustPathComponent(t, "a-app", "internal/app/**"),
			mustExactComponent(t, "library", "example.com/library"),
		},
		[]domainpolicy.Rule{
			mustRule(t, "a-deps", "a-app", domainpolicy.RuleKindStandard, nil, nil),
			mustRule(t, "z-deps", "z-app", domainpolicy.RuleKindStandard, nil, nil),
		},
		nil,
	)
	evaluator := domainanalysis.NewEvaluator(plan, evaluatorNow)
	unit := mustLogicalPath(t, "internal/app")

	sources := evaluator.SourceComponents(unit)
	if len(sources) != 2 || sources[0].String() != "a-app" || sources[1].String() != "z-app" {
		t.Fatalf("source components = %v, want [a-app z-app]", sources)
	}
	targets := evaluator.TargetComponents(unit)
	if len(targets) != 2 || targets[0].String() != "a-app" || targets[1].String() != "z-app" {
		t.Fatalf("target components = %v, want [a-app z-app]", targets)
	}
	id, err := domainanalysis.NewDependencyID("example.com/library")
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

func TestEvaluatorAmbiguityDoesNotDependOnDeclarationOrder(t *testing.T) {
	components := []domainpolicy.Component{
		mustPathComponent(t, "alpha", "internal/app/**"),
		mustPathComponent(t, "beta", "internal/**"),
	}
	rules := []domainpolicy.Rule{
		mustRule(t, "alpha-deps", "alpha", domainpolicy.RuleKindStandard, nil, nil),
		mustRule(t, "beta-deps", "beta", domainpolicy.RuleKindStandard, nil, nil),
	}
	unit := mustLogicalPath(t, "internal/app/service")
	for name, plan := range map[string]domainpolicy.PolicyPlan{
		"original": mustPlan(t, components, rules, nil),
		"reversed": mustPlan(t,
			[]domainpolicy.Component{components[1], components[0]},
			[]domainpolicy.Rule{rules[1], rules[0]},
			nil),
	} {
		decision := domainanalysis.NewEvaluator(plan, evaluatorNow).SelectSource(unit)
		if !decision.Ambiguous() {
			t.Fatalf("%s: ambiguity was not reported", name)
		}
		if _, ok := decision.Rule(); ok {
			t.Fatalf("%s: ambiguous selection returned a rule", name)
		}
	}
}
