package goadapter_test

import (
	"path/filepath"
	"sort"
	"strings"
	"testing"

	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
)

func requireExactStrings(t *testing.T, label string, got, want []string) {
	t.Helper()
	got = append([]string(nil), got...)
	want = append([]string(nil), want...)
	sort.Strings(got)
	sort.Strings(want)
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("%s = %v, want %v", label, got, want)
	}
}

func edgeSubjects(result analysisResult) map[string]domainanalysis.Dependency {
	subjects := make(map[string]domainanalysis.Dependency)
	for _, edge := range result.edges() {
		subjects[edge.SourceUnit().String()+"->"+edge.Dependency().ID().String()] = edge.Dependency()
	}
	return subjects
}

func requireEdge(t *testing.T, result analysisResult, source, dependency string, kind domainanalysis.DependencyKind, targetUnit, location string, line int) {
	t.Helper()
	for _, edge := range result.edges() {
		if edge.SourceUnit().String() != source || edge.Dependency().ID().String() != dependency {
			continue
		}
		if edge.Dependency().Kind() != kind {
			t.Fatalf("%s -> %s kind = %q, want %q", source, dependency, edge.Dependency().Kind(), kind)
		}
		gotTarget, hasTarget := edge.TargetUnit()
		if targetUnit == "" {
			if hasTarget {
				t.Fatalf("%s -> %s unexpectedly carries target unit %s", source, dependency, gotTarget)
			}
		} else if !hasTarget || gotTarget.String() != targetUnit {
			t.Fatalf("%s -> %s target unit = %s, want %s", source, dependency, gotTarget, targetUnit)
		}
		if got := edge.Location().Path().String(); got != location {
			t.Fatalf("%s -> %s location = %s, want %s", source, dependency, got, location)
		}
		if got := edge.Location().Line(); got != line {
			t.Fatalf("%s -> %s line = %d, want %d", source, dependency, got, line)
		}
		return
	}
	t.Fatalf("missing edge %s -> %s", source, dependency)
}

func requireNoEdge(t *testing.T, result analysisResult, dependency string) {
	t.Helper()
	for _, edge := range result.edges() {
		if edge.Dependency().ID().String() == dependency {
			t.Fatalf("unexpected edge to %s from %s", dependency, edge.SourceUnit())
		}
	}
}

func requireDiagnosticCode(t *testing.T, result analysisResult, code string) {
	t.Helper()
	for _, diagnostic := range result.diagnostics() {
		if diagnostic.Code().String() == code {
			return
		}
	}
	t.Fatalf("missing diagnostic %q in %v", code, diagnosticCodes(result))
}

func diagnosticCodes(result analysisResult) []string {
	var codes []string
	for _, diagnostic := range result.diagnostics() {
		codes = append(codes, diagnostic.Code().String())
	}
	sort.Strings(codes)
	return codes
}

func requireLogicalEvidence(t *testing.T, result analysisResult) {
	t.Helper()
	for _, edge := range result.edges() {
		path := edge.Location().Path().String()
		if filepath.IsAbs(path) || strings.HasPrefix(path, "../") || strings.Contains(path, "\\") {
			t.Fatalf("edge location is not repository-relative: %q", path)
		}
		if edge.Location().Line() < 1 {
			t.Fatalf("edge location line = %d", edge.Location().Line())
		}
	}
	for _, diagnostic := range result.diagnostics() {
		if location, ok := diagnostic.Location(); ok {
			path := location.Path().String()
			if filepath.IsAbs(path) || strings.HasPrefix(path, "../") || strings.Contains(path, "\\") {
				t.Fatalf("diagnostic location is not repository-relative: %q", path)
			}
		}
	}
}

func assertModuleEvidence(t *testing.T, result analysisResult) {
	t.Helper()
	requireExactStrings(t, "units", result.units(), []string{
		"cmd/app",
		"internal/alpha",
		"internal/beta",
		"internal/gamma",
	})
	if len(result.diagnostics()) != 0 {
		t.Fatalf("diagnostics = %v", diagnosticCodes(result))
	}
	requireEdge(t, result, "cmd/app", "fmt", domainanalysis.DependencyStandardLibrary, "", "cmd/app/main.go", 3)
	requireEdge(t, result, "internal/alpha", "fmt", domainanalysis.DependencyStandardLibrary, "", "internal/alpha/alpha.go", 4)
	requireEdge(t, result, "internal/alpha", "example.com/module/internal/beta", domainanalysis.DependencyProject, "internal/beta", "internal/alpha/alpha.go", 6)
	requireEdge(t, result, "internal/alpha", "testing", domainanalysis.DependencyStandardLibrary, "", "internal/alpha/alpha_test.go", 4)
	requireEdge(t, result, "internal/alpha", "example.com/module/internal/gamma", domainanalysis.DependencyProject, "internal/gamma", "internal/alpha/alpha_test.go", 6)
	requireEdge(t, result, "internal/alpha", "strings", domainanalysis.DependencyStandardLibrary, "", "internal/alpha/external_test.go", 4)
	requireEdge(t, result, "internal/alpha", "example.com/module/internal/alpha", domainanalysis.DependencyProject, "internal/alpha", "internal/alpha/external_test.go", 7)
	if len(result.edges()) != 7 {
		t.Fatalf("edges = %d, want 7: %v", len(result.edges()), edgeSubjects(result))
	}
	requireNoEdge(t, result, "os")
	requireNoEdge(t, result, "reflect")
	requireNoEdge(t, result, "testing/internal/testdeps")
	requireLogicalEvidence(t, result)
}
