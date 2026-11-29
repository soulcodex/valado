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
