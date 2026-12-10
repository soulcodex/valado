package typescript

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
)

var errSinkRejected = errors.New("sink rejected record")

type cancellingSink struct {
	cancel context.CancelFunc
	writes int
}

func (s *cancellingSink) Write(context.Context, domainanalysis.AnalysisRecord) error {
	s.writes++
	s.cancel()
	return nil
}

type failingSink struct {
	writes int
}

func (s *failingSink) Write(context.Context, domainanalysis.AnalysisRecord) error {
	s.writes++
	return errSinkRejected
}

func blockingFrames(t *testing.T, executable, lock, buildID string, repo repository) {
	t.Helper()
	writeFrames(t, executable, sampleFrames(t, repo, lock, buildID)[:1])
	fifo := filepath.Join(filepath.Dir(executable), "block.fifo")
	if err := syscall.Mkfifo(fifo, 0o600); err != nil {
		t.Fatalf("create block fifo: %v", err)
	}
}

func TestAnalyzeTerminatesBlockedChildOnCancellation(t *testing.T) {
	repo := newRepository(t)
	executable := helperExecutable(t)
	lock := strings.Repeat("a", 64)
	buildID := "valado-typescript-collector/0.1.0"
	blockingFrames(t, executable, lock, buildID, repo)
	adapter := newSyntheticAdapter(t, executable, lock, buildID)

	ctx, cancel := context.WithCancel(context.Background())
	sink := &cancellingSink{cancel: cancel}
	_, err := adapter.Analyze(ctx, analysisRequest(t, repo.root), sink)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Analyze error = %v, want caller cancellation", err)
	}
	if sink.writes != 1 {
		t.Fatalf("sink writes = %d, want only the start record", sink.writes)
	}
}

func TestAnalyzeTerminatesBlockedChildOnSinkFailure(t *testing.T) {
	repo := newRepository(t)
	executable := helperExecutable(t)
	lock := strings.Repeat("a", 64)
	buildID := "valado-typescript-collector/0.1.0"
	blockingFrames(t, executable, lock, buildID, repo)
	adapter := newSyntheticAdapter(t, executable, lock, buildID)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	sink := &failingSink{}
	_, err := adapter.Analyze(ctx, analysisRequest(t, repo.root), sink)
	if !errors.Is(err, errSinkRejected) {
		t.Fatalf("Analyze error = %v, want sink rejection before the deadline", err)
	}
	if sink.writes != 1 {
		t.Fatalf("sink writes = %d, want only the start record", sink.writes)
	}
}

func TestMapStreamStopsAfterCancellationFollowingChildExit(t *testing.T) {
	repo := newRepository(t)
	executable := helperExecutable(t)
	lock := strings.Repeat("a", 64)
	buildID := "valado-typescript-collector/0.1.0"
	writeFrames(t, executable, sampleFrames(t, repo, lock, buildID))
	adapter := newSyntheticAdapter(t, executable, lock, buildID)

	ctx, cancel := context.WithCancel(context.Background())
	child, err := adapter.startChild(ctx, repo.root)
	if err != nil {
		t.Fatalf("start child: %v", err)
	}
	sink := &collectingSink{}
	writer := newRecordWriter(ctx, sink)
	stream, err := decodeStream(child, adapter.admission, adapter.projects, writer)
	if err != nil {
		t.Fatalf("decode stream: %v", err)
	}
	if err := child.wait(); err != nil {
		t.Fatalf("wait child: %v", err)
	}
	cancel()
	if _, err := mapStream(ctx, repo.root, stream, writer); !errors.Is(err, context.Canceled) {
		t.Fatalf("mapStream error = %v, want cancellation after child exit", err)
	}
	if sink.ended() {
		t.Fatal("mapStream emitted a canonical end after cancellation")
	}
}

func TestDescribeAdmitsExecutableWithoutRunningTheCollector(t *testing.T) {
	executable := helperExecutable(t)
	lock := strings.Repeat("a", 64)
	buildID := "valado-typescript-collector/0.1.0"
	adapter := newSyntheticAdapter(t, executable, lock, buildID)
	capabilities, err := adapter.Describe(context.Background())
	if err != nil {
		t.Fatalf("Describe: %v", err)
	}
	identity := capabilities.Identity()
	if identity.ID() != "typescript" || identity.Version() != "v1" {
		t.Fatalf("identity = %s/%s, want typescript/v1", identity.ID(), identity.Version())
	}
	if capabilities.CapabilityResolution() {
		t.Fatal("typescript adapter claims capability resolution")
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(executable), "frames.ndjson")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("Describe ran the collector: %v", err)
	}
}
