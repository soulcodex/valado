package goadapter

import (
	"path/filepath"

	"golang.org/x/tools/go/packages"
)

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
