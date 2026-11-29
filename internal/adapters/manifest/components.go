package manifest

import (
	"fmt"
	"sort"
	"strconv"

	"github.com/soulcodex/valado/internal/domain/policy"
)

func compileComponents(source *sourceDocument, definitions map[string]componentDocument) ([]policy.Component, map[string]policy.Component, *Failure) {
	names := sortedKeys(definitions)
	components := make([]policy.Component, 0, len(names))
	byName := make(map[string]policy.Component, len(names))
	exactImports := make(map[string]string, len(names))

	for _, name := range names {
		definition := definitions[name]
		componentName, err := policy.NewComponentName(name)
		if err != nil {
			return nil, nil, source.failure([]string{"components", name}, "invalid-policy", err.Error(), err)
		}

		var component policy.Component
		if definition.Imports != nil {
			dependency, err := policy.NewDependencyRef(definition.Imports.Exact)
			if err != nil {
				return nil, nil, source.failure([]string{"components", name, "imports", "exact"},
					"invalid-policy", err.Error(), err)
			}
			if previous, duplicate := exactImports[dependency.String()]; duplicate {
				return nil, nil, source.failure([]string{"components", name, "imports", "exact"},
					"duplicate-exact-import",
					fmt.Sprintf("duplicate exact import %q also declared by %q", dependency.String(), previous),
					nil)
			}
			exactImports[dependency.String()] = name
			component, err = policy.NewExactImportComponent(componentName, dependency)
			if err != nil {
				return nil, nil, source.failure([]string{"components", name}, "invalid-policy", err.Error(), err)
			}
		} else {
			selectors := make([]policy.Selector, 0, len(definition.Paths))
			for index, value := range definition.Paths {
				selector, err := policy.ParseSelector(value)
				if err != nil {
					return nil, nil, source.failure([]string{"components", name, "paths", strconv.Itoa(index)},
						"invalid-selector", err.Error(), err)
				}
				selectors = append(selectors, selector)
			}
			component, err = policy.NewPathComponent(componentName, selectors)
			if err != nil {
				return nil, nil, source.failure([]string{"components", name}, "invalid-policy", err.Error(), err)
			}
		}

		components = append(components, component)
		byName[name] = component
	}
	return components, byName, nil
}

func compileCapabilities(source *sourceDocument, definitions map[string]capabilityDocument) ([]policy.Capability, map[string]policy.Capability, *Failure) {
	names := sortedKeys(definitions)
	capabilities := make([]policy.Capability, 0, len(names))
	byName := make(map[string]policy.Capability, len(names))

	for _, name := range names {
		definition := definitions[name]
		capabilityName, err := policy.NewCapabilityName(name)
		if err != nil {
			return nil, nil, source.failure([]string{"capabilities", name}, "invalid-capability", err.Error(), err)
		}
		target, err := policy.NewComponentName(definition.Target)
		if err != nil {
			return nil, nil, source.failure([]string{"capabilities", name, "target"}, "invalid-capability", err.Error(), err)
		}
		packagePath, err := policy.NewDependencyRef(definition.Go.Package)
		if err != nil {
			return nil, nil, source.failure([]string{"capabilities", name, "go", "package"}, "invalid-capability", err.Error(), err)
		}
		capability, err := policy.NewCapability(capabilityName, target, packagePath,
			definition.Go.Functions, definition.Reason, definition.Owner, definition.Reference)
		if err != nil {
			return nil, nil, source.failure([]string{"capabilities", name}, "invalid-capability", err.Error(), err)
		}
		capabilities = append(capabilities, capability)
		byName[name] = capability
	}
	return capabilities, byName, nil
}

func sortedKeys[V any](values map[string]V) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}
