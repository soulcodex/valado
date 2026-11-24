package goadapter

import (
	"context"
	"go/ast"
	"go/token"
	"go/types"
	"sort"
	"strconv"

	"golang.org/x/tools/go/packages"

	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	"github.com/soulcodex/valado/internal/domain/policy"
)

type capabilityCandidate struct {
	pkg        *packages.Package
	dependency domainanalysis.Dependency
	targetUnit policy.LogicalPath
	production bool
}

func loadCapabilityPackages(
	ctx context.Context,
	root string,
	gowork string,
	patterns []string,
	packagePaths []string,
) ([]*packages.Package, error) {
	loadPatterns := append([]string(nil), patterns...)
	seen := make(map[string]struct{}, len(patterns)+len(packagePaths))
	for _, pattern := range patterns {
		seen[pattern] = struct{}{}
	}
	for _, packagePath := range packagePaths {
		if _, exists := seen[packagePath]; exists {
			continue
		}
		seen[packagePath] = struct{}{}
		loadPatterns = append(loadPatterns, packagePath)
	}
	config := &packages.Config{
		Mode:       packages.LoadSyntax | packages.NeedModule | packages.NeedForTest,
		Context:    ctx,
		Dir:        root,
		Env:        hermeticEnvironment(gowork),
		BuildFlags: []string{"-mod=readonly"},
		Tests:      true,
	}
	return packages.Load(config, loadPatterns...)
}

// absentCapabilityPackage reports a declared package that the selected build
// context cannot provide at all. Other load failures remain diagnostics.
func absentCapabilityPackage(pkg *packages.Package) bool {
	if pkg.Dir != "" || len(pkg.GoFiles) != 0 || len(pkg.Errors) == 0 {
		return false
	}
	for _, packageError := range pkg.Errors {
		if packageError.Kind != packages.ListError {
			return false
		}
	}
	return true
}

func capabilityPackagePaths(requests []domainanalysis.CapabilityRequest) []string {
	paths := make([]string, 0, len(requests))
	seen := make(map[string]struct{}, len(requests))
	for _, request := range requests {
		packagePath := request.Package().String()
		if _, exists := seen[packagePath]; exists {
			continue
		}
		seen[packagePath] = struct{}{}
		paths = append(paths, packagePath)
	}
	return paths
}

func (c *collector) addCapabilityEvidence(
	ctx context.Context,
	roots []*packages.Package,
	requests []domainanalysis.CapabilityRequest,
) {
	declared := make(map[string]map[string]struct{}, len(requests))
	for _, request := range requests {
		packagePath := request.Package().String()
		if declared[packagePath] == nil {
			declared[packagePath] = make(map[string]struct{})
		}
		for _, function := range request.Functions() {
			declared[packagePath][function] = struct{}{}
		}
	}
	if len(declared) == 0 {
		return
	}

	sorted := sortedPackages(roots)
	candidates := make(map[string]*capabilityCandidate)
	for _, pkg := range sorted {
		if err := ctx.Err(); err != nil {
			return
		}
		if syntheticTestBinary(pkg) {
			continue
		}
		_, declaredPackage := declared[pkg.PkgPath]
		if declaredPackage && absentCapabilityPackage(pkg) {
			continue
		}
		c.addPackageErrors(pkg)
		if !declaredPackage {
			continue
		}
		identity, err := resolveIdentity(pkg)
		if err != nil {
			if pkg.Dir != "" && lexicalWithin(c.root, pkg.Dir) {
				c.addIssue(codeSourceUnresolvable, messageSourceUnresolvable, nil)
			}
			continue
		}
		dependency, err := classifyIdentity(identity, c.root, c.toolchainSource)
		if err != nil {
			c.addIssue(codeFirstPartyPackageIncomplete, messageFirstPartyPackageIncomplete, nil)
			continue
		}
		var targetUnit policy.LogicalPath
		if dependency.Kind() == domainanalysis.DependencyProject {
			targetUnit, err = relativeLogicalPath(c.root, identity.directory)
			if err != nil {
				c.addIssue(codeSourceUnitUnrepresentable, messageSourceUnitUnrepresentable, nil)
				continue
			}
		}
		key := pkg.PkgPath + "\x00" + identity.directory
		production := pkg.ForTest == ""
		existing, seen := candidates[key]
		if !seen || (production && !existing.production) {
			candidates[key] = &capabilityCandidate{
				pkg:        pkg,
				dependency: dependency,
				targetUnit: targetUnit,
				production: production,
			}
		}
	}

	candidateKeys := make([]string, 0, len(candidates))
	for key := range candidates {
		candidateKeys = append(candidateKeys, key)
	}
	sort.Strings(candidateKeys)
	for _, key := range candidateKeys {
		candidate := candidates[key]
		members, ok := capabilityMembers(candidate.pkg, declared[candidate.pkg.PkgPath])
		if !ok {
			c.addIssue(codePackageTypeCheckFailed, messagePackageTypeCheckFailed, nil)
			continue
		}
		packagePath, err := policy.NewDependencyRef(candidate.pkg.PkgPath)
		if err != nil {
			continue
		}
		capabilityPackage, err := domainanalysis.NewCapabilityPackage(
			packagePath,
			candidate.dependency,
			candidate.targetUnit,
			members,
		)
		if err != nil {
			c.addIssue(codePackageLoadFailed, messagePackageLoadFailed, nil)
			continue
		}
		key := capabilityPackage.Package().String() + "\x00" +
			capabilityPackage.Dependency().Kind().String() + "\x00" +
			candidate.targetUnit.String()
		c.capabilityPackages[key] = capabilityPackage
	}

	for _, pkg := range sorted {
		if err := ctx.Err(); err != nil {
			return
		}
		if syntheticTestBinary(pkg) {
			continue
		}
		if pkg.Types == nil || pkg.TypesInfo == nil || pkg.Fset == nil {
			continue
		}
		identity, err := resolveIdentity(pkg)
		if err != nil || identity.directory == "" || !within(c.root, identity.directory) {
			continue
		}
		if !importsDeclaredPackage(pkg, declared) {
			continue
		}
		unit, err := relativeLogicalPath(c.root, identity.directory)
		if err != nil {
			continue
		}
		for _, file := range pkg.Syntax {
			c.addCapabilityFileUses(pkg, unit, file, declared)
		}
	}
}

