package cli_test

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

const checkExternalManifest = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  app:
    paths: ["internal/app/**"]
  criteria:
    imports:
      exact: example.com/criteria
rules:
  - id: app-external
    from: app
    allow:
      components: [criteria]
      kinds: [external]
limits: {max_findings: 10}
`

const checkExceptionManifest = `apiVersion: valado.soulcodex.link/v1alpha1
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
exceptions:
  - id: legacy-domain
    source: app
    dependency: example.com/app/internal/domain
    reason: Remove the temporary dependency.
    owner: platform-team
    reference: ARCH-123
    expires_on: "2099-12-31"
limits: {max_findings: 10}
`

func externalCheckRepository(t *testing.T, manifest string) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "go.mod"), `module example.com/app

go 1.27.4

require example.com/criteria v0.0.0

replace example.com/criteria => ./vendor/criteria
`)
	writeFile(t, filepath.Join(root, "internal", "app", "app.go"), `package app

import (
	"example.com/criteria"
	"example.com/criteria/sql"
)

func Run() string { return criteria.Value() + sql.Value() }
`)
	writeFile(t, filepath.Join(root, "vendor", "criteria", "go.mod"),
		"module example.com/criteria\n\ngo 1.27.4\n")
	writeFile(t, filepath.Join(root, "vendor", "criteria", "criteria.go"),
		"package criteria\n\nfunc Value() string { return \"criteria\" }\n")
	writeFile(t, filepath.Join(root, "vendor", "criteria", "sql", "sql.go"),
		"package sql\n\nfunc Value() string { return \"sql\" }\n")
	writeFile(t, filepath.Join(root, "valado.yaml"), manifest)
	return root
}

func TestCheckExactExternalImportDoesNotApproveSibling(t *testing.T) {
	root := externalCheckRepository(t, checkExternalManifest)
	status, stdout, stderr := run(t, "check", root, "--format", "json")
	require.Equal(t, 1, status, "stderr=%s stdout=%s", stderr, stdout)
	require.Empty(t, stderr)
	result := decodeResult(t, stdout)
	require.Equal(t, "violation", result.Result, "result = %+v", result)
	require.Equal(t, 1, result.Summary.Units, "result = %+v", result)
	require.Equal(t, 2, result.Summary.Edges, "result = %+v", result)
	require.Equal(t, 1, result.Summary.Violations, "result = %+v", result)
	require.Len(t, result.Findings, 1, "findings = %+v", result.Findings)
	finding := result.Findings[0]
	require.Equal(t, "dependency-not-allowed", finding.Code, "finding = %+v", finding)
	require.NotNil(t, finding.Dependency, "finding = %+v", finding)
	require.Equal(t, "example.com/criteria/sql", finding.Dependency.ID, "finding = %+v", finding)
	require.Equal(t, "external", finding.Dependency.Kind, "finding = %+v", finding)
}

func TestCheckActiveExceptionOverridesExactDenial(t *testing.T) {
	root := checkRepository(t, checkExceptionManifest)
	status, stdout, stderr := run(t, "check", root, "--format", "json")
	require.Equal(t, 0, status, "stderr=%s stdout=%s", stderr, stdout)
	require.Empty(t, stderr)
	result := decodeResult(t, stdout)
	require.Equal(t, "pass", result.Result, "result = %+v", result)
	require.Zero(t, result.Summary.Violations, "result = %+v", result)
	require.Equal(t, 2, result.Summary.Units, "result = %+v", result)
	require.Equal(t, 2, result.Summary.Edges, "result = %+v", result)
	require.Empty(t, result.Findings, "findings = %+v", result.Findings)
}
