package policydiff

import (
	"strings"
	"testing"

	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
)

func TestMetadataChangeUsesSafeFingerprint(t *testing.T) {
	base := compilePolicy(t, basePolicy)
	candidate := compilePolicy(t, mutate(t,
		"reason: Shared utilities are the supported value boundary.",
		"reason: /Users/private/secret reason text",
	))
	changes := comparePlans(base, candidate)
	if len(changes) != 1 || changes[0].Entity != EntityCapability || changes[0].Action != ActionChanged {
		t.Fatalf("changes = %+v, want one changed capability", changes)
	}
	before := changes[0].Before.Capability
	after := changes[0].After.Capability
	if before.ReasonHash == "" || after.ReasonHash == "" || before.ReasonHash == after.ReasonHash {
		t.Fatalf("reason fingerprints = %q, %q", before.ReasonHash, after.ReasonHash)
	}
	rendered := before.ReasonHash + after.ReasonHash
	if strings.Contains(rendered, "Users") || strings.Contains(rendered, "secret") {
		t.Fatalf("free text leaked into a fragment: %s", rendered)
	}
}

func TestLimitsChangeRemainsVisibleUnderItsOwnBound(t *testing.T) {
	base := compilePolicy(t, `apiVersion: valado.soulcodex.link/v1alpha1
components:
  app: {paths: ["internal/app/**"]}
  domain: {paths: ["internal/domain/**"]}
rules:
  - id: app-deps
    from: app
    allow: {components: [domain], kinds: [project]}
limits: {max_findings: 1}
`)
	candidate := compilePolicy(t, `apiVersion: valado.soulcodex.link/v1alpha1
components:
  app: {paths: ["cmd/app/**"]}
  domain: {paths: ["pkg/domain/**"]}
rules:
  - id: app-deps
    from: app
    priority: 1
    allow: {components: [domain], kinds: [project, standard-library]}
limits: {max_findings: 5}
`)
	full := comparePlans(base, candidate)
	if len(full) < 4 {
		t.Fatalf("expected several semantic changes, got %d: %+v", len(full), full)
	}
	check := configcheckForPlans(t, map[string]sidePolicy{
		"base":      {plan: base},
		"candidate": {plan: candidate},
	}, &passAdapter{})
	diff, err := New(Dependencies{Checks: check})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	result, err := diff.CompareAt(t.Context(), Request{BaseRoot: "base", CandidateRoot: "candidate"}, testEvaluationTime)
	if err != nil {
		t.Fatalf("CompareAt: %v", err)
	}
	if result.State() != domainanalysis.StatePass {
		t.Fatalf("state = %s, want pass; findings = %+v", result.State(), result.Findings())
	}
	if result.Summary().Changes() != len(full) {
		t.Fatalf("summary changes = %d, want %d", result.Summary().Changes(), len(full))
	}
	if !result.Summary().Truncated() {
		t.Fatal("summary is not truncated under a bound of one")
	}
	changes := result.Changes()
	if len(changes) != 1 || changes[0].Entity != EntityLimits {
		t.Fatalf("retained changes = %+v, want the limits change", changes)
	}
}
