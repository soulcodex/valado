package cli_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

const checkPassManifest = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  app:
    paths: ["internal/app/**"]
  domain:
    paths: ["internal/domain/**"]
rules:
  - id: app-deps
    from: app
    allow:
      components: [domain]
      kinds: [project, standard-library]
  - id: domain-pure
    from: domain
    allow:
      kinds: [standard-library]
limits: {max_findings: 10}
`

const checkViolationManifest = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  app:
    paths: ["internal/app/**"]
  domain:
    paths: ["internal/domain/**"]
rules:
  - id: app-deps
    from: app
    allow:
      kinds: [standard-library]
  - id: domain-pure
    from: domain
    allow:
      kinds: [standard-library]
limits: {max_findings: 10}
`

func checkRepository(t *testing.T, manifest string) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "go.mod"), "module example.com/app\n\ngo 1.27.4\n")
	writeFile(t, filepath.Join(root, "internal", "app", "app.go"), `package app

import (
	"fmt"

	"example.com/app/internal/domain"
)

func Run() string { return fmt.Sprint(domain.Value()) }
`)
	writeFile(t, filepath.Join(root, "internal", "domain", "domain.go"), `package domain

func Value() string { return "domain" }
`)
	writeFile(t, filepath.Join(root, "valado.yaml"), manifest)
	return root
}

func TestCheckPassJSONUsesCanonicalCheckResult(t *testing.T) {
	root := checkRepository(t, checkPassManifest)
	status, stdout, stderr := run(t, "check", root, "--format", "json")
	require.Equal(t, 0, status, "stderr=%s stdout=%s", stderr, stdout)
	require.Empty(t, stderr)
	result := decodeResult(t, stdout)
	require.Equal(t, "valado.soulcodex.link/v1alpha1", result.APIVersion, "result envelope = %+v", result)
	require.Equal(t, "CheckResult", result.Kind, "result envelope = %+v", result)
	require.Equal(t, "pass", result.Result, "result envelope = %+v", result)
	require.Len(t, result.PolicyHash, 64, "policyHash = %q", result.PolicyHash)
	require.NotNil(t, result.Config, "config = %+v", result.Config)
	require.Equal(t, "valado.yaml", result.Config.Path, "config = %+v", result.Config)
	require.Equal(t, 2, result.Summary.Units, "summary = %+v", result.Summary)
	require.Equal(t, 2, result.Summary.Edges, "summary = %+v", result.Summary)
	require.Zero(t, result.Summary.Violations, "summary = %+v", result.Summary)
	require.Zero(t, result.Summary.Incomplete, "summary = %+v", result.Summary)
	require.Zero(t, result.Summary.InvalidPolicy, "summary = %+v", result.Summary)
	require.False(t, result.Summary.Truncated, "summary = %+v", result.Summary)
	require.NotNil(t, result.Findings, "findings = %+v, want empty array", result.Findings)
	require.Empty(t, result.Findings, "findings = %+v, want empty array", result.Findings)
	require.Contains(t, stdout, `"findings":[]`, "pass JSON lacks an empty findings array: %s", stdout)
	require.NotContains(t, stdout, root, "JSON exposed the absolute root: %s", stdout)

	secondStatus, secondOutput, secondStderr := run(t, "check", root, "--format", "json")
	require.Equal(t, 0, secondStatus, "second run stderr = %q", secondStderr)
	require.Empty(t, secondStderr, "second run status = %d", secondStatus)
	require.Equal(t, stdout, secondOutput, "check JSON is not deterministic:\n%s\n%s", stdout, secondOutput)
}

