package port_test

import (
	"context"

	"github.com/soulcodex/valado/internal/application/port"
	"github.com/soulcodex/valado/internal/domain/analysis"
)

type typedAdapter struct{}

func (typedAdapter) Describe(context.Context) (analysis.AdapterCapabilities, error) {
	identity, err := analysis.NewAdapterIdentity("test", "v1")
	if err != nil {
		return analysis.AdapterCapabilities{}, err
	}
	return analysis.NewAdapterCapabilities(identity, true)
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
