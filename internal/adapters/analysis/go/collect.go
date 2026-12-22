package goadapter

import (
	"context"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"golang.org/x/tools/go/packages"

	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

type collector struct {
	root               string
	toolchainSource    string
	units              map[string]domainpolicy.LogicalPath
	edges              map[edgeKey]edgeEvidence
	capabilityPackages map[string]domainanalysis.CapabilityPackage
	capabilityUses     map[string]domainanalysis.CapabilityUse
	issues             map[string]issue
	parsed             map[string]parsedSource
}

func collectEvidence(
	ctx context.Context,
	root string,
	toolchainSource string,
	roots []*packages.Package,
) (*collector, error) {
	collector := &collector{
		root:               root,
		toolchainSource:    toolchainSource,
		units:              make(map[string]domainpolicy.LogicalPath),
		edges:              make(map[edgeKey]edgeEvidence),
		capabilityPackages: make(map[string]domainanalysis.CapabilityPackage),
		capabilityUses:     make(map[string]domainanalysis.CapabilityUse),
		issues:             make(map[string]issue),
		parsed:             make(map[string]parsedSource),
	}
	if err := collector.addPackages(ctx, roots); err != nil {
		return nil, err
	}
	return collector, nil
}

func (c *collector) addPackages(ctx context.Context, roots []*packages.Package) error {
	var all []*packages.Package
	packages.Visit(roots, nil, func(pkg *packages.Package) {
		all = append(all, pkg)
	})
	sortPackages(all)

	for _, pkg := range all {
		if err := ctx.Err(); err != nil {
			return err
		}
		if syntheticTestBinary(pkg) {
			continue
		}
		identity, err := resolveIdentity(pkg)
		if err != nil {
			if pkg.Dir != "" && lexicalWithin(c.root, pkg.Dir) {
				c.addIssue(codeSourceUnresolvable, messageSourceUnresolvable, nil)
			}
			continue
		}
		candidate := false
		if pkg.Dir != "" && lexicalWithin(c.root, pkg.Dir) {
			candidate = true
		}
		if identity.directory != "" && within(c.root, identity.directory) {
			candidate = true
		}
		if !candidate {
			continue
		}
		if identity.directory == "" || !within(c.root, identity.directory) {
			c.addIssue(codeSourceUnitOutsideRoot, messageSourceUnitOutsideRoot, nil)
			continue
		}
		dependency, err := classifyIdentity(identity, c.root, c.toolchainSource)
		if err != nil {
			c.addIssue(codeFirstPartyPackageIncomplete, messageFirstPartyPackageIncomplete, nil)
			continue
		}
		if dependency.Kind() != domainanalysis.DependencyProject {
			continue
		}
		unit, err := relativeLogicalPath(c.root, identity.directory)
		if err != nil {
			c.addIssue(codeSourceUnitUnrepresentable, messageSourceUnitUnrepresentable, nil)
			continue
		}
		c.addUnit(unit)
		c.addPackageErrors(pkg)
		c.addPackageImports(pkg, unit)
	}
	return nil
}

func sortPackages(all []*packages.Package) {
	sort.Slice(all, func(i, j int) bool {
		left, right := all[i], all[j]
		if left.PkgPath != right.PkgPath {
			return left.PkgPath < right.PkgPath
		}
		if left.ForTest != right.ForTest {
			return left.ForTest < right.ForTest
		}
		if left.ID != right.ID {
			return left.ID < right.ID
		}
		return left.Dir < right.Dir
	})
}

func syntheticTestBinary(pkg *packages.Package) bool {
	if pkg.Name != "main" || !strings.HasSuffix(pkg.PkgPath, ".test") || len(pkg.GoFiles) == 0 {
		return false
	}
	for _, file := range pkg.GoFiles {
		if filepath.Clean(filepath.Dir(file)) == filepath.Clean(pkg.Dir) {
			return false
		}
	}
	return true
}

func (c *collector) addUnit(unit domainpolicy.LogicalPath) {
	c.units[unit.String()] = unit
}

func (c *collector) addEdge(
	sourceUnit domainpolicy.LogicalPath,
	dependency domainanalysis.Dependency,
	targetUnit domainpolicy.LogicalPath,
	location domainpolicy.LogicalPath,
	line int,
) {
	key := edgeKey{
		sourceUnit:     sourceUnit.String(),
		dependencyID:   dependency.ID().String(),
		dependencyKind: dependency.Kind().String(),
	}
	candidate := edgeEvidence{
		sourceUnit: sourceUnit,
		dependency: dependency,
		targetUnit: targetUnit,
		location:   location,
		line:       line,
	}
	existing, exists := c.edges[key]
	if !exists || locationLess(candidate, existing) {
		c.edges[key] = candidate
	}
}

func locationLess(left, right edgeEvidence) bool {
	if left.location.String() != right.location.String() {
		return left.location.String() < right.location.String()
	}
	return left.line < right.line
}

func (c *collector) addIssue(code, message string, location *domainanalysis.Location) {
	key := code + "\x00" + message
	var copied *domainanalysis.Location
	if location != nil {
		value := *location
		copied = &value
		key += "\x00" + value.Path().String() + "\x00" + strconv.Itoa(value.Line())
	}
	if _, exists := c.issues[key]; exists {
		return
	}
	c.issues[key] = issue{code: code, message: message, location: copied}
}

func (c *collector) addPackageErrors(pkg *packages.Package) {
	for _, packageError := range pkg.Errors {
		code, message := packageErrorDiagnostic(packageError.Kind)
		c.addIssue(code, message, c.positionLocation(packageError.Pos))
	}
}

func packageErrorDiagnostic(kind packages.ErrorKind) (string, string) {
	switch kind {
	case packages.ParseError:
		return codeSourceParseFailed, messageSourceParseFailed
	case packages.ListError:
		return codePackageListFailed, messagePackageListFailed
	case packages.TypeError:
		return codePackageTypeCheckFailed, messagePackageTypeCheckFailed
	default:
		return codePackageLoadFailed, messagePackageLoadFailed
	}
}

func (c *collector) positionLocation(position string) *domainanalysis.Location {
	file, line, ok := absolutePosition(position)
	if !ok {
		return nil
	}
	canonical, err := canonicalPath(file)
	if err != nil || !within(c.root, canonical) {
		return nil
	}
	logical, err := relativeLogicalPath(c.root, canonical)
	if err != nil {
		return nil
	}
	location, err := domainanalysis.NewLocation(logical, line)
	if err != nil {
		return nil
	}
	return &location
}

func absolutePosition(position string) (string, int, bool) {
	lastColon := strings.LastIndex(position, ":")
	if lastColon < 0 {
		return "", 0, false
	}
	file := position[:lastColon]
	lineText := position[lastColon+1:]
	if previousColon := strings.LastIndex(file, ":"); previousColon >= 0 {
		if _, err := strconv.Atoi(lineText); err == nil {
			if _, err := strconv.Atoi(file[previousColon+1:]); err == nil {
				lineText = file[previousColon+1:]
				file = file[:previousColon]
			}
		}
	}
	line, err := strconv.Atoi(lineText)
	if err != nil || line < 1 || !filepath.IsAbs(file) {
		return "", 0, false
	}
	return filepath.Clean(file), line, true
}
