package analysis_test

import (
	"context"
	"encoding/binary"
	"strings"
	"testing"

	applicationanalysis "github.com/soulcodex/valado/internal/application/analysis"
	applicationanalysisport "github.com/soulcodex/valado/internal/application/port"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

const knownAnswerDigest = "cdbd2b3d5218f4bd0f987b8cccdcef21ad3bff439384d3705db616e20d598996"

func TestKnownAnswerFrameBytesAndDigest(t *testing.T) {
	start := mustStartRecord(0)
	unit := mustUnitRecord(t, 1, "internal/user/domain")

	startFrame, err := applicationanalysis.CanonicalFrame(start)
	if err != nil {
		t.Fatalf("CanonicalFrame(start): %v", err)
	}
	unitFrame, err := applicationanalysis.CanonicalFrame(unit)
	if err != nil {
		t.Fatalf("CanonicalFrame(unit): %v", err)
	}

	const wantStart = `{"kind":"AnalysisStart","payload":{"apiVersion":"valado.soulcodex.link/v1alpha1"},"sequence":0}`
	const wantUnit = `{"kind":"Unit","payload":{"logicalPath":"internal/user/domain"},"sequence":1}`
	if got := string(startFrame[8:]); got != wantStart {
		t.Fatalf("start frame = %s, want %s", got, wantStart)
	}
	if got := string(unitFrame[8:]); got != wantUnit {
		t.Fatalf("unit frame = %s, want %s", got, wantUnit)
	}
	if length := binary.BigEndian.Uint64(startFrame[:8]); length != uint64(len(wantStart)) {
		t.Fatalf("start length prefix = %d, want %d", length, len(wantStart))
	}
	if length := binary.BigEndian.Uint64(unitFrame[:8]); length != uint64(len(wantUnit)) {
		t.Fatalf("unit length prefix = %d, want %d", length, len(wantUnit))
	}
	if total := len(startFrame) + len(unitFrame); total != 188 {
		t.Fatalf("framed length = %d, want 188", total)
	}
	if digest := mustDigest(t, start, unit); digest != knownAnswerDigest {
		t.Fatalf("known-answer digest = %s, want %s", digest, knownAnswerDigest)
	}
}

func TestCanonicalFrameCarriesExplicitRootUnitAndTarget(t *testing.T) {
	root := domainpolicy.NewRootLogicalPath()
	unit, err := domainanalysis.NewUnit(root)
	if err != nil {
		t.Fatalf("NewUnit(root): %v", err)
	}
	unitRecord, err := domainanalysis.NewUnitRecord(1, unit)
	if err != nil {
		t.Fatalf("NewUnitRecord: %v", err)
	}
	unitFrame, err := applicationanalysis.CanonicalFrame(unitRecord)
	if err != nil {
		t.Fatalf("CanonicalFrame(unit): %v", err)
	}
	if !strings.Contains(string(unitFrame[8:]), `"logicalPath":"."`) {
		t.Fatalf("root unit frame = %s", unitFrame[8:])
	}

	dependencyID, err := domainanalysis.NewDependencyID("example.com/app")
	if err != nil {
		t.Fatalf("NewDependencyID: %v", err)
	}
	dependency, err := domainanalysis.NewDependency(dependencyID, domainanalysis.DependencyProject)
	if err != nil {
		t.Fatalf("NewDependency: %v", err)
	}
	location, err := domainanalysis.NewLocation(mustLogicalPath(t, "app/app.go"), 3)
	if err != nil {
		t.Fatalf("NewLocation: %v", err)
	}
	edge, err := domainanalysis.NewDependencyEdge(
		mustLogicalPath(t, "app"),
		dependency,
		root,
		location,
	)
	if err != nil {
		t.Fatalf("NewDependencyEdge: %v", err)
	}
	edgeRecord, err := domainanalysis.NewDependencyEdgeRecord(2, edge)
	if err != nil {
		t.Fatalf("NewDependencyEdgeRecord: %v", err)
	}
	edgeFrame, err := applicationanalysis.CanonicalFrame(edgeRecord)
	if err != nil {
		t.Fatalf("CanonicalFrame(edge): %v", err)
	}
	if !strings.Contains(string(edgeFrame[8:]), `"targetUnit":"."`) {
		t.Fatalf("root target frame = %s", edgeFrame[8:])
	}

	start := mustStartRecord(0)
	digest := mustDigest(t, start, unitRecord, edgeRecord)
	end := mustEndRecord(t, 3, digest, 1, 1, 0)
	adapter := adapterFunc(func(
		ctx context.Context,
		_ domainanalysis.AnalysisRequest,
		sink applicationanalysisport.AnalysisRecordSink,
	) (domainanalysis.AnalysisSummary, error) {
		for _, record := range []domainanalysis.AnalysisRecord{start, unitRecord, edgeRecord, end} {
			if err := sink.Write(ctx, record); err != nil {
				return domainanalysis.AnalysisSummary{}, err
			}
		}
		return mustSummary(t, digest, 1, 1, 0), nil
	})
	summary, err := mustVerifier(t, 8, noopConsumer).Verify(context.Background(), adapter, mustRequest(t))
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	if summary.Digest().String() != digest {
		t.Fatalf("summary digest = %s, want %s", summary.Digest(), digest)
	}
	counts := summary.Counts()
	if counts.Units() != 1 || counts.DependencyEdges() != 1 {
		t.Fatalf("summary counts = %+v", counts)
	}
}

func mustEdgeRecord(
	t *testing.T,
	sequence uint64,
	source, dependencyID string,
	kind domainanalysis.DependencyKind,
	target string,
) domainanalysis.AnalysisRecord {
	t.Helper()
	id, err := domainanalysis.NewDependencyID(dependencyID)
	if err != nil {
		t.Fatalf("NewDependencyID: %v", err)
	}
	dependency, err := domainanalysis.NewDependency(id, kind)
	if err != nil {
		t.Fatalf("NewDependency: %v", err)
	}
	location, err := domainanalysis.NewLocation(mustLogicalPath(t, "internal/app/service.go"), 12)
	if err != nil {
		t.Fatalf("NewLocation: %v", err)
	}
	targetUnit := domainpolicy.LogicalPath{}
	if target != "" {
		targetUnit = mustLogicalPath(t, target)
	}
	edge, err := domainanalysis.NewDependencyEdge(
		mustLogicalPath(t, source),
		dependency,
		targetUnit,
		location,
	)
	if err != nil {
		t.Fatalf("NewDependencyEdge: %v", err)
	}
	record, err := domainanalysis.NewDependencyEdgeRecord(domainanalysis.RecordSequence(sequence), edge)
	if err != nil {
		t.Fatalf("NewDependencyEdgeRecord: %v", err)
	}
	return record
}

func TestCanonicalFrameIncludesProjectTargetUnit(t *testing.T) {
	first := mustEdgeRecord(t, 1, "internal/app", "example.com/module/internal/beta",
		domainanalysis.DependencyProject, "internal/beta")
	second := mustEdgeRecord(t, 1, "internal/app", "example.com/module/internal/beta",
		domainanalysis.DependencyProject, "internal/gamma")
	external := mustEdgeRecord(t, 1, "internal/app", "example.com/library",
		domainanalysis.DependencyExternal, "")

	firstFrame, err := applicationanalysis.CanonicalFrame(first)
	if err != nil {
		t.Fatalf("CanonicalFrame(first): %v", err)
	}
	secondFrame, err := applicationanalysis.CanonicalFrame(second)
	if err != nil {
		t.Fatalf("CanonicalFrame(second): %v", err)
	}
	if string(firstFrame) == string(secondFrame) {
		t.Fatal("project target unit did not affect the canonical frame")
	}
	if !strings.Contains(string(firstFrame), `"targetUnit":"internal/beta"`) {
		t.Fatalf("project frame does not carry its target unit: %s", firstFrame)
	}
	externalFrame, err := applicationanalysis.CanonicalFrame(external)
	if err != nil {
		t.Fatalf("CanonicalFrame(external): %v", err)
	}
	if strings.Contains(string(externalFrame), "targetUnit") {
		t.Fatalf("external frame carries a target unit: %s", externalFrame)
	}
}
