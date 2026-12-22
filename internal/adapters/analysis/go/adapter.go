package goadapter

import (
	"context"

	applicationanalysisport "github.com/soulcodex/valado/internal/application/port"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
)

// Adapter analyzes contained Go modules and workspaces without network
// resolution and resolves declared function capabilities with go/types.
type Adapter struct{}

var _ applicationanalysisport.Adapter = Adapter{}

func (Adapter) Describe(context.Context) (domainanalysis.AdapterCapabilities, error) {
	identity, err := domainanalysis.NewAdapterIdentity("go", "v1")
	if err != nil {
		return domainanalysis.AdapterCapabilities{}, err
	}
	return domainanalysis.NewAdapterCapabilities(identity, true)
}

func (Adapter) Analyze(
	ctx context.Context,
	request domainanalysis.AnalysisRequest,
	sink applicationanalysisport.AnalysisRecordSink,
) (domainanalysis.AnalysisSummary, error) {
	if err := ctx.Err(); err != nil {
		return domainanalysis.AnalysisSummary{}, err
	}
	root := request.Target().Root()
	writer := newStreamWriter(ctx, sink)
	if err := writer.write(domainanalysis.NewAnalysisStartRecord(0)); err != nil {
		return domainanalysis.AnalysisSummary{}, err
	}

	configuration, issues := inspectConfiguration(
		ctx,
		root,
		request.Target().ConfigProvenance().String(),
	)
	if err := ctx.Err(); err != nil {
		return domainanalysis.AnalysisSummary{}, err
	}
	if len(issues) != 0 {
		if err := writer.writeEvidence(streamEvidence{issues: issues}); err != nil {
			return domainanalysis.AnalysisSummary{}, err
		}
		return writer.finish()
	}
	// Only the contained empty-repository exception may reach this point without a module.
	if len(configuration.moduleRoots) == 0 {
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

	collector, err := collectEvidence(ctx, root, toolchainSource, roots)
	if err != nil {
		if ctx.Err() != nil {
			return domainanalysis.AnalysisSummary{}, ctx.Err()
		}
		return domainanalysis.AnalysisSummary{}, err
	}
	if len(request.Capabilities()) > 0 {
		typedRoots, err := loadCapabilityPackages(
			ctx,
			root,
			configuration.gowork,
			patterns,
			capabilityPackagePaths(request.Capabilities()),
		)
		if err != nil {
			if ctx.Err() != nil {
				return domainanalysis.AnalysisSummary{}, ctx.Err()
			}
			collector.addIssue(codePackageLoadFailed, messagePackageLoadFailed, nil)
		} else {
			collector.addCapabilityEvidence(ctx, typedRoots, request.Capabilities())
			if err := ctx.Err(); err != nil {
				return domainanalysis.AnalysisSummary{}, err
			}
		}
	}
	if err := writer.writeEvidence(collector.evidence()); err != nil {
		return domainanalysis.AnalysisSummary{}, err
	}
	return writer.finish()
}
