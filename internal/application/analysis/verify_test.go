package analysis_test

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"strings"
	"sync"
	"testing"

	appanalysis "github.com/soulcodex/valado/internal/application/analysis"
	"github.com/soulcodex/valado/internal/application/port"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	"github.com/soulcodex/valado/internal/domain/policy"
)

const knownAnswerDigest = "cdbd2b3d5218f4bd0f987b8cccdcef21ad3bff439384d3705db616e20d598996"

type adapterFunc func(
	context.Context,
	domainanalysis.AnalysisRequest,
	port.AnalysisRecordSink,
) (domainanalysis.AnalysisSummary, error)

func (f adapterFunc) Describe(context.Context) (domainanalysis.AdapterCapabilities, error) {
	identity, err := domainanalysis.NewAdapterIdentity("test", "v1")
	if err != nil {
		return domainanalysis.AdapterCapabilities{}, err
	}
	return domainanalysis.NewAdapterCapabilities(identity, true)
}

func (f adapterFunc) Analyze(
	ctx context.Context,
	request domainanalysis.AnalysisRequest,
	sink port.AnalysisRecordSink,
) (domainanalysis.AnalysisSummary, error) {
	return f(ctx, request, sink)
}

var (
	_ port.Adapter            = adapterFunc(nil)
	_ port.AnalysisRecordSink = (*appanalysis.Verifier)(nil)
)

func mustLogicalPath(t *testing.T, value string) policy.LogicalPath {
	t.Helper()
	path, err := policy.NewLogicalPath(value)
	if err != nil {
		t.Fatalf("NewLogicalPath(%q): %v", value, err)
	}
	return path
}

func mustPolicyHash(t *testing.T) policy.PolicyHash {
	t.Helper()
	selector, err := policy.ParseSelector("internal/**")
	if err != nil {
		t.Fatalf("ParseSelector: %v", err)
	}
	name, err := policy.NewComponentName("application")
	if err != nil {
		t.Fatalf("NewComponentName: %v", err)
	}
	component, err := policy.NewPathComponent(name, []policy.Selector{selector})
	if err != nil {
		t.Fatalf("NewPathComponent: %v", err)
	}
	limits, err := policy.NewLimits(100)
	if err != nil {
		t.Fatalf("NewLimits: %v", err)
	}
	plan, err := policy.NewPolicyPlan(policy.PolicyPlanInput{
		Components: []policy.Component{component},
		Limits:     limits,
	})
	if err != nil {
		t.Fatalf("NewPolicyPlan: %v", err)
	}
	return plan.Hash()
}

func mustRequest(t *testing.T) domainanalysis.AnalysisRequest {
	t.Helper()
	target, err := policy.NewRepositoryTarget("/work/repo", "/work/repo/valado.yaml", "valado.yaml")
	if err != nil {
		t.Fatalf("NewRepositoryTarget: %v", err)
	}
	request, err := domainanalysis.NewAnalysisRequest(target, mustPolicyHash(t), nil)
	if err != nil {
		t.Fatalf("NewAnalysisRequest: %v", err)
	}
	return request
}

func mustStartRecord(sequence uint64) domainanalysis.AnalysisRecord {
	return domainanalysis.NewAnalysisStartRecord(domainanalysis.RecordSequence(sequence))
}

func mustUnitRecord(t *testing.T, sequence uint64, path string) domainanalysis.AnalysisRecord {
	t.Helper()
	unit, err := domainanalysis.NewUnit(mustLogicalPath(t, path))
	if err != nil {
		t.Fatalf("NewUnit: %v", err)
	}
	record, err := domainanalysis.NewUnitRecord(domainanalysis.RecordSequence(sequence), unit)
	if err != nil {
		t.Fatalf("NewUnitRecord: %v", err)
	}
	return record
}

