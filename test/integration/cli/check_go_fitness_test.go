package cli_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

const goChainManifest = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  a:
    paths: ["internal/a/**"]
  b:
    paths: ["internal/b/**"]
  c:
    paths: ["internal/c/**"]
rules:
  - id: a-deps
    from: a
    allow: {components: [b], kinds: [project]}
  - id: b-deps
    from: b
    allow: {components: [c], kinds: [project]}
  - id: c-leaf
    from: c
    allow: {kinds: [project]}
limits: {max_findings: 10}
`

const goBuildContextManifest = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  app:
    paths: ["internal/app/**"]
  domain:
    paths: ["internal/domain/**"]
  forbidden:
    paths: ["internal/forbidden/**"]
rules:
  - id: app-deps
    from: app
    allow: {components: [domain], kinds: [project]}
  - id: domain-leaf
    from: domain
    allow: {kinds: [project]}
  - id: forbidden-leaf
    from: forbidden
    allow: {kinds: [project]}
limits: {max_findings: 10}
`

const goImportCycleManifest = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  a:
    paths: ["a/**"]
  b:
    paths: ["b/**"]
rules:
  - id: a-deps
    from: a
    allow: {components: [b], kinds: [project]}
  - id: b-deps
    from: b
    allow: {components: [a], kinds: [project]}
limits: {max_findings: 10}
`

const goSelectedImport = `package app

import _ "example.com/constraint/internal/forbidden"
`

// The adapter passes no custom tags, so the default host Go build context
// excludes this file until the constraint is removed.
const goExcludedImport = `//go:build valado_evidence_excluded

` + goSelectedImport

func goChainRepository(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "go.mod"), "module example.com/chain\n\ngo 1.27.4\n")
	writeFile(t, filepath.Join(root, "internal", "a", "a.go"), `package a

import "example.com/chain/internal/b"

func Use() string { return b.Value() }
`)
	writeFile(t, filepath.Join(root, "internal", "b", "b.go"), `package b

import "example.com/chain/internal/c"

func Value() string { return c.Value() }
`)
	writeFile(t, filepath.Join(root, "internal", "c", "c.go"), `package c

func Value() string { return "c" }
`)
	writeFile(t, filepath.Join(root, "valado.yaml"), goChainManifest)
	return root
}

func goBuildContextRepository(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "go.mod"), "module example.com/constraint\n\ngo 1.27.4\n")
	writeFile(t, filepath.Join(root, "internal", "app", "app.go"), `package app

import "example.com/constraint/internal/domain"

func Use() string { return domain.Value() }
`)
	writeFile(t, filepath.Join(root, "internal", "app", "excluded.go"), goExcludedImport)
	writeFile(t, filepath.Join(root, "internal", "domain", "domain.go"), `package domain

func Value() string { return "domain" }
`)
	writeFile(t, filepath.Join(root, "internal", "forbidden", "forbidden.go"), "package forbidden\n")
	writeFile(t, filepath.Join(root, "valado.yaml"), goBuildContextManifest)
	return root
}

func TestCheckGoDirectEdgesPassWithExactTwoEdges(t *testing.T) {
	root := goChainRepository(t)
	status, stdout, stderr := run(t, "check", root, "--format", "json")
	require.Equal(t, 0, status, "stderr=%s stdout=%s", stderr, stdout)
	require.Empty(t, stderr)
	result := decodeResult(t, stdout)
	require.Equal(t, "pass", result.Result, "result = %+v", result)
	require.Equal(t, 3, result.Summary.Units, "summary = %+v", result.Summary)
	require.Equal(t, 2, result.Summary.Edges, "summary = %+v", result.Summary)
	require.Zero(t, result.Summary.Violations, "summary = %+v", result.Summary)
	require.Empty(t, result.Findings, "findings = %+v", result.Findings)
}

func TestCheckGoDirectEdgeViolationNamesRealSource(t *testing.T) {
	root := goChainRepository(t)
	writeFile(t, filepath.Join(root, "internal", "a", "a.go"), `package a

import (
	"example.com/chain/internal/b"
	_ "example.com/chain/internal/c"
)

