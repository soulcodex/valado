package analysis_test

import (
	"testing"
	"time"

	"github.com/soulcodex/valado/internal/domain/analysis"
	"github.com/soulcodex/valado/internal/domain/policy"
)

var evaluatorNow = time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)

func mustPathComponent(t *testing.T, name string, selectors ...string) policy.Component {
	t.Helper()
	parsed := make([]policy.Selector, 0, len(selectors))
	for _, value := range selectors {
		selector, err := policy.ParseSelector(value)
		if err != nil {
			t.Fatalf("ParseSelector(%q): %v", value, err)
		}
		parsed = append(parsed, selector)
	}
	component, err := policy.NewPathComponent(mustComponentName(t, name), parsed)
	if err != nil {
		t.Fatalf("NewPathComponent(%q): %v", name, err)
	}
	return component
}

func mustExactComponent(t *testing.T, name, exact string) policy.Component {
	t.Helper()
	reference, err := policy.NewDependencyRef(exact)
	if err != nil {
		t.Fatalf("NewDependencyRef(%q): %v", exact, err)
	}
	component, err := policy.NewExactImportComponent(mustComponentName(t, name), reference)
	if err != nil {
		t.Fatalf("NewExactImportComponent(%q): %v", name, err)
	}
	return component
}

func mustRule(
	t *testing.T,
	id, from string,
	priority int,
	kind policy.RuleKind,
	components []policy.TargetRef,
	kinds []policy.AllowedKind,
) policy.Rule {
	t.Helper()
	allow, err := policy.NewAllow(components, nil, kinds)
	if err != nil {
		t.Fatalf("NewAllow: %v", err)
	}
	rule, err := policy.NewRule(
		mustRuleID(t, id),
		mustComponentName(t, from),
		priority,
		kind,
		allow,
	)
	if err != nil {
		t.Fatalf("NewRule(%q): %v", id, err)
	}
	return rule
}

func mustExceptionWithID(t *testing.T, id, source, dependency, expires string) policy.Exception {
	t.Helper()
	reference, err := policy.NewDependencyRef(dependency)
	if err != nil {
		t.Fatalf("NewDependencyRef(%q): %v", dependency, err)
	}
	exceptionID, err := policy.NewExceptionID(id)
	if err != nil {
		t.Fatalf("NewExceptionID(%q): %v", id, err)
	}
	exception, err := policy.NewException(
		exceptionID,
		mustComponentName(t, source),
		reference,
		"temporary deviation",
		"platform-team",
		"ARCH-9",
		expires,
	)
	if err != nil {
		t.Fatalf("NewException(%q): %v", id, err)
	}
	return exception
}

func mustPlan(
	t *testing.T,
	components []policy.Component,
	rules []policy.Rule,
	exceptions []policy.Exception,
) policy.PolicyPlan {
	t.Helper()
	limits, err := policy.NewLimits(100)
	if err != nil {
		t.Fatalf("NewLimits: %v", err)
	}
	plan, err := policy.NewPolicyPlan(policy.PolicyPlanInput{
		Components: components,
		Rules:      rules,
		Exceptions: exceptions,
		Limits:     limits,
	})
	if err != nil {
		t.Fatalf("NewPolicyPlan: %v", err)
	}
	return plan
}

func mustEdge(
	t *testing.T,
	source string,
	kind analysis.DependencyKind,
	dependencyID, target string,
) analysis.DependencyEdge {
	t.Helper()
	dependency := mustDependency(t, dependencyID, kind)
	var targetUnit policy.LogicalPath
	if target != "" {
		targetUnit = mustLogicalPath(t, target)
	}
	edge, err := analysis.NewDependencyEdge(
		mustLogicalPath(t, source),
		dependency,
		targetUnit,
		mustLocation(t, "internal/app/service.go", 7),
	)
	if err != nil {
		t.Fatalf("NewDependencyEdge: %v", err)
	}
	return edge
}

