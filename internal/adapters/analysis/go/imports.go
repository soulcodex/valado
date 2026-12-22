package goadapter

import (
	"go/parser"
	"go/token"
	"strconv"

	"golang.org/x/tools/go/packages"

	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

type sourceImport struct {
	path     string
	location domainpolicy.LogicalPath
	line     int
}

type parsedSource struct {
	imports []sourceImport
	ok      bool
}

func (c *collector) addPackageImports(pkg *packages.Package, unit domainpolicy.LogicalPath) {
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

func (c *collector) addImport(pkg *packages.Package, unit domainpolicy.LogicalPath, imported sourceImport) {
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
	var targetUnit domainpolicy.LogicalPath
	if dependency.Kind() == domainanalysis.DependencyProject {
		targetUnit, err = relativeLogicalPath(c.root, identity.directory)
		if err != nil {
			c.addIssue(codeDependencyTargetUnrepresentable, messageDependencyTargetUnrepresentable, &location)
			return
		}
	}
	c.addEdge(unit, dependency, targetUnit, imported.location, imported.line)
}