func TestCheckViolationJSONCarriesStructuredID(t *testing.T) {
	root := checkRepository(t, checkViolationManifest)
	status, stdout, stderr := run(t, "check", root, "--format", "json")
	require.Equal(t, 1, status, "stderr=%s stdout=%s", stderr, stdout)
	require.Empty(t, stderr)
	result := decodeResult(t, stdout)
	require.Equal(t, "violation", result.Result, "result = %+v", result)
	require.Equal(t, 1, result.Summary.Violations, "result = %+v", result)
	require.Equal(t, 2, result.Summary.Units, "result = %+v", result)
	require.Equal(t, 2, result.Summary.Edges, "result = %+v", result)
	require.NotEmpty(t, result.PolicyHash, "compiled result missing hash or config: %+v", result)
	require.NotNil(t, result.Config, "compiled result missing hash or config: %+v", result)
	require.Len(t, result.Findings, 1, "findings = %+v", result.Findings)
	finding := result.Findings[0]
	require.True(t, strings.HasPrefix(finding.ID, "f1_"), "finding = %+v", finding)
	require.Equal(t, "violation", finding.State, "finding = %+v", finding)
	require.Equal(t, "dependency-not-allowed", finding.Code, "finding = %+v", finding)
	require.NotNil(t, finding.Source, "finding subject = %+v", finding)
	require.Equal(t, "internal/app", finding.Source.Unit, "finding subject = %+v", finding)
	require.Equal(t, "app", finding.Source.Component, "finding subject = %+v", finding)
	require.NotNil(t, finding.Dependency, "finding subject = %+v", finding)
	require.Equal(t, "example.com/app/internal/domain", finding.Dependency.ID, "finding subject = %+v", finding)
	require.Equal(t, "project", finding.Dependency.Kind, "finding subject = %+v", finding)
	require.Equal(t, "app-deps", finding.Rule, "finding subject = %+v", finding)
	require.NotNil(t, finding.Location, "finding location = %+v", finding.Location)
	require.Equal(t, "internal/app/app.go", finding.Location.Path, "finding location = %+v", finding.Location)
	require.GreaterOrEqual(t, finding.Location.Line, 1, "finding location = %+v", finding.Location)
	require.NotContains(t, stdout, root, "JSON exposed unsafe evidence: %s", stdout)
	require.NotContains(t, stdout, "accepted", "JSON exposed unsafe evidence: %s", stdout)
}

func TestCheckTextRendersTheSameResult(t *testing.T) {
	root := checkRepository(t, checkViolationManifest)
	status, stdout, stderr := run(t, "check", root, "--format", "text")
	require.Equal(t, 1, status, "stderr=%s stdout=%s", stderr, stdout)
	require.Empty(t, stderr)
	require.True(t, strings.HasPrefix(stdout, "check: violation\n"), "text output = %s", stdout)
	require.Contains(t, stdout, "summary: units=2 edges=2 violations=1", "text output = %s", stdout)
	require.Contains(t, stdout, "- violation dependency-not-allowed: the dependency is not allowed\n", "text output = %s", stdout)
	require.Contains(t, stdout, "  source: internal/app (app)\n", "text output = %s", stdout)
	require.Contains(t, stdout, "  dependency: example.com/app/internal/domain (project)\n", "text output = %s", stdout)
	require.Contains(t, stdout, "  rule: app-deps\n", "text output = %s", stdout)
	require.NotContains(t, stdout, root, "text exposed unsafe evidence: %s", stdout)
	require.NotContains(t, stdout, "accepted", "text exposed unsafe evidence: %s", stdout)
}

func TestCheckInvalidInvocationIsSafeStatusTwo(t *testing.T) {
	root := checkRepository(t, checkPassManifest)
	for _, args := range [][]string{
		{"check", root, "--format", "/Users/example/secret"},
		{"check", root, "/Users/example/other", "--format", "json"},
		{"check", root, "--unknown=/Users/example/secret"},
	} {
		status, stdout, stderr := run(t, args...)
		require.Equal(t, 2, status, "%v status; stdout=%s stderr=%s", args, stdout, stderr)
		require.Empty(t, stdout, "%v stdout = %q, want empty", args, stdout)
		require.Equal(t, "valado: invalid invocation\n", stderr, "%v stderr = %q", args, stderr)
		require.NotContains(t, stderr, "/Users/example", "%v stderr echoed user input: %q", args, stderr)
	}
}
