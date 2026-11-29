package cli_test

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

const undeclaredContextManifest = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  app:
    paths: ["internal/{context}/app/**"]
rules:
  - id: app-deps
    from: app
    allow:
      kinds: [standard-library]
contexts: [accounts]
limits: {max_findings: 10}
`

const inferredContextManifest = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  app:
    paths: ["internal/{context}/app/**"]
rules:
  - id: app-deps
    from: app
    allow:
      kinds: [standard-library]
limits: {max_findings: 10}
`

const dormantContextManifest = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  app:
    paths: ["internal/{context}/app/**"]
rules:
  - id: app-deps
    from: app
    allow:
      kinds: [standard-library]
contexts: [accounts, identity]
limits: {max_findings: 10}
`

const boundedInferenceContextManifest = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  app:
    paths: ["internal/{context}/app/**"]
rules:
  - id: app-deps
    from: app
    allow:
      kinds: [standard-library]
limits: {max_findings: 1}
`

const boundedDeclaredContextManifest = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  app:
    paths: ["internal/{context}/app/**"]
rules:
  - id: app-deps
    from: app
    allow:
      kinds: [standard-library]
contexts: [accounts]
limits: {max_findings: 1}
`

func contextRepository(t *testing.T, manifest, context string) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "go.mod"), "module example.com/app\n\ngo 1.27.4\n")
	writeFile(t, filepath.Join(root, "internal", context, "app", "app.go"), `package app

func Value() string { return "context" }
`)
	writeFile(t, filepath.Join(root, "valado.yaml"), manifest)
	return root
}

func multiContextRepository(t *testing.T, manifest string, contexts ...string) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "go.mod"), "module example.com/app\n\ngo 1.27.4\n")
	for _, context := range contexts {
		writeFile(t, filepath.Join(root, "internal", context, "app", "app.go"), `package app

