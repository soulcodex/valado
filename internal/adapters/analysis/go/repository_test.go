package goadapter_test

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAnalyzeMissingRootModuleIsIncomplete(t *testing.T) {
	result := analyze(t, copyFixture(t, "no-module"))
	requireDiagnosticCode(t, result, "root-module-missing")
	if len(result.units()) != 0 || len(result.edges()) != 0 {
		t.Fatalf("missing module still produced units %v edges %v", result.units(), edgeSubjects(result))
	}
}

func TestAnalyzeEmptyRepositoryWithoutModuleEmitsNoEvidence(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "valado.yaml"), []byte("apiVersion: test\n"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	if err := os.Mkdir(filepath.Join(root, ".git"), 0o755); err != nil {
		t.Fatalf("Mkdir(.git): %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, ".git", "HEAD"), []byte("ref: refs/heads/main\n"), 0o644); err != nil {
		t.Fatalf("WriteFile(.git/HEAD): %v", err)
	}
	if err := os.MkdirAll(filepath.Join(root, "empty", "nested"), 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}

	result := analyze(t, root)
	if len(result.diagnostics()) != 0 {
		t.Fatalf("diagnostics = %v, want none", diagnosticCodes(result))
	}
	if len(result.units()) != 0 || len(result.edges()) != 0 {
		t.Fatalf("empty repository produced units %v edges %v", result.units(), edgeSubjects(result))
	}
}

func TestAnalyzeNonGoNonemptyRepositoryWithoutModuleIsIncomplete(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "src"), 0o755); err != nil {
		t.Fatalf("Mkdir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, "src", "main.ts"), []byte("export const value = 1;\n"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	result := analyze(t, root)
	requireDiagnosticCode(t, result, "root-module-missing")
	if len(result.units()) != 0 || len(result.edges()) != 0 {
		t.Fatalf("non-Go repository produced units %v edges %v", result.units(), edgeSubjects(result))
	}
}

func TestAnalyzeSymlinkedRepositoryContentWithoutModuleIsIncomplete(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(root, "linked")); err != nil {
		t.Fatalf("Symlink: %v", err)
	}

	result := analyze(t, root)
	requireDiagnosticCode(t, result, "root-module-missing")
	if len(result.units()) != 0 || len(result.edges()) != 0 {
		t.Fatalf("symlinked repository produced units %v edges %v", result.units(), edgeSubjects(result))
	}
}
