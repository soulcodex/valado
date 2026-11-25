package configcheck

import (
	"sort"

	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	"github.com/soulcodex/valado/internal/domain/policy"
)

type issueEmitter func(code, message string) error

type applicability struct {
	report     Report
	issueCount int
	truncated  bool
}

func assessApplicability(
	plan policy.PolicyPlan,
	evaluator *domainanalysis.Evaluator,
	units []policy.LogicalPath,
	targets []policy.LogicalPath,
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
			Inferred:   []policy.ContextValue{},
			Declared:   []policy.ContextName{},
			Observed:   []policy.ContextValue{},
			Dormant:    []policy.ContextName{},
			Undeclared: []policy.ContextValue{},
		},
		Coverage: CoverageReport{
			UnclassifiedSourceUnits: UnitList{Units: []policy.LogicalPath{}},
			UnclassifiedTargetUnits: UnitList{Units: []policy.LogicalPath{}},
			TiedSourceUnits:         UnitList{Units: []policy.LogicalPath{}},
		},
	}

	sourceCounts := make(map[string]int)
	targetCounts := make(map[string]int)
	importMatches := make(map[string]int)
	observedContexts := make(map[string]policy.ContextValue)
	overlaps := make([]OverlapUnit, 0)
	unclassifiedSources := make([]policy.LogicalPath, 0)
	tiedSources := make([]policy.LogicalPath, 0)
	unclassifiedTargets := make([]policy.LogicalPath, 0)

	for _, unit := range units {
		matched := evaluator.SourceComponents(unit)
		for _, name := range matched {
			sourceCounts[name.String()]++
		}
		if len(matched) > 1 {
			overlaps = append(overlaps, OverlapUnit{Unit: unit, Components: matched})
		}
		decision := evaluator.SelectSource(unit)
		if decision.Tied() {
			tiedSources = append(tiedSources, unit)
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
		tiedTruncated       bool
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
	report.Coverage.TiedSourceUnits, tiedTruncated = boundUnits(tiedSources, limit)

	observed := sortedContextValues(observedContexts)
	report.Contexts.ObservedCount, report.Contexts.Observed, observedTruncated =
		boundContextValues(observed, limit)
	var undeclared []policy.ContextValue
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
		report.Contexts.Inferred = []policy.ContextValue{}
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
	for range tiedSources {
		if err := emitIssue(codePriorityTie, messagePriorityTie); err != nil {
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
		truncated: overlapTruncated || sourceTruncated || targetTruncated || tiedTruncated ||
			inferredTruncated || declaredTruncated || observedTruncated ||
			dormantTruncated || undeclaredTruncated,
	}, nil
}

func boundUnits(units []policy.LogicalPath, limit int) (UnitList, bool) {
	sort.Slice(units, func(i, j int) bool {
		return units[i].String() < units[j].String()
	})
	total := len(units)
	truncated := total > limit
	if truncated {
		units = units[:limit]
	}
	return UnitList{Count: total, Units: append([]policy.LogicalPath{}, units...)}, truncated
}

func boundOverlaps(overlaps []OverlapUnit, limit int) ([]OverlapUnit, bool) {
	sort.Slice(overlaps, func(i, j int) bool {
		return overlaps[i].Unit.String() < overlaps[j].Unit.String()
	})
	truncated := len(overlaps) > limit
	if truncated {
		overlaps = overlaps[:limit]
	}
	bounded := make([]OverlapUnit, 0, len(overlaps))
	for _, overlap := range overlaps {
		bounded = append(bounded, OverlapUnit{
			Unit:       overlap.Unit,
			Components: append([]policy.ComponentName{}, overlap.Components...),
		})
	}
	return bounded, truncated
}

func boundContextValues(
	values []policy.ContextValue,
	limit int,
) (int, []policy.ContextValue, bool) {
	sort.Slice(values, func(i, j int) bool {
		return values[i].String() < values[j].String()
	})
	total := len(values)
	truncated := total > limit
	if truncated {
		values = values[:limit]
	}
	return total, append([]policy.ContextValue{}, values...), truncated
}

func boundContextNames(
	values []policy.ContextName,
	limit int,
) (int, []policy.ContextName, bool) {
	sort.Slice(values, func(i, j int) bool {
		return values[i].String() < values[j].String()
	})
	total := len(values)
	truncated := total > limit
	if truncated {
		values = values[:limit]
	}
	return total, append([]policy.ContextName{}, values...), truncated
}

func sortedContextValues(values map[string]policy.ContextValue) []policy.ContextValue {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	sorted := make([]policy.ContextValue, 0, len(keys))
	for _, key := range keys {
		sorted = append(sorted, values[key])
	}
	return sorted
}

func dormantContexts(contexts policy.Contexts, observed []policy.ContextValue) []policy.ContextName {
	observedValues := make(map[string]struct{}, len(observed))
	for _, value := range observed {
		observedValues[value.String()] = struct{}{}
	}
	dormant := make([]policy.ContextName, 0)
	for _, declared := range contexts.Values() {
		if _, ok := observedValues[declared.String()]; !ok {
			dormant = append(dormant, declared)
		}
	}
	return dormant
}

func undeclaredContexts(contexts policy.Contexts, observed []policy.ContextValue) []policy.ContextValue {
	undeclared := make([]policy.ContextValue, 0)
	for _, value := range observed {
		if !contexts.Declares(value) {
			undeclared = append(undeclared, value)
		}
	}
	return undeclared
}

func sortedSourceUnits(units map[string]policy.LogicalPath) []policy.LogicalPath {
	keys := make([]string, 0, len(units))
	for key := range units {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	sorted := make([]policy.LogicalPath, 0, len(keys))
	for _, key := range keys {
		sorted = append(sorted, units[key])
	}
	return sorted
}

func sortedDependencyIDs(imports map[string]domainanalysis.DependencyID) []domainanalysis.DependencyID {
	keys := make([]string, 0, len(imports))
	for key := range imports {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	sorted := make([]domainanalysis.DependencyID, 0, len(keys))
	for _, key := range keys {
		sorted = append(sorted, imports[key])
	}
	return sorted
}
