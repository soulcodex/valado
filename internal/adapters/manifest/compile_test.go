package manifest_test

import (
	"fmt"
	"testing"
)

func TestCompileProducesImmutablePlan(t *testing.T) {
	plan := mustCompile(t, validManifest)
	if plan.Hash().IsZero() {
		t.Fatal("compiled plan has no policy hash")
	}
	if got := plan.Limits().MaxFindings(); got != 100 {
		t.Fatalf("MaxFindings() = %d, want 100", got)
	}
	if got := len(plan.Components()); got != 4 {
		t.Fatalf("len(Components()) = %d, want 4", got)
	}
	if got := len(plan.Rules()); got != 2 {
		t.Fatalf("len(Rules()) = %d, want 2", got)
	}
	if got := len(plan.Capabilities()); got != 1 {
		t.Fatalf("len(Capabilities()) = %d, want 1", got)
	}
	if got := len(plan.Exceptions()); got != 1 {
		t.Fatalf("len(Exceptions()) = %d, want 1", got)
	}
}

func TestEquivalentYAMLProducesTheSamePolicyHash(t *testing.T) {
	first := mustCompile(t, validManifest)

	equivalent := `# Comments, key order, quoting, and explicit defaults do not change semantics.
limits:
  max_findings: 100
contexts:
  - "accounts"
  - identity
rules:
  - allow:
      kinds:
        - standard-library
        - project
      components:
        - utilities
        - domain
    from: application
    id: application-depends-inward
    priority: 10
    kind: standard
  - id: domain-is-pure
    from: domain
    priority: 20
    kind: standard
    allow:
      capabilities: [domain-utility-functions]
      components:
        - same: domain
      kinds: [standard-library]
exceptions:
  - expires_on: "2027-01-31"
    reference: ARCH-123
    owner: platform-team
    reason: Remove the temporary dependency.
    dependency: example.com/legacy
    source: application
    id: legacy-import
capabilities:
  domain-utility-functions:
    reference: ARCH-123
    owner: platform-team
    reason: Deterministic value transformations.
    go:
      functions: [MillisToTime, IsAlphaNumeric]
      package: example.com/service/pkg/utils
    target: utilities
components:
  criteria:
    imports: {exact: example.com/criteria}
  utilities:
    paths: ["pkg/utils/**"]
  domain:
    paths:
      - 'internal/{context}/domain'
  application:
    paths: ["internal/app/**"]
apiVersion: "valado.soulcodex.link/v1alpha1"
`
	second := mustCompile(t, equivalent)
	if first.Hash() != second.Hash() {
		t.Fatalf("semantically equivalent manifests hash differently: %s != %s",
			first.Hash(), second.Hash())
	}
}

func TestOmittedAndExplicitStandardRuleKindAreEquivalent(t *testing.T) {
	withoutKind := `
apiVersion: valado.soulcodex.link/v1alpha1
components:
  application: {paths: [internal/app/**]}
  domain: {paths: [internal/domain/**]}
rules:
  - id: application-depends-inward
    from: application
    allow: {components: [domain]}
limits: {max_findings: 10}
`
	withKind := `
apiVersion: valado.soulcodex.link/v1alpha1
components:
  application: {paths: [internal/app/**]}
  domain: {paths: [internal/domain/**]}
rules:
  - id: application-depends-inward
    from: application
    kind: standard
    allow: {components: [domain]}
limits: {max_findings: 10}
`
	if mustCompile(t, withoutKind).Hash() != mustCompile(t, withKind).Hash() {
		t.Fatal("omitted and explicit standard rule kind hashed differently")
	}
}

func TestRuleKindChangesThePolicyHash(t *testing.T) {
	template := `
apiVersion: valado.soulcodex.link/v1alpha1
components:
  application: {paths: [internal/app/**]}
  domain: {paths: [internal/domain/**]}
rules:
  - id: application-depends-inward
    from: application
    kind: %s
    allow: {components: [domain]}
limits: {max_findings: 10}
`
	standard := mustCompile(t, fmt.Sprintf(template, "standard"))
	composition := mustCompile(t, fmt.Sprintf(template, "composition"))
	technical := mustCompile(t, fmt.Sprintf(template, "technical"))
	if standard.Hash() == composition.Hash() {
		t.Fatal("standard and composition rule kinds hashed the same")
	}
	if composition.Hash() == technical.Hash() {
		t.Fatal("composition and technical rule kinds hashed the same")
	}
}