func evaluatorPlan(t *testing.T) policy.PolicyPlan {
	t.Helper()
	return mustPlan(t,
		[]policy.Component{
			mustPathComponent(t, "app", "internal/app/**"),
			mustPathComponent(t, "domain", "internal/domain/**"),
			mustPathComponent(t, "infra", "internal/app/infra/**"),
			mustPathComponent(t, "utilities", "pkg/utils/**"),
			mustExactComponent(t, "criteria", "example.com/criteria"),
		},
		[]policy.Rule{
			mustRule(t, "app-deps", "app", 10, policy.RuleKindStandard,
				[]policy.TargetRef{policy.NewComponentTargetRef(mustComponentName(t, "domain"))},
				[]policy.AllowedKind{policy.AllowedKindProject, policy.AllowedKindStandardLibrary}),
			mustRule(t, "domain-pure", "domain", 20, policy.RuleKindStandard,
				[]policy.TargetRef{policy.NewSameTargetRef(mustComponentName(t, "domain"))},
				nil),
			mustRule(t, "infra-deps", "infra", 10, policy.RuleKindStandard,
				[]policy.TargetRef{policy.NewComponentTargetRef(mustComponentName(t, "domain"))},
				nil),
		},
		nil,
	)
}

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

func TestEvaluatorExceptionIsExactAndSourceScoped(t *testing.T) {
	plan := mustPlan(t,
		[]policy.Component{
			mustPathComponent(t, "app", "internal/app/**"),
			mustPathComponent(t, "domain", "internal/domain/**"),
			mustExactComponent(t, "legacy", "example.com/legacy"),
		},
		[]policy.Rule{
			mustRule(t, "app-deps", "app", 0, policy.RuleKindStandard, nil, nil),
			mustRule(t, "domain-deps", "domain", 0, policy.RuleKindStandard, nil, nil),
		},
		[]policy.Exception{
			mustExceptionWithID(t, "app-legacy", "app", "example.com/legacy", "2027-01-31"),
			mustExceptionWithID(t, "domain-legacy", "domain", "example.com/legacy", "2027-01-31"),
		},
	)
	evaluator := analysis.NewEvaluator(plan, evaluatorNow)
	app := evaluator.SelectSource(mustLogicalPath(t, "internal/app/service"))
	domain := evaluator.SelectSource(mustLogicalPath(t, "internal/domain/model"))

	exact := mustEdge(t, "internal/app/service", analysis.DependencyExternal, "example.com/legacy", "")
	if verdict := evaluator.Evaluate(app, exact); verdict != analysis.EdgeAllowed {
		t.Fatalf("exact exception verdict = %v", verdict)
	}
	sibling := mustEdge(t, "internal/app/service", analysis.DependencyExternal, "example.com/legacy/sql", "")
	if verdict := evaluator.Evaluate(app, sibling); verdict != analysis.EdgeDenied {
		t.Fatalf("exception approved sibling: %v", verdict)
	}
	// The domain exception is scoped to the domain source component.
	domainExact := mustEdge(t, "internal/domain/model", analysis.DependencyExternal, "example.com/legacy", "")
	if verdict := evaluator.Evaluate(domain, domainExact); verdict != analysis.EdgeAllowed {
		t.Fatalf("domain exception verdict = %v", verdict)
	}

	denied := mustEdge(t, "internal/app/service", analysis.DependencyExternal, "example.com/other", "")
	if verdict := evaluator.Evaluate(app, denied); verdict != analysis.EdgeDenied {
		t.Fatalf("unrelated external verdict = %v", verdict)
	}
}

func TestEvaluatorExpiredExceptionIsIgnored(t *testing.T) {
	plan := mustPlan(t,
		[]policy.Component{mustPathComponent(t, "app", "internal/app/**")},
		[]policy.Rule{mustRule(t, "app-deps", "app", 0, policy.RuleKindStandard, nil, nil)},
		[]policy.Exception{mustExceptionWithID(t, "expired", "app", "example.com/legacy", "2026-01-01")},
	)
	evaluator := analysis.NewEvaluator(plan, evaluatorNow)
	source := evaluator.SelectSource(mustLogicalPath(t, "internal/app/service"))
	edge := mustEdge(t, "internal/app/service", analysis.DependencyExternal, "example.com/legacy", "")
	if verdict := evaluator.Evaluate(source, edge); verdict != analysis.EdgeDenied {
		t.Fatalf("expired exception granted the edge: %v", verdict)
	}
}