func mustCapabilityPackageRecord(t *testing.T, sequence uint64) domainanalysis.AnalysisRecord {
	t.Helper()
	dependencyID, err := domainanalysis.NewDependencyID("example.com/app/internal/app")
	if err != nil {
		t.Fatalf("NewDependencyID: %v", err)
	}
	dependency, err := domainanalysis.NewDependency(dependencyID, domainanalysis.DependencyProject)
	if err != nil {
		t.Fatalf("NewDependency: %v", err)
	}
	packagePath, err := policy.NewDependencyRef("example.com/app/internal/app")
	if err != nil {
		t.Fatalf("NewDependencyRef: %v", err)
	}
	member, err := domainanalysis.NewCapabilityMember("Run", domainanalysis.CapabilityObjectFunction)
	if err != nil {
		t.Fatalf("NewCapabilityMember: %v", err)
	}
	capabilityPackage, err := domainanalysis.NewCapabilityPackage(
		packagePath,
		dependency,
		mustLogicalPath(t, "internal/app"),
		[]domainanalysis.CapabilityMember{member},
	)
	if err != nil {
		t.Fatalf("NewCapabilityPackage: %v", err)
	}
	record, err := domainanalysis.NewCapabilityPackageRecord(domainanalysis.RecordSequence(sequence), capabilityPackage)
	if err != nil {
		t.Fatalf("NewCapabilityPackageRecord: %v", err)
	}
	return record
}

func mustCapabilityUseRecord(t *testing.T, sequence uint64) domainanalysis.AnalysisRecord {
	t.Helper()
	packagePath, err := policy.NewDependencyRef("example.com/app/internal/app")
	if err != nil {
		t.Fatalf("NewDependencyRef: %v", err)
	}
	location, err := domainanalysis.NewLocation(mustLogicalPath(t, "internal/app/app.go"), 5)
	if err != nil {
		t.Fatalf("NewLocation: %v", err)
	}
	capabilityUse, err := domainanalysis.NewCapabilityUse(
		mustLogicalPath(t, "internal/app"),
		packagePath,
		location,
		"Run",
		domainanalysis.CapabilityObjectFunction,
	)
	if err != nil {
		t.Fatalf("NewCapabilityUse: %v", err)
	}
	record, err := domainanalysis.NewCapabilityUseRecord(domainanalysis.RecordSequence(sequence), capabilityUse)
	if err != nil {
		t.Fatalf("NewCapabilityUseRecord: %v", err)
	}
	return record
}

