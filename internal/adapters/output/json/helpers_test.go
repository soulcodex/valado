package jsonoutput_test

import (
	"testing"

	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	"github.com/soulcodex/valado/internal/domain/policy"
)

func testPolicyHash(t *testing.T) policy.PolicyHash {
	t.Helper()
	limits, err := policy.NewLimits(10)
	if err != nil {
		t.Fatalf("NewLimits: %v", err)
	}
	plan, err := policy.NewPolicyPlan(policy.PolicyPlanInput{Limits: limits})
	if err != nil {
		t.Fatalf("NewPolicyPlan: %v", err)
	}
	return plan.Hash()
}

func mustLogicalPath(t *testing.T, value string) policy.LogicalPath {
	t.Helper()
	logical, err := policy.NewLogicalPath(value)
	if err != nil {
		t.Fatalf("NewLogicalPath(%q): %v", value, err)
	}
	return logical
}

func mustComponentName(t *testing.T, value string) policy.ComponentName {
	t.Helper()
	name, err := policy.NewComponentName(value)
	if err != nil {
		t.Fatalf("NewComponentName(%q): %v", value, err)
	}
	return name
}

func mustRuleID(t *testing.T, value string) policy.RuleID {
	t.Helper()
	id, err := policy.NewRuleID(value)
	if err != nil {
		t.Fatalf("NewRuleID(%q): %v", value, err)
	}
	return id
}

func mustContextValue(t *testing.T, value string) policy.ContextValue {
	t.Helper()
	context, err := policy.NewContextValue(value)
	if err != nil {
		t.Fatalf("NewContextValue(%q): %v", value, err)
	}
	return context
}

func mustContextName(t *testing.T, value string) policy.ContextName {
	t.Helper()
	name, err := policy.NewContextName(value)
	if err != nil {
		t.Fatalf("NewContextName(%q): %v", value, err)
	}
	return name
}

func mustCode(t *testing.T, value string) domainanalysis.Code {
	t.Helper()
	code, err := domainanalysis.NewCode(value)
	if err != nil {
		t.Fatalf("NewCode(%q): %v", value, err)
	}
	return code
}

func mustMessage(t *testing.T, value string) domainanalysis.Message {
	t.Helper()
	message, err := domainanalysis.NewMessage(value)
	if err != nil {
		t.Fatalf("NewMessage(%q): %v", value, err)
	}
	return message
}

func checkPolicyHash(t *testing.T) policy.PolicyHash {
	t.Helper()
	limits, err := policy.NewLimits(10)
	if err != nil {
		t.Fatalf("NewLimits: %v", err)
	}
	plan, err := policy.NewPolicyPlan(policy.PolicyPlanInput{Limits: limits})
	if err != nil {
		t.Fatalf("NewPolicyPlan: %v", err)
	}
	return plan.Hash()
}
