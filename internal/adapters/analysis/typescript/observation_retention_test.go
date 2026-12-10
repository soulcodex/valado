package typescript

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestFailedLaterAnalyzeInvalidatesRetainedObservation(t *testing.T) {
	repo := newRepository(t)
	executable := helperExecutable(t)
	lock := strings.Repeat("a", 64)
	buildID := "valado-typescript-collector/0.1.0"
	writeFrames(t, executable, sampleFrames(t, repo, lock, buildID))
	adapter := newSyntheticAdapter(t, executable, lock, buildID)
	root := repo.root

	if _, err := adapter.Analyze(
		context.Background(), analysisRequest(t, root), &collectingSink{},
	); err != nil {
		t.Fatalf("first Analyze: %v", err)
	}
	observed, err := adapter.ObserveContext(context.Background(), root, root)
	if err != nil {
		t.Fatalf("ObserveContext after success: %v", err)
	}
	if _, ok := observed.TypeScript(); !ok {
		t.Fatal("observed context is not TypeScript")
	}
	controls, err := adapter.ReachedInputs(context.Background(), root)
	if err != nil {
		t.Fatalf("ReachedInputs after success: %v", err)
	}
	if strings.Join(controls, ",") != "tsconfig.json" {
		t.Fatalf("controls = %v, want the reached config", controls)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := adapter.Analyze(
		ctx, analysisRequest(t, root), &collectingSink{},
	); !errors.Is(err, context.Canceled) {
		t.Fatalf("second Analyze error = %v, want cancellation", err)
	}
	if _, err := adapter.ObserveContext(context.Background(), root, root); err == nil {
		t.Fatal("failed later analysis exposed the earlier observation context")
	}
	if _, err := adapter.ReachedInputs(context.Background(), root); err == nil {
		t.Fatal("failed later analysis exposed the earlier reached controls")
	}
}
