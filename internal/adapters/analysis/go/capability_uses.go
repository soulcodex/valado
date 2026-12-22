package goadapter

import (
	"go/ast"
	"go/token"
	"strconv"

	"golang.org/x/tools/go/packages"

	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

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
	unit domainpolicy.LogicalPath,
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
	unit domainpolicy.LogicalPath,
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
	dependency, err := domainpolicy.NewDependencyRef(packagePath)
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
