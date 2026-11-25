package analysis_test

import (
	"strings"
	"testing"

	"github.com/soulcodex/valado/internal/domain/analysis"
	"github.com/soulcodex/valado/internal/domain/policy"
)

func mustLogicalPath(t *testing.T, value string) policy.LogicalPath {
	t.Helper()
	path, err := policy.NewLogicalPath(value)
	if err != nil {
		t.Fatalf("NewLogicalPath(%q): %v", value, err)
	}
	return path
}

func zeroLogicalPath() policy.LogicalPath { return policy.LogicalPath{} }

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

func mustCapabilityName(t *testing.T, value string) policy.CapabilityName {
	t.Helper()
	name, err := policy.NewCapabilityName(value)
	if err != nil {
		t.Fatalf("NewCapabilityName(%q): %v", value, err)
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

func mustPolicyHash(t *testing.T, maxFindings int) policy.PolicyHash {
	t.Helper()
	selector, err := policy.ParseSelector("internal/**")
	if err != nil {
		t.Fatalf("ParseSelector: %v", err)
	}
	component, err := policy.NewPathComponent(mustComponentName(t, "application"), []policy.Selector{selector})
	if err != nil {
		t.Fatalf("NewPathComponent: %v", err)
	}
	limits, err := policy.NewLimits(maxFindings)
	if err != nil {
		t.Fatalf("NewLimits: %v", err)
	}
	plan, err := policy.NewPolicyPlan(policy.PolicyPlanInput{
		Components: []policy.Component{component},
		Limits:     limits,
	})
	if err != nil {
		t.Fatalf("NewPolicyPlan: %v", err)
	}
	return plan.Hash()
}

func mustAdapter(t *testing.T, id, version string) analysis.AdapterIdentity {
	t.Helper()
	identity, err := analysis.NewAdapterIdentity(id, version)
	if err != nil {
		t.Fatalf("NewAdapterIdentity: %v", err)
	}
	return identity
}

func mustCode(t *testing.T, value string) analysis.Code {
	t.Helper()
	code, err := analysis.NewCode(value)
	if err != nil {
		t.Fatalf("NewCode(%q): %v", value, err)
	}
	return code
}

func mustDependency(t *testing.T, id string, kind analysis.DependencyKind) analysis.Dependency {
	t.Helper()
	dependencyID, err := analysis.NewDependencyID(id)
	if err != nil {
		t.Fatalf("NewDependencyID(%q): %v", id, err)
	}
	dependency, err := analysis.NewDependency(dependencyID, kind)
	if err != nil {
		t.Fatalf("NewDependency: %v", err)
	}
	return dependency
}

func mustLocation(t *testing.T, path string, line int) analysis.Location {
	t.Helper()
	location, err := analysis.NewLocation(mustLogicalPath(t, path), line)
	if err != nil {
		t.Fatalf("NewLocation: %v", err)
	}
	return location
}

func mustMessage(t *testing.T, value string) analysis.Message {
	t.Helper()
	message, err := analysis.NewMessage(value)
	if err != nil {
		t.Fatalf("NewMessage(%q): %v", value, err)
	}
	return message
}

func mustSubject(t *testing.T) analysis.Subject {
	t.Helper()
	sourceUnit := mustLogicalPath(t, "internal/app")
	sourceComponent := mustComponentName(t, "application")
	dependency := mustDependency(t, "example.com/legacy", analysis.DependencyProject)
	rule := mustRuleID(t, "application-depends-inward")
	capability := mustCapabilityName(t, "shared-utilities")
	context := mustContextValue(t, "accounts")
	return analysis.NewSubject(analysis.SubjectInput{
		SourceUnit:      &sourceUnit,
		SourceComponent: &sourceComponent,
		Dependency:      &dependency,
		Rule:            &rule,
		Capability:      &capability,
		Context:         &context,
	})
}

func baseFindingInput(t *testing.T) analysis.FindingInput {
	t.Helper()
	location := mustLocation(t, "internal/app/service.go", 12)
	message := mustMessage(t, "dependency is not allowed")
	return analysis.FindingInput{
		Adapter:    mustAdapter(t, "go", "v1"),
		PolicyHash: mustPolicyHash(t, 100),
		State:      analysis.StateViolation,
		Code:       mustCode(t, "dependency-not-allowed"),
		Subject:    mustSubject(t),
		Location:   &location,
		Message:    &message,
	}
}

func mustFinding(t *testing.T, input analysis.FindingInput) analysis.Finding {
	t.Helper()
	finding, err := analysis.NewFinding(input)
	if err != nil {
		t.Fatalf("NewFinding: %v", err)
	}
	return finding
}

func TestFindingIDIgnoresLocationAndMessage(t *testing.T) {
	firstInput := baseFindingInput(t)
	secondInput := baseFindingInput(t)
	secondLocation := mustLocation(t, "internal/app/other.go", 900)
	secondMessage := mustMessage(t, "a different human-readable explanation")
	secondInput.Location = &secondLocation
	secondInput.Message = &secondMessage

	first := mustFinding(t, firstInput)
	second := mustFinding(t, secondInput)
	if first.ID() != second.ID() {
		t.Fatalf("location or message changed finding ID: %s != %s", first.ID(), second.ID())
	}

	firstID := first.ID().String()
	if !strings.HasPrefix(firstID, "f1_") || len(firstID) != 67 {
		t.Fatalf("finding ID = %q, want f1_ plus 64 hex characters", firstID)
	}
	if strings.ToLower(firstID[3:]) != firstID[3:] {
		t.Fatalf("finding ID hex is not lowercase: %q", firstID)
	}
}

func TestFindingIDKnownAnswer(t *testing.T) {
	const want = "f1_46149c2792e74c3134147c17f77887809396e9e9382fa584dcf8bb97bf51e26a"
	if got := mustFinding(t, baseFindingInput(t)).ID().String(); got != want {
		t.Fatalf("finding ID = %s, want %s", got, want)
	}
}

func TestFindingIDChangesForFingerprintFields(t *testing.T) {
	base := mustFinding(t, baseFindingInput(t)).ID()

	mutations := map[string]func(*analysis.FindingInput){
		"policy hash": func(input *analysis.FindingInput) {
			input.PolicyHash = mustPolicyHash(t, 101)
		},
		"adapter id": func(input *analysis.FindingInput) {
			input.Adapter = mustAdapter(t, "go-alt", "v1")
		},
		"adapter version": func(input *analysis.FindingInput) {
			input.Adapter = mustAdapter(t, "go", "v2")
		},
		"source unit": func(input *analysis.FindingInput) {
			sourceUnit := mustLogicalPath(t, "internal/app/other")
			input.Subject = analysis.NewSubject(analysis.SubjectInput{
				SourceUnit: &sourceUnit,
			})
		},
		"source component": func(input *analysis.FindingInput) {
			sourceComponent := mustComponentName(t, "infrastructure")
			input.Subject = analysis.NewSubject(analysis.SubjectInput{
				SourceComponent: &sourceComponent,
			})
		},
		"dependency": func(input *analysis.FindingInput) {
			dependency := mustDependency(t, "example.com/other", analysis.DependencyProject)
			input.Subject = analysis.NewSubject(analysis.SubjectInput{
				Dependency: &dependency,
			})
		},
		"dependency kind": func(input *analysis.FindingInput) {
			dependency := mustDependency(t, "example.com/legacy", analysis.DependencyExternal)
			input.Subject = analysis.NewSubject(analysis.SubjectInput{
				Dependency: &dependency,
			})
		},
		"selected rule": func(input *analysis.FindingInput) {
			rule := mustRuleID(t, "infrastructure-dependencies")
			input.Subject = analysis.NewSubject(analysis.SubjectInput{
				Rule: &rule,
			})
		},
		"capability": func(input *analysis.FindingInput) {
			capability := mustCapabilityName(t, "other-utilities")
			input.Subject = analysis.NewSubject(analysis.SubjectInput{
				Capability: &capability,
			})
		},
		"context": func(input *analysis.FindingInput) {
			context := mustContextValue(t, "billing")
			input.Subject = analysis.NewSubject(analysis.SubjectInput{
				Context: &context,
			})
		},
		"state": func(input *analysis.FindingInput) {
			input.State = analysis.StateIncomplete
		},
		"code": func(input *analysis.FindingInput) {
			input.Code = mustCode(t, "dependency-unresolved")
		},
	}

	for name, mutate := range mutations {
		t.Run(name, func(t *testing.T) {
			input := baseFindingInput(t)
			mutate(&input)
			if id := mustFinding(t, input).ID(); id == base {
				t.Fatalf("change to %s preserved finding ID %s", name, base)
			}
		})
	}
}

func TestFindingIDParsing(t *testing.T) {
	id := mustFinding(t, baseFindingInput(t)).ID()
	parsed, err := analysis.ParseFindingID(id.String())
	if err != nil {
		t.Fatalf("ParseFindingID: %v", err)
	}
	if parsed != id {
		t.Fatalf("parsed ID %s != %s", parsed, id)
	}

	invalid := []string{
		"",
		"f1_",
		"F1_" + strings.Repeat("a", 64),
		"x1_" + strings.Repeat("a", 64),
		"f1_" + strings.Repeat("A", 64),
		"f1_" + strings.Repeat("a", 63),
		"f1_" + strings.Repeat("a", 65),
		"f1_" + strings.Repeat("g", 64),
	}
	for _, value := range invalid {
		t.Run(value, func(t *testing.T) {
			if _, err := analysis.ParseFindingID(value); err == nil {
				t.Fatalf("ParseFindingID(%q) succeeded", value)
			}
		})
	}
}

func TestSafeValuesRejectAbsolutePaths(t *testing.T) {
	if _, err := analysis.NewDependencyID("/Users/soulcodex/secret"); err == nil {
		t.Fatal("absolute dependency ID succeeded")
	}
	if _, err := analysis.NewDependencyID("example.com/../secret"); err == nil {
		t.Fatal("escaping dependency ID succeeded")
	}
	unsafeMessages := []string{
		"/Users/soulcodex/secret",
		"see C:/Users/soulcodex/secret",
		"see internal\\app\\secret.go",
		"line one\nline two",
		"open(/private/secret)",
		"path=/etc/passwd",
		"error:/var/tmp/x",
		"error:/Users/soulcodex/secret",
		"file:///Users/soulcodex/secret",
	}
	for _, value := range unsafeMessages {
		t.Run(value, func(t *testing.T) {
			if _, err := analysis.NewMessage(value); err == nil {
				t.Fatalf("NewMessage(%q) succeeded", value)
			}
		})
	}

	safeMessages := []string{
		"see internal/app/secret.go",
		"see https://example.com/valado/docs",
	}
	for _, value := range safeMessages {
		t.Run(value, func(t *testing.T) {
			if _, err := analysis.NewMessage(value); err != nil {
				t.Fatalf("NewMessage(%q): %v", value, err)
			}
		})
	}
	if _, err := analysis.NewLocation(mustLogicalPath(t, "internal/app/service.go"), 0); err == nil {
		t.Fatal("zero line location succeeded")
	}
}

func TestResultSortsAndCopiesFindings(t *testing.T) {
	firstInput := baseFindingInput(t)
	first := mustFinding(t, firstInput)

	secondInput := baseFindingInput(t)
	secondInput.Code = mustCode(t, "dependency-unresolved")
	second := mustFinding(t, secondInput)

	hash := mustPolicyHash(t, 100)
	summary, err := analysis.NewResultSummary(analysis.ResultCounts{
		Units:      1,
		Edges:      2,
		Violations: 2,
	}, false)
	if err != nil {
		t.Fatalf("NewResultSummary: %v", err)
	}
	provenance, err := analysis.NewProvenance(mustLogicalPath(t, "policies/valado.yaml"))
	if err != nil {
		t.Fatalf("NewProvenance: %v", err)
	}
	result, err := analysis.NewResult(analysis.ResultInput{
		State:      analysis.StateViolation,
		PolicyHash: hash,
		Summary:    summary,
		Findings:   []analysis.Finding{second, first},
		Provenance: provenance,
	})
	if err != nil {
		t.Fatalf("NewResult: %v", err)
	}

	findings := result.Findings()
	if len(findings) != 2 {
		t.Fatalf("len(Findings()) = %d", len(findings))
	}
	if findings[0].ID().String() >= findings[1].ID().String() {
		t.Fatalf("findings are not sorted by ID: %s, %s", findings[0].ID(), findings[1].ID())
	}
	findings[0] = second
	if result.Findings()[0].ID() == second.ID() && result.Findings()[1].ID() == second.ID() {
		t.Fatal("mutating returned findings changed the result")
	}
}

func TestResultRejectsPassWithFindings(t *testing.T) {
	finding := mustFinding(t, baseFindingInput(t))
	summary, err := analysis.NewResultSummary(analysis.ResultCounts{Units: 1, Edges: 1, Violations: 1}, false)
	if err != nil {
		t.Fatalf("NewResultSummary: %v", err)
	}
	provenance, err := analysis.NewProvenance(mustLogicalPath(t, "valado.yaml"))
	if err != nil {
		t.Fatalf("NewProvenance: %v", err)
	}
	if _, err := analysis.NewResult(analysis.ResultInput{
		State:      analysis.StatePass,
		PolicyHash: mustPolicyHash(t, 100),
		Summary:    summary,
		Findings:   []analysis.Finding{finding},
		Provenance: provenance,
	}); err == nil {
		t.Fatal("pass result with findings succeeded")
	}
}

func TestRootUnitAndProjectTargetAreValidTypedEvidence(t *testing.T) {
	root := policy.NewRootLogicalPath()
	unit, err := analysis.NewUnit(root)
	if err != nil {
		t.Fatalf("NewUnit(root): %v", err)
	}
	if unit.IsZero() || unit.LogicalPath() != root {
		t.Fatalf("root unit = %+v", unit)
	}

	location := mustLocation(t, "root.go", 5)
	project := mustDependency(t, "example.com/module/leaf", analysis.DependencyProject)
	child := mustLogicalPath(t, "leaf")
	fromRoot, err := analysis.NewDependencyEdge(root, project, child, location)
	if err != nil {
		t.Fatalf("NewDependencyEdge(root source): %v", err)
	}
	if fromRoot.SourceUnit() != root {
		t.Fatalf("root source = %s", fromRoot.SourceUnit())
	}
	toRoot, err := analysis.NewDependencyEdge(mustLogicalPath(t, "app"), project, root, location)
	if err != nil {
		t.Fatalf("NewDependencyEdge(root target): %v", err)
	}
	target, ok := toRoot.TargetUnit()
	if !ok || target != root {
		t.Fatalf("root target unit = %s, %v", target, ok)
	}
}

func TestRootIsNotAFileLocationOrConfigProvenance(t *testing.T) {
	root := policy.NewRootLogicalPath()
	if _, err := analysis.NewLocation(root, 1); err == nil {
		t.Fatal("root logical path was accepted as a file location")
	}
	if _, err := analysis.NewProvenance(root); err == nil {
		t.Fatal("root logical path was accepted as config provenance")
	}
}

func TestFindingIDRootUnitIsStableAndDistinct(t *testing.T) {
	input := baseFindingInput(t)
	root := policy.NewRootLogicalPath()
	input.Subject = analysis.NewSubject(analysis.SubjectInput{SourceUnit: &root})
	input.Location = nil
	first := mustFinding(t, input)
	second := mustFinding(t, input)
	if first.ID() != second.ID() {
		t.Fatalf("root finding ID is unstable: %s != %s", first.ID(), second.ID())
	}
	if first.ID() == mustFinding(t, baseFindingInput(t)).ID() {
		t.Fatal("root source unit did not change the finding ID")
	}
}

func TestDependencyEdgeTargetUnitIsProjectOnly(t *testing.T) {
	location := mustLocation(t, "internal/app/service.go", 12)
	source := mustLogicalPath(t, "internal/app")
	target := mustLogicalPath(t, "internal/domain")
	project := mustDependency(t, "example.com/module/internal/domain", analysis.DependencyProject)
	external := mustDependency(t, "example.com/library", analysis.DependencyExternal)
	standard := mustDependency(t, "fmt", analysis.DependencyStandardLibrary)

	if _, err := analysis.NewDependencyEdge(source, project, zeroLogicalPath(), location); err == nil {
		t.Fatal("project edge without target unit succeeded")
	}
	edge, err := analysis.NewDependencyEdge(source, project, target, location)
	if err != nil {
		t.Fatalf("NewDependencyEdge(project): %v", err)
	}
	if got, ok := edge.TargetUnit(); !ok || got != target {
		t.Fatalf("TargetUnit() = %s, %v, want %s", got, ok, target)
	}

	for _, dependency := range []analysis.Dependency{external, standard} {
		t.Run(dependency.Kind().String(), func(t *testing.T) {
			if _, err := analysis.NewDependencyEdge(source, dependency, target, location); err == nil {
				t.Fatalf("%s edge with target unit succeeded", dependency.Kind())
			}
			edge, err := analysis.NewDependencyEdge(source, dependency, zeroLogicalPath(), location)
			if err != nil {
				t.Fatalf("NewDependencyEdge(%s): %v", dependency.Kind(), err)
			}
			if got, ok := edge.TargetUnit(); ok {
				t.Fatalf("%s TargetUnit() = %s, want absent", dependency.Kind(), got)
			}
		})
	}
}
