package policydiff

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	applicationconfigcheck "github.com/soulcodex/valado/internal/application/configcheck"
	applicationpolicy "github.com/soulcodex/valado/internal/application/port"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

func TestCompareAtUsesOneEvaluationInstantForBothSides(t *testing.T) {
	base := sidePolicy{failure: failureFor(t, applicationpolicy.FailureInvalidPolicy, "invalid-selector")}
	candidate := sidePolicy{failure: failureFor(t, applicationpolicy.FailureIncomplete, "cancelled")}
	policies := map[string]sidePolicy{"base": base, "candidate": candidate}
	check, seen, targetRoots := configcheckForPlansWithSeen(t, policies, &passAdapter{})
	diff, err := New(Dependencies{Checks: check})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	midnight := time.Date(2026, 11, 25, 0, 0, 0, 0, time.UTC)
	result, err := diff.CompareAt(t.Context(), Request{BaseRoot: "base", CandidateRoot: "candidate"}, midnight)
	if err != nil {
		t.Fatalf("CompareAt: %v", err)
	}
	if result.State() != domainanalysis.StateInvalidPolicy {
		t.Fatalf("state = %s, want invalid-policy precedence", result.State())
	}
	for root := range policies {
		at, ok := seen[targetRoots[root]]
		if !ok {
			t.Fatalf("%s manifest was not evaluated", root)
		}
		if !at.Equal(midnight) {
			t.Fatalf("%s manifest evaluated at %s, want %s", root, at, midnight)
		}
	}
}

func TestCompareAtUsesOneInstantForExceptionExpiry(t *testing.T) {
	const expiringPolicy = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  app: {paths: ["internal/app/**"]}
rules:
  - id: app-deps
    from: app
    allow: {kinds: [project]}
exceptions:
  - id: legacy-window
    source: app
    dependency: example.com/legacy
    reason: Temporary migration window.
    owner: platform-team
    reference: ARCH-9
    expires_on: "2026-11-24"
limits: {max_findings: 10}
`
	targets := make(map[string]domainpolicy.RepositoryTarget, 2)
	for _, root := range []string{"base", "candidate"} {
		dir := t.TempDir()
		config := filepath.Join(dir, "valado.yaml")
		if err := os.WriteFile(config, []byte(expiringPolicy), 0o600); err != nil {
			t.Fatalf("write policy: %v", err)
		}
		target, err := domainpolicy.NewRepositoryTarget(dir, config, "valado.yaml")
		if err != nil {
			t.Fatalf("NewRepositoryTarget: %v", err)
		}
		targets[root] = target
	}
	seen := make(map[string]time.Time, 2)
	check, err := applicationconfigcheck.New(applicationconfigcheck.Dependencies{
		Targets:   sideTargetResolver{targets: targets},
		Manifests: recordingManifestCompiler{seen: seen},
		Adapter:   &passAdapter{},
	})
	if err != nil {
		t.Fatalf("configcheck.New: %v", err)
	}
	diff, err := New(Dependencies{Checks: check})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	beforeExpiry := time.Date(2026, 11, 24, 23, 59, 59, 0, time.UTC)
	result, err := diff.CompareAt(t.Context(), Request{BaseRoot: "base", CandidateRoot: "candidate"}, beforeExpiry)
	if err != nil {
		t.Fatalf("CompareAt before expiry: %v", err)
	}
	if result.State() != domainanalysis.StatePass {
		t.Fatalf("state before expiry = %s, want pass, findings = %+v", result.State(), result.Findings())
	}
	if equivalent, ok := result.Equivalent(); !ok || !equivalent {
		t.Fatalf("equivalent before expiry = %t, %t, want true", equivalent, ok)
	}

	atExpiry := time.Date(2026, 11, 25, 0, 0, 0, 0, time.UTC)
	result, err = diff.CompareAt(t.Context(), Request{BaseRoot: "base", CandidateRoot: "candidate"}, atExpiry)
	if err != nil {
		t.Fatalf("CompareAt at expiry: %v", err)
	}
	if result.State() != domainanalysis.StateInvalidPolicy {
		t.Fatalf("state at expiry = %s, want invalid-policy", result.State())
	}
	findings := result.Findings()
	if len(findings) != 2 {
		t.Fatalf("findings at expiry = %+v, want one per side", findings)
	}
	for _, finding := range findings {
		if finding.Code.String() != "exception-expired" {
			t.Fatalf("finding = %+v, want exception-expired", finding)
		}
	}
	for root, target := range targets {
		at, ok := seen[target.Root()]
		if !ok {
			t.Fatalf("%s side was not compiled", root)
		}
		if !at.Equal(atExpiry) {
			t.Fatalf("%s side compiled at %s, want %s", root, at, atExpiry)
		}
	}
}