func TestEvaluatorPermutationsProduceSameVerdicts(t *testing.T) {
	plan := evaluatorPlan(t)
	units := []policy.LogicalPath{
		mustLogicalPath(t, "internal/app/service"),
		mustLogicalPath(t, "internal/domain/model"),
		mustLogicalPath(t, "internal/other/service"),
	}
	edges := []analysis.DependencyEdge{
		mustEdge(t, "internal/app/service", analysis.DependencyProject,
			"example.com/module/internal/domain", "internal/domain"),
		mustEdge(t, "internal/app/service", analysis.DependencyExternal, "example.com/criteria", ""),
		mustEdge(t, "internal/domain/model", analysis.DependencyStandardLibrary, "fmt", ""),
	}
	verdicts := func(evaluator *analysis.Evaluator) []analysis.EdgeVerdict {
		result := make([]analysis.EdgeVerdict, 0, len(edges))
		for _, unit := range units {
			decision := evaluator.SelectSource(unit)
			for _, edge := range edges {
				result = append(result, evaluator.Evaluate(decision, edge))
			}
		}
		return result
	}
	first := verdicts(analysis.NewEvaluator(plan, evaluatorNow))
	reversed := make([]policy.Component, 0)
	components := plan.Components()
	for index := len(components) - 1; index >= 0; index-- {
		reversed = append(reversed, components[index])
	}
	reorderedPlan, err := policy.NewPolicyPlan(policy.PolicyPlanInput{
		Components: reversed,
		Rules:      plan.Rules(),
		Exceptions: plan.Exceptions(),
		Limits:     plan.Limits(),
	})
	if err != nil {
		t.Fatalf("NewPolicyPlan(reordered): %v", err)
	}
	second := verdicts(analysis.NewEvaluator(reorderedPlan, evaluatorNow))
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
		[]policy.Component{
			mustPathComponent(t, "app", "internal/app/**"),
			mustPathComponent(t, "domain", "internal/domain/**"),
			mustPathComponent(t, "infra", "internal/app/infra/**"),
			mustExactComponent(t, "legacy", "example.com/legacy"),
		},
		[]policy.Rule{
			mustRule(t, "app-deps", "app", 0, policy.RuleKindStandard, nil, nil),
		},
		[]policy.Exception{
			mustExceptionWithID(t, "app-legacy", "app", "example.com/legacy", "2027-01-31"),
		},
	)
	evaluator := analysis.NewEvaluator(plan, evaluatorNow)
	source := evaluator.SelectSource(mustLogicalPath(t, "internal/app/service"))

	denied := evaluator.DecideWithCapability(source, mustEdge(t,
		"internal/app/service", analysis.DependencyProject,
		"example.com/module/internal/app/infra/db", "internal/app/infra/db"), nil)
	if denied.Verdict() != analysis.EdgeDenied {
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
		"internal/app/service", analysis.DependencyExternal, "example.com/legacy", ""), nil)
	if excepted.Verdict() != analysis.EdgeAllowed {
		t.Fatalf("exception verdict = %v", excepted.Verdict())
	}
	exception, ok := excepted.Exception()
	if !ok || exception.ID().String() != "app-legacy" || exception.ExpiresOn() != "2027-01-31" {
		t.Fatalf("exception = %+v, %v", exception, ok)
	}
	unclassified := evaluator.DecideWithCapability(source, mustEdge(t,
		"internal/app/service", analysis.DependencyProject,
		"example.com/module/internal/other", "internal/other"), nil)
	if unclassified.Verdict() != analysis.EdgeUnclassifiedTarget {
		t.Fatalf("unclassified verdict = %v", unclassified.Verdict())
	}
	if targets := unclassified.MatchedTargets(); len(targets) != 0 {
		t.Fatalf("unclassified targets = %v, want none", targets)
	}
}
