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
