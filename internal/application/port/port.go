package port

import (
	"context"

	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
)

type Adapter interface {
	Describe(ctx context.Context) (domainanalysis.AdapterCapabilities, error)
	Analyze(ctx context.Context, request domainanalysis.AnalysisRequest, sink AnalysisRecordSink) (domainanalysis.AnalysisSummary, error)
}

type AnalysisRecordSink interface {
	Write(ctx context.Context, record domainanalysis.AnalysisRecord) error
}

var (
	_ func(Adapter, context.Context) (domainanalysis.AdapterCapabilities, error)                                                 = Adapter.Describe
	_ func(Adapter, context.Context, domainanalysis.AnalysisRequest, AnalysisRecordSink) (domainanalysis.AnalysisSummary, error) = Adapter.Analyze
	_ func(AnalysisRecordSink, context.Context, domainanalysis.AnalysisRecord) error                                             = AnalysisRecordSink.Write
)
