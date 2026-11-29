package configcheck

import (
	"sort"

	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	"github.com/soulcodex/valado/internal/domain/policy"
)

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
