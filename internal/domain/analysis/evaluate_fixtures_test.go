package analysis_test

import (
	"testing"
	"time"

	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

var evaluatorNow = time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)

func mustPathComponent(t *testing.T, name string, selectors ...string) domainpolicy.Component {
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

func mustExactComponent(t *testing.T, name, exact string) domainpolicy.Component {
	t.Helper()
	reference, err := domainpolicy.NewDependencyRef(exact)
	if err != nil {
		t.Fatalf("NewDependencyRef(%q): %v", exact, err)
	}
	component, err := domainpolicy.NewExactImportComponent(mustComponentName(t, name), reference)
	if err != nil {
		t.Fatalf("NewExactImportComponent(%q): %v", name, err)
	}
	return component
}

func mustRule(
	t *testing.T,
	id, from string,
	kind domainpolicy.RuleKind,
	components []domainpolicy.TargetRef,
	kinds []domainpolicy.AllowedKind,
) domainpolicy.Rule {
	t.Helper()
	allow, err := domainpolicy.NewAllow(components, nil, kinds)
	if err != nil {
		t.Fatalf("NewAllow: %v", err)
	}
	rule, err := domainpolicy.NewRule(
		mustRuleID(t, id),
		mustComponentName(t, from),
		kind,
		allow,
	)
	if err != nil {
		t.Fatalf("NewRule(%q): %v", id, err)
	}
	return rule
}

func mustExceptionWithID(t *testing.T, id, source, dependency, expires string) domainpolicy.Exception {
	t.Helper()
	reference, err := domainpolicy.NewDependencyRef(dependency)
	if err != nil {
		t.Fatalf("NewDependencyRef(%q): %v", dependency, err)
	}
	exceptionID, err := domainpolicy.NewExceptionID(id)
	if err != nil {
		t.Fatalf("NewExceptionID(%q): %v", id, err)
	}
	exception, err := domainpolicy.NewException(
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
	components []domainpolicy.Component,
	rules []domainpolicy.Rule,
	exceptions []domainpolicy.Exception,
) domainpolicy.PolicyPlan {
	t.Helper()
	limits, err := domainpolicy.NewLimits(100)
	if err != nil {
		t.Fatalf("NewLimits: %v", err)
	}
	plan, err := domainpolicy.NewPolicyPlan(domainpolicy.PolicyPlanInput{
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
	kind domainanalysis.DependencyKind,
	dependencyID, target string,
) domainanalysis.DependencyEdge {
	t.Helper()
	dependency := mustDependency(t, dependencyID, kind)
	var targetUnit domainpolicy.LogicalPath
	if target != "" {
		targetUnit = mustLogicalPath(t, target)
	}
	edge, err := domainanalysis.NewDependencyEdge(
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

func evaluatorPlan(t *testing.T) domainpolicy.PolicyPlan {
	t.Helper()
	return mustPlan(t,
		[]domainpolicy.Component{
			mustPathComponent(t, "app", "internal/app/**"),
			mustPathComponent(t, "domain", "internal/domain/**"),
			mustPathComponent(t, "infra", "internal/app/infra/**"),
			mustPathComponent(t, "utilities", "pkg/utils/**"),
			mustExactComponent(t, "criteria", "example.com/criteria"),
		},
		[]domainpolicy.Rule{
			mustRule(t, "app-deps", "app", domainpolicy.RuleKindStandard,
				[]domainpolicy.TargetRef{domainpolicy.NewComponentTargetRef(mustComponentName(t, "domain"))},
				[]domainpolicy.AllowedKind{domainpolicy.AllowedKindProject, domainpolicy.AllowedKindStandardLibrary}),
			mustRule(t, "domain-pure", "domain", domainpolicy.RuleKindStandard,
				[]domainpolicy.TargetRef{domainpolicy.NewSameTargetRef(mustComponentName(t, "domain"))},
				nil),
			mustRule(t, "infra-deps", "infra", domainpolicy.RuleKindStandard,
				[]domainpolicy.TargetRef{domainpolicy.NewComponentTargetRef(mustComponentName(t, "domain"))},
				nil),
		},
		nil,
	)
}
