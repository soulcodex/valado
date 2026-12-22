package check_test

import (
	"testing"

	applicationcheck "github.com/soulcodex/valado/internal/application/check"
	applicationpolicy "github.com/soulcodex/valado/internal/application/port"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

func mustDeclaredContexts(t *testing.T, values []string) domainpolicy.Contexts {
	t.Helper()
	if values == nil {
		return domainpolicy.InferContexts()
	}
	names := make([]domainpolicy.ContextName, 0, len(values))
	for _, value := range values {
		name, err := domainpolicy.NewContextName(value)
		if err != nil {
			t.Fatalf("NewContextName(%q): %v", value, err)
		}
		names = append(names, name)
	}
	contexts, err := domainpolicy.DeclareContexts(names)
	if err != nil {
		t.Fatalf("DeclareContexts: %v", err)
	}
	return contexts
}

func contextPlan(t *testing.T, maxFindings int, declarations []string) domainpolicy.PolicyPlan {
	t.Helper()
	limits, err := domainpolicy.NewLimits(maxFindings)
	if err != nil {
		t.Fatalf("NewLimits: %v", err)
	}
	plan, err := domainpolicy.NewPolicyPlan(domainpolicy.PolicyPlanInput{
		Components: []domainpolicy.Component{
			mustPathComponent(t, "app", "internal/{context}/app/**"),
		},
		Rules: []domainpolicy.Rule{
			mustRule(t, "app-deps", "app", nil, nil),
		},
		Contexts: mustDeclaredContexts(t, declarations),
		Limits:   limits,
	})
	if err != nil {
		t.Fatalf("NewPolicyPlan: %v", err)
	}
	return plan
}

func runCheckBody(t *testing.T, plan domainpolicy.PolicyPlan, body []domainanalysis.AnalysisRecord) applicationcheck.Result {
	t.Helper()
	checker := newCheck(t, targetStub{target: repositoryTarget(t)}, manifestStub{plan: plan}, staticAdapter(body))
	result, err := checker.Check(t.Context(), applicationpolicy.Request{})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	return result
}

func TestCheckInferenceModeAcceptsObservedContext(t *testing.T) {
	plan := contextPlan(t, 10, nil)
	result := runCheckBody(t, plan, []domainanalysis.AnalysisRecord{
		domainanalysis.NewAnalysisStartRecord(0),
		mustUnitRecord(t, 1, "internal/accounts/app"),
	})
	if result.State() != domainanalysis.StatePass {
		t.Fatalf("state = %q (%+v)", result.State(), result.Findings())
	}
	if len(result.Findings()) != 0 {
		t.Fatalf("findings = %+v, want none", result.Findings())
	}
}

func TestCheckAcceptsDormantDeclaredContext(t *testing.T) {
	plan := contextPlan(t, 10, []string{"accounts", "identity"})
	result := runCheckBody(t, plan, []domainanalysis.AnalysisRecord{
		domainanalysis.NewAnalysisStartRecord(0),
		mustUnitRecord(t, 1, "internal/accounts/app"),
	})
	if result.State() != domainanalysis.StatePass {
		t.Fatalf("state = %q (%+v)", result.State(), result.Findings())
	}
}

func TestCheckRejectsEachDistinctUndeclaredContextOnce(t *testing.T) {
	plan := contextPlan(t, 10, []string{"accounts"})
	result := runCheckBody(t, plan, []domainanalysis.AnalysisRecord{
		domainanalysis.NewAnalysisStartRecord(0),
		mustUnitRecord(t, 1, "internal/other/app"),
		mustUnitRecord(t, 2, "internal/other/app"),
		mustUnitRecord(t, 3, "internal/Other/app"),
	})
	if result.State() != domainanalysis.StateViolation {
		t.Fatalf("state = %q, want violation", result.State())
	}
	if counts := result.Summary().Counts(); counts.Violations != 2 {
		t.Fatalf("violations = %d, want 2", counts.Violations)
	}
	contexts := make(map[string]struct{})
	for _, finding := range result.Findings() {
		if finding.Code().String() != "undeclared-context" {
			t.Fatalf("finding code = %q, want undeclared-context", finding.Code())
		}
		subject := finding.Subject()
		context, ok := subject.Context()
		if !ok {
			t.Fatal("undeclared-context finding has no context subject")
		}
		if _, ok := subject.SourceUnit(); ok {
			t.Fatal("undeclared-context finding carries a source unit")
		}
		if _, ok := subject.Dependency(); ok {
			t.Fatal("undeclared-context finding carries a dependency")
		}
		contexts[context.String()] = struct{}{}
	}
	if len(contexts) != 2 {
		t.Fatalf("context values = %v, want two distinct values", contexts)
	}
	for _, want := range []string{"other", "Other"} {
		if _, ok := contexts[want]; !ok {
			t.Fatalf("contexts = %v, missing %q", contexts, want)
		}
	}
}

func TestCheckUndeclaredContextRetentionKeepsExactCounts(t *testing.T) {
	plan := contextPlan(t, 1, []string{"accounts"})
	result := runCheckBody(t, plan, []domainanalysis.AnalysisRecord{
		domainanalysis.NewAnalysisStartRecord(0),
		mustUnitRecord(t, 1, "internal/other/app"),
		mustUnitRecord(t, 2, "internal/second/app"),
	})
	if result.State() != domainanalysis.StateViolation {
		t.Fatalf("state = %q, want violation", result.State())
	}
	if counts := result.Summary().Counts(); counts.Violations != 2 {
		t.Fatalf("violations = %d, want 2", counts.Violations)
	}
	if !result.Summary().Truncated() {
		t.Fatal("truncated = false, want true")
	}
	if len(result.Findings()) != 1 {
		t.Fatalf("findings = %+v, want one retained finding", result.Findings())
	}
}

func TestCheckDependencyFindingCarriesSourceContext(t *testing.T) {
	limits, err := domainpolicy.NewLimits(10)
	if err != nil {
		t.Fatalf("NewLimits: %v", err)
	}
	plan, err := domainpolicy.NewPolicyPlan(domainpolicy.PolicyPlanInput{
		Components: []domainpolicy.Component{
			mustPathComponent(t, "app", "internal/{context}/app/**"),
			mustPathComponent(t, "domain", "internal/domain/**"),
		},
		Rules: []domainpolicy.Rule{
			mustRule(t, "app-deps", "app", nil, nil),
			mustRule(t, "domain-pure", "domain", nil, nil),
		},
		Contexts: mustDeclaredContexts(t, []string{"accounts"}),
		Limits:   limits,
	})
	if err != nil {
		t.Fatalf("NewPolicyPlan: %v", err)
	}
	result := runCheckBody(t, plan, []domainanalysis.AnalysisRecord{
		domainanalysis.NewAnalysisStartRecord(0),
		mustUnitRecord(t, 1, "internal/accounts/app"),
		edgeRecord(t, 2, "internal/accounts/app",
			"example.com/app/internal/domain", domainanalysis.DependencyProject, "internal/domain"),
	})
	if result.State() != domainanalysis.StateViolation {
		t.Fatalf("state = %q, want violation", result.State())
	}
	findings := result.Findings()
	if len(findings) != 1 || findings[0].Code().String() != "dependency-not-allowed" {
		t.Fatalf("findings = %+v", findings)
	}
	subject := findings[0].Subject()
	context, ok := subject.Context()
	if !ok || context.String() != "accounts" {
		t.Fatalf("context = %q, %v, want accounts", context, ok)
	}
	if unit, ok := subject.SourceUnit(); !ok || unit.String() != "internal/accounts/app" {
		t.Fatalf("source unit = %q, %v", unit, ok)
	}
}

func TestCheckContextViolationDoesNotOverrideInvalidPolicy(t *testing.T) {
	limits, err := domainpolicy.NewLimits(10)
	if err != nil {
		t.Fatalf("NewLimits: %v", err)
	}
	contexts := mustDeclaredContexts(t, []string{"accounts"})
	plan, err := domainpolicy.NewPolicyPlan(domainpolicy.PolicyPlanInput{
		Components: []domainpolicy.Component{
			mustPathComponent(t, "app", "internal/{context}/app/**"),
			mustPathComponent(t, "infra", "internal/infra/**"),
		},
		Rules: []domainpolicy.Rule{
			mustRule(t, "app-deps", "app", nil, nil),
			mustRule(t, "infra-deps", "infra", nil, nil),
		},
		Contexts: contexts,
		Limits:   limits,
	})
	if err != nil {
		t.Fatalf("NewPolicyPlan: %v", err)
	}
	result := runCheckBody(t, plan, []domainanalysis.AnalysisRecord{
		domainanalysis.NewAnalysisStartRecord(0),
		mustUnitRecord(t, 1, "internal/infra/app"),
		mustUnitRecord(t, 2, "internal/other/app"),
	})
	if result.State() != domainanalysis.StateInvalidPolicy {
		t.Fatalf("state = %q, want invalid-policy", result.State())
	}
	counts := result.Summary().Counts()
	if counts.InvalidPolicy != 1 || counts.Violations != 1 {
		t.Fatalf("counts = %+v, want one ambiguous unit and one undeclared context", counts)
	}
	codes := make(map[string]struct{})
	for _, finding := range result.Findings() {
		codes[finding.Code().String()] = struct{}{}
	}
	for _, want := range []string{"ambiguous-source-rule", "undeclared-context"} {
		if _, ok := codes[want]; !ok {
			t.Fatalf("codes = %v, missing %q", codes, want)
		}
	}
}
