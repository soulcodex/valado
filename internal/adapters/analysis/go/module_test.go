package goadapter_test

import (
	"os"
	"path/filepath"
	"testing"

	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
)

func TestAnalyzeEmitsEveryPackageVariant(t *testing.T) {
	assertModuleEvidence(t, analyze(t, copyFixture(t, "module")))
}

func assertRootPackageEvidence(t *testing.T, result analysisResult) {
	t.Helper()
	requireExactStrings(t, "units", result.units(), []string{
		".",
		"app",
		"consumer",
		"leaf",
	})
	if len(result.diagnostics()) != 0 {
		t.Fatalf("diagnostics = %v", diagnosticCodes(result))
	}
	requireEdge(t, result, ".", "example.com/rootpkg/leaf",
		domainanalysis.DependencyProject, "leaf", "root.go", 3)
	requireEdge(t, result, ".", "strings",
		domainanalysis.DependencyStandardLibrary, "", "root_external_test.go", 3)
	requireEdge(t, result, "app", "example.com/rootpkg",
		domainanalysis.DependencyProject, ".", "app/app.go", 3)
	requireEdge(t, result, "consumer", "example.com/rootpkg",
		domainanalysis.DependencyProject, ".", "consumer/consumer_external_test.go", 3)
	if len(result.edges()) != 4 {
		t.Fatalf("edges = %d, want 4: %v", len(result.edges()), edgeSubjects(result))
	}
	requireLogicalEvidence(t, result)
}

func TestAnalyzeSelectedRootPackageAsSourceAndTarget(t *testing.T) {
	assertRootPackageEvidence(t, analyze(t, copyFixture(t, "root-package")))
}

func TestAnalyzeSelectedRootPackageInWorkspace(t *testing.T) {
	root := copyFixture(t, "root-package")
	if err := os.WriteFile(filepath.Join(root, "go.work"), []byte("go 1.27.4\n\nuse .\n"), 0o644); err != nil {
		t.Fatalf("write go.work: %v", err)
	}
	assertRootPackageEvidence(t, analyze(t, root))
}
