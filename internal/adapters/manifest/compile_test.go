package manifest_test

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/soulcodex/valado/internal/adapters/manifest"
	"github.com/soulcodex/valado/internal/domain/policy"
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
    priority: 20
    allow:
      components: [{same: domain}]
      capabilities: [domain-utility-functions]
      kinds: [standard-library]
  - id: application-depends-inward
    from: application
    priority: 10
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

func writeTarget(t *testing.T, contents string) policy.RepositoryTarget {
	t.Helper()
	root := t.TempDir()
	config := filepath.Join(root, "valado.yaml")
	if err := os.WriteFile(config, []byte(contents), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}
	target, err := policy.NewRepositoryTarget(root, config, "valado.yaml")
	if err != nil {
		t.Fatalf("NewRepositoryTarget: %v", err)
	}
	return target
}

func compile(t *testing.T, contents string) (policy.PolicyPlan, error) {
	t.Helper()
	return manifest.Compile(t.Context(), writeTarget(t, contents), evaluationTime)
}

func mustCompile(t *testing.T, contents string) policy.PolicyPlan {
	t.Helper()
	plan, err := compile(t, contents)
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	return plan
}

func requireFailure(t *testing.T, err error, code string) *manifest.Failure {
	t.Helper()
	if err == nil {
		t.Fatal("Compile succeeded")
	}
	var failure *manifest.Failure
	if !errors.As(err, &failure) {
		t.Fatalf("error type = %T, want *manifest.Failure: %v", err, err)
	}
	if failure.Diagnostic().Code != code {
		t.Fatalf("diagnostic code = %q, want %q (%v)", failure.Diagnostic().Code, code, err)
	}
	return failure
}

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

func TestCompileRejectsYAMLNodeHazards(t *testing.T) {
	tests := []struct {
		name   string
		code   string
		values string
	}{
		{
			name: "anchor",
			code: "yaml-anchor",
			values: `apiVersion: &version valado.soulcodex.link/v1alpha1
components: {}
rules: []
limits: {max_findings: 10}
`,
		},
		{
			name: "anchor and alias",
			code: "yaml-alias",
			values: `apiVersion: valado.soulcodex.link/v1alpha1
components:
  first: &paths {paths: [internal/first/**]}
  second: *paths
rules: []
limits: {max_findings: 10}
`,
		},
		{
			name: "merge key",
			code: "yaml-merge-key",
			values: `apiVersion: valado.soulcodex.link/v1alpha1
components: {}
rules: []
limits: {max_findings: 10}
<<: {}
`,
		},
		{
			name: "explicit tag",
			code: "yaml-explicit-tag",
			values: `apiVersion: !!str valado.soulcodex.link/v1alpha1
components: {}
rules: []
limits: {max_findings: 10}
`,
		},
		{
			name: "duplicate key",
			code: "yaml-duplicate-key",
			values: `apiVersion: valado.soulcodex.link/v1alpha1
components: {}
rules: []
limits: {max_findings: 10, max_findings: 20}
`,
		},
		{
			name: "non-string key",
			code: "yaml-non-string-key",
			values: `apiVersion: valado.soulcodex.link/v1alpha1
components: {}
rules: []
limits: {1: 10}
`,
		},
		{
			name: "multiple documents",
			code: "yaml-multiple-documents",
			values: `apiVersion: valado.soulcodex.link/v1alpha1
components: {}
rules: []
limits: {max_findings: 10}
---
apiVersion: valado.soulcodex.link/v1alpha1
components: {}
rules: []
limits: {max_findings: 20}
`,
		},
		{
			name: "unsupported scalar",
			code: "yaml-unsupported-scalar",
			values: `apiVersion: valado.soulcodex.link/v1alpha1
components: {}
rules: []
limits: {max_findings: 2027-01-31}
`,
		},
		{
			name: "unquoted exception date",
			code: "yaml-unsupported-scalar",
			values: `apiVersion: valado.soulcodex.link/v1alpha1
components:
  application: {paths: [internal/app/**]}
rules: []
exceptions:
  - id: legacy-import
    source: application
    dependency: example.com/legacy
    reason: Remove the temporary dependency.
    owner: platform-team
    reference: ARCH-123
    expires_on: 2027-01-31
limits: {max_findings: 10}
`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requireFailure(t, compileErr(t, tt.values), tt.code)
		})
	}
}

func TestBareNonSpecificTagIsAcceptedAfterParserErasesIt(t *testing.T) {
	contents := `apiVersion: ! valado.soulcodex.link/v1alpha1
components: {}
rules: []
limits: {max_findings: 10}
`
	if _, err := compile(t, contents); err != nil {
		t.Fatalf("Compile rejected the parser-erased bare tag: %v", err)
	}
}

func TestCompileRejectsSchemaViolations(t *testing.T) {
	tests := []struct {
		name   string
		code   string
		values string
	}{
		{
			name: "unknown top-level key",
			code: "unknown-key",
			values: `apiVersion: valado.soulcodex.link/v1alpha1
components: {}
rules: []
limits: {max_findings: 10}
unexpected: true
`,
		},
		{
			name: "unknown nested key",
			code: "unknown-key",
			values: `apiVersion: valado.soulcodex.link/v1alpha1
components: {}
rules:
  - id: application
    from: application
    allow: {}
    unexpected: true
limits: {max_findings: 10}
`,
		},
		{
			name: "unsupported api version",
			code: "unsupported-api-version",
			values: `apiVersion: valado.soulcodex.link/v2
components: {}
rules: []
limits: {max_findings: 10}
`,
		},
		{
			name: "missing required limits",
			code: "missing-key",
			values: `apiVersion: valado.soulcodex.link/v1alpha1
components: {}
rules: []
`,
		},
		{
			name: "zero findings limit",
			code: "invalid-limit",
			values: `apiVersion: valado.soulcodex.link/v1alpha1
components: {}
rules: []
limits: {max_findings: 0}
`,
		},
		{
			name: "empty contexts",
			code: "invalid-contexts",
			values: `apiVersion: valado.soulcodex.link/v1alpha1
components: {}
rules: []
contexts: []
limits: {max_findings: 10}
`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requireFailure(t, compileErr(t, tt.values), tt.code)
		})
	}
}

