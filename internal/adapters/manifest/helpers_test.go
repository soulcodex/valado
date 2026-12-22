package manifest_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	adaptermanifest "github.com/soulcodex/valado/internal/adapters/manifest"
	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

var evaluationTime = time.Date(2026, 11, 24, 12, 0, 0, 0, time.UTC)

const validManifest = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  application:
    paths: ["internal/app/**"]
  domain:
    paths: ["internal/{context}/domain"]
  utilities:
    paths: ["pkg/utils/**"]
  criteria:
    imports:
      exact: example.com/criteria
capabilities:
  domain-utility-functions:
    target: utilities
    go:
      package: example.com/service/pkg/utils
      functions: [IsAlphaNumeric, MillisToTime]
    reason: Deterministic value transformations.
    owner: platform-team
    reference: ARCH-123
rules:
  - id: domain-is-pure
    from: domain
    allow:
      components: [{same: domain}]
      capabilities: [domain-utility-functions]
      kinds: [standard-library]
  - id: application-depends-inward
    from: application
    allow:
      components: [domain, utilities]
      kinds: [project, standard-library]
exceptions:
  - id: legacy-import
    source: application
    dependency: example.com/legacy
    reason: Remove the temporary dependency.
    owner: platform-team
    reference: ARCH-123
    expires_on: "2027-01-31"
contexts: [accounts, identity]
limits:
  max_findings: 100
`

func writeTarget(t *testing.T, contents string) domainpolicy.RepositoryTarget {
	t.Helper()
	root := t.TempDir()
	config := filepath.Join(root, "valado.yaml")
	if err := os.WriteFile(config, []byte(contents), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}
	target, err := domainpolicy.NewRepositoryTarget(root, config, "valado.yaml")
	if err != nil {
		t.Fatalf("NewRepositoryTarget: %v", err)
	}
	return target
}

func compile(t *testing.T, contents string) (domainpolicy.PolicyPlan, error) {
	t.Helper()
	return adaptermanifest.Compile(t.Context(), writeTarget(t, contents), evaluationTime)
}

func mustCompile(t *testing.T, contents string) domainpolicy.PolicyPlan {
	t.Helper()
	plan, err := compile(t, contents)
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	return plan
}

func requireFailure(t *testing.T, err error, code string) adaptermanifest.Diagnostic {
	t.Helper()
	if err == nil {
		t.Fatal("Compile succeeded")
	}
	var failure *adaptermanifest.Failure
	if !errors.As(err, &failure) {
		t.Fatalf("error type = %T, want *manifest.Failure: %v", err, err)
	}
	diagnostic := failure.Diagnostic()
	if diagnostic.Code != code {
		t.Fatalf("diagnostic code = %q, want %q (%v)", diagnostic.Code, code, err)
	}
	return diagnostic
}

func compileErr(t *testing.T, contents string) error {
	t.Helper()
	_, err := compile(t, contents)
	return err
}