func sortedPackages(roots []*packages.Package) []*packages.Package {
	all := append([]*packages.Package(nil), roots...)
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
	return all
}

func capabilityMembers(
	pkg *packages.Package,
	functions map[string]struct{},
) ([]domainanalysis.CapabilityMember, bool) {
	if pkg.Types == nil {
		return nil, false
	}
	scope := pkg.Types.Scope()
	if scope == nil {
		return nil, false
	}
	names := make([]string, 0, len(functions))
	for name := range functions {
		names = append(names, name)
	}
	sort.Strings(names)
	members := make([]domainanalysis.CapabilityMember, 0, len(names))
	for _, name := range names {
		object := scope.Lookup(name)
		if object == nil {
			continue
		}
		if object.Pkg() == nil || object.Pkg().Path() != pkg.PkgPath {
			continue
		}
		member, err := domainanalysis.NewCapabilityMember(name, capabilityObjectKind(object))
		if err != nil {
			return nil, false
		}
		members = append(members, member)
	}
	return members, true
}

func capabilityObjectKind(object types.Object) domainanalysis.CapabilityObjectKind {
	switch value := object.(type) {
	case *types.Func:
		if signature, ok := value.Type().(*types.Signature); ok && signature.Recv() == nil {
			return domainanalysis.CapabilityObjectFunction
		}
		return domainanalysis.CapabilityObjectMethod
	case *types.TypeName:
		return domainanalysis.CapabilityObjectType
	case *types.Var:
		return domainanalysis.CapabilityObjectVariable
	case *types.Const:
		return domainanalysis.CapabilityObjectConstant
	default:
		return domainanalysis.CapabilityObjectOther
	}
}

func importsDeclaredPackage(pkg *packages.Package, declared map[string]map[string]struct{}) bool {
	for imported := range pkg.Imports {
		if _, ok := declared[imported]; ok {
			return true
		}
	}
	return false
}

func (c *collector) addCapabilityFileUses(
	pkg *packages.Package,
	unit policy.LogicalPath,
	file *ast.File,
	declared map[string]map[string]struct{},
) {
	for _, spec := range file.Imports {
		if spec.Name == nil || spec.Name.Name != "_" {
			continue
		}
		packagePath, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			continue
		}
		if _, ok := declared[packagePath]; !ok {
			continue
		}
		c.addCapabilityUseAt(
			pkg,
			unit,
			spec.Pos(),
			packagePath,
			"_",
			domainanalysis.CapabilityObjectPackage,
		)
	}
	ast.Inspect(file, func(node ast.Node) bool {
		identifier, ok := node.(*ast.Ident)
		if !ok {
			return true
		}
		object := pkg.TypesInfo.Uses[identifier]
		if object == nil || object.Pkg() == nil {
			return true
		}
		if _, ok := declared[object.Pkg().Path()]; !ok {
			return true
		}
		c.addCapabilityUseAt(
			pkg,
			unit,
			identifier.Pos(),
			object.Pkg().Path(),
			object.Name(),
			capabilityObjectKind(object),
		)
		return true
	})
}

func (c *collector) addCapabilityUseAt(
	pkg *packages.Package,
	unit policy.LogicalPath,
	position token.Pos,
	packagePath string,
	name string,
	kind domainanalysis.CapabilityObjectKind,
) {
	absolute := pkg.Fset.Position(position)
	if absolute.Line < 1 {
		return
	}
	file, err := canonicalPath(absolute.Filename)
	if err != nil || !within(c.root, file) {
		return
	}
	logical, err := relativeLogicalPath(c.root, file)
	if err != nil {
		return
	}
	location, err := domainanalysis.NewLocation(logical, absolute.Line)
	if err != nil {
		return
	}
	dependency, err := policy.NewDependencyRef(packagePath)
	if err != nil {
		return
	}
	capabilityUse, err := domainanalysis.NewCapabilityUse(unit, dependency, location, name, kind)
	if err != nil {
		return
	}
	key := unit.String() + "\x00" + dependency.String() + "\x00" + name + "\x00" + kind.String()
	existing, seen := c.capabilityUses[key]
	if !seen || capabilityUseLess(capabilityUse, existing) {
		c.capabilityUses[key] = capabilityUse
	}
}

func capabilityUseLess(left, right domainanalysis.CapabilityUse) bool {
	if left.Location().Path().String() != right.Location().Path().String() {
		return left.Location().Path().String() < right.Location().Path().String()
	}
	return left.Location().Line() < right.Location().Line()
}
