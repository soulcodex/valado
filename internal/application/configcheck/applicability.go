package configcheck

import (
	"sort"

	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	"github.com/soulcodex/valado/internal/domain/policy"
)

type applicabilityIssue struct {
	code    string
	message string
}

type applicability struct {
	report    Report
	issues    []applicabilityIssue
	truncated bool
}

func assessApplicability(
	plan policy.PolicyPlan,
	evaluator *domainanalysis.Evaluator,
	units []policy.LogicalPath,
	targets []policy.LogicalPath,
	imports []domainanalysis.DependencyID,
	limit int,
) applicability {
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
		overlapTruncated bool
		sourceTruncated  bool
		targetTruncated  bool
		tiedTruncated    bool
	)
	report.Overlaps.Units, overlapTruncated = boundOverlaps(overlaps, limit)
	report.Overlaps.Count = len(overlaps)
	report.Coverage.UnclassifiedSourceUnits, sourceTruncated = boundUnits(unclassifiedSources, limit)
	report.Coverage.UnclassifiedTargetUnits, targetTruncated = boundUnits(unclassifiedTargets, limit)
	report.Coverage.TiedSourceUnits, tiedTruncated = boundUnits(tiedSources, limit)

	report.Contexts.Observed = sortedContextValues(observedContexts)
	if plan.Contexts().IsDeclared() {
		report.Contexts.Mode = ContextModeDeclared
		report.Contexts.Declared = plan.Contexts().Values()
		report.Contexts.Inferred = []policy.ContextValue{}
		report.Contexts.Dormant = dormantContexts(plan.Contexts(), report.Contexts.Observed)
		report.Contexts.Undeclared = undeclaredContexts(plan.Contexts(), report.Contexts.Observed)
	} else {
		report.Contexts.Mode = ContextModeInferred
		report.Contexts.Inferred = append([]policy.ContextValue{}, report.Contexts.Observed...)
	}

	issues := make([]applicabilityIssue, 0)
	for range unclassifiedSources {
		issues = append(issues, applicabilityIssue{
			code:    codeUnclassifiedFirstPartyUnit,
			message: messageUnclassifiedFirstPartyUnit,
		})
	}
	for range unclassifiedTargets {
		issues = append(issues, applicabilityIssue{
			code:    codeUnclassifiedFirstPartyTarget,
			message: messageUnclassifiedFirstPartyTarget,
		})
	}
	for range tiedSources {
		issues = append(issues, applicabilityIssue{
			code:    codePriorityTie,
			message: messagePriorityTie,
		})
	}
	for range report.Contexts.Undeclared {
		issues = append(issues, applicabilityIssue{
			code:    codeUndeclaredContext,
			message: messageUndeclaredContext,
		})
	}

	return applicability{
		report:    report,
		issues:    issues,
		truncated: overlapTruncated || sourceTruncated || targetTruncated || tiedTruncated,
	}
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
