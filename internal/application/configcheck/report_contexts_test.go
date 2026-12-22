package configcheck_test

import (
	"testing"

	applicationconfigcheck "github.com/soulcodex/valado/internal/application/configcheck"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

func TestConfigCheckReportsInferredContexts(t *testing.T) {
	plan := mustConfigPlan(t, 10,
		[]domainpolicy.Component{mustConfigComponent(t, "app", "internal/{context}/app/**")},
		[]domainpolicy.Rule{mustConfigRule(t, "app-deps", "app", nil, nil)},
		nil,
		nil,
	)
	result := runConfigCheckWithPlan(t, plan, configUnitRecord(t, 1, "internal/accounts/app"))
	if result.State() != domainanalysis.StatePass {
		t.Fatalf("state = %q (%+v)", result.State(), result.Findings())
	}
	report := resultReport(t, result)
	if report.Contexts.Mode != applicationconfigcheck.ContextModeInferred {
		t.Fatalf("context mode = %q, want inferred", report.Contexts.Mode)
	}
	if report.Contexts.InferredCount != 1 ||
		len(report.Contexts.Inferred) != 1 || report.Contexts.Inferred[0].String() != "accounts" {
		t.Fatalf("inferred = %v (%d), want [accounts]", report.Contexts.Inferred, report.Contexts.InferredCount)
	}
	if report.Contexts.ObservedCount != 1 ||
		len(report.Contexts.Observed) != 1 || report.Contexts.Observed[0].String() != "accounts" {
		t.Fatalf("observed = %v (%d), want [accounts]", report.Contexts.Observed, report.Contexts.ObservedCount)
	}
	if report.Contexts.DeclaredCount != 0 || len(report.Contexts.Declared) != 0 ||
		report.Contexts.DormantCount != 0 || len(report.Contexts.Dormant) != 0 ||
		report.Contexts.UndeclaredCount != 0 || len(report.Contexts.Undeclared) != 0 {
		t.Fatalf("inference mode reported declarations: %+v", report.Contexts)
	}
	if len(report.Components) != 1 {
		t.Fatalf("components = %+v, want one", report.Components)
	}
	component := report.Components[0]
	if component.Name.String() != "app" || component.Kind != applicationconfigcheck.ComponentKindPaths ||
		component.SourceUnits != 1 || component.TargetUnits != 0 ||
		component.ImportMatches != 0 || component.SelectedRule == nil ||
		component.SelectedRule.String() != "app-deps" {
		t.Fatalf("component = %+v", component)
	}
}

func TestConfigCheckReportsDeclaredDormantContext(t *testing.T) {
	plan := mustConfigPlan(t, 10,
		[]domainpolicy.Component{mustConfigComponent(t, "app", "internal/{context}/app/**")},
		[]domainpolicy.Rule{mustConfigRule(t, "app-deps", "app", nil, nil)},
		[]string{"accounts", "identity"},
		nil,
	)
	result := runConfigCheckWithPlan(t, plan, configUnitRecord(t, 1, "internal/accounts/app"))
	if result.State() != domainanalysis.StatePass {
		t.Fatalf("state = %q (%+v)", result.State(), result.Findings())
	}
	report := resultReport(t, result)
	if report.Contexts.Mode != applicationconfigcheck.ContextModeDeclared {
		t.Fatalf("context mode = %q, want declared", report.Contexts.Mode)
	}
	if report.Contexts.InferredCount != 0 || len(report.Contexts.Inferred) != 0 {
		t.Fatalf("declared mode inferred = %v (%d), want empty", report.Contexts.Inferred, report.Contexts.InferredCount)
	}
	if report.Contexts.DeclaredCount != 2 || len(report.Contexts.Declared) != 2 {
		t.Fatalf("declared = %v (%d), want two values", report.Contexts.Declared, report.Contexts.DeclaredCount)
	}
	if report.Contexts.ObservedCount != 1 || len(report.Contexts.Observed) != 1 {
		t.Fatalf("observed = %v (%d), want one value", report.Contexts.Observed, report.Contexts.ObservedCount)
	}
	if report.Contexts.DormantCount != 1 || len(report.Contexts.Dormant) != 1 ||
		report.Contexts.Dormant[0].String() != "identity" {
		t.Fatalf("dormant = %v (%d), want [identity]", report.Contexts.Dormant, report.Contexts.DormantCount)
	}
	if report.Contexts.UndeclaredCount != 0 || len(report.Contexts.Undeclared) != 0 {
		t.Fatalf("undeclared = %v (%d), want empty", report.Contexts.Undeclared, report.Contexts.UndeclaredCount)
	}
}

func TestConfigCheckRejectsUndeclaredContext(t *testing.T) {
	plan := mustConfigPlan(t, 10,
		[]domainpolicy.Component{mustConfigComponent(t, "app", "internal/{context}/app/**")},
		[]domainpolicy.Rule{mustConfigRule(t, "app-deps", "app", nil, nil)},
		[]string{"accounts"},
		nil,
	)
	result := runConfigCheckWithPlan(t, plan, configUnitRecord(t, 1, "internal/Other/app"))
	if result.State() != domainanalysis.StateInvalidPolicy {
		t.Fatalf("state = %q, want invalid-policy", result.State())
	}
	if counts := result.Summary().Counts(); counts.InvalidPolicy != 1 {
		t.Fatalf("invalid-policy = %d, want 1", counts.InvalidPolicy)
	}
	report := resultReport(t, result)
	if report.Contexts.UndeclaredCount != 1 ||
		len(report.Contexts.Undeclared) != 1 || report.Contexts.Undeclared[0].String() != "Other" {
		t.Fatalf("undeclared = %v (%d), want [Other]", report.Contexts.Undeclared, report.Contexts.UndeclaredCount)
	}
	if report.Contexts.DormantCount != 1 ||
		len(report.Contexts.Dormant) != 1 || report.Contexts.Dormant[0].String() != "accounts" {
		t.Fatalf("dormant = %v (%d), want [accounts]", report.Contexts.Dormant, report.Contexts.DormantCount)
	}
	if report.Contexts.DeclaredCount != 1 || report.Contexts.ObservedCount != 1 {
		t.Fatalf("context counts = %+v, want one declared and one observed", report.Contexts)
	}
	findings := result.Findings()
	if len(findings) != 1 || findings[0].Code().String() != "undeclared-context" ||
		findings[0].Message().String() != "the observed context is not declared" {
		t.Fatalf("findings = %+v, want one undeclared-context", findings)
	}
}

func TestConfigCheckBoundsInferenceContextReport(t *testing.T) {
	plan := mustConfigPlan(t, 1,
		[]domainpolicy.Component{mustConfigComponent(t, "app", "internal/{context}/app/**")},
		[]domainpolicy.Rule{mustConfigRule(t, "app-deps", "app", nil, nil)},
		nil,
		nil,
	)
	result := runConfigCheckWithPlan(t, plan,
		configUnitRecord(t, 1, "internal/alpha/app"),
		configUnitRecord(t, 2, "internal/beta/app"),
		configUnitRecord(t, 3, "internal/gamma/app"),
	)
	if result.State() != domainanalysis.StatePass {
		t.Fatalf("state = %q, want pass", result.State())
	}
	if !result.Summary().Truncated() {
		t.Fatal("truncated = false, want true for bounded inference contexts")
	}
	if len(result.Findings()) != 0 {
		t.Fatalf("findings = %+v, want none", result.Findings())
	}
	report := resultReport(t, result)
	if report.Contexts.Mode != applicationconfigcheck.ContextModeInferred {
		t.Fatalf("context mode = %q, want inferred", report.Contexts.Mode)
	}
	assertContextList(t, "inferred", report.Contexts.InferredCount, report.Contexts.Inferred, "alpha")
	if report.Contexts.ObservedCount != 3 || len(report.Contexts.Observed) != 1 ||
		report.Contexts.Observed[0].String() != "alpha" {
		t.Fatalf("observed = %v (%d), want count 3 and [alpha]", report.Contexts.Observed, report.Contexts.ObservedCount)
	}
	if report.Contexts.DeclaredCount != 0 || len(report.Contexts.Declared) != 0 ||
		report.Contexts.DormantCount != 0 || len(report.Contexts.Dormant) != 0 ||
		report.Contexts.UndeclaredCount != 0 || len(report.Contexts.Undeclared) != 0 {
		t.Fatalf("inference mode reported declarations: %+v", report.Contexts)
	}
}

func TestConfigCheckBoundsDeclaredContextsWithExactUndeclaredCount(t *testing.T) {
	plan := mustConfigPlan(t, 1,
		[]domainpolicy.Component{mustConfigComponent(t, "app", "internal/{context}/app/**")},
		[]domainpolicy.Rule{mustConfigRule(t, "app-deps", "app", nil, nil)},
		[]string{"accounts"},
		nil,
	)
	result := runConfigCheckWithPlan(t, plan,
		configUnitRecord(t, 1, "internal/alpha/app"),
		configUnitRecord(t, 2, "internal/beta/app"),
		configUnitRecord(t, 3, "internal/gamma/app"),
	)
	if result.State() != domainanalysis.StateInvalidPolicy {
		t.Fatalf("state = %q, want invalid-policy", result.State())
	}
	if counts := result.Summary().Counts(); counts.InvalidPolicy != 3 {
		t.Fatalf("invalid-policy = %d, want exact 3 undeclared contexts", counts.InvalidPolicy)
	}
	if !result.Summary().Truncated() {
		t.Fatal("truncated = false, want true")
	}
	if findings := result.Findings(); len(findings) != 1 ||
		findings[0].Code().String() != "undeclared-context" {
		t.Fatalf("findings = %+v, want one bounded undeclared-context", result.Findings())
	}
	report := resultReport(t, result)
	if report.Contexts.Mode != applicationconfigcheck.ContextModeDeclared {
		t.Fatalf("context mode = %q, want declared", report.Contexts.Mode)
	}
	if report.Contexts.InferredCount != 0 || len(report.Contexts.Inferred) != 0 {
		t.Fatalf("inferred = %v (%d), want empty", report.Contexts.Inferred, report.Contexts.InferredCount)
	}
	if report.Contexts.DeclaredCount != 1 || len(report.Contexts.Declared) != 1 ||
		report.Contexts.Declared[0].String() != "accounts" {
		t.Fatalf("declared = %v (%d), want [accounts]", report.Contexts.Declared, report.Contexts.DeclaredCount)
	}
	if report.Contexts.ObservedCount != 3 || len(report.Contexts.Observed) != 1 ||
		report.Contexts.Observed[0].String() != "alpha" {
		t.Fatalf("observed = %v (%d), want count 3 and [alpha]", report.Contexts.Observed, report.Contexts.ObservedCount)
	}
	if report.Contexts.DormantCount != 1 || len(report.Contexts.Dormant) != 1 ||
		report.Contexts.Dormant[0].String() != "accounts" {
		t.Fatalf("dormant = %v (%d), want [accounts]", report.Contexts.Dormant, report.Contexts.DormantCount)
	}
	assertContextList(t, "undeclared", report.Contexts.UndeclaredCount, report.Contexts.Undeclared, "alpha")
	if report.Contexts.UndeclaredCount != 3 {
		t.Fatalf("undeclared count = %d, want 3", report.Contexts.UndeclaredCount)
	}
}

func TestConfigCheckRetainsUndeclaredContextBeyondObservedSubset(t *testing.T) {
	plan := mustConfigPlan(t, 1,
		[]domainpolicy.Component{mustConfigComponent(t, "app", "internal/{context}/app/**")},
		[]domainpolicy.Rule{mustConfigRule(t, "app-deps", "app", nil, nil)},
		[]string{"alpha"},
		nil,
	)
	result := runConfigCheckWithPlan(t, plan,
		configUnitRecord(t, 1, "internal/alpha/app"),
		configUnitRecord(t, 2, "internal/zeta/app"),
	)
	if result.State() != domainanalysis.StateInvalidPolicy {
		t.Fatalf("state = %q, want invalid-policy", result.State())
	}
	if counts := result.Summary().Counts(); counts.InvalidPolicy != 1 {
		t.Fatalf("invalid-policy = %d, want the undeclared context", counts.InvalidPolicy)
	}
	if !result.Summary().Truncated() {
		t.Fatal("truncated = false, want true")
	}
	if findings := result.Findings(); len(findings) != 1 ||
		findings[0].Code().String() != "undeclared-context" {
		t.Fatalf("findings = %+v, want one undeclared-context", result.Findings())
	}
	report := resultReport(t, result)
	if report.Contexts.ObservedCount != 2 || len(report.Contexts.Observed) != 1 ||
		report.Contexts.Observed[0].String() != "alpha" {
		t.Fatalf("observed = %v (%d), want count 2 and [alpha]", report.Contexts.Observed, report.Contexts.ObservedCount)
	}
	if report.Contexts.UndeclaredCount != 1 || len(report.Contexts.Undeclared) != 1 ||
		report.Contexts.Undeclared[0].String() != "zeta" {
		t.Fatalf("undeclared = %v (%d), want [zeta]", report.Contexts.Undeclared, report.Contexts.UndeclaredCount)
	}
}

func TestConfigCheckBoundsDeclaredPolicyContextLists(t *testing.T) {
	plan := mustConfigPlan(t, 1,
		[]domainpolicy.Component{mustConfigComponent(t, "app", "internal/{context}/app/**")},
		[]domainpolicy.Rule{mustConfigRule(t, "app-deps", "app", nil, nil)},
		[]string{"accounts", "billing", "identity"},
		nil,
	)
	result := runConfigCheckWithPlan(t, plan, configUnitRecord(t, 1, "internal/accounts/app"))
	if result.State() != domainanalysis.StatePass {
		t.Fatalf("state = %q, want pass", result.State())
	}
	if !result.Summary().Truncated() {
		t.Fatal("truncated = false, want true for bounded declarations")
	}
	report := resultReport(t, result)
	assertContextNameList(t, "declared", report.Contexts.DeclaredCount, report.Contexts.Declared, "accounts")
	if report.Contexts.DeclaredCount != 3 {
		t.Fatalf("declared count = %d, want 3", report.Contexts.DeclaredCount)
	}
	assertContextNameList(t, "dormant", report.Contexts.DormantCount, report.Contexts.Dormant, "billing")
	if report.Contexts.DormantCount != 2 {
		t.Fatalf("dormant count = %d, want 2", report.Contexts.DormantCount)
	}
	if report.Contexts.ObservedCount != 1 || len(report.Contexts.Observed) != 1 ||
		report.Contexts.Observed[0].String() != "accounts" {
		t.Fatalf("observed = %v (%d), want [accounts]", report.Contexts.Observed, report.Contexts.ObservedCount)
	}
	if report.Contexts.UndeclaredCount != 0 || len(report.Contexts.Undeclared) != 0 {
		t.Fatalf("undeclared = %v (%d), want empty", report.Contexts.Undeclared, report.Contexts.UndeclaredCount)
	}
}

func assertContextList(
	t *testing.T,
	name string,
	count int,
	values []domainpolicy.ContextValue,
	first string,
) {
	t.Helper()
	if count < 1 || len(values) != 1 || values[0].String() != first {
		t.Fatalf("%s = %v (%d), want count >= 1 and [%s]", name, values, count, first)
	}
}

func assertContextNameList(
	t *testing.T,
	name string,
	count int,
	values []domainpolicy.ContextName,
	first string,
) {
	t.Helper()
	if count < 1 || len(values) != 1 || values[0].String() != first {
		t.Fatalf("%s = %v (%d), want count >= 1 and [%s]", name, values, count, first)
	}
}
