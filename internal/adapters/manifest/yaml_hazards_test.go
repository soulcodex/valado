package manifest_test

import (
	"testing"
)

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
