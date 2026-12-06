package cli_test

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/soulcodex/valado/cmd/di"
)

const capabilityManifest = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  application:
    paths: ["internal/**"]
capabilities:
  run-entrypoint:
    target: application
    go:
      package: example.com/app/internal/app
      functions: [Run]
    reason: Invoke the contained entrypoint.
    owner: platform-team
    reference: ARCH-123
rules:
  - id: application-deps
    from: application
    allow:
      kinds: [standard-library]
limits: {max_findings: 10}
`

func containedRepository(t *testing.T, manifest string) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "go.mod"), "module example.com/app\n\ngo 1.27.4\n")
	writeFile(t, filepath.Join(root, "internal", "app", "app.go"), `package app

import "fmt"

func Run() string { return fmt.Sprint("run") }
`)
	writeFile(t, filepath.Join(root, "valado.yaml"), manifest)
	return root
}

func TestConfigCheckPassJSONUsesCanonicalSafeResult(t *testing.T) {
	root := containedRepository(t, validManifest)
	status, stdout, stderr := run(t, "config", "check", root, "--format", "json")
	require.Equal(t, 0, status, "stderr=%s stdout=%s", stderr, stdout)
	require.Empty(t, stderr)
	result := decodeResult(t, stdout)
	require.Equal(t, "valado.soulcodex.link/v1alpha1", result.APIVersion, "result envelope = %+v", result)
	require.Equal(t, "ConfigCheckResult", result.Kind, "result envelope = %+v", result)
	require.Equal(t, "pass", result.Result, "result envelope = %+v", result)
	require.Len(t, result.PolicyHash, 64, "policyHash = %q, want a sha256", result.PolicyHash)
	require.NotNil(t, result.Config, "config = %+v, want valado.yaml", result.Config)
	require.Equal(t, "valado.yaml", result.Config.Path, "config = %+v, want valado.yaml", result.Config)
	require.Equal(t, 1, result.Summary.Units, "summary = %+v, want one unit and one edge", result.Summary)
	require.Equal(t, 1, result.Summary.Edges, "summary = %+v, want one unit and one edge", result.Summary)
	require.Zero(t, result.Summary.Incomplete, "summary = %+v, want one unit and one edge", result.Summary)
	require.Zero(t, result.Summary.InvalidPolicy, "summary = %+v, want one unit and one edge", result.Summary)
	require.False(t, result.Summary.Truncated, "summary = %+v, want one unit and one edge", result.Summary)
	require.NotNil(t, result.Findings, "findings = %+v, want an empty array", result.Findings)
	require.Empty(t, result.Findings, "findings = %+v, want an empty array", result.Findings)
	require.Contains(t, stdout, `"findings":[]`, "pass JSON does not contain an empty findings array: %s", stdout)
	report := decodeReport(t, stdout)
	require.Equal(t, "inferred", report.Contexts.Mode, "report contexts = %+v, want empty inference", report.Contexts)
	require.Empty(t, report.Contexts.Inferred, "report contexts = %+v, want empty inference", report.Contexts)
	require.Empty(t, report.Contexts.Observed, "report contexts = %+v, want empty inference", report.Contexts)
	require.Len(t, report.Components, 1, "report components = %+v", report.Components)
	require.Equal(t, "application", report.Components[0].Name, "report components = %+v", report.Components)
	require.Equal(t, "paths", report.Components[0].Kind, "report components = %+v", report.Components)
	require.Equal(t, 1, report.Components[0].SourceUnits, "report components = %+v", report.Components)
	require.Equal(t, "application-deps", report.Components[0].SelectedRule, "report components = %+v", report.Components)
	require.NotContains(t, stdout, root, "JSON exposed the absolute repository root: %s", stdout)

	secondStatus, secondOutput, secondStderr := run(t, "config", "check", root, "--format", "json")
	require.Equal(t, 0, secondStatus, "second run stderr = %q", secondStderr)
	require.Empty(t, secondStderr, "second run status = %d", secondStatus)
	require.Equal(t, stdout, secondOutput, "JSON output is not deterministic:\n%s\n%s", stdout, secondOutput)
}

func TestConfigCheckAcceptsZeroPositionalRoots(t *testing.T) {
	root := containedRepository(t, validManifest)
	t.Chdir(root)
	status, stdout, stderr := run(t, "config", "check", "--format", "json")
	require.Equal(t, 0, status, "stderr=%s stdout=%s", stderr, stdout)
	result := decodeResult(t, stdout)
	require.Equal(t, "pass", result.Result, "result = %+v, want pass with valado.yaml", result)
	require.NotNil(t, result.Config, "result = %+v, want pass with valado.yaml", result)
	require.Equal(t, "valado.yaml", result.Config.Path, "result = %+v, want pass with valado.yaml", result)
}

func TestConfigCheckValidatesDeclaredCapabilityPackageAndFunctions(t *testing.T) {
	root := containedRepository(t, capabilityManifest)
	status, stdout, stderr := run(t, "config", "check", root, "--format", "json")
	require.Equal(t, 0, status, "stderr=%s stdout=%s", stderr, stdout)
	require.Empty(t, stderr)
	result := decodeResult(t, stdout)
	require.Equal(t, "pass", result.Result, "result = %+v, want a validated capability pass", result)
	require.Equal(t, 1, result.Summary.Units, "result = %+v, want a validated capability pass", result)
	require.Equal(t, 1, result.Summary.Edges, "result = %+v, want a validated capability pass", result)
	require.Zero(t, result.Summary.InvalidPolicy, "result = %+v, want a validated capability pass", result)
	require.Zero(t, result.Summary.Incomplete, "result = %+v, want a validated capability pass", result)
	require.NotEmpty(t, result.PolicyHash, "result = %+v, want a validated capability pass", result)
	require.NotNil(t, result.Findings, "findings = %+v, want an empty array", result.Findings)
	require.Empty(t, result.Findings, "findings = %+v, want an empty array", result.Findings)
	require.NotContains(t, stdout, root, "JSON exposed the absolute repository root: %s", stdout)
}

func TestConfigCheckTextIsRenderedFromTheSameResult(t *testing.T) {
	root := containedRepository(t, validManifest)
	status, stdout, stderr := run(t, "config", "check", root, "--format", "text")
	require.Equal(t, 0, status, "stderr=%s stdout=%s", stderr, stdout)
	require.Empty(t, stderr)
	require.True(t, strings.HasPrefix(stdout, "config check: pass\n"), "text output = %s", stdout)
	require.Contains(t, stdout, "config: valado.yaml\n", "text output = %s", stdout)
	require.Contains(t, stdout, "summary: units=1 edges=1", "text output = %s", stdout)
	require.Contains(t, stdout, "report:\n", "text output = %s", stdout)
	require.Contains(t, stdout, "unclassified-source-units: count=0 units=[]", "text output = %s", stdout)
	require.Contains(t, stdout, "findings: none\n", "text output = %s", stdout)
	require.NotContains(t, stdout, root, "text exposed the absolute repository root: %s", stdout)
}

func TestConfigCheckOutputWriteFailureIsSafeStatusTwo(t *testing.T) {
	root := containedRepository(t, validManifest)
	var stderr bytes.Buffer
	status := di.Run(
		t.Context(),
		[]string{"config", "check", root, "--format", "json"},
		bytes.NewReader(nil),
		failingWriter{},
		&stderr,
		testVersion,
	)
	require.Equal(t, 2, status)
	require.Equal(t, "valado: output could not be written\n", stderr.String())
	require.NotContains(t, stderr.String(), root, "stderr exposed the absolute repository root: %s", stderr.String())
}
