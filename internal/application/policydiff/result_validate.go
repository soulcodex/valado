package policydiff

import (
	"fmt"
	"sort"

	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
)

func validateChanges(changes []Change) error {
	for _, change := range changes {
		switch change.Action {
		case ActionAdded, ActionRemoved, ActionChanged:
		default:
			return fmt.Errorf("unsupported change action %q", change.Action)
		}
		if change.Identity == "" {
			return fmt.Errorf("change identity must not be empty")
		}
		if err := validateFragment(change.Entity, change.Before); err != nil {
			return fmt.Errorf("change %q before: %w", change.Identity, err)
		}
		if err := validateFragment(change.Entity, change.After); err != nil {
			return fmt.Errorf("change %q after: %w", change.Identity, err)
		}
		switch change.Action {
		case ActionAdded:
			if change.Before != nil || change.After == nil {
				return fmt.Errorf("added change %q must carry only an after fragment", change.Identity)
			}
		case ActionRemoved:
			if change.Before == nil || change.After != nil {
				return fmt.Errorf("removed change %q must carry only a before fragment", change.Identity)
			}
		case ActionChanged:
			if change.Before == nil || change.After == nil {
				return fmt.Errorf("changed change %q must carry before and after fragments", change.Identity)
			}
		}
	}
	return nil
}

func validateFragment(entity EntityType, fragment *Fragment) error {
	if fragment == nil {
		return nil
	}
	fields := 0
	if fragment.Component != nil {
		fields++
	}
	if fragment.Rule != nil {
		fields++
	}
	if fragment.AllowEntry != nil {
		fields++
	}
	if fragment.Capability != nil {
		fields++
	}
	if fragment.Exception != nil {
		fields++
	}
	if fragment.Contexts != nil {
		fields++
	}
	if fragment.Limits != nil {
		fields++
	}
	if fields != 1 || !fragmentMatchesEntity(entity, fragment) {
		return fmt.Errorf("fragment does not match entity %q", entity)
	}
	return nil
}

func fragmentMatchesEntity(entity EntityType, fragment *Fragment) bool {
	switch entity {
	case EntityComponent:
		return fragment.Component != nil
	case EntityRule:
		return fragment.Rule != nil
	case EntityAllowEntry:
		return fragment.AllowEntry != nil
	case EntityCapability:
		return fragment.Capability != nil
	case EntityException:
		return fragment.Exception != nil
	case EntityContexts:
		return fragment.Contexts != nil
	case EntityLimits:
		return fragment.Limits != nil
	default:
		return false
	}
}

func validateFindings(findings []Finding) error {
	for _, finding := range findings {
		if finding.Side != SideBase && finding.Side != SideCandidate {
			return fmt.Errorf("unsupported finding side %q", finding.Side)
		}
		if finding.State != domainanalysis.StateIncomplete &&
			finding.State != domainanalysis.StateInvalidPolicy {
			return fmt.Errorf("policy diff finding state %q is not supported", finding.State)
		}
		if finding.Code.IsZero() || finding.Message.IsZero() {
			return fmt.Errorf("policy diff finding must carry a code and message")
		}
		if finding.Location != nil && finding.Location.Path.IsZero() {
			return fmt.Errorf("policy diff finding location must carry a path")
		}
	}
	sort.Slice(findings, func(i, j int) bool {
		return findingLess(findings[i], findings[j])
	})
	return nil
}
