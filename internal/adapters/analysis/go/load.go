package goadapter

import (
	"bytes"
	"context"
	"fmt"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"golang.org/x/tools/go/packages"

	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	"github.com/soulcodex/valado/internal/domain/policy"
)

type sourceImport struct {
	path     string
	location policy.LogicalPath
	line     int
}

type parsedSource struct {
	imports []sourceImport
	ok      bool
}

type edgeEvidence struct {
	sourceUnit policy.LogicalPath
	dependency domainanalysis.Dependency
	targetUnit policy.LogicalPath
	location   policy.LogicalPath
	line       int
}

type streamEvidence struct {
	units              []policy.LogicalPath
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

type collector struct {
	root               string
	toolchainSource    string
	units              map[string]policy.LogicalPath
	edges              map[edgeKey]edgeEvidence
	capabilityPackages map[string]domainanalysis.CapabilityPackage
	capabilityUses     map[string]domainanalysis.CapabilityUse
	issues             map[string]issue
	parsed             map[string]parsedSource
}

func buildPatterns(root string, moduleRoots []string) ([]string, error) {
	patterns := make(map[string]bool)
	for _, moduleRoot := range moduleRoots {
		if !lexicalWithin(root, moduleRoot) {
			return nil, fmt.Errorf("module root is outside the repository root")
		}
		relative, err := filepath.Rel(root, moduleRoot)
		if err != nil {
			return nil, fmt.Errorf("resolve module pattern: %w", err)
		}
		pattern := "./..."
		if relative != "." {
			pattern = "./" + filepath.ToSlash(relative) + "/..."
		}
		patterns[pattern] = true
	}
	if len(patterns) == 0 {
		return nil, fmt.Errorf("no module roots were resolved")
	}
	result := make([]string, 0, len(patterns))
	for pattern := range patterns {
		result = append(result, pattern)
	}
	sort.Strings(result)
	return result, nil
}

func toolchainSourceRoot(ctx context.Context, root, gowork string) (string, error) {
	command := exec.CommandContext(ctx, "go", "env", "GOROOT")
	command.Dir = root
	command.Env = hermeticEnvironment(gowork)
	var stdout bytes.Buffer
	command.Stdout = &stdout
	if err := command.Run(); err != nil {
		return "", fmt.Errorf("run go env GOROOT: %w", err)
	}
	value := strings.TrimSpace(stdout.String())
	if value == "" {
		return "", fmt.Errorf("go env GOROOT returned no path")
	}
	goroot, err := canonicalPath(value)
	if err != nil {
		return "", fmt.Errorf("canonicalize GOROOT: %w", err)
	}
	source := filepath.Join(goroot, "src")
	info, err := os.Stat(source)
	if err != nil {
		return "", fmt.Errorf("locate toolchain source: %w", err)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("toolchain source is not a directory")
	}
	return source, nil
}

func loadPackages(
	ctx context.Context,
	root string,
	gowork string,
	patterns []string,
) ([]*packages.Package, error) {
	config := &packages.Config{
		Mode: packages.NeedName |
			packages.NeedFiles |
			packages.NeedCompiledGoFiles |
			packages.NeedImports |
			packages.NeedDeps |
			packages.NeedModule |
			packages.NeedForTest,
		Context:    ctx,
		Dir:        root,
		Env:        hermeticEnvironment(gowork),
		BuildFlags: []string{"-mod=readonly"},
		Tests:      true,
	}
	// Source locations come from parsing each repository GoFiles entry. Loading
	// dependency syntax or type information here would analyze third-party code
	// that direct import evidence does not require.
	return packages.Load(config, patterns...)
}

func resolveIdentity(pkg *packages.Package) (packageIdentity, error) {
	identity := packageIdentity{path: pkg.PkgPath}
	if pkg.Dir != "" {
		identity.lexicalDirectory = filepath.Clean(pkg.Dir)
		directory, err := canonicalPath(pkg.Dir)
		if err != nil {
			return packageIdentity{}, err
		}
		identity.directory = directory
	}
	if pkg.Module == nil {
		return identity, nil
	}
	identity.modulePath = pkg.Module.Path
	identity.moduleMain = pkg.Module.Main
	identity.moduleErr = pkg.Module.Error != nil
	if pkg.Module.Main && pkg.Module.Dir != "" {
		moduleDirectory, err := canonicalPath(pkg.Module.Dir)
		if err != nil {
			return packageIdentity{}, err
		}
		identity.moduleDir = moduleDirectory
	}
	if pkg.Module.Replace != nil {
		identity.replaceErr = pkg.Module.Replace.Error != nil
		if pkg.Module.Replace.Version == "" {
			identity.replaceLocal = true
			if pkg.Module.Replace.Dir != "" {
				replaceDirectory, err := canonicalPath(pkg.Module.Replace.Dir)
				if err != nil {
					return packageIdentity{}, err
				}
				identity.replaceDir = replaceDirectory
			}
		}
	}
	return identity, nil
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
		units:              make(map[string]policy.LogicalPath),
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

func (c *collector) addUnit(unit policy.LogicalPath) {
	c.units[unit.String()] = unit
}

func (c *collector) addEdge(
	sourceUnit policy.LogicalPath,
	dependency domainanalysis.Dependency,
	targetUnit policy.LogicalPath,
	location policy.LogicalPath,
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

func (c *collector) addPackageImports(pkg *packages.Package, unit policy.LogicalPath) {
	for _, file := range pkg.GoFiles {
		parsed, ok := c.parseFile(file)
		if !ok {
			continue
		}
		for _, imported := range parsed {
			c.addImport(pkg, unit, imported)
		}
	}
}

func (c *collector) parseFile(file string) ([]sourceImport, bool) {
	canonical, err := canonicalPath(file)
	if err != nil {
		c.addIssue(codeSourceUnresolvable, messageSourceUnresolvable, nil)
		return nil, false
	}
	if parsed, exists := c.parsed[canonical]; exists {
		return parsed.imports, parsed.ok
	}
	if !within(c.root, canonical) {
		c.addIssue(codeSourceOutsideRoot, messageSourceOutsideRoot, nil)
		c.parsed[canonical] = parsedSource{}
		return nil, false
	}
	logical, err := relativeLogicalPath(c.root, canonical)
	if err != nil {
		c.addIssue(codeSourceUnresolvable, messageSourceUnresolvable, nil)
		c.parsed[canonical] = parsedSource{}
		return nil, false
	}
	files := token.NewFileSet()
	syntax, err := parser.ParseFile(files, canonical, nil, parser.ImportsOnly)
	if err != nil {
		location, locationErr := domainanalysis.NewLocation(logical, 1)
		if locationErr == nil {
			c.addIssue(codeSourceParseFailed, messageSourceParseFailed, &location)
		} else {
			c.addIssue(codeSourceParseFailed, messageSourceParseFailed, nil)
		}
		c.parsed[canonical] = parsedSource{}
		return nil, false
	}
	imports := make([]sourceImport, 0, len(syntax.Imports))
	for _, spec := range syntax.Imports {
		path, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			location, locationErr := domainanalysis.NewLocation(logical, 1)
			if locationErr == nil {
				c.addIssue(codeSourceParseFailed, messageSourceParseFailed, &location)
			} else {
				c.addIssue(codeSourceParseFailed, messageSourceParseFailed, nil)
			}
			continue
		}
		line := files.Position(spec.Pos()).Line
		if line < 1 {
			line = 1
		}
		imports = append(imports, sourceImport{path: path, location: logical, line: line})
	}
	c.parsed[canonical] = parsedSource{imports: imports, ok: true}
	return imports, true
}

func (c *collector) addImport(pkg *packages.Package, unit policy.LogicalPath, imported sourceImport) {
	location, err := domainanalysis.NewLocation(imported.location, imported.line)
	if err != nil {
		return
	}
	if imported.path == "C" {
		c.addIssue(codeCgoImportNotSupported, messageCgoImportNotSupported, &location)
		return
	}
	dependencyPackage, ok := pkg.Imports[imported.path]
	if !ok || dependencyPackage == nil || len(dependencyPackage.Errors) != 0 {
		c.addIssue(codeImportUnresolved, messageImportUnresolved, &location)
		return
	}
	identity, err := resolveIdentity(dependencyPackage)
	if err != nil {
		c.addIssue(codeImportUnresolved, messageImportUnresolved, &location)
		return
	}
	dependency, err := classifyIdentity(identity, c.root, c.toolchainSource)
	if err != nil {
		c.addIssue(codeImportUnresolved, messageImportUnresolved, &location)
		return
	}
	var targetUnit policy.LogicalPath
	if dependency.Kind() == domainanalysis.DependencyProject {
		targetUnit, err = relativeLogicalPath(c.root, identity.directory)
		if err != nil {
			c.addIssue(codeDependencyTargetUnrepresentable, messageDependencyTargetUnrepresentable, &location)
			return
		}
	}
	c.addEdge(unit, dependency, targetUnit, imported.location, imported.line)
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

func (c *collector) evidence() streamEvidence {
	units := make([]policy.LogicalPath, 0, len(c.units))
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
