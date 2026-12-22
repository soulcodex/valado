package configcheck

import (
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

type issueEmitter func(code, message string) error

type applicability struct {
	report     Report
	issueCount int
	truncated  bool
}

func assessApplicability(
	plan domainpolicy.PolicyPlan,
	evaluator *domainanalysis.Evaluator,
	units []domainpolicy.LogicalPath,
	targets []domainpolicy.LogicalPath,
	imports []domainanalysis.DependencyID,
	limit int,
	emit issueEmitter,
) (applicability, error) {
	report := Report{
		Components: make([]ComponentReport, 0, len(plan.Components())),
		Overlaps: OverlapReport{
			Units: []OverlapUnit{},
		},
		Contexts: ContextReport{
			Inferred:   []domainpolicy.ContextValue{},
			Declared:   []domainpolicy.ContextName{},
			Observed:   []domainpolicy.ContextValue{},
			Dormant:    []domainpolicy.ContextName{},
			Undeclared: []domainpolicy.ContextValue{},
		},
		Coverage: CoverageReport{
			UnclassifiedSourceUnits: UnitList{Units: []domainpolicy.LogicalPath{}},
			UnclassifiedTargetUnits: UnitList{Units: []domainpolicy.LogicalPath{}},
			AmbiguousSourceUnits:    UnitList{Units: []domainpolicy.LogicalPath{}},
		},
	}

	sourceCounts := make(map[string]int)
	targetCounts := make(map[string]int)
	importMatches := make(map[string]int)
	observedContexts := make(map[string]domainpolicy.ContextValue)
	overlaps := make([]OverlapUnit, 0)
	unclassifiedSources := make([]domainpolicy.LogicalPath, 0)
	ambiguousSources := make([]domainpolicy.LogicalPath, 0)
	unclassifiedTargets := make([]domainpolicy.LogicalPath, 0)

	for _, unit := range units {
		matched := evaluator.SourceComponents(unit)
		for _, name := range matched {
			sourceCounts[name.String()]++
		}
		if len(matched) > 1 {
			overlaps = append(overlaps, OverlapUnit{Unit: unit, Components: matched})
		}
		decision := evaluator.SelectSource(unit)
		if decision.Ambiguous() {
			ambiguousSources = append(ambiguousSources, unit)
			continue
		}
		if _, ok := decision.Rule(); !ok {
			unclassifiedSources = append(unclassifiedSources, unit)
			continue
		}
		if context, ok := decision.Context(); ok {
			observedContexts[context.String()] = context
		}
	}

	for _, target := range targets {
		matched := evaluator.TargetComponents(target)
		if len(matched) == 0 {
			unclassifiedTargets = append(unclassifiedTargets, target)
			continue
		}
		for _, name := range matched {
			targetCounts[name.String()]++
		}
	}

	for _, id := range imports {
		if name, ok := evaluator.ImportComponent(id); ok {
			importMatches[name.String()]++
		}
	}

	for _, component := range plan.Components() {
		entry := ComponentReport{Name: component.Name()}
		if _, ok := component.ExactImport(); ok {
			entry.Kind = ComponentKindImportsExact
			entry.ImportMatches = importMatches[component.Name().String()]
		} else {
			entry.Kind = ComponentKindPaths
			entry.SourceUnits = sourceCounts[component.Name().String()]
			entry.TargetUnits = targetCounts[component.Name().String()]
			if rule, ok := evaluator.SourceRule(component.Name()); ok {
				id := rule.ID()
				entry.SelectedRule = &id
			}
		}
		report.Components = append(report.Components, entry)
	}

	var (
		overlapTruncated    bool
		sourceTruncated     bool
		targetTruncated     bool
		ambiguousTruncated  bool
		inferredTruncated   bool
		declaredTruncated   bool
		observedTruncated   bool
		dormantTruncated    bool
		undeclaredTruncated bool
	)
	report.Overlaps.Units, overlapTruncated = boundOverlaps(overlaps, limit)
	report.Overlaps.Count = len(overlaps)
	report.Coverage.UnclassifiedSourceUnits, sourceTruncated = boundUnits(unclassifiedSources, limit)
	report.Coverage.UnclassifiedTargetUnits, targetTruncated = boundUnits(unclassifiedTargets, limit)
	report.Coverage.AmbiguousSourceUnits, ambiguousTruncated = boundUnits(ambiguousSources, limit)

	observed := sortedContextValues(observedContexts)
	report.Contexts.ObservedCount, report.Contexts.Observed, observedTruncated =
		boundContextValues(observed, limit)
	var undeclared []domainpolicy.ContextValue
	if plan.Contexts().IsDeclared() {
		declared := plan.Contexts().Values()
		dormant := dormantContexts(plan.Contexts(), observed)
		undeclared = undeclaredContexts(plan.Contexts(), observed)
		report.Contexts.Mode = ContextModeDeclared
		report.Contexts.DeclaredCount, report.Contexts.Declared, declaredTruncated =
			boundContextNames(declared, limit)
		report.Contexts.DormantCount, report.Contexts.Dormant, dormantTruncated =
			boundContextNames(dormant, limit)
		report.Contexts.UndeclaredCount, report.Contexts.Undeclared, undeclaredTruncated =
			boundContextValues(undeclared, limit)
		report.Contexts.Inferred = []domainpolicy.ContextValue{}
	} else {
		report.Contexts.Mode = ContextModeInferred
		report.Contexts.InferredCount, report.Contexts.Inferred, inferredTruncated =
			boundContextValues(observed, limit)
	}

	issueCount := 0
	emitIssue := func(code, message string) error {
		issueCount++
		return emit(code, message)
	}
	for range unclassifiedSources {
		if err := emitIssue(codeUnclassifiedFirstPartyUnit, messageUnclassifiedFirstPartyUnit); err != nil {
			return applicability{}, err
		}
	}
	for range unclassifiedTargets {
		if err := emitIssue(codeUnclassifiedFirstPartyTarget, messageUnclassifiedFirstPartyTarget); err != nil {
			return applicability{}, err
		}
	}
	for range ambiguousSources {
		if err := emitIssue(codeAmbiguousSourceRule, messageAmbiguousSourceRule); err != nil {
			return applicability{}, err
		}
	}
	for range undeclared {
		if err := emitIssue(codeUndeclaredContext, messageUndeclaredContext); err != nil {
			return applicability{}, err
		}
	}

	return applicability{
		report:     report,
		issueCount: issueCount,
		truncated: overlapTruncated || sourceTruncated || targetTruncated || ambiguousTruncated ||
			inferredTruncated || declaredTruncated || observedTruncated ||
			dormantTruncated || undeclaredTruncated,
	}, nil
}
