package manifest_test

import (
	"testing"
)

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
			name: "duplicate source rule",
			code: "ambiguous-source-rule",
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
			name: "legacy priority key",
			code: "unknown-key",
			values: `apiVersion: valado.soulcodex.link/v1alpha1
components:
  application: {paths: [internal/app/**]}
rules:
  - id: application-deps
    from: application
    priority: 0
    allow: {}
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
