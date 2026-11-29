package analysis

import "fmt"

type RecordCounts struct {
	units              int
	dependencyEdges    int
	capabilityPackages int
	capabilityUses     int
	diagnostics        int
}

func NewRecordCounts(
	units, dependencyEdges, capabilityPackages, capabilityUses, diagnostics int,
) (RecordCounts, error) {
	if units < 0 || dependencyEdges < 0 || capabilityPackages < 0 ||
		capabilityUses < 0 || diagnostics < 0 {
		return RecordCounts{}, fmt.Errorf("record counts must not be negative")
	}
	return RecordCounts{
		units:              units,
		dependencyEdges:    dependencyEdges,
		capabilityPackages: capabilityPackages,
		capabilityUses:     capabilityUses,
		diagnostics:        diagnostics,
	}, nil
}

func (c RecordCounts) Units() int { return c.units }

func (c RecordCounts) DependencyEdges() int { return c.dependencyEdges }

func (c RecordCounts) CapabilityPackages() int { return c.capabilityPackages }

func (c RecordCounts) CapabilityUses() int { return c.capabilityUses }

func (c RecordCounts) Diagnostics() int { return c.diagnostics }

type AnalysisEnd struct {
	digest RecordDigest
	counts RecordCounts
}

func NewAnalysisEnd(digest RecordDigest, counts RecordCounts) (AnalysisEnd, error) {
	if digest.IsZero() {
		return AnalysisEnd{}, fmt.Errorf("analysis end digest must not be zero")
	}
	return AnalysisEnd{digest: digest, counts: counts}, nil
}

func (e AnalysisEnd) Digest() RecordDigest { return e.digest }

func (e AnalysisEnd) Counts() RecordCounts { return e.counts }

type AnalysisSummary struct {
	counts RecordCounts
	digest RecordDigest
}

func NewAnalysisSummary(counts RecordCounts, digest RecordDigest) (AnalysisSummary, error) {
	if digest.IsZero() {
		return AnalysisSummary{}, fmt.Errorf("analysis summary digest must not be zero")
	}
	return AnalysisSummary{counts: counts, digest: digest}, nil
}

func (s AnalysisSummary) Counts() RecordCounts { return s.counts }

func (s AnalysisSummary) Digest() RecordDigest { return s.digest }