func Use() string { return b.Value() }
`)
	status, stdout, stderr := run(t, "check", root, "--format", "json")
	require.Equal(t, 1, status, "stderr=%s stdout=%s", stderr, stdout)
	require.Empty(t, stderr)
	result := decodeResult(t, stdout)
	require.Equal(t, "violation", result.Result, "result = %+v", result)
	require.Equal(t, 3, result.Summary.Units, "summary = %+v", result.Summary)
	require.Equal(t, 3, result.Summary.Edges, "summary = %+v", result.Summary)
	require.Equal(t, 1, result.Summary.Violations, "summary = %+v", result.Summary)
	require.Len(t, result.Findings, 1, "findings = %+v", result.Findings)
	finding := result.Findings[0]
	require.Equal(t, "dependency-not-allowed", finding.Code, "finding = %+v", finding)
	require.NotNil(t, finding.Source, "finding = %+v", finding)
	require.Equal(t, "internal/a", finding.Source.Unit, "finding = %+v", finding)
	require.Equal(t, "a", finding.Source.Component, "finding = %+v", finding)
	require.NotNil(t, finding.Dependency, "finding = %+v", finding)
	require.Equal(t, "example.com/chain/internal/c", finding.Dependency.ID, "finding = %+v", finding)
	require.Equal(t, "a-deps", finding.Rule, "finding = %+v", finding)
	require.NotNil(t, finding.Location, "finding = %+v", finding)
	require.Equal(t, "internal/a/a.go", finding.Location.Path, "finding = %+v", finding)
}

func TestCheckGoSelectedBuildContextControlsImportEvidence(t *testing.T) {
	root := goBuildContextRepository(t)
	t.Run("excluded", func(t *testing.T) {
		status, stdout, stderr := run(t, "check", root, "--format", "json")
		require.Equal(t, 0, status, "stderr=%s stdout=%s", stderr, stdout)
		require.Empty(t, stderr)
		result := decodeResult(t, stdout)
		require.Equal(t, "pass", result.Result, "result = %+v", result)
		require.Equal(t, 3, result.Summary.Units, "summary = %+v", result.Summary)
		require.Equal(t, 1, result.Summary.Edges, "summary = %+v", result.Summary)
		require.Empty(t, result.Findings, "findings = %+v", result.Findings)
	})

	writeFile(t, filepath.Join(root, "internal", "app", "excluded.go"), goSelectedImport)
	t.Run("included", func(t *testing.T) {
		status, stdout, stderr := run(t, "check", root, "--format", "json")
		require.Equal(t, 1, status, "stderr=%s stdout=%s", stderr, stdout)
		require.Empty(t, stderr)
		result := decodeResult(t, stdout)
		require.Equal(t, "violation", result.Result, "result = %+v", result)
		require.Equal(t, 3, result.Summary.Units, "summary = %+v", result.Summary)
		require.Equal(t, 2, result.Summary.Edges, "summary = %+v", result.Summary)
		require.Equal(t, 1, result.Summary.Violations, "summary = %+v", result.Summary)
		require.Len(t, result.Findings, 1, "findings = %+v", result.Findings)
		finding := result.Findings[0]
		require.Equal(t, "dependency-not-allowed", finding.Code, "finding = %+v", finding)
		require.NotNil(t, finding.Source, "finding = %+v", finding)
		require.Equal(t, "internal/app", finding.Source.Unit, "finding = %+v", finding)
		require.NotNil(t, finding.Dependency, "finding = %+v", finding)
		require.Equal(t, "example.com/constraint/internal/forbidden", finding.Dependency.ID, "finding = %+v", finding)
		require.Equal(t, "app-deps", finding.Rule, "finding = %+v", finding)
		require.NotNil(t, finding.Location, "finding = %+v", finding)
		require.Equal(t, "internal/app/excluded.go", finding.Location.Path, "finding = %+v", finding)
	})
}

func TestCheckGoImportCycleIsIncompleteAndSafe(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "go.mod"), "module example.com/cycle\n\ngo 1.27.4\n")
	writeFile(t, filepath.Join(root, "a", "a.go"), `package a

import "example.com/cycle/b"

func A() string { return b.B() }
`)
	writeFile(t, filepath.Join(root, "b", "b.go"), `package b

import "example.com/cycle/a"

func B() string { return a.A() }
`)
	writeFile(t, filepath.Join(root, "valado.yaml"), goImportCycleManifest)

	status, stdout, stderr := run(t, "check", root, "--format", "json")
	require.Equal(t, 1, status, "stderr=%s stdout=%s", stderr, stdout)
	require.Empty(t, stderr)
	result := decodeResult(t, stdout)
	require.Equal(t, "incomplete", result.Result, "result = %+v", result)
	require.Positive(t, result.Summary.Incomplete, "summary = %+v", result.Summary)
	require.Zero(t, result.Summary.Violations, "summary = %+v", result.Summary)
	codes := make(map[string]bool, len(result.Findings))
	for _, finding := range result.Findings {
		codes[finding.Code] = true
		require.NotContains(t, finding.Message, root, "finding exposed the absolute root: %+v", finding)
		if finding.Location != nil {
			require.False(t, filepath.IsAbs(finding.Location.Path), "finding location is absolute: %+v", finding)
		}
	}
	require.True(t, codes["package-list-failed"], "findings = %+v", result.Findings)
	require.True(t, codes["import-unresolved"], "findings = %+v", result.Findings)
	require.NotContains(t, stdout, root, "JSON exposed the absolute root: %s", stdout)
	for _, raw := range []string{"import cycle not allowed", "go list"} {
		require.NotContains(t, strings.ToLower(stdout), raw, "JSON exposed a raw loader message: %s", stdout)
	}
}
