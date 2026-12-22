package typescript

import (
	"context"
	"strings"
	"testing"

	applicationanalysis "github.com/soulcodex/valado/internal/application/analysis"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
)

func TestEncodeDependencyIDPreservesFrozenMapping(t *testing.T) {
	cases := map[string]string{
		"src/a b.ts":     "src/a%20b.ts",
		"@scope/pkg/sub": "@scope/pkg/sub",
		"node/fs":        "node/fs",
		"src/ünicode.ts": "src/%C3%BCnicode.ts",
	}
	for basis, expected := range cases {
		if encoded := encodeDependencyID(basis); encoded != expected {
			t.Fatalf("encodeDependencyID(%q) = %q, want %q", basis, encoded, expected)
		}
	}
}

func TestAnalyzeMapsValidatedFactsThroughCanonicalVerifier(t *testing.T) {
	repo := newRepository(t)
	executable := helperExecutable(t)
	lock := strings.Repeat("a", 64)
	buildID := "valado-typescript-collector/0.1.0"
	writeFrames(t, executable, sampleFrames(t, repo, lock, buildID))
	adapter := newSyntheticAdapter(t, executable, lock, buildID)

	records := make([]domainanalysis.AnalysisRecord, 0)
	verifier, err := applicationanalysis.NewVerifier(
		applicationanalysis.Options{QueueLimit: 4096},
		func(_ context.Context, record domainanalysis.AnalysisRecord) error {
			records = append(records, record)
			return nil
		},
	)
	if err != nil {
		t.Fatalf("new verifier: %v", err)
	}
	summary, err := verifier.Verify(context.Background(), adapter, analysisRequest(t, repo.root))
	if err != nil {
		t.Fatalf("verify: %v", err)
	}
	counts := summary.Counts()
	if counts.Units() != 2 || counts.DependencyEdges() != 4 || counts.Diagnostics() != 0 {
		t.Fatalf("summary counts = %+v, want 2 units, 4 edges", counts)
	}
	if summary.Digest().IsZero() {
		t.Fatal("summary digest is zero")
	}

	units := make([]string, 0, 2)
	edges := make([]domainanalysis.DependencyEdge, 0, 4)
	for _, record := range records {
		if unit, ok := record.Unit(); ok {
			units = append(units, unit.LogicalPath().String())
		}
		if edge, ok := record.DependencyEdge(); ok {
			edges = append(edges, edge)
		}
	}
	if strings.Join(units, ",") != "src/dep.ts,src/main.ts" {
		t.Fatalf("units = %v, want sorted sources", units)
	}
	expectedIDs := []string{"src/dep.ts", "src/dep.ts", "@scope/pkg", "node/fs"}
	expectedLines := []int{1, 1, 2, 3}
	for index, edge := range edges {
		if edge.Dependency().ID().String() != expectedIDs[index] {
			t.Fatalf("edge %d dependency = %q, want %q", index, edge.Dependency().ID().String(), expectedIDs[index])
		}
		if edge.Location().Path().String() != "src/main.ts" || edge.Location().Line() != expectedLines[index] {
			t.Fatalf("edge %d location = %s:%d", index, edge.Location().Path().String(), edge.Location().Line())
		}
	}
	first, second := edges[0], edges[1]
	if first.Dependency().Kind() != domainanalysis.DependencyProject ||
		second.Dependency().Kind() != domainanalysis.DependencyProject {
		t.Fatalf("first edges are not project dependencies")
	}
	target, ok := second.TargetUnit()
	if !ok || target.String() != "src/dep.ts" {
		t.Fatalf("project target unit = %v/%v", target, ok)
	}
	if edges[2].Dependency().Kind() != domainanalysis.DependencyExternal {
		t.Fatalf("external edge kind = %s", edges[2].Dependency().Kind())
	}
	if edges[3].Dependency().Kind() != domainanalysis.DependencyStandardLibrary {
		t.Fatalf("standard-library edge kind = %s", edges[3].Dependency().Kind())
	}
}
