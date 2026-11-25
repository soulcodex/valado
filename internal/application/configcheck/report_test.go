package configcheck_test

import (
	"testing"

	"github.com/soulcodex/valado/internal/application/configcheck"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	"github.com/soulcodex/valado/internal/domain/policy"
)

func mustComponentName(t *testing.T, value string) policy.ComponentName {
	t.Helper()
	name, err := policy.NewComponentName(value)
	if err != nil {
		t.Fatalf("NewComponentName(%q): %v", value, err)
	}
	return name
}

func mustContextValue(t *testing.T, value string) policy.ContextValue {
	t.Helper()
	context, err := policy.NewContextValue(value)
	if err != nil {
		t.Fatalf("NewContextValue(%q): %v", value, err)
	}
	return context
}

func mustConfigComponent(t *testing.T, name string, selectors ...string) policy.Component {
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

func mustConfigExactComponent(t *testing.T, name, importPath string) policy.Component {
	t.Helper()
	reference, err := policy.NewDependencyRef(importPath)
	if err != nil {
		t.Fatalf("NewDependencyRef(%q): %v", importPath, err)
	}
	component, err := policy.NewExactImportComponent(mustComponentName(t, name), reference)
	if err != nil {
		t.Fatalf("NewExactImportComponent(%q): %v", name, err)
	}
	return component
}

func mustConfigRule(
	t *testing.T,
	id, from string,
	priority int,
	targets []policy.TargetRef,
	kinds []policy.AllowedKind,
) policy.Rule {
	t.Helper()
	ruleID, err := policy.NewRuleID(id)
	if err != nil {
		t.Fatalf("NewRuleID(%q): %v", id, err)
	}
	allow, err := policy.NewAllow(targets, nil, kinds)
	if err != nil {
		t.Fatalf("NewAllow: %v", err)
	}
	rule, err := policy.NewRule(ruleID, mustComponentName(t, from), priority, policy.RuleKindStandard, allow)
	if err != nil {
		t.Fatalf("NewRule(%q): %v", id, err)
	}
	return rule
}

func mustConfigPlan(
	t *testing.T,
	maxFindings int,
	components []policy.Component,
	rules []policy.Rule,
	declarations []string,
	capabilities []policy.Capability,
) policy.PolicyPlan {
	t.Helper()
	limits, err := policy.NewLimits(maxFindings)
	if err != nil {
		t.Fatalf("NewLimits: %v", err)
	}
	contexts := policy.InferContexts()
	if declarations != nil {
		names := make([]policy.ContextName, 0, len(declarations))
		for _, value := range declarations {
			name, err := policy.NewContextName(value)
			if err != nil {
				t.Fatalf("NewContextName(%q): %v", value, err)
			}
			names = append(names, name)
		}
		contexts, err = policy.DeclareContexts(names)
		if err != nil {
			t.Fatalf("DeclareContexts: %v", err)
		}
	}
	plan, err := policy.NewPolicyPlan(policy.PolicyPlanInput{
		Components:   components,
		Rules:        rules,
		Capabilities: capabilities,
		Contexts:     contexts,
		Limits:       limits,
	})
	if err != nil {
		t.Fatalf("NewPolicyPlan: %v", err)
	}
	return plan
}

func configUnitRecord(t *testing.T, sequence domainanalysis.RecordSequence, path string) domainanalysis.AnalysisRecord {
	t.Helper()
	unit, err := domainanalysis.NewUnit(mustLogicalPath(t, path))
	if err != nil {
		t.Fatalf("NewUnit: %v", err)
	}
	record, err := domainanalysis.NewUnitRecord(sequence, unit)
	if err != nil {
		t.Fatalf("NewUnitRecord: %v", err)
	}
	return record
}

func configProjectEdge(
	t *testing.T,
	sequence domainanalysis.RecordSequence,
	source, dependencyID, target string,
) domainanalysis.AnalysisRecord {
	t.Helper()
	dependency := mustDependency(t, dependencyID, domainanalysis.DependencyProject)
	location, err := domainanalysis.NewLocation(mustLogicalPath(t, "internal/app/app.go"), 3)
	if err != nil {
		t.Fatalf("NewLocation: %v", err)
	}
	edge, err := domainanalysis.NewDependencyEdge(
		mustLogicalPath(t, source),
		dependency,
		mustLogicalPath(t, target),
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

func configExternalEdge(
	t *testing.T,
	sequence domainanalysis.RecordSequence,
	source, dependencyID string,
) domainanalysis.AnalysisRecord {
	t.Helper()
	dependency := mustDependency(t, dependencyID, domainanalysis.DependencyExternal)
	location, err := domainanalysis.NewLocation(mustLogicalPath(t, "internal/app/app.go"), 3)
	if err != nil {
		t.Fatalf("NewLocation: %v", err)
	}
	edge, err := domainanalysis.NewDependencyEdge(
		mustLogicalPath(t, source),
		dependency,
		policy.LogicalPath{},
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

func resultReport(t *testing.T, result configcheck.Result) configcheck.Report {
	t.Helper()
	report, ok := result.Report()
	if !ok {
		t.Fatal("config check result has no report")
	}
	return report
}

func TestConfigCheckReportsInferredContexts(t *testing.T) {
	plan := mustConfigPlan(t, 10,
		[]policy.Component{mustConfigComponent(t, "app", "internal/{context}/app/**")},
		[]policy.Rule{mustConfigRule(t, "app-deps", "app", 0, nil, nil)},
		nil,
		nil,
	)
	result := runConfigCheckWithPlan(t, plan, configUnitRecord(t, 1, "internal/accounts/app"))
	if result.State() != domainanalysis.StatePass {
		t.Fatalf("state = %q (%+v)", result.State(), result.Findings())
	}
	report := resultReport(t, result)
	if report.Contexts.Mode != configcheck.ContextModeInferred {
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
	if component.Name.String() != "app" || component.Kind != configcheck.ComponentKindPaths ||
		component.SourceUnits != 1 || component.TargetUnits != 0 ||
		component.ImportMatches != 0 || component.SelectedRule == nil ||
		component.SelectedRule.String() != "app-deps" {
		t.Fatalf("component = %+v", component)
	}
}

func TestConfigCheckReportsDeclaredDormantContext(t *testing.T) {
	plan := mustConfigPlan(t, 10,
		[]policy.Component{mustConfigComponent(t, "app", "internal/{context}/app/**")},
		[]policy.Rule{mustConfigRule(t, "app-deps", "app", 0, nil, nil)},
		[]string{"accounts", "identity"},
		nil,
	)
	result := runConfigCheckWithPlan(t, plan, configUnitRecord(t, 1, "internal/accounts/app"))
	if result.State() != domainanalysis.StatePass {
		t.Fatalf("state = %q (%+v)", result.State(), result.Findings())
	}
	report := resultReport(t, result)
	if report.Contexts.Mode != configcheck.ContextModeDeclared {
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
		[]policy.Component{mustConfigComponent(t, "app", "internal/{context}/app/**")},
		[]policy.Rule{mustConfigRule(t, "app-deps", "app", 0, nil, nil)},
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
		[]policy.Component{mustConfigComponent(t, "app", "internal/{context}/app/**")},
		[]policy.Rule{mustConfigRule(t, "app-deps", "app", 0, nil, nil)},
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
	if report.Contexts.Mode != configcheck.ContextModeInferred {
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
		[]policy.Component{mustConfigComponent(t, "app", "internal/{context}/app/**")},
		[]policy.Rule{mustConfigRule(t, "app-deps", "app", 0, nil, nil)},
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
	if report.Contexts.Mode != configcheck.ContextModeDeclared {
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
		[]policy.Component{mustConfigComponent(t, "app", "internal/{context}/app/**")},
		[]policy.Rule{mustConfigRule(t, "app-deps", "app", 0, nil, nil)},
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
		[]policy.Component{mustConfigComponent(t, "app", "internal/{context}/app/**")},
		[]policy.Rule{mustConfigRule(t, "app-deps", "app", 0, nil, nil)},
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
	values []policy.ContextValue,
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
	values []policy.ContextName,
	first string,
) {
	t.Helper()
	if count < 1 || len(values) != 1 || values[0].String() != first {
		t.Fatalf("%s = %v (%d), want count >= 1 and [%s]", name, values, count, first)
	}
}

func TestConfigCheckReportsSourceAndTargetCoverage(t *testing.T) {
	plan := mustConfigPlan(t, 10,
		[]policy.Component{mustConfigComponent(t, "app", "internal/app/**")},
		[]policy.Rule{mustConfigRule(t, "app-deps", "app", 0, nil, nil)},
		nil,
		nil,
	)
	result := runConfigCheckWithPlan(t, plan,
		configUnitRecord(t, 1, "internal/other"),
		configProjectEdge(t, 2, "internal/other", "example.com/app/internal/unlisted", "internal/unlisted"),
	)
	if result.State() != domainanalysis.StateInvalidPolicy {
		t.Fatalf("state = %q, want invalid-policy", result.State())
	}
	if counts := result.Summary().Counts(); counts.InvalidPolicy != 2 {
		t.Fatalf("invalid-policy = %d, want 2", counts.InvalidPolicy)
	}
	report := resultReport(t, result)
	if report.Coverage.UnclassifiedSourceUnits.Count != 1 ||
		len(report.Coverage.UnclassifiedSourceUnits.Units) != 1 ||
		report.Coverage.UnclassifiedSourceUnits.Units[0].String() != "internal/other" {
		t.Fatalf("unclassified source = %+v", report.Coverage.UnclassifiedSourceUnits)
	}
	if report.Coverage.UnclassifiedTargetUnits.Count != 1 ||
		len(report.Coverage.UnclassifiedTargetUnits.Units) != 1 ||
		report.Coverage.UnclassifiedTargetUnits.Units[0].String() != "internal/unlisted" {
		t.Fatalf("unclassified target = %+v", report.Coverage.UnclassifiedTargetUnits)
	}
	codes := make(map[string]struct{})
	for _, finding := range result.Findings() {
		codes[finding.Code().String()] = struct{}{}
	}
	for _, want := range []string{"unclassified-first-party-unit", "unclassified-first-party-target"} {
		if _, ok := codes[want]; !ok {
			t.Fatalf("codes = %v, missing %q", codes, want)
		}
	}
}

func TestConfigCheckReportsCrossComponentPriorityTie(t *testing.T) {
	plan := mustConfigPlan(t, 10,
		[]policy.Component{
			mustConfigComponent(t, "app", "internal/{context}/app/**"),
			mustConfigComponent(t, "infra", "internal/infra/**"),
		},
		[]policy.Rule{
			mustConfigRule(t, "app-deps", "app", 10, nil, nil),
			mustConfigRule(t, "infra-deps", "infra", 10, nil, nil),
		},
		nil,
		nil,
	)
	result := runConfigCheckWithPlan(t, plan, configUnitRecord(t, 1, "internal/infra/app"))
	if result.State() != domainanalysis.StateInvalidPolicy {
		t.Fatalf("state = %q, want invalid-policy", result.State())
	}
	report := resultReport(t, result)
	if report.Coverage.TiedSourceUnits.Count != 1 ||
		len(report.Coverage.TiedSourceUnits.Units) != 1 ||
		report.Coverage.TiedSourceUnits.Units[0].String() != "internal/infra/app" {
		t.Fatalf("tied source = %+v", report.Coverage.TiedSourceUnits)
	}
	if report.Overlaps.Count != 1 || len(report.Overlaps.Units) != 1 ||
		len(report.Overlaps.Units[0].Components) != 2 {
		t.Fatalf("overlaps = %+v, want one two-component overlap", report.Overlaps)
	}
	if result.Findings()[0].Code().String() != "priority-tie" {
		t.Fatalf("findings = %+v, want priority-tie", result.Findings())
	}
}

func TestConfigCheckReportsComponentCountsOverlapAndImportMatches(t *testing.T) {
	plan := mustConfigPlan(t, 10,
		[]policy.Component{
			mustConfigComponent(t, "app", "internal/**"),
			mustConfigComponent(t, "infra", "internal/app/**"),
			mustConfigExactComponent(t, "library", "example.com/library"),
		},
		[]policy.Rule{
			mustConfigRule(t, "app-deps", "app", 10, nil, nil),
			mustConfigRule(t, "infra-deps", "infra", 20, nil, nil),
		},
		nil,
		nil,
	)
	result := runConfigCheckWithPlan(t, plan,
		configUnitRecord(t, 1, "internal/app"),
		configUnitRecord(t, 2, "internal/app"),
		configProjectEdge(t, 3, "internal/app", "example.com/app/internal/app", "internal/app"),
		configExternalEdge(t, 4, "internal/app", "example.com/library"),
		configExternalEdge(t, 5, "internal/app", "example.com/library"),
	)
	if result.State() != domainanalysis.StatePass {
		t.Fatalf("state = %q (%+v)", result.State(), result.Findings())
	}
	report := resultReport(t, result)
	if len(report.Components) != 3 {
		t.Fatalf("components = %+v, want three", report.Components)
	}
	byName := make(map[string]configcheck.ComponentReport)
	for _, component := range report.Components {
		byName[component.Name.String()] = component
	}
	app := byName["app"]
	if app.Kind != configcheck.ComponentKindPaths || app.SourceUnits != 1 ||
		app.TargetUnits != 1 || app.ImportMatches != 0 || app.SelectedRule == nil ||
		app.SelectedRule.String() != "app-deps" {
		t.Fatalf("app component = %+v", app)
	}
	infra := byName["infra"]
	if infra.SourceUnits != 1 || infra.TargetUnits != 1 || infra.SelectedRule == nil ||
		infra.SelectedRule.String() != "infra-deps" {
		t.Fatalf("infra component = %+v", infra)
	}
	library := byName["library"]
	if library.Kind != configcheck.ComponentKindImportsExact || library.ImportMatches != 1 ||
		library.SourceUnits != 0 || library.TargetUnits != 0 || library.SelectedRule != nil {
		t.Fatalf("library component = %+v", library)
	}
	if report.Overlaps.Count != 1 || len(report.Overlaps.Units) != 1 ||
		report.Overlaps.Units[0].Unit.String() != "internal/app" ||
		len(report.Overlaps.Units[0].Components) != 2 ||
		report.Overlaps.Units[0].Components[0].String() != "app" ||
		report.Overlaps.Units[0].Components[1].String() != "infra" {
		t.Fatalf("overlaps = %+v", report.Overlaps)
	}
}

func TestConfigCheckDoesNotEvaluateOrdinaryDeniedEdges(t *testing.T) {
	plan := mustConfigPlan(t, 10,
		[]policy.Component{
			mustConfigComponent(t, "app", "internal/app/**"),
			mustConfigComponent(t, "domain", "internal/domain/**"),
		},
		[]policy.Rule{mustConfigRule(t, "app-deps", "app", 0, nil, nil)},
		nil,
		nil,
	)
	result := runConfigCheckWithPlan(t, plan,
		configUnitRecord(t, 1, "internal/app"),
		configProjectEdge(t, 2, "internal/app", "example.com/app/internal/domain", "internal/domain"),
	)
	if result.State() != domainanalysis.StatePass {
		t.Fatalf("state = %q (%+v), ordinary denial changed config-check validity", result.State(), result.Findings())
	}
	report := resultReport(t, result)
	for _, component := range report.Components {
		if component.Name.String() == "domain" && component.TargetUnits != 1 {
			t.Fatalf("domain target units = %d, want 1", component.TargetUnits)
		}
	}
}

func TestConfigCheckBoundsReportUnitsAndFindingsWithExactCounts(t *testing.T) {
	plan := mustConfigPlan(t, 1,
		[]policy.Component{mustConfigComponent(t, "app", "unused/**")},
		[]policy.Rule{mustConfigRule(t, "app-deps", "app", 0, nil, nil)},
		nil,
		nil,
	)
	result := runConfigCheckWithPlan(t, plan,
		configUnitRecord(t, 1, "internal/a"),
		configUnitRecord(t, 2, "internal/b"),
		configUnitRecord(t, 3, "internal/c"),
	)
	if result.State() != domainanalysis.StateInvalidPolicy {
		t.Fatalf("state = %q, want invalid-policy", result.State())
	}
	if counts := result.Summary().Counts(); counts.InvalidPolicy != 3 {
		t.Fatalf("invalid-policy = %d, want exact 3", counts.InvalidPolicy)
	}
	if !result.Summary().Truncated() {
		t.Fatal("truncated = false, want true")
	}
	if len(result.Findings()) != 1 {
		t.Fatalf("findings = %+v, want one retained finding", result.Findings())
	}
	report := resultReport(t, result)
	list := report.Coverage.UnclassifiedSourceUnits
	if list.Count != 3 || len(list.Units) != 1 || list.Units[0].String() != "internal/a" {
		t.Fatalf("unclassified source list = %+v", list)
	}
}

func TestConfigCheckReportIsCopySafe(t *testing.T) {
	plan := mustConfigPlan(t, 10,
		[]policy.Component{mustConfigComponent(t, "app", "internal/{context}/app/**")},
		[]policy.Rule{mustConfigRule(t, "app-deps", "app", 0, nil, nil)},
		nil,
		nil,
	)
	result := runConfigCheckWithPlan(t, plan, configUnitRecord(t, 1, "internal/accounts/app"))
	first, ok := result.Report()
	if !ok {
		t.Fatal("result has no report")
	}
	first.Components[0].SourceUnits = 99
	first.Contexts.Inferred[0] = mustContextValue(t, "changed")

	second, ok := result.Report()
	if !ok {
		t.Fatal("result has no report")
	}
	if second.Components[0].SourceUnits != 1 {
		t.Fatalf("source units = %d, want the stored copy", second.Components[0].SourceUnits)
	}
	if second.Contexts.Inferred[0].String() != "accounts" {
		t.Fatalf("inferred context = %q, want the stored copy", second.Contexts.Inferred[0])
	}
}

func TestConfigCheckCombinesCapabilityAndCoverageIssues(t *testing.T) {
	result := runConfigCheckWithPlan(t, testPlan(t, 10, true),
		configUnitRecord(t, 1, "cmd"),
	)
	if result.State() != domainanalysis.StateInvalidPolicy {
		t.Fatalf("state = %q, want invalid-policy", result.State())
	}
	if counts := result.Summary().Counts(); counts.InvalidPolicy != 2 {
		t.Fatalf("invalid-policy = %d, want capability plus coverage", counts.InvalidPolicy)
	}
	report := resultReport(t, result)
	if report.Coverage.UnclassifiedSourceUnits.Count != 1 ||
		report.Coverage.UnclassifiedSourceUnits.Units[0].String() != "cmd" {
		t.Fatalf("coverage = %+v, want cmd", report.Coverage.UnclassifiedSourceUnits)
	}
	codes := make(map[string]struct{})
	for _, finding := range result.Findings() {
		codes[finding.Code().String()] = struct{}{}
	}
	for _, want := range []string{"capability-package-missing", "unclassified-first-party-unit"} {
		if _, ok := codes[want]; !ok {
			t.Fatalf("codes = %v, missing %q", codes, want)
		}
	}
}
