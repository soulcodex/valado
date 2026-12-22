package goadapter

import (
	"sort"

	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

type edgeEvidence struct {
	sourceUnit domainpolicy.LogicalPath
	dependency domainanalysis.Dependency
	targetUnit domainpolicy.LogicalPath
	location   domainpolicy.LogicalPath
	line       int
}

type streamEvidence struct {
	units              []domainpolicy.LogicalPath
	edges              []edgeEvidence
	capabilityPackages []domainanalysis.CapabilityPackage
	capabilityUses     []domainanalysis.CapabilityUse
	issues             []issue
}

type edgeKey struct {
	sourceUnit     string
	dependencyID   string
	dependencyKind string
}

func (c *collector) evidence() streamEvidence {
	units := make([]domainpolicy.LogicalPath, 0, len(c.units))
	for _, unit := range c.units {
		units = append(units, unit)
	}
	sort.Slice(units, func(i, j int) bool {
		return units[i].String() < units[j].String()
	})

	edges := make([]edgeEvidence, 0, len(c.edges))
	for _, edge := range c.edges {
		edges = append(edges, edge)
	}
	sort.Slice(edges, func(i, j int) bool {
		left, right := edges[i], edges[j]
		if left.sourceUnit.String() != right.sourceUnit.String() {
			return left.sourceUnit.String() < right.sourceUnit.String()
		}
		if left.dependency.ID().String() != right.dependency.ID().String() {
			return left.dependency.ID().String() < right.dependency.ID().String()
		}
		return left.dependency.Kind().String() < right.dependency.Kind().String()
	})

	issues := make([]issue, 0, len(c.issues))
	for _, entry := range c.issues {
		issues = append(issues, entry)
	}
	sort.Slice(issues, func(i, j int) bool {
		left, right := issues[i], issues[j]
		if left.code != right.code {
			return left.code < right.code
		}
		if left.message != right.message {
			return left.message < right.message
		}
		leftPath, leftLine := issueLocation(left)
		rightPath, rightLine := issueLocation(right)
		if leftPath != rightPath {
			return leftPath < rightPath
		}
		return leftLine < rightLine
	})

	capabilityPackages := make([]domainanalysis.CapabilityPackage, 0, len(c.capabilityPackages))
	for _, capabilityPackage := range c.capabilityPackages {
		capabilityPackages = append(capabilityPackages, capabilityPackage)
	}
	sort.Slice(capabilityPackages, func(i, j int) bool {
		left, right := capabilityPackages[i], capabilityPackages[j]
		if left.Package().String() != right.Package().String() {
			return left.Package().String() < right.Package().String()
		}
		if left.Dependency().Kind().String() != right.Dependency().Kind().String() {
			return left.Dependency().Kind().String() < right.Dependency().Kind().String()
		}
		leftTarget, _ := left.TargetUnit()
		rightTarget, _ := right.TargetUnit()
		return leftTarget.String() < rightTarget.String()
	})

	capabilityUses := make([]domainanalysis.CapabilityUse, 0, len(c.capabilityUses))
	for _, capabilityUse := range c.capabilityUses {
		capabilityUses = append(capabilityUses, capabilityUse)
	}
	sort.Slice(capabilityUses, func(i, j int) bool {
		left, right := capabilityUses[i], capabilityUses[j]
		if left.SourceUnit().String() != right.SourceUnit().String() {
			return left.SourceUnit().String() < right.SourceUnit().String()
		}
		if left.Package().String() != right.Package().String() {
			return left.Package().String() < right.Package().String()
		}
		if left.Location().Path().String() != right.Location().Path().String() {
			return left.Location().Path().String() < right.Location().Path().String()
		}
		if left.Location().Line() != right.Location().Line() {
			return left.Location().Line() < right.Location().Line()
		}
		if left.Name() != right.Name() {
			return left.Name() < right.Name()
		}
		return left.Kind().String() < right.Kind().String()
	})

	return streamEvidence{
		units:              units,
		edges:              edges,
		capabilityPackages: capabilityPackages,
		capabilityUses:     capabilityUses,
		issues:             issues,
	}
}

func issueLocation(value issue) (string, int) {
	if value.location == nil {
		return "", 0
	}
	return value.location.Path().String(), value.location.Line()
}
