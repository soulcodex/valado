package policydiff

// CloneChanges returns independent copies of changes, their fragments and nested slices.
func CloneChanges(changes []Change) []Change {
	cloned := make([]Change, 0, len(changes))
	for _, change := range changes {
		entry := change
		entry.Before = cloneFragment(change.Before)
		entry.After = cloneFragment(change.After)
		cloned = append(cloned, entry)
	}
	return cloned
}

func cloneFragment(fragment *Fragment) *Fragment {
	if fragment == nil {
		return nil
	}
	cloned := *fragment
	if fragment.Component != nil {
		component := *fragment.Component
		component.Paths = append([]string(nil), fragment.Component.Paths...)
		if fragment.Component.Imports != nil {
			exact := *fragment.Component.Imports
			component.Imports = &exact
		}
		cloned.Component = &component
	}
	if fragment.Rule != nil {
		rule := *fragment.Rule
		cloned.Rule = &rule
	}
	if fragment.AllowEntry != nil {
		allowEntry := *fragment.AllowEntry
		if fragment.AllowEntry.Target != nil {
			target := *fragment.AllowEntry.Target
			allowEntry.Target = &target
		}
		cloned.AllowEntry = &allowEntry
	}
	if fragment.Capability != nil {
		capability := *fragment.Capability
		capability.Functions = append([]string(nil), fragment.Capability.Functions...)
		cloned.Capability = &capability
	}
	if fragment.Exception != nil {
		exception := *fragment.Exception
		cloned.Exception = &exception
	}
	if fragment.Contexts != nil {
		contexts := *fragment.Contexts
		contexts.Values = append([]string(nil), fragment.Contexts.Values...)
		cloned.Contexts = &contexts
	}
	if fragment.Limits != nil {
		limits := *fragment.Limits
		cloned.Limits = &limits
	}
	return &cloned
}

func cloneFindings(findings []Finding) []Finding {
	cloned := make([]Finding, 0, len(findings))
	for _, finding := range findings {
		entry := finding
		if finding.Location != nil {
			location := *finding.Location
			entry.Location = &location
		}
		cloned = append(cloned, entry)
	}
	return cloned
}
