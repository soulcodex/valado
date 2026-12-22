package configcheck_test

import (
	"testing"

	applicationconfigcheck "github.com/soulcodex/valado/internal/application/configcheck"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

func mustComponentName(t *testing.T, value string) domainpolicy.ComponentName {
	t.Helper()
	name, err := domainpolicy.NewComponentName(value)
	if err != nil {
		t.Fatalf("NewComponentName(%q): %v", value, err)
	}
	return name
}

func mustContextValue(t *testing.T, value string) domainpolicy.ContextValue {
	t.Helper()
	context, err := domainpolicy.NewContextValue(value)
	if err != nil {
		t.Fatalf("NewContextValue(%q): %v", value, err)
	}
	return context
}

func mustConfigComponent(t *testing.T, name string, selectors ...string) domainpolicy.Component {
	t.Helper()
	parsed := make([]domainpolicy.Selector, 0, len(selectors))
	for _, value := range selectors {
		selector, err := domainpolicy.ParseSelector(value)
		if err != nil {
			t.Fatalf("ParseSelector(%q): %v", value, err)
		}
		parsed = append(parsed, selector)
	}
	component, err := domainpolicy.NewPathComponent(mustComponentName(t, name), parsed)
	if err != nil {
		t.Fatalf("NewPathComponent(%q): %v", name, err)
	}
	return component
}

func mustConfigExactComponent(t *testing.T, name, importPath string) domainpolicy.Component {
	t.Helper()
	reference, err := domainpolicy.NewDependencyRef(importPath)
	if err != nil {
		t.Fatalf("NewDependencyRef(%q): %v", importPath, err)
	}
	component, err := domainpolicy.NewExactImportComponent(mustComponentName(t, name), reference)
	if err != nil {
		t.Fatalf("NewExactImportComponent(%q): %v", name, err)
	}
	return component
}

func mustConfigRule(
	t *testing.T,
	id, from string,
	targets []domainpolicy.TargetRef,
	kinds []domainpolicy.AllowedKind,
) domainpolicy.Rule {
	t.Helper()
	ruleID, err := domainpolicy.NewRuleID(id)
	if err != nil {
		t.Fatalf("NewRuleID(%q): %v", id, err)
	}
	allow, err := domainpolicy.NewAllow(targets, nil, kinds)
	if err != nil {
		t.Fatalf("NewAllow: %v", err)
	}
	rule, err := domainpolicy.NewRule(ruleID, mustComponentName(t, from), domainpolicy.RuleKindStandard, allow)
	if err != nil {
		t.Fatalf("NewRule(%q): %v", id, err)
	}
	return rule
}

func mustConfigPlan(
	t *testing.T,
	maxFindings int,
	components []domainpolicy.Component,
	rules []domainpolicy.Rule,
	declarations []string,
	capabilities []domainpolicy.Capability,
) domainpolicy.PolicyPlan {
	t.Helper()
	limits, err := domainpolicy.NewLimits(maxFindings)
	if err != nil {
		t.Fatalf("NewLimits: %v", err)
	}
	contexts := domainpolicy.InferContexts()
	if declarations != nil {
		names := make([]domainpolicy.ContextName, 0, len(declarations))
		for _, value := range declarations {
			name, err := domainpolicy.NewContextName(value)
			if err != nil {
				t.Fatalf("NewContextName(%q): %v", value, err)
			}
			names = append(names, name)
		}
		contexts, err = domainpolicy.DeclareContexts(names)
		if err != nil {
			t.Fatalf("DeclareContexts: %v", err)
		}
	}
	plan, err := domainpolicy.NewPolicyPlan(domainpolicy.PolicyPlanInput{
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
		domainpolicy.LogicalPath{},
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

func resultReport(t *testing.T, result applicationconfigcheck.Result) applicationconfigcheck.Report {
	t.Helper()
	report, ok := result.Report()
	if !ok {
		t.Fatal("config check result has no report")
	}
	return report
}
