package policydiff

import domainpolicy "github.com/soulcodex/valado/internal/domain/policy"

func compareCapabilities(base, candidate []domainpolicy.SemanticCapability) []Change {
	baseByName := make(map[string]domainpolicy.SemanticCapability, len(base))
	for _, capability := range base {
		baseByName[capability.Name] = capability
	}
	candidateByName := make(map[string]domainpolicy.SemanticCapability, len(candidate))
	for _, capability := range candidate {
		candidateByName[capability.Name] = capability
	}
	changes := make([]Change, 0)
	for name, before := range baseByName {
		after, exists := candidateByName[name]
		if !exists {
			changes = append(changes, Change{
				Action:   ActionRemoved,
				Entity:   EntityCapability,
				Identity: name,
				Before:   &Fragment{Capability: capabilityFragment(before)},
			})
			continue
		}
		if !equalCapability(before, after) {
			changes = append(changes, Change{
				Action:   ActionChanged,
				Entity:   EntityCapability,
				Identity: name,
				Before:   &Fragment{Capability: capabilityFragment(before)},
				After:    &Fragment{Capability: capabilityFragment(after)},
			})
		}
	}
	for name, after := range candidateByName {
		if _, exists := baseByName[name]; !exists {
			changes = append(changes, Change{
				Action:   ActionAdded,
				Entity:   EntityCapability,
				Identity: name,
				After:    &Fragment{Capability: capabilityFragment(after)},
			})
		}
	}
	return changes
}

func compareExceptions(base, candidate []domainpolicy.SemanticException) []Change {
	baseByID := make(map[string]domainpolicy.SemanticException, len(base))
	for _, exception := range base {
		baseByID[exception.ID] = exception
	}
	candidateByID := make(map[string]domainpolicy.SemanticException, len(candidate))
	for _, exception := range candidate {
		candidateByID[exception.ID] = exception
	}
	changes := make([]Change, 0)
	for id, before := range baseByID {
		after, exists := candidateByID[id]
		if !exists {
			changes = append(changes, Change{
				Action:   ActionRemoved,
				Entity:   EntityException,
				Identity: id,
				Before:   &Fragment{Exception: exceptionFragment(before)},
			})
			continue
		}
		if !equalException(before, after) {
			changes = append(changes, Change{
				Action:   ActionChanged,
				Entity:   EntityException,
				Identity: id,
				Before:   &Fragment{Exception: exceptionFragment(before)},
				After:    &Fragment{Exception: exceptionFragment(after)},
			})
		}
	}
	for id, after := range candidateByID {
		if _, exists := baseByID[id]; !exists {
			changes = append(changes, Change{
				Action:   ActionAdded,
				Entity:   EntityException,
				Identity: id,
				After:    &Fragment{Exception: exceptionFragment(after)},
			})
		}
	}
	return changes
}