func TestCompileRejectsSemanticPolicyErrors(t *testing.T) {
	tests := []struct {
		name   string
		code   string
		values string
	}{
		{
			name: "bad selector",
			code: "invalid-selector",
			values: `apiVersion: valado.soulcodex.link/v1alpha1
components:
  application: {paths: ["/internal/app"]}
rules: []
limits: {max_findings: 10}
`,
		},
		{
			name: "duplicate exact import",
			code: "duplicate-exact-import",
			values: `apiVersion: valado.soulcodex.link/v1alpha1
components:
  first: {imports: {exact: example.com/library}}
  second: {imports: {exact: example.com/library}}
rules: []
limits: {max_findings: 10}
`,
		},
		{
			name: "top priority tie",
			code: "priority-tie",
			values: `apiVersion: valado.soulcodex.link/v1alpha1
components:
  application: {paths: [internal/app/**]}
  domain: {paths: [internal/domain/**]}
rules:
  - id: first-rule
    from: application
    allow: {components: [domain]}
  - id: second-rule
    from: application
    allow: {components: [domain]}
limits: {max_findings: 10}
`,
		},
		{
			name: "invalid exception date",
			code: "invalid-exception",
			values: `apiVersion: valado.soulcodex.link/v1alpha1
components:
  application: {paths: [internal/app/**]}
rules: []
exceptions:
  - id: legacy-import
    source: application
    dependency: example.com/legacy
    reason: Remove the temporary dependency.
    owner: platform-team
    reference: ARCH-123
    expires_on: "2027-13-01"
limits: {max_findings: 10}
`,
		},
		{
			name: "expired exception",
			code: "exception-expired",
			values: `apiVersion: valado.soulcodex.link/v1alpha1
components:
  application: {paths: [internal/app/**]}
rules: []
exceptions:
  - id: legacy-import
    source: application
    dependency: example.com/legacy
    reason: Remove the temporary dependency.
    owner: platform-team
    reference: ARCH-123
    expires_on: "2026-01-31"
limits: {max_findings: 10}
`,
		},
		{
			name: "duplicate contexts",
			code: "invalid-contexts",
			values: `apiVersion: valado.soulcodex.link/v1alpha1
components:
  domain: {paths: ["internal/{context}/domain"]}
rules: []
contexts: [accounts, accounts]
limits: {max_findings: 10}
`,
		},
		{
			name: "declared contexts without capture",
			code: "invalid-contexts",
			values: `apiVersion: valado.soulcodex.link/v1alpha1
components:
  application: {paths: [internal/app/**]}
rules: []
contexts: [accounts]
limits: {max_findings: 10}
`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requireFailure(t, compileErr(t, tt.values), tt.code)
		})
	}
}

func TestDiagnosticsStayLogicalAndPathSafe(t *testing.T) {
	root := t.TempDir()
	contents := `apiVersion: valado.soulcodex.link/v1alpha1
components:
  application: {paths: ["/absolute"]}
rules: []
limits: {max_findings: 10}
`
	config := filepath.Join(root, "valado.yaml")
	if err := os.WriteFile(config, []byte(contents), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}
	target, err := policy.NewRepositoryTarget(root, config, "valado.yaml")
	if err != nil {
		t.Fatalf("NewRepositoryTarget: %v", err)
	}

	_, err = manifest.Compile(t.Context(), target, evaluationTime)
	failure := requireFailure(t, err, "invalid-selector")

	diagnostic := failure.Diagnostic()
	if got := diagnostic.Provenance.String(); got != "valado.yaml" {
		t.Fatalf("diagnostic provenance = %q, want valado.yaml", got)
	}
	if diagnostic.Line < 1 || diagnostic.Column < 1 {
		t.Fatalf("diagnostic location = %d:%d, want a logical line and column",
			diagnostic.Line, diagnostic.Column)
	}
	if strings.Contains(err.Error(), root) {
		t.Fatalf("diagnostic exposed the absolute root: %v", err)
	}
	if strings.Contains(err.Error(), "jsonschema") || strings.Contains(err.Error(), "yaml: unmarshal") {
		t.Fatalf("diagnostic exposed a raw parser error: %v", err)
	}
}

func TestCompileDoesNotUseNetwork(t *testing.T) {
	original := http.DefaultTransport
	requests := 0
	http.DefaultTransport = roundTripperFunc(func(*http.Request) (*http.Response, error) {
		requests++
		return nil, errors.New("network disabled")
	})
	t.Cleanup(func() { http.DefaultTransport = original })

	if _, err := compile(t, validManifest); err != nil {
		t.Fatalf("Compile: %v", err)
	}
	if requests != 0 {
		t.Fatalf("Compile issued %d network requests", requests)
	}
}

type roundTripperFunc func(*http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return f(request)
}

func compileErr(t *testing.T, contents string) error {
	t.Helper()
	_, err := compile(t, contents)
	return err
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
