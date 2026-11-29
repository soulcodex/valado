package analysis_test

import (
	"testing"

	"github.com/soulcodex/valado/internal/domain/analysis"
	"github.com/soulcodex/valado/internal/domain/policy"
)

func TestSafeValuesRejectAbsolutePaths(t *testing.T) {
	if _, err := analysis.NewDependencyID("/Users/soulcodex/secret"); err == nil {
		t.Fatal("absolute dependency ID succeeded")
	}
	if _, err := analysis.NewDependencyID("example.com/../secret"); err == nil {
		t.Fatal("escaping dependency ID succeeded")
	}
	unsafeMessages := []string{
		"/Users/soulcodex/secret",
		"see C:/Users/soulcodex/secret",
		"see internal\\app\\secret.go",
		"line one\nline two",
		"open(/private/secret)",
		"path=/etc/passwd",
		"error:/var/tmp/x",
		"error:/Users/soulcodex/secret",
		"file:///Users/soulcodex/secret",
	}
	for _, value := range unsafeMessages {
		t.Run(value, func(t *testing.T) {
			if _, err := analysis.NewMessage(value); err == nil {
				t.Fatalf("NewMessage(%q) succeeded", value)
			}
		})
	}

	safeMessages := []string{
		"see internal/app/secret.go",
		"see https://example.com/valado/docs",
	}
	for _, value := range safeMessages {
		t.Run(value, func(t *testing.T) {
			if _, err := analysis.NewMessage(value); err != nil {
				t.Fatalf("NewMessage(%q): %v", value, err)
			}
		})
	}
	if _, err := analysis.NewLocation(mustLogicalPath(t, "internal/app/service.go"), 0); err == nil {
		t.Fatal("zero line location succeeded")
	}
}

func TestRootUnitAndProjectTargetAreValidTypedEvidence(t *testing.T) {
	root := policy.NewRootLogicalPath()
	unit, err := analysis.NewUnit(root)
	if err != nil {
		t.Fatalf("NewUnit(root): %v", err)
	}
	if unit.IsZero() || unit.LogicalPath() != root {
		t.Fatalf("root unit = %+v", unit)
	}

	location := mustLocation(t, "root.go", 5)
	project := mustDependency(t, "example.com/module/leaf", analysis.DependencyProject)
	child := mustLogicalPath(t, "leaf")
	fromRoot, err := analysis.NewDependencyEdge(root, project, child, location)
	if err != nil {
		t.Fatalf("NewDependencyEdge(root source): %v", err)
	}
	if fromRoot.SourceUnit() != root {
		t.Fatalf("root source = %s", fromRoot.SourceUnit())
	}
	toRoot, err := analysis.NewDependencyEdge(mustLogicalPath(t, "app"), project, root, location)
	if err != nil {
		t.Fatalf("NewDependencyEdge(root target): %v", err)
	}
	target, ok := toRoot.TargetUnit()
	if !ok || target != root {
		t.Fatalf("root target unit = %s, %v", target, ok)
	}
}

func TestRootIsNotAFileLocationOrConfigProvenance(t *testing.T) {
	root := policy.NewRootLogicalPath()
	if _, err := analysis.NewLocation(root, 1); err == nil {
		t.Fatal("root logical path was accepted as a file location")
	}
	if _, err := analysis.NewProvenance(root); err == nil {
		t.Fatal("root logical path was accepted as config provenance")
	}
}

func TestDependencyEdgeTargetUnitIsProjectOnly(t *testing.T) {
	location := mustLocation(t, "internal/app/service.go", 12)
	source := mustLogicalPath(t, "internal/app")
	target := mustLogicalPath(t, "internal/domain")
	project := mustDependency(t, "example.com/module/internal/domain", analysis.DependencyProject)
	external := mustDependency(t, "example.com/library", analysis.DependencyExternal)
	standard := mustDependency(t, "fmt", analysis.DependencyStandardLibrary)

	if _, err := analysis.NewDependencyEdge(source, project, zeroLogicalPath(), location); err == nil {
		t.Fatal("project edge without target unit succeeded")
	}
	edge, err := analysis.NewDependencyEdge(source, project, target, location)
	if err != nil {
		t.Fatalf("NewDependencyEdge(project): %v", err)
	}
	if got, ok := edge.TargetUnit(); !ok || got != target {
		t.Fatalf("TargetUnit() = %s, %v, want %s", got, ok, target)
	}

	for _, dependency := range []analysis.Dependency{external, standard} {
		t.Run(dependency.Kind().String(), func(t *testing.T) {
			if _, err := analysis.NewDependencyEdge(source, dependency, target, location); err == nil {
				t.Fatalf("%s edge with target unit succeeded", dependency.Kind())
			}
			edge, err := analysis.NewDependencyEdge(source, dependency, zeroLogicalPath(), location)
			if err != nil {
				t.Fatalf("NewDependencyEdge(%s): %v", dependency.Kind(), err)
			}
			if got, ok := edge.TargetUnit(); ok {
				t.Fatalf("%s TargetUnit() = %s, want absent", dependency.Kind(), got)
			}
		})
	}
}
