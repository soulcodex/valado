package goadapter

import (
	"context"

	"github.com/soulcodex/valado/internal/application/port"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
)

// Adapter analyzes contained Go modules and workspaces without network
// resolution. It does not implement function capability resolution.
type Adapter struct{}

var _ port.Adapter = Adapter{}

func (Adapter) Describe(context.Context) (domainanalysis.AdapterCapabilities, error) {
	identity, err := domainanalysis.NewAdapterIdentity("go", "v1")
	if err != nil {
		return domainanalysis.AdapterCapabilities{}, err
	}
	return domainanalysis.NewAdapterCapabilities(identity, false)
}

func (Adapter) Analyze(
	ctx context.Context,
	request domainanalysis.AnalysisRequest,
	sink port.AnalysisRecordSink,
) (domainanalysis.AnalysisSummary, error) {
	if err := ctx.Err(); err != nil {
		return domainanalysis.AnalysisSummary{}, err
	}
	root := request.Target().Root()
	writer := newStreamWriter(ctx, sink)
	if err := writer.write(domainanalysis.NewAnalysisStartRecord(0)); err != nil {
		return domainanalysis.AnalysisSummary{}, err
	}

	configuration, issues := inspectConfiguration(ctx, root)
	if err := ctx.Err(); err != nil {
		return domainanalysis.AnalysisSummary{}, err
	}
	if len(issues) != 0 {
		if err := writer.writeEvidence(streamEvidence{issues: issues}); err != nil {
			return domainanalysis.AnalysisSummary{}, err
		}
		return writer.finish()
	}

	toolchainSource, err := toolchainSourceRoot(ctx, root, configuration.gowork)
	if err != nil {
		if ctx.Err() != nil {
			return domainanalysis.AnalysisSummary{}, ctx.Err()
		}
		failure := issue{
			code:    codeToolchainUnavailable,
			message: messageToolchainUnavailable,
		}
		if err := writer.writeEvidence(streamEvidence{issues: []issue{failure}}); err != nil {
			return domainanalysis.AnalysisSummary{}, err
		}
		return writer.finish()
	}

	patterns, err := buildPatterns(root, configuration.moduleRoots)
	if err != nil {
		failure := issue{
			code:    codePackageLoadFailed,
			message: messagePackageLoadFailed,
		}
		if err := writer.writeEvidence(streamEvidence{issues: []issue{failure}}); err != nil {
			return domainanalysis.AnalysisSummary{}, err
		}
		return writer.finish()
	}

	roots, err := loadPackages(ctx, root, configuration.gowork, patterns)
	if err != nil {
		if ctx.Err() != nil {
			return domainanalysis.AnalysisSummary{}, ctx.Err()
		}
		failure := issue{
			code:    codePackageLoadFailed,
			message: messagePackageLoadFailed,
		}
		if err := writer.writeEvidence(streamEvidence{issues: []issue{failure}}); err != nil {
			return domainanalysis.AnalysisSummary{}, err
		}
		return writer.finish()
	}

	evidence, err := collectEvidence(ctx, root, toolchainSource, roots)
	if err != nil {
		if ctx.Err() != nil {
			return domainanalysis.AnalysisSummary{}, ctx.Err()
		}
		return domainanalysis.AnalysisSummary{}, err
	}
	if err := writer.writeEvidence(evidence); err != nil {
		return domainanalysis.AnalysisSummary{}, err
	}
	return writer.finish()
}