func mustDependencyEdgeRecord(t *testing.T, sequence uint64, source, dependencyID string) domainanalysis.AnalysisRecord {
	t.Helper()
	id, err := domainanalysis.NewDependencyID(dependencyID)
	if err != nil {
		t.Fatalf("NewDependencyID: %v", err)
	}
	dependency, err := domainanalysis.NewDependency(id, domainanalysis.DependencyProject)
	if err != nil {
		t.Fatalf("NewDependency: %v", err)
	}
	location, err := domainanalysis.NewLocation(mustLogicalPath(t, "internal/app/service.go"), 12)
	if err != nil {
		t.Fatalf("NewLocation: %v", err)
	}
	edge, err := domainanalysis.NewDependencyEdge(
		mustLogicalPath(t, source),
		dependency,
		mustLogicalPath(t, "internal/app"),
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

func mustDiagnosticRecord(t *testing.T, sequence uint64) domainanalysis.AnalysisRecord {
	t.Helper()
	code, err := domainanalysis.NewCode("source-unreadable")
	if err != nil {
		t.Fatalf("NewCode: %v", err)
	}
	message, err := domainanalysis.NewMessage("source could not be read")
	if err != nil {
		t.Fatalf("NewMessage: %v", err)
	}
	diagnostic, err := domainanalysis.NewDiagnostic(code, message, nil)
	if err != nil {
		t.Fatalf("NewDiagnostic: %v", err)
	}
	record, err := domainanalysis.NewDiagnosticRecord(domainanalysis.RecordSequence(sequence), diagnostic)
	if err != nil {
		t.Fatalf("NewDiagnosticRecord: %v", err)
	}
	return record
}

func mustEndRecord(t *testing.T, sequence uint64, digest string, units, edges, diagnostics int) domainanalysis.AnalysisRecord {
	t.Helper()
	parsed, err := domainanalysis.ParseRecordDigest(digest)
	if err != nil {
		t.Fatalf("ParseRecordDigest: %v", err)
	}
	counts, err := domainanalysis.NewRecordCounts(units, edges, 0, 0, diagnostics)
	if err != nil {
		t.Fatalf("NewRecordCounts: %v", err)
	}
	end, err := domainanalysis.NewAnalysisEnd(parsed, counts)
	if err != nil {
		t.Fatalf("NewAnalysisEnd: %v", err)
	}
	record, err := domainanalysis.NewAnalysisEndRecord(domainanalysis.RecordSequence(sequence), end)
	if err != nil {
		t.Fatalf("NewAnalysisEndRecord: %v", err)
	}
	return record
}

func mustDigest(t *testing.T, records ...domainanalysis.AnalysisRecord) string {
	t.Helper()
	hasher := sha256.New()
	for _, record := range records {
		frame, err := appanalysis.CanonicalFrame(record)
		if err != nil {
			t.Fatalf("CanonicalFrame: %v", err)
		}
		if _, err := hasher.Write(frame); err != nil {
			t.Fatalf("hash frame: %v", err)
		}
	}
	return hex.EncodeToString(hasher.Sum(nil))
}

func mustSummary(t *testing.T, digest string, units, edges, diagnostics int) domainanalysis.AnalysisSummary {
	t.Helper()
	parsed, err := domainanalysis.ParseRecordDigest(digest)
	if err != nil {
		t.Fatalf("ParseRecordDigest: %v", err)
	}
	counts, err := domainanalysis.NewRecordCounts(units, edges, 0, 0, diagnostics)
	if err != nil {
		t.Fatalf("NewRecordCounts: %v", err)
	}
	summary, err := domainanalysis.NewAnalysisSummary(counts, parsed)
	if err != nil {
		t.Fatalf("NewAnalysisSummary: %v", err)
	}
	return summary
}

func noopConsumer(context.Context, domainanalysis.AnalysisRecord) error { return nil }

type unsafeCause struct {
	text string
	wrap error
}

func (e *unsafeCause) Error() string { return e.text }

func (e *unsafeCause) Unwrap() error { return e.wrap }

func requireSafeIncomplete(t *testing.T, err error, cause error, forbidden ...string) {
	t.Helper()
	var leaked *unsafeCause
	if errors.As(err, &leaked) {
		t.Fatalf("incomplete outcome exposed arbitrary cause type %T", leaked)
	}
	if errors.Is(err, cause) {
		t.Fatalf("incomplete outcome exposed arbitrary cause identity: %v", cause)
	}
	for _, value := range forbidden {
		if strings.Contains(err.Error(), value) {
			t.Fatalf("incomplete error %q contains unsafe cause text %q", err, value)
		}
	}
}

func mustVerifier(t *testing.T, queueLimit int, consumer appanalysis.RecordConsumer) *appanalysis.Verifier {
	t.Helper()
	verifier, err := appanalysis.NewVerifier(appanalysis.Options{QueueLimit: queueLimit}, consumer)
	if err != nil {
		t.Fatalf("NewVerifier: %v", err)
	}
	return verifier
}

func requireIncomplete(t *testing.T, err error, reason appanalysis.IncompleteReason) {
	t.Helper()
	if err == nil {
		t.Fatal("expected an incomplete outcome, got nil")
	}
	if !errors.Is(err, appanalysis.ErrIncomplete) {
		t.Fatalf("error %v is not incomplete", err)
	}
	var incomplete *appanalysis.IncompleteError
	if !errors.As(err, &incomplete) {
		t.Fatalf("error %v has no typed incomplete classification", err)
	}
	if incomplete.Reason() != reason {
		t.Fatalf("incomplete reason = %q, want %q (error: %v)", incomplete.Reason(), reason, err)
	}
}

func adapterWriting(t *testing.T, records ...domainanalysis.AnalysisRecord) adapterFunc {
	t.Helper()
	return func(
		ctx context.Context,
		_ domainanalysis.AnalysisRequest,
		sink port.AnalysisRecordSink,
	) (domainanalysis.AnalysisSummary, error) {
		for _, record := range records {
			if err := sink.Write(ctx, record); err != nil {
				return domainanalysis.AnalysisSummary{}, err
			}
		}
		return domainanalysis.AnalysisSummary{}, nil
	}
}

func TestKnownAnswerFrameBytesAndDigest(t *testing.T) {
	start := mustStartRecord(0)
	unit := mustUnitRecord(t, 1, "internal/user/domain")

	startFrame, err := appanalysis.CanonicalFrame(start)
	if err != nil {
		t.Fatalf("CanonicalFrame(start): %v", err)
	}
	unitFrame, err := appanalysis.CanonicalFrame(unit)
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
	root := policy.NewRootLogicalPath()
	unit, err := domainanalysis.NewUnit(root)
	if err != nil {
		t.Fatalf("NewUnit(root): %v", err)
	}
	unitRecord, err := domainanalysis.NewUnitRecord(1, unit)
	if err != nil {
		t.Fatalf("NewUnitRecord: %v", err)
	}
	unitFrame, err := appanalysis.CanonicalFrame(unitRecord)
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
	edgeFrame, err := appanalysis.CanonicalFrame(edgeRecord)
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
		sink port.AnalysisRecordSink,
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

func TestVerifiesKnownAnswerStream(t *testing.T) {
	start := mustStartRecord(0)
	unit := mustUnitRecord(t, 1, "internal/user/domain")
	end := mustEndRecord(t, 2, knownAnswerDigest, 1, 0, 0)

	adapter := func(
		ctx context.Context,
		_ domainanalysis.AnalysisRequest,
		sink port.AnalysisRecordSink,
	) (domainanalysis.AnalysisSummary, error) {
		for _, record := range []domainanalysis.AnalysisRecord{start, unit, end} {
			if err := sink.Write(ctx, record); err != nil {
				return domainanalysis.AnalysisSummary{}, err
			}
		}
		return mustSummary(t, knownAnswerDigest, 1, 0, 0), nil
	}

	summary, err := mustVerifier(t, 8, noopConsumer).Verify(context.Background(), adapterFunc(adapter), mustRequest(t))
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	if summary.Digest().String() != knownAnswerDigest {
		t.Fatalf("summary digest = %s, want %s", summary.Digest(), knownAnswerDigest)
	}
	if counts := summary.Counts(); counts.Units() != 1 || counts.DependencyEdges() != 0 || counts.Diagnostics() != 0 {
		t.Fatalf("summary counts = %+v", counts)
	}
}

func TestVerifiesOrderedEvidenceStream(t *testing.T) {
	start := mustStartRecord(0)
	unit := mustUnitRecord(t, 1, "internal/app")
	edge := mustDependencyEdgeRecord(t, 2, "internal/app", "example.com/legacy")
	diagnostic := mustDiagnosticRecord(t, 3)
	digest := mustDigest(t, start, unit, edge, diagnostic)
	end := mustEndRecord(t, 4, digest, 1, 1, 1)

	adapter := func(
		ctx context.Context,
		_ domainanalysis.AnalysisRequest,
		sink port.AnalysisRecordSink,
	) (domainanalysis.AnalysisSummary, error) {
		for _, record := range []domainanalysis.AnalysisRecord{start, unit, edge, diagnostic, end} {
			if err := sink.Write(ctx, record); err != nil {
				return domainanalysis.AnalysisSummary{}, err
			}
		}
		return mustSummary(t, digest, 1, 1, 1), nil
	}

	summary, err := mustVerifier(t, 8, noopConsumer).Verify(
		context.Background(),
		adapterFunc(adapter),
		mustRequest(t),
	)
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	if summary.Digest().String() != digest {
		t.Fatalf("summary digest = %s, want %s", summary.Digest(), digest)
	}
	counts := summary.Counts()
	if counts.Units() != 1 || counts.DependencyEdges() != 1 || counts.Diagnostics() != 1 {
		t.Fatalf("summary counts = units %d, edges %d, diagnostics %d", counts.Units(), counts.DependencyEdges(), counts.Diagnostics())
	}
}

func TestVerifiesCapabilityEvidenceAndRejectsCountMismatch(t *testing.T) {
	start := mustStartRecord(0)
	capabilityPackage := mustCapabilityPackageRecord(t, 1)
	capabilityUse := mustCapabilityUseRecord(t, 2)
	digest := mustDigest(t, start, capabilityPackage, capabilityUse)
	counts, err := domainanalysis.NewRecordCounts(0, 0, 1, 1, 0)
	if err != nil {
		t.Fatalf("NewRecordCounts: %v", err)
	}
	parsed, err := domainanalysis.ParseRecordDigest(digest)
	if err != nil {
		t.Fatalf("ParseRecordDigest: %v", err)
	}
	end, err := domainanalysis.NewAnalysisEnd(parsed, counts)
	if err != nil {
		t.Fatalf("NewAnalysisEnd: %v", err)
	}
	endRecord, err := domainanalysis.NewAnalysisEndRecord(3, end)
	if err != nil {
		t.Fatalf("NewAnalysisEndRecord: %v", err)
	}
	summary, err := domainanalysis.NewAnalysisSummary(counts, parsed)
	if err != nil {
		t.Fatalf("NewAnalysisSummary: %v", err)
	}

	adapter := func(
		ctx context.Context,
		_ domainanalysis.AnalysisRequest,
		sink port.AnalysisRecordSink,
	) (domainanalysis.AnalysisSummary, error) {
		for _, record := range []domainanalysis.AnalysisRecord{
			start, capabilityPackage, capabilityUse, endRecord,
		} {
			if err := sink.Write(ctx, record); err != nil {
				return domainanalysis.AnalysisSummary{}, err
			}
		}
		return summary, nil
	}
	verified, err := mustVerifier(t, 8, noopConsumer).Verify(
		context.Background(),
		adapterFunc(adapter),
		mustRequest(t),
	)
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	if verified.Counts().CapabilityPackages() != 1 || verified.Counts().CapabilityUses() != 1 {
		t.Fatalf("verified capability counts = %+v", verified.Counts())
	}

	badCounts, err := domainanalysis.NewRecordCounts(0, 0, 0, 1, 0)
	if err != nil {
		t.Fatalf("NewRecordCounts: %v", err)
	}
	badEnd, err := domainanalysis.NewAnalysisEnd(parsed, badCounts)
	if err != nil {
		t.Fatalf("NewAnalysisEnd: %v", err)
	}
	badEndRecord, err := domainanalysis.NewAnalysisEndRecord(3, badEnd)
	if err != nil {
		t.Fatalf("NewAnalysisEndRecord: %v", err)
	}
	_, err = mustVerifier(t, 8, noopConsumer).Verify(
		context.Background(),
		adapterWriting(t, start, capabilityPackage, capabilityUse, badEndRecord),
		mustRequest(t),
	)
	requireIncomplete(t, err, appanalysis.ReasonCountMismatch)
}

func TestRejectsMalformedStreams(t *testing.T) {
	start := mustStartRecord(0)
	unit := mustUnitRecord(t, 1, "internal/app")
	startDigest := mustDigest(t, start)
	emptyEnd := mustEndRecord(t, 1, startDigest, 0, 0, 0)
	knownStart := mustStartRecord(0)
	knownUnit := mustUnitRecord(t, 1, "internal/user/domain")
	knownEnd := mustEndRecord(t, 2, knownAnswerDigest, 1, 0, 0)

	tests := []struct {
		name    string
		records []domainanalysis.AnalysisRecord
		reason  appanalysis.IncompleteReason
	}{
		{
			name:    "missing start",
			records: []domainanalysis.AnalysisRecord{mustUnitRecord(t, 0, "internal/app")},
			reason:  appanalysis.ReasonMissingStart,
		},
		{
			name:    "sequence gap",
			records: []domainanalysis.AnalysisRecord{start, mustUnitRecord(t, 2, "internal/app")},
			reason:  appanalysis.ReasonSequence,
		},
		{
			name:    "duplicate sequence",
			records: []domainanalysis.AnalysisRecord{start, mustUnitRecord(t, 0, "internal/app")},
			reason:  appanalysis.ReasonSequence,
		},
		{
			name: "unordered sequence",
			records: []domainanalysis.AnalysisRecord{
				start,
				mustUnitRecord(t, 2, "internal/app"),
				mustUnitRecord(t, 1, "internal/other"),
			},
			reason: appanalysis.ReasonSequence,
		},
		{
			name:    "duplicate start",
			records: []domainanalysis.AnalysisRecord{start, mustStartRecord(1)},
			reason:  appanalysis.ReasonUnexpectedStart,
		},
		{
			name:    "missing terminal",
			records: []domainanalysis.AnalysisRecord{start, unit},
			reason:  appanalysis.ReasonMissingTerminal,
		},
		{
			name:    "second terminal",
			records: []domainanalysis.AnalysisRecord{start, emptyEnd, mustEndRecord(t, 2, startDigest, 0, 0, 0)},
			reason:  appanalysis.ReasonAfterTerminal,
		},
		{
			name:    "record after terminal",
			records: []domainanalysis.AnalysisRecord{start, emptyEnd, mustUnitRecord(t, 2, "internal/app")},
			reason:  appanalysis.ReasonAfterTerminal,
		},
		{
			name:    "count mismatch",
			records: []domainanalysis.AnalysisRecord{knownStart, knownUnit, mustEndRecord(t, 2, knownAnswerDigest, 2, 0, 0)},
			reason:  appanalysis.ReasonCountMismatch,
		},
		{
			name:    "digest mismatch",
			records: []domainanalysis.AnalysisRecord{knownStart, knownUnit, mustEndRecord(t, 2, strings.Repeat("0", 64), 1, 0, 0)},
			reason:  appanalysis.ReasonDigestMismatch,
		},
		{
			name:    "altered payload",
			records: []domainanalysis.AnalysisRecord{knownStart, mustUnitRecord(t, 1, "internal/user/other"), knownEnd},
			reason:  appanalysis.ReasonDigestMismatch,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := mustVerifier(t, 8, noopConsumer).Verify(
				context.Background(),
				adapterWriting(t, test.records...),
				mustRequest(t),
			)
			requireIncomplete(t, err, test.reason)
		})
	}
}

func TestRejectsAdapterSummaryMismatch(t *testing.T) {
	start := mustStartRecord(0)
	unit := mustUnitRecord(t, 1, "internal/app")
	digest := mustDigest(t, start, unit)
	end := mustEndRecord(t, 2, digest, 1, 0, 0)

	adapter := func(
		ctx context.Context,
		_ domainanalysis.AnalysisRequest,
		sink port.AnalysisRecordSink,
	) (domainanalysis.AnalysisSummary, error) {
		for _, record := range []domainanalysis.AnalysisRecord{start, unit, end} {
			if err := sink.Write(ctx, record); err != nil {
				return domainanalysis.AnalysisSummary{}, err
			}
		}
		return mustSummary(t, digest, 2, 0, 0), nil
	}

	_, err := mustVerifier(t, 8, noopConsumer).Verify(context.Background(), adapterFunc(adapter), mustRequest(t))
	requireIncomplete(t, err, appanalysis.ReasonSummaryMismatch)
}

func TestCancellationBecomesIncomplete(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	adapter := func(
		ctx context.Context,
		_ domainanalysis.AnalysisRequest,
		sink port.AnalysisRecordSink,
	) (domainanalysis.AnalysisSummary, error) {
		cancel()
		return domainanalysis.AnalysisSummary{}, sink.Write(ctx, mustStartRecord(0))
	}

	_, err := mustVerifier(t, 8, noopConsumer).Verify(ctx, adapterFunc(adapter), mustRequest(t))
	requireIncomplete(t, err, appanalysis.ReasonCancelled)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error %v does not preserve context cancellation", err)
	}
}

func TestRejectsAdapterFailure(t *testing.T) {
	cause := &unsafeCause{text: "open /Users/soulcodex/secret/go.mod: parser dump: GOPATH=/Users/soulcodex/secret"}
	adapter := func(
		context.Context,
		domainanalysis.AnalysisRequest,
		port.AnalysisRecordSink,
	) (domainanalysis.AnalysisSummary, error) {
		return domainanalysis.AnalysisSummary{}, cause
	}

	_, err := mustVerifier(t, 8, noopConsumer).Verify(context.Background(), adapterFunc(adapter), mustRequest(t))
	requireIncomplete(t, err, appanalysis.ReasonAdapterFailure)
	requireSafeIncomplete(t, err, cause, "/Users/soulcodex/secret", "parser dump", "GOPATH=")
	if !strings.Contains(err.Error(), string(appanalysis.ReasonAdapterFailure)) {
		t.Fatalf("incomplete error %q does not preserve the adapter-failure reason", err)
	}
}

func TestRejectsConsumerFailure(t *testing.T) {
	cause := &unsafeCause{text: "read /Users/soulcodex/secret: raw parser dump"}
	consumer := func(context.Context, domainanalysis.AnalysisRecord) error { return cause }
	adapter := adapterWriting(t, mustStartRecord(0), mustUnitRecord(t, 1, "internal/app"))

	_, err := mustVerifier(t, 8, consumer).Verify(context.Background(), adapter, mustRequest(t))
	requireIncomplete(t, err, appanalysis.ReasonConsumerFailure)
	requireSafeIncomplete(t, err, cause, "/Users/soulcodex/secret", "raw parser dump")
}

func TestCancellationExposesOnlyStandardContextIdentity(t *testing.T) {
	for _, test := range []struct {
		name     string
		sentinel error
	}{
		{name: "canceled", sentinel: context.Canceled},
		{name: "deadline", sentinel: context.DeadlineExceeded},
	} {
		t.Run(test.name, func(t *testing.T) {
			cause := &unsafeCause{
				text: "load /Users/soulcodex/secret/go.mod: parser dump",
				wrap: test.sentinel,
			}
			adapter := func(
				context.Context,
				domainanalysis.AnalysisRequest,
				port.AnalysisRecordSink,
			) (domainanalysis.AnalysisSummary, error) {
				return domainanalysis.AnalysisSummary{}, cause
			}

			_, err := mustVerifier(t, 8, noopConsumer).Verify(context.Background(), adapterFunc(adapter), mustRequest(t))
			requireIncomplete(t, err, appanalysis.ReasonCancelled)
			requireSafeIncomplete(t, err, cause, "/Users/soulcodex/secret", "parser dump")
			if !errors.Is(err, test.sentinel) {
				t.Fatalf("error %v does not preserve standard cancellation identity %v", err, test.sentinel)
			}
		})
	}
}

func runSlowConsumer(t *testing.T, queueLimit int) (int, error) {
	t.Helper()
	release := make(chan struct{})
	entered := make(chan struct{})
	var once sync.Once
	consumer := func(context.Context, domainanalysis.AnalysisRecord) error {
		once.Do(func() {
			close(entered)
			<-release
		})
		return nil
	}
	verifier := mustVerifier(t, queueLimit, consumer)
	accepted := 0
	adapter := func(
		ctx context.Context,
		_ domainanalysis.AnalysisRequest,
		sink port.AnalysisRecordSink,
	) (domainanalysis.AnalysisSummary, error) {
		defer close(release)
		if err := sink.Write(ctx, mustStartRecord(0)); err != nil {
			return domainanalysis.AnalysisSummary{}, err
		}
		<-entered
		for sequence := uint64(1); ; sequence++ {
			if err := sink.Write(ctx, mustUnitRecord(t, sequence, "internal/app")); err != nil {
				return domainanalysis.AnalysisSummary{}, err
			}
			accepted++
			if accepted > 1000 {
				t.Fatal("slow consumer did not bound accepted evidence")
			}
		}
	}

	_, err := verifier.Verify(context.Background(), adapterFunc(adapter), mustRequest(t))
	return accepted, err
}

func TestSlowConsumerProducesIncompleteBackPressure(t *testing.T) {
	_, err := runSlowConsumer(t, 4)
	requireIncomplete(t, err, appanalysis.ReasonBackPressure)
}

func TestQueueBackPressureIsBounded(t *testing.T) {
	const queueLimit = 3
	accepted, err := runSlowConsumer(t, queueLimit)
	if err == nil {
		t.Fatal("slow consumer stream unexpectedly completed")
	}
	if accepted > queueLimit {
		t.Fatalf("accepted %d records while the consumer was blocked, want at most %d", accepted, queueLimit)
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
	targetUnit := policy.LogicalPath{}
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

	firstFrame, err := appanalysis.CanonicalFrame(first)
	if err != nil {
		t.Fatalf("CanonicalFrame(first): %v", err)
	}
	secondFrame, err := appanalysis.CanonicalFrame(second)
	if err != nil {
		t.Fatalf("CanonicalFrame(second): %v", err)
	}
	if string(firstFrame) == string(secondFrame) {
		t.Fatal("project target unit did not affect the canonical frame")
	}
	if !strings.Contains(string(firstFrame), `"targetUnit":"internal/beta"`) {
		t.Fatalf("project frame does not carry its target unit: %s", firstFrame)
	}
	externalFrame, err := appanalysis.CanonicalFrame(external)
	if err != nil {
		t.Fatalf("CanonicalFrame(external): %v", err)
	}
	if strings.Contains(string(externalFrame), "targetUnit") {
		t.Fatalf("external frame carries a target unit: %s", externalFrame)
	}
}
