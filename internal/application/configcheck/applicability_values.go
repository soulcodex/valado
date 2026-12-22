package configcheck

import (
	"sort"

	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

func boundUnits(units []domainpolicy.LogicalPath, limit int) (UnitList, bool) {
	sort.Slice(units, func(i, j int) bool {
		return units[i].String() < units[j].String()
	})
	total := len(units)
	truncated := total > limit
	if truncated {
		units = units[:limit]
	}
	return UnitList{Count: total, Units: append([]domainpolicy.LogicalPath{}, units...)}, truncated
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
			Components: append([]domainpolicy.ComponentName{}, overlap.Components...),
		})
	}
	return bounded, truncated
}

func boundContextValues(
	values []domainpolicy.ContextValue,
	limit int,
) (int, []domainpolicy.ContextValue, bool) {
	sort.Slice(values, func(i, j int) bool {
		return values[i].String() < values[j].String()
	})
	total := len(values)
	truncated := total > limit
	if truncated {
		values = values[:limit]
	}
	return total, append([]domainpolicy.ContextValue{}, values...), truncated
}

func boundContextNames(
	values []domainpolicy.ContextName,
	limit int,
) (int, []domainpolicy.ContextName, bool) {
	sort.Slice(values, func(i, j int) bool {
		return values[i].String() < values[j].String()
	})
	total := len(values)
	truncated := total > limit
	if truncated {
		values = values[:limit]
	}
	return total, append([]domainpolicy.ContextName{}, values...), truncated
}

func sortedContextValues(values map[string]domainpolicy.ContextValue) []domainpolicy.ContextValue {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	sorted := make([]domainpolicy.ContextValue, 0, len(keys))
	for _, key := range keys {
		sorted = append(sorted, values[key])
	}
	return sorted
}

func dormantContexts(contexts domainpolicy.Contexts, observed []domainpolicy.ContextValue) []domainpolicy.ContextName {
	observedValues := make(map[string]struct{}, len(observed))
	for _, value := range observed {
		observedValues[value.String()] = struct{}{}
	}
	dormant := make([]domainpolicy.ContextName, 0)
	for _, declared := range contexts.Values() {
		if _, ok := observedValues[declared.String()]; !ok {
			dormant = append(dormant, declared)
		}
	}
	return dormant
}

func undeclaredContexts(contexts domainpolicy.Contexts, observed []domainpolicy.ContextValue) []domainpolicy.ContextValue {
	undeclared := make([]domainpolicy.ContextValue, 0)
	for _, value := range observed {
		if !contexts.Declares(value) {
			undeclared = append(undeclared, value)
		}
	}
	return undeclared
}

func sortedSourceUnits(units map[string]domainpolicy.LogicalPath) []domainpolicy.LogicalPath {
	keys := make([]string, 0, len(units))
	for key := range units {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	sorted := make([]domainpolicy.LogicalPath, 0, len(keys))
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
