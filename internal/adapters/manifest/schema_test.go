package manifest_test

import (
	"testing"
)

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
