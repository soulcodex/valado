package check

import (
	"context"
	"fmt"

	applicationanalysis "github.com/soulcodex/valado/internal/application/analysis"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

type evaluation struct {
	plan                 domainpolicy.PolicyPlan
	identity             domainanalysis.AdapterIdentity
	capabilityResolution bool
	capabilityRefused    bool
	decisions            map[string]domainanalysis.SourceDecision
	observedContexts     map[string]struct{}
	capabilityPackages   []domainanalysis.CapabilityPackage
	capabilityUses       map[string][]domainanalysis.CapabilityUse
	retained             *retainedFindings
	counts               domainanalysis.ResultCounts
	target               *domainanalysis.FindingID
	observation          *Observation
}

func newEvaluation(
	plan domainpolicy.PolicyPlan,
	identity domainanalysis.AdapterIdentity,
	target *domainanalysis.FindingID,
	capabilityResolution bool,
) *evaluation {
	return &evaluation{
		plan:                 plan,
		identity:             identity,
		capabilityResolution: capabilityResolution,
		decisions:            make(map[string]domainanalysis.SourceDecision),
		observedContexts:     make(map[string]struct{}),
		capabilityUses:       make(map[string][]domainanalysis.CapabilityUse),
		retained:             newRetainedFindings(plan.Limits().MaxFindings()),
		target:               target,
	}
}

func (e *evaluation) consume(evaluator *domainanalysis.Evaluator) applicationanalysis.RecordConsumer {
	return func(ctx context.Context, record domainanalysis.AnalysisRecord) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		switch record.Kind() {
		case domainanalysis.RecordUnit:
			unit, ok := record.Unit()
			if !ok {
				return fmt.Errorf("unit record payload is missing")
			}
			_, err := e.sourceDecision(evaluator, unit.LogicalPath())
			return err
		case domainanalysis.RecordDependencyEdge:
			edge, ok := record.DependencyEdge()
			if !ok {
				return fmt.Errorf("dependency edge record payload is missing")
			}
			return e.evaluateEdge(evaluator, edge)
		case domainanalysis.RecordCapabilityPackage:
			capabilityPackage, ok := record.CapabilityPackage()
			if !ok {
				return fmt.Errorf("capability package record payload is missing")
			}
			e.capabilityPackages = append(e.capabilityPackages, capabilityPackage)
			return nil
		case domainanalysis.RecordCapabilityUse:
			capabilityUse, ok := record.CapabilityUse()
			if !ok {
				return fmt.Errorf("capability use record payload is missing")
			}
			key := capabilityUseKey(capabilityUse.SourceUnit(), capabilityUse.Package().String())
			e.capabilityUses[key] = append(e.capabilityUses[key], capabilityUse)
			return nil
		case domainanalysis.RecordDiagnostic:
			diagnostic, ok := record.Diagnostic()
			if !ok {
				return fmt.Errorf("diagnostic record payload is missing")
			}
			return e.evaluateDiagnostic(diagnostic)
		default:
			return nil
		}
	}
}

func (e *evaluation) recordCapabilityUnavailable() error {
	if e.capabilityRefused {
		return nil
	}
	e.capabilityRefused = true
	finding, err := e.semantic(
		domainanalysis.StateInvalidPolicy,
		codeAdapterCapabilityUnavailable,
		messageAdapterCapabilityUnavailable,
		domainanalysis.Subject{},
		nil,
	)
	if err != nil {
		return err
	}
	e.counts.InvalidPolicy++
	e.add(finding, Explanation{})
	return nil
}

func (e *evaluation) assessCapabilities(evaluator *domainanalysis.Evaluator) error {
	if !e.capabilityResolution || len(e.plan.Capabilities()) == 0 || e.counts.Incomplete != 0 {
		return nil
	}
	for _, issue := range evaluator.AssessCapabilities(e.capabilityPackages) {
		code, message := capabilityIssueContent(issue.Kind())
		capability := issue.Capability().Name()
		finding, err := e.semantic(
			domainanalysis.StateInvalidPolicy,
			code,
			message,
			domainanalysis.NewSubject(domainanalysis.SubjectInput{Capability: &capability}),
			nil,
		)
		if err != nil {
			return err
		}
		e.counts.InvalidPolicy++
		e.add(finding, Explanation{})
	}
	return nil
}

func capabilityUseKey(sourceUnit domainpolicy.LogicalPath, packageID string) string {
	return sourceUnit.String() + "\x00" + packageID
}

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
