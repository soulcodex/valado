package port_test

import (
	"context"
	"testing"

	"github.com/soulcodex/valado/internal/application/port"
	"github.com/soulcodex/valado/internal/domain/analysis"
)

type typedAdapter struct{}

func (typedAdapter) Describe(context.Context) analysis.AdapterCapabilities {
	return analysis.NewAdapterCapabilities(true)
}

func (typedAdapter) Analyze(
	context.Context,
	analysis.AnalysisRequest,
	port.AnalysisRecordSink,
) (analysis.AnalysisSummary, error) {
	return analysis.AnalysisSummary{}, nil
}

type typedSink struct{}

func (typedSink) Write(context.Context, analysis.AnalysisRecord) error { return nil }

var (
	_ port.Adapter            = typedAdapter{}
	_ port.AnalysisRecordSink = typedSink{}
)

func TestTypedPortContract(t *testing.T) {
	t.Helper()
	if !(typedAdapter{}).Describe(context.Background()).CapabilityResolution() {
		t.Fatal("typed adapter capability contract was not preserved")
	}
	var _ port.Adapter = typedAdapter{}
	var _ port.AnalysisRecordSink = typedSink{}
}
