package configcheck

import (
	"context"

	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

func capabilityRequests(plan domainpolicy.PolicyPlan) ([]domainanalysis.CapabilityRequest, error) {
	capabilities := plan.Capabilities()
	requests := make([]domainanalysis.CapabilityRequest, 0, len(capabilities))
	for _, capability := range capabilities {
		request, err := domainanalysis.NewCapabilityRequest(
			capability.Name(),
			capability.Target(),
			capability.Package(),
			capability.Functions(),
		)
		if err != nil {
			return nil, err
		}
		requests = append(requests, request)
	}
	return requests, nil
}

type evidenceCollector struct {
	limit              int
	diagnostics        []domainanalysis.Diagnostic
	capabilityPackages []domainanalysis.CapabilityPackage
	sourceUnits        map[string]domainpolicy.LogicalPath
	targetUnits        map[string]domainpolicy.LogicalPath
	imports            map[string]domainanalysis.DependencyID
}

func (c *evidenceCollector) consume(ctx context.Context, record domainanalysis.AnalysisRecord) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	switch record.Kind() {
	case domainanalysis.RecordUnit:
		unit, ok := record.Unit()
		if !ok {
			return nil
		}
		c.sourceUnits[unit.LogicalPath().String()] = unit.LogicalPath()
	case domainanalysis.RecordDependencyEdge:
		edge, ok := record.DependencyEdge()
		if !ok {
			return nil
		}
		if target, ok := edge.TargetUnit(); ok {
			c.targetUnits[target.String()] = target
		}
		if edge.Dependency().Kind() == domainanalysis.DependencyExternal {
			id := edge.Dependency().ID()
			c.imports[id.String()] = id
		}
	case domainanalysis.RecordDiagnostic:
		if len(c.diagnostics) >= c.limit {
			return nil
		}
		diagnostic, ok := record.Diagnostic()
		if !ok {
			return nil
		}
		c.diagnostics = append(c.diagnostics, diagnostic)
	case domainanalysis.RecordCapabilityPackage:
		capabilityPackage, ok := record.CapabilityPackage()
		if !ok {
			return nil
		}
		c.capabilityPackages = append(c.capabilityPackages, capabilityPackage)
	}
	return nil
}
