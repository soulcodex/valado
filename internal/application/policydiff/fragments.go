package policydiff

import (
	"crypto/sha256"
	"encoding/hex"

	"github.com/soulcodex/valado/internal/domain/policy"
)

func componentFragment(component policy.SemanticComponent) *ComponentFragment {
	fragment := &ComponentFragment{
		Name:  component.Name,
		Paths: append([]string(nil), component.Paths...),
	}
	if component.Imports != nil {
		fragment.Imports = &ImportFragment{Exact: component.Imports.Exact}
	}
	return fragment
}

func ruleFragment(rule policy.SemanticRule) *RuleFragment {
	return &RuleFragment{
		From:     rule.From,
		Priority: rule.Priority,
		Kind:     rule.Kind,
	}
}

func capabilityFragment(capability policy.SemanticCapability) *CapabilityFragment {
	return &CapabilityFragment{
		Name:          capability.Name,
		Target:        capability.Target,
		Package:       capability.Package,
		Functions:     append([]string(nil), capability.Functions...),
		ReasonHash:    textHash(capability.Reason),
		OwnerHash:     textHash(capability.Owner),
		ReferenceHash: textHash(capability.Reference),
	}
}

func exceptionFragment(exception policy.SemanticException) *ExceptionFragment {
	return &ExceptionFragment{
		ID:            exception.ID,
		Source:        exception.Source,
		Dependency:    exception.Dependency,
		ReasonHash:    textHash(exception.Reason),
		OwnerHash:     textHash(exception.Owner),
		ReferenceHash: textHash(exception.Reference),
		ExpiresOn:     exception.ExpiresOn,
	}
}

func contextsFragment(contexts policy.SemanticContexts) *ContextsFragment {
	values := append([]string(nil), contexts.Values...)
	if values == nil {
		values = []string{}
	}
	return &ContextsFragment{Mode: contexts.Mode, Values: values}
}

func equalComponent(left, right policy.SemanticComponent) bool {
	if left.Name != right.Name || !equalStrings(left.Paths, right.Paths) {
		return false
	}
	if left.Imports == nil || right.Imports == nil {
		return left.Imports == nil && right.Imports == nil
	}
	return left.Imports.Exact == right.Imports.Exact
}

func equalCapability(left, right policy.SemanticCapability) bool {
	return left.Name == right.Name &&
		left.Target == right.Target &&
		left.Package == right.Package &&
		equalStrings(left.Functions, right.Functions) &&
		left.Reason == right.Reason &&
		left.Owner == right.Owner &&
		left.Reference == right.Reference
}

func equalException(left, right policy.SemanticException) bool {
	return left.ID == right.ID &&
		left.Source == right.Source &&
		left.Dependency == right.Dependency &&
		left.Reason == right.Reason &&
		left.Owner == right.Owner &&
		left.Reference == right.Reference &&
		left.ExpiresOn == right.ExpiresOn
}

func equalStrings(left, right []string) bool {
	if len(left) != len(right) {
		return false
	}
	for index := range left {
		if left[index] != right[index] {
			return false
		}
	}
	return true
}

func textHash(value string) string {
	digest := sha256.Sum256([]byte(value))
	return hex.EncodeToString(digest[:])
}