func Value() string { return "context" }
`)
	}
	writeFile(t, filepath.Join(root, "valado.yaml"), manifest)
	return root
}

func TestCheckUndeclaredContextViolationJSON(t *testing.T) {
	root := contextRepository(t, undeclaredContextManifest, "other")
	status, stdout, stderr := run(t, "check", root, "--format", "json")
	require.Equal(t, 1, status, "stderr=%s stdout=%s", stderr, stdout)
	require.Empty(t, stderr)
	result := decodeResult(t, stdout)
	require.Equal(t, "violation", result.Result, "result = %+v", result)
	require.Equal(t, 1, result.Summary.Violations, "result = %+v", result)
	require.Equal(t, 1, result.Summary.Units, "result = %+v", result)
	require.Zero(t, result.Summary.Edges, "result = %+v", result)
	require.Len(t, result.Findings, 1, "findings = %+v", result.Findings)
	finding := result.Findings[0]
	require.Equal(t, "undeclared-context", finding.Code, "finding = %+v", finding)
	require.Equal(t, "other", finding.Context, "finding = %+v", finding)
	require.Nil(t, finding.Source, "finding = %+v", finding)
	require.Nil(t, finding.Dependency, "finding = %+v", finding)
	require.NotEmpty(t, finding.ID, "finding = %+v", finding)
	require.NotContains(t, stdout, root, "JSON exposed unsafe evidence: %s", stdout)
	require.NotContains(t, stdout, "accepted", "JSON exposed unsafe evidence: %s", stdout)
}

func TestConfigCheckInferenceContextPasses(t *testing.T) {
	root := contextRepository(t, inferredContextManifest, "accounts")
	status, stdout, stderr := run(t, "config", "check", root, "--format", "json")
	require.Equal(t, 0, status, "stderr=%s stdout=%s", stderr, stdout)
	require.Empty(t, stderr)
	result := decodeResult(t, stdout)
	require.Equal(t, "pass", result.Result, "result = %+v, want pass", result)
	require.Zero(t, result.Summary.InvalidPolicy, "result = %+v, want pass", result)
	require.Zero(t, result.Summary.Incomplete, "result = %+v, want pass", result)
	report := decodeReport(t, stdout)
	require.Equal(t, "inferred", report.Contexts.Mode, "report contexts = %+v", report.Contexts)
	require.Equal(t, []string{"accounts"}, report.Contexts.Inferred, "report contexts = %+v", report.Contexts)
	require.Equal(t, []string{"accounts"}, report.Contexts.Observed, "report contexts = %+v", report.Contexts)
	require.Empty(t, report.Contexts.Declared, "report contexts = %+v", report.Contexts)
	require.Empty(t, report.Contexts.Dormant, "report contexts = %+v", report.Contexts)
	require.Empty(t, report.Contexts.Undeclared, "report contexts = %+v", report.Contexts)
}

func TestConfigCheckDormantContextPasses(t *testing.T) {
	root := contextRepository(t, dormantContextManifest, "accounts")
	status, stdout, stderr := run(t, "config", "check", root, "--format", "json")
	require.Equal(t, 0, status, "stderr=%s stdout=%s", stderr, stdout)
	require.Empty(t, stderr)
	report := decodeReport(t, stdout)
	require.Equal(t, "declared", report.Contexts.Mode, "report contexts = %+v", report.Contexts)
	require.Equal(t, []string{"identity"}, report.Contexts.Dormant, "report contexts = %+v", report.Contexts)
	require.Empty(t, report.Contexts.Undeclared, "report contexts = %+v", report.Contexts)
}

func TestConfigCheckBoundsInferenceContextReport(t *testing.T) {
	root := multiContextRepository(t, boundedInferenceContextManifest, "alpha", "beta", "gamma")
	status, stdout, stderr := run(t, "config", "check", root, "--format", "json")
	require.Equal(t, 0, status, "stderr=%s stdout=%s", stderr, stdout)
	require.Empty(t, stderr)
	result := decodeResult(t, stdout)
	require.Equal(t, "pass", result.Result, "result = %+v, want pass with truncation", result)
	require.True(t, result.Summary.Truncated, "result = %+v, want pass with truncation", result)
	report := decodeReport(t, stdout)
	contexts := report.Contexts
	require.Equal(t, "inferred", contexts.Mode, "context report = %+v", contexts)
	require.Equal(t, 3, contexts.InferredCount, "context report = %+v", contexts)
	require.Equal(t, []string{"alpha"}, contexts.Inferred, "context report = %+v", contexts)
	require.Equal(t, 3, contexts.ObservedCount, "context report = %+v", contexts)
	require.Equal(t, []string{"alpha"}, contexts.Observed, "context report = %+v", contexts)
	for _, value := range []string{"beta", "gamma"} {
		require.NotContains(t, stdout, value, "bounded context report exposed %q: %s", value, stdout)
	}
}

func TestConfigCheckBoundsDeclaredContextOutput(t *testing.T) {
	root := multiContextRepository(t, boundedDeclaredContextManifest, "alpha", "beta", "gamma")
	status, stdout, stderr := run(t, "config", "check", root, "--format", "json")
	require.Equal(t, 1, status, "stderr=%s stdout=%s", stderr, stdout)
	require.Empty(t, stderr)
	result := decodeResult(t, stdout)
	require.Equal(t, "invalid-policy", result.Result, "result = %+v, want exact three invalid-policy contexts with truncation", result)
	require.Equal(t, 3, result.Summary.InvalidPolicy, "result = %+v, want exact three invalid-policy contexts with truncation", result)
	require.True(t, result.Summary.Truncated, "result = %+v, want exact three invalid-policy contexts with truncation", result)
	require.Len(t, result.Findings, 1, "findings = %+v, want one retained undeclared-context", result.Findings)
	require.Equal(t, "undeclared-context", result.Findings[0].Code, "findings = %+v, want one retained undeclared-context", result.Findings)
	report := decodeReport(t, stdout)
	contexts := report.Contexts
	require.Equal(t, "declared", contexts.Mode, "context report = %+v", contexts)
	require.Equal(t, 1, contexts.DeclaredCount, "context report = %+v", contexts)
	require.Equal(t, 3, contexts.ObservedCount, "context report = %+v", contexts)
	require.Equal(t, 1, contexts.DormantCount, "context report = %+v", contexts)
	require.Equal(t, 3, contexts.UndeclaredCount, "context report = %+v", contexts)
	require.Equal(t, []string{"alpha"}, contexts.Undeclared, "context report = %+v", contexts)
}
