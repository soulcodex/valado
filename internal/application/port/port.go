package port

import (
	"context"

	"github.com/soulcodex/valado/internal/domain/analysis"
)

type Adapter interface {
	Describe(ctx context.Context) (analysis.AdapterCapabilities, error)
	Analyze(ctx context.Context, request analysis.AnalysisRequest, sink AnalysisRecordSink) (analysis.AnalysisSummary, error)
}

type AnalysisRecordSink interface {
	Write(ctx context.Context, record analysis.AnalysisRecord) error
}

var (
	_ func(Adapter, context.Context) (analysis.AdapterCapabilities, error)                                           = Adapter.Describe
	_ func(Adapter, context.Context, analysis.AnalysisRequest, AnalysisRecordSink) (analysis.AnalysisSummary, error) = Adapter.Analyze
	_ func(AnalysisRecordSink, context.Context, analysis.AnalysisRecord) error                                       = AnalysisRecordSink.Write
)
