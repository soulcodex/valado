package configcheck

import (
	"sort"

	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

// ComponentKind identifies how a component selects units.
type ComponentKind string

const (
	ComponentKindPaths        ComponentKind = "paths"
	ComponentKindImportsExact ComponentKind = "imports.exact"
)

// ContextMode identifies the authoritative context declaration mode.
type ContextMode string

const (
	ContextModeInferred ContextMode = "inferred"
	ContextModeDeclared ContextMode = "declared"
)

// Report is the safe applicability report produced by one completed,
// diagnostic-free config check. It never describes ordinary allowed or denied
// dependency edges.
type Report struct {
	Components []ComponentReport
	Overlaps   OverlapReport
	Contexts   ContextReport
	Coverage   CoverageReport
}

// ComponentReport carries deterministic match counts for one declared
// component.
type ComponentReport struct {
	Name          domainpolicy.ComponentName
	Kind          ComponentKind
	SourceUnits   int
	TargetUnits   int
	ImportMatches int
	SelectedRule  *domainpolicy.RuleID
}

// OverlapReport carries source units that match more than one path component.
type OverlapReport struct {
	Count int
	Units []OverlapUnit
}

// OverlapUnit names one overlapping source unit and its matching components.
type OverlapUnit struct {
	Unit       domainpolicy.LogicalPath
	Components []domainpolicy.ComponentName
}

// ContextReport carries observed context values and their declaration status.
// Every array is a deterministic, bounded subset of its exact ...Count total.
type ContextReport struct {
	Mode            ContextMode
	InferredCount   int
	Inferred        []domainpolicy.ContextValue
	DeclaredCount   int
	Declared        []domainpolicy.ContextName
	ObservedCount   int
	Observed        []domainpolicy.ContextValue
	DormantCount    int
	Dormant         []domainpolicy.ContextName
	UndeclaredCount int
	Undeclared      []domainpolicy.ContextValue
}

// CoverageReport carries bounded source and target coverage gaps.
type CoverageReport struct {
	UnclassifiedSourceUnits UnitList
	UnclassifiedTargetUnits UnitList
	AmbiguousSourceUnits    UnitList
}

// UnitList carries an exact count and a deterministic, bounded unit subset.
type UnitList struct {
	Count int
	Units []domainpolicy.LogicalPath
}

func cloneReport(report *Report) *Report {
	if report == nil {
		return nil
	}
	cloned := &Report{
		Components: make([]ComponentReport, len(report.Components)),
		Overlaps: OverlapReport{
			Count: report.Overlaps.Count,
			Units: make([]OverlapUnit, len(report.Overlaps.Units)),
		},
		Contexts: ContextReport{
			Mode:            report.Contexts.Mode,
			InferredCount:   report.Contexts.InferredCount,
			Inferred:        append([]domainpolicy.ContextValue{}, report.Contexts.Inferred...),
			DeclaredCount:   report.Contexts.DeclaredCount,
			Declared:        append([]domainpolicy.ContextName{}, report.Contexts.Declared...),
			ObservedCount:   report.Contexts.ObservedCount,
			Observed:        append([]domainpolicy.ContextValue{}, report.Contexts.Observed...),
			DormantCount:    report.Contexts.DormantCount,
			Dormant:         append([]domainpolicy.ContextName{}, report.Contexts.Dormant...),
			UndeclaredCount: report.Contexts.UndeclaredCount,
			Undeclared:      append([]domainpolicy.ContextValue{}, report.Contexts.Undeclared...),
		},
		Coverage: CoverageReport{
			UnclassifiedSourceUnits: cloneUnitList(report.Coverage.UnclassifiedSourceUnits),
			UnclassifiedTargetUnits: cloneUnitList(report.Coverage.UnclassifiedTargetUnits),
			AmbiguousSourceUnits:    cloneUnitList(report.Coverage.AmbiguousSourceUnits),
		},
	}
	for index, component := range report.Components {
		cloned.Components[index] = component
		if component.SelectedRule != nil {
			rule := *component.SelectedRule
			cloned.Components[index].SelectedRule = &rule
		}
	}
	for index, overlap := range report.Overlaps.Units {
		cloned.Overlaps.Units[index] = OverlapUnit{
			Unit:       overlap.Unit,
			Components: append([]domainpolicy.ComponentName{}, overlap.Components...),
		}
	}
	sortReport(cloned)
	return cloned
}

func sortReport(report *Report) {
	sort.Slice(report.Components, func(i, j int) bool {
		return report.Components[i].Name.String() < report.Components[j].Name.String()
	})
	sort.Slice(report.Overlaps.Units, func(i, j int) bool {
		return report.Overlaps.Units[i].Unit.String() < report.Overlaps.Units[j].Unit.String()
	})
	for index := range report.Overlaps.Units {
		components := report.Overlaps.Units[index].Components
		sort.Slice(components, func(i, j int) bool {
			return components[i].String() < components[j].String()
		})
	}
	sort.Slice(report.Contexts.Inferred, func(i, j int) bool {
		return report.Contexts.Inferred[i].String() < report.Contexts.Inferred[j].String()
	})
	sort.Slice(report.Contexts.Declared, func(i, j int) bool {
		return report.Contexts.Declared[i].String() < report.Contexts.Declared[j].String()
	})
	sort.Slice(report.Contexts.Observed, func(i, j int) bool {
		return report.Contexts.Observed[i].String() < report.Contexts.Observed[j].String()
	})
	sort.Slice(report.Contexts.Dormant, func(i, j int) bool {
		return report.Contexts.Dormant[i].String() < report.Contexts.Dormant[j].String()
	})
	sort.Slice(report.Contexts.Undeclared, func(i, j int) bool {
		return report.Contexts.Undeclared[i].String() < report.Contexts.Undeclared[j].String()
	})
	sort.Slice(report.Coverage.UnclassifiedSourceUnits.Units, func(i, j int) bool {
		return report.Coverage.UnclassifiedSourceUnits.Units[i].String() <
			report.Coverage.UnclassifiedSourceUnits.Units[j].String()
	})
	sort.Slice(report.Coverage.UnclassifiedTargetUnits.Units, func(i, j int) bool {
		return report.Coverage.UnclassifiedTargetUnits.Units[i].String() <
			report.Coverage.UnclassifiedTargetUnits.Units[j].String()
	})
	sort.Slice(report.Coverage.AmbiguousSourceUnits.Units, func(i, j int) bool {
		return report.Coverage.AmbiguousSourceUnits.Units[i].String() <
			report.Coverage.AmbiguousSourceUnits.Units[j].String()
	})
}

func cloneUnitList(list UnitList) UnitList {
	return UnitList{Count: list.Count, Units: append([]domainpolicy.LogicalPath{}, list.Units...)}
}
