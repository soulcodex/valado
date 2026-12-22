package analysis_test

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"

	applicationanalysis "github.com/soulcodex/valado/internal/application/analysis"
	applicationanalysisport "github.com/soulcodex/valado/internal/application/port"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
)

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

func TestCancellationBecomesIncomplete(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	adapter := func(
		ctx context.Context,
		_ domainanalysis.AnalysisRequest,
		sink applicationanalysisport.AnalysisRecordSink,
	) (domainanalysis.AnalysisSummary, error) {
		cancel()
		return domainanalysis.AnalysisSummary{}, sink.Write(ctx, mustStartRecord(0))
	}

	_, err := mustVerifier(t, 8, noopConsumer).Verify(ctx, adapterFunc(adapter), mustRequest(t))
	requireIncomplete(t, err, applicationanalysis.ReasonCancelled)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error %v does not preserve context cancellation", err)
	}
}

func TestRejectsAdapterFailure(t *testing.T) {
	cause := &unsafeCause{text: "open /Users/soulcodex/secret/go.mod: parser dump: GOPATH=/Users/soulcodex/secret"}
	adapter := func(
		context.Context,
		domainanalysis.AnalysisRequest,
		applicationanalysisport.AnalysisRecordSink,
	) (domainanalysis.AnalysisSummary, error) {
		return domainanalysis.AnalysisSummary{}, cause
	}

	_, err := mustVerifier(t, 8, noopConsumer).Verify(context.Background(), adapterFunc(adapter), mustRequest(t))
	requireIncomplete(t, err, applicationanalysis.ReasonAdapterFailure)
	requireSafeIncomplete(t, err, cause, "/Users/soulcodex/secret", "parser dump", "GOPATH=")
	if !strings.Contains(err.Error(), string(applicationanalysis.ReasonAdapterFailure)) {
		t.Fatalf("incomplete error %q does not preserve the adapter-failure reason", err)
	}
}

func TestRejectsConsumerFailure(t *testing.T) {
	cause := &unsafeCause{text: "read /Users/soulcodex/secret: raw parser dump"}
	consumer := func(context.Context, domainanalysis.AnalysisRecord) error { return cause }
	adapter := adapterWriting(t, mustStartRecord(0), mustUnitRecord(t, 1, "internal/app"))

	_, err := mustVerifier(t, 8, consumer).Verify(context.Background(), adapter, mustRequest(t))
	requireIncomplete(t, err, applicationanalysis.ReasonConsumerFailure)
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
				applicationanalysisport.AnalysisRecordSink,
			) (domainanalysis.AnalysisSummary, error) {
				return domainanalysis.AnalysisSummary{}, cause
			}

			_, err := mustVerifier(t, 8, noopConsumer).Verify(context.Background(), adapterFunc(adapter), mustRequest(t))
			requireIncomplete(t, err, applicationanalysis.ReasonCancelled)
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
		sink applicationanalysisport.AnalysisRecordSink,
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
	requireIncomplete(t, err, applicationanalysis.ReasonBackPressure)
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
