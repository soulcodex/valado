package manifest_test

import (
	"testing"
)

func TestCompositionAndTechnicalRulesAcceptWildcardTargets(t *testing.T) {
	for _, kind := range []string{"composition", "technical"} {
		t.Run(kind, func(t *testing.T) {
			plan := mustCompile(t, wildcardManifest(kind))
			if plan.Hash().IsZero() {
				t.Fatal("wildcard plan has no policy hash")
			}
		})
	}
}

func TestStandardRuleRejectsWildcardTarget(t *testing.T) {
	requireFailure(t, compileErr(t, wildcardManifest("standard")), "wildcard-rule-kind")
}

func TestWildcardTargetParticipatesInPolicyHash(t *testing.T) {
	compositionWildcard := mustCompile(t, wildcardManifest("composition"))
	technicalWildcard := mustCompile(t, wildcardManifest("technical"))
	if compositionWildcard.Hash() == technicalWildcard.Hash() {
		t.Fatal("composition and technical wildcard rules hashed the same")
	}

	named := `
apiVersion: valado.soulcodex.link/v1alpha1
components:
  application: {paths: [internal/app/**]}
  domain: {paths: [internal/domain/**]}
rules:
  - id: application-composes
    from: application
    kind: composition
    allow:
      components: [application, domain]
limits: {max_findings: 10}
`
	if compositionWildcard.Hash() == mustCompile(t, named).Hash() {
		t.Fatal("wildcard and explicit target representations hashed the same")
	}
}

func TestAllFirstPartyWildcardExcludesExactImportComponents(t *testing.T) {
	plan := mustCompile(t, wildcardManifestWithExactImport())

	var names []string
	for _, name := range plan.FirstPartyComponents() {
		names = append(names, name.String())
	}
	if !contains(names, "application") || !contains(names, "domain") {
		t.Fatalf("FirstPartyComponents() = %v, want declared path components", names)
	}
	if contains(names, "external") {
		t.Fatalf("FirstPartyComponents() = %v, includes an exact-import component", names)
	}
}

func TestWildcardDoesNotShadowExactImportCapabilityTarget(t *testing.T) {
	contents := `
apiVersion: valado.soulcodex.link/v1alpha1
components:
  application: {paths: [internal/app/**]}
  external: {imports: {exact: example.com/external}}
capabilities:
  external-functions:
    target: external
    go: {package: example.com/external, functions: [Do]}
    reason: Exact external package capability.
    owner: platform-team
    reference: ARCH-123
rules:
  - id: application-composes
    from: application
    kind: composition
    allow:
      components: ["*"]
      capabilities: [external-functions]
limits: {max_findings: 10}
`
	if _, err := compile(t, contents); err != nil {
		t.Fatalf("wildcard shadowed an exact-import capability target: %v", err)
	}
}

func TestWildcardRuleRejectsShadowedCapability(t *testing.T) {
	contents := `
apiVersion: valado.soulcodex.link/v1alpha1
components:
  application: {paths: [internal/app/**]}
  utilities: {paths: [pkg/utils/**]}
capabilities:
  utility-functions:
    target: utilities
    go: {package: example.com/service/pkg/utils, functions: [IsAlphaNumeric]}
    reason: Deterministic value transformations.
    owner: platform-team
    reference: ARCH-123
rules:
  - id: application-composes
    from: application
    kind: composition
    allow:
      components: ["*"]
      capabilities: [utility-functions]
limits: {max_findings: 10}
`
	requireFailure(t, compileErr(t, contents), "capability-shadowed")
}

func wildcardManifest(kind string) string {
	return `
apiVersion: valado.soulcodex.link/v1alpha1
components:
  application: {paths: [internal/app/**]}
  domain: {paths: [internal/domain/**]}
rules:
  - id: application-composes
    from: application
    kind: ` + kind + `
    allow:
      components: ["*"]
limits: {max_findings: 10}
`
}

func wildcardManifestWithExactImport() string {
	return `
apiVersion: valado.soulcodex.link/v1alpha1
components:
  application: {paths: [internal/app/**]}
  domain: {paths: [internal/domain/**]}
  external: {imports: {exact: example.com/external}}
rules:
  - id: application-composes
    from: application
    kind: composition
    allow:
      components: ["*"]
limits: {max_findings: 10}
`
}

func contains(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}
