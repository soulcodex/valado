package goadapter_test

import (
	"os"
	"path/filepath"
	"testing"

	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
)

func TestAnalyzeEscapingRootSourceSymlinkIsIncomplete(t *testing.T) {
	root := copyFixture(t, "root-package")
	outside := t.TempDir()
	outsideFile := filepath.Join(outside, "escape.go")
	content := []byte("package rootpkg\n\nimport \"net/http\"\n\nvar _ = http.MethodGet\n")
	if err := os.WriteFile(outsideFile, content, 0o644); err != nil {
		t.Fatalf("write outside source: %v", err)
	}
	if err := os.Symlink(outsideFile, filepath.Join(root, "escape.go")); err != nil {
		t.Fatalf("create escaping root source symlink: %v", err)
	}

	result := analyze(t, root)
	requireDiagnosticCode(t, result, "source-outside-root")
	requireNoEdge(t, result, "net/http")
	requireExactStrings(t, "root source unit", result.units(), []string{
		".",
		"app",
		"consumer",
		"leaf",
	})
	requireLogicalEvidence(t, result)
}

func TestAnalyzeContainedWorkspaceAndLocalReplacement(t *testing.T) {
	result := analyze(t, copyFixture(t, "workspace"))
	requireExactStrings(t, "units", result.units(), []string{
		"app",
		"dep",
		"sub/pkg",
	})
	if len(result.diagnostics()) != 0 {
		t.Fatalf("diagnostics = %v", diagnosticCodes(result))
	}
	requireEdge(t, result, "app", "example.com/dep", domainanalysis.DependencyProject, "dep", "app/app.go", 4)
	requireEdge(t, result, "app", "example.com/worksub/pkg", domainanalysis.DependencyProject, "sub/pkg", "app/app.go", 5)
	requireEdge(t, result, "dep", "strings", domainanalysis.DependencyStandardLibrary, "", "dep/dep.go", 3)
	requireEdge(t, result, "sub/pkg", "fmt", domainanalysis.DependencyStandardLibrary, "", "sub/pkg/pkg.go", 3)
	if len(result.edges()) != 4 {
		t.Fatalf("edges = %d, want 4: %v", len(result.edges()), edgeSubjects(result))
	}
	requireLogicalEvidence(t, result)
}

func TestAnalyzeEscapingSourceSymlinkIsIncomplete(t *testing.T) {
	root := copyFixture(t, "module")
	outside := t.TempDir()
	outsideFile := filepath.Join(outside, "escape.go")
	content := []byte("package beta\n\nimport \"net/http\"\n\nvar _ = http.MethodGet\n")
	if err := os.WriteFile(outsideFile, content, 0o644); err != nil {
		t.Fatalf("write outside source: %v", err)
	}
	if err := os.Symlink(outsideFile, filepath.Join(root, "internal", "beta", "escape.go")); err != nil {
		t.Fatalf("create escaping source symlink: %v", err)
	}

	result := analyze(t, root)
	requireDiagnosticCode(t, result, "source-outside-root")
	requireNoEdge(t, result, "net/http")
	requireLogicalEvidence(t, result)
}

func TestAnalyzeVendorSymlinkEscapeIsIncomplete(t *testing.T) {
	root := copyFixture(t, "vendor-symlink")
	outside := t.TempDir()
	escapeDirectory := filepath.Join(outside, "escape")
	if err := os.MkdirAll(escapeDirectory, 0o755); err != nil {
		t.Fatalf("create outside package: %v", err)
	}
	content := []byte("package escape\n\nimport \"fmt\"\n\nfunc Value() string { return fmt.Sprint(\"escape\") }\n")
	if err := os.WriteFile(filepath.Join(escapeDirectory, "escape.go"), content, 0o644); err != nil {
		t.Fatalf("write outside source: %v", err)
	}
	if err := os.Symlink(escapeDirectory, filepath.Join(root, "vendor", "dep", "escape")); err != nil {
		t.Fatalf("create vendor symlink: %v", err)
	}

	result := analyze(t, root)
	requireDiagnosticCode(t, result, "import-unresolved")
	requireDiagnosticCode(t, result, "source-unit-outside-root")
	requireNoEdge(t, result, "example.com/dep/escape")
	requireNoEdge(t, result, "fmt")
	requireExactStrings(t, "units", result.units(), []string{"app"})
	if len(result.edges()) != 0 {
		t.Fatalf("escaping vendor package produced edges: %v", edgeSubjects(result))
	}
	requireLogicalEvidence(t, result)
}

func TestAnalyzeOutsideWorkspaceUseIsIncomplete(t *testing.T) {
	base := t.TempDir()
	repository := copyFixtureTo(t, "workspace-outside", filepath.Join(base, "repository"))
	outside := filepath.Join(base, "outside-module")
	if err := os.MkdirAll(outside, 0o755); err != nil {
		t.Fatalf("create outside module: %v", err)
	}
	if err := os.WriteFile(filepath.Join(outside, "go.mod"), []byte("module example.com/outside\n\ngo 1.27.4\n"), 0o644); err != nil {
		t.Fatalf("write outside module: %v", err)
	}

	result := analyze(t, repository)
	requireDiagnosticCode(t, result, "workspace-module-outside-root")
	if len(result.units()) != 0 || len(result.edges()) != 0 {
		t.Fatalf("outside workspace still produced units %v edges %v", result.units(), edgeSubjects(result))
	}
}

func TestAnalyzeOutsideLocalReplacementIsIncomplete(t *testing.T) {
	base := t.TempDir()
	repository := copyFixtureTo(t, "replace-outside", filepath.Join(base, "repository"))
	outside := filepath.Join(base, "outside-module")
	if err := os.MkdirAll(outside, 0o755); err != nil {
		t.Fatalf("create outside module: %v", err)
	}
	if err := os.WriteFile(filepath.Join(outside, "go.mod"), []byte("module example.com/outside\n\ngo 1.27.4\n"), 0o644); err != nil {
		t.Fatalf("write outside module: %v", err)
	}

	result := analyze(t, repository)
	requireDiagnosticCode(t, result, "replace-outside-root")
	if len(result.units()) != 0 || len(result.edges()) != 0 {
		t.Fatalf("outside replacement still produced units %v edges %v", result.units(), edgeSubjects(result))
	}
}
