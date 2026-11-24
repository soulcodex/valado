package policy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"

	"github.com/gowebpki/jcs"
)

type PolicyHash struct {
	value string
}

func (h PolicyHash) String() string { return h.value }

func (h PolicyHash) IsZero() bool { return h.value == "" }

type canonicalPolicy struct {
	APIVersion   string                `json:"apiVersion"`
	Components   []canonicalComponent  `json:"components"`
	Rules        []canonicalRule       `json:"rules"`
	Capabilities []canonicalCapability `json:"capabilities"`
	Exceptions   []canonicalException  `json:"exceptions"`
	Contexts     canonicalContexts     `json:"contexts"`
	Limits       canonicalLimits       `json:"limits"`
}

type canonicalComponent struct {
	Name    string           `json:"name"`
	Paths   []string         `json:"paths,omitempty"`
	Imports *canonicalImport `json:"imports,omitempty"`
}

type canonicalImport struct {
	Exact string `json:"exact"`
}

type canonicalRule struct {
	ID       string         `json:"id"`
	From     string         `json:"from"`
	Priority int            `json:"priority"`
	Kind     string         `json:"kind"`
	Allow    canonicalAllow `json:"allow"`
}

type canonicalAllow struct {
	Components   []canonicalTarget `json:"components"`
	Capabilities []string          `json:"capabilities"`
	Kinds        []string          `json:"kinds"`
}

type canonicalTarget struct {
	Same          string `json:"same,omitempty"`
	Component     string `json:"component,omitempty"`
	AllFirstParty bool   `json:"allFirstParty,omitempty"`
}

type canonicalCapability struct {
	Name      string   `json:"name"`
	Target    string   `json:"target"`
	Package   string   `json:"package"`
	Functions []string `json:"functions"`
	Reason    string   `json:"reason"`
	Owner     string   `json:"owner"`
	Reference string   `json:"reference"`
}

type canonicalException struct {
	ID         string `json:"id"`
	Source     string `json:"source"`
	Dependency string `json:"dependency"`
	Reason     string `json:"reason"`
	Owner      string `json:"owner"`
	Reference  string `json:"reference"`
	ExpiresOn  string `json:"expiresOn"`
}

type canonicalContexts struct {
	Mode   string   `json:"mode"`
	Values []string `json:"values,omitempty"`
}

type canonicalLimits struct {
	MaxFindings int `json:"maxFindings"`
}

func hashPolicy(plan PolicyPlan) (PolicyHash, error) {
	canonical := canonicalPolicy{
		APIVersion:   APIVersion,
		Components:   make([]canonicalComponent, 0, len(plan.components)),
		Rules:        make([]canonicalRule, 0, len(plan.rules)),
		Capabilities: make([]canonicalCapability, 0, len(plan.capabilities)),
		Exceptions:   make([]canonicalException, 0, len(plan.exceptions)),
		Contexts:     canonicalContexts{Mode: "inferred"},
		Limits:       canonicalLimits{MaxFindings: plan.limits.MaxFindings()},
	}

	for _, component := range plan.components {
		entry := canonicalComponent{Name: component.Name().String()}
		if exactImport, ok := component.ExactImport(); ok {
			entry.Imports = &canonicalImport{Exact: exactImport.String()}
		} else {
			entry.Paths = make([]string, 0, len(component.selectors))
			for _, selector := range component.selectors {
				entry.Paths = append(entry.Paths, selector.String())
			}
		}
		canonical.Components = append(canonical.Components, entry)
	}

	for _, rule := range plan.rules {
		allow := canonicalAllow{
			Components:   make([]canonicalTarget, 0, len(rule.allow.components)),
			Capabilities: make([]string, 0, len(rule.allow.capabilities)),
			Kinds:        make([]string, 0, len(rule.allow.kinds)),
		}
		for _, target := range rule.allow.components {
			switch {
			case target.IsAllFirstParty():
				allow.Components = append(allow.Components, canonicalTarget{AllFirstParty: true})
			case target.IsSame():
				allow.Components = append(allow.Components, canonicalTarget{Same: target.Component().String()})
			default:
				allow.Components = append(allow.Components, canonicalTarget{Component: target.Component().String()})
			}
		}
		for _, capability := range rule.allow.capabilities {
			allow.Capabilities = append(allow.Capabilities, capability.String())
		}
		for _, kind := range rule.allow.kinds {
			allow.Kinds = append(allow.Kinds, string(kind))
		}
		canonical.Rules = append(canonical.Rules, canonicalRule{
			ID:       rule.id.String(),
			From:     rule.from.String(),
			Priority: rule.priority,
			Kind:     rule.kind.String(),
			Allow:    allow,
		})
	}

	for _, capability := range plan.capabilities {
		canonical.Capabilities = append(canonical.Capabilities, canonicalCapability{
			Name:      capability.name.String(),
			Target:    capability.target.String(),
			Package:   capability.packagePath.String(),
			Functions: capability.Functions(),
			Reason:    capability.reason,
			Owner:     capability.owner,
			Reference: capability.reference,
		})
	}

	for _, exception := range plan.exceptions {
		canonical.Exceptions = append(canonical.Exceptions, canonicalException{
			ID:         exception.id.String(),
			Source:     exception.source.String(),
			Dependency: exception.dependency.String(),
			Reason:     exception.reason,
			Owner:      exception.owner,
			Reference:  exception.reference,
			ExpiresOn:  exception.expiresOn,
		})
	}

	if plan.contexts.IsDeclared() {
		canonical.Contexts.Mode = "declared"
		canonical.Contexts.Values = make([]string, 0, len(plan.contexts.values))
		for _, value := range plan.contexts.values {
			canonical.Contexts.Values = append(canonical.Contexts.Values, value.String())
		}
	}

	encoded, err := json.Marshal(canonical)
	if err != nil {
		return PolicyHash{}, fmt.Errorf("marshal canonical policy: %w", err)
	}
	canonicalJSON, err := jcs.Transform(encoded)
	if err != nil {
		return PolicyHash{}, fmt.Errorf("canonicalize policy: %w", err)
	}
	digest := sha256.Sum256(canonicalJSON)
	return PolicyHash{value: hex.EncodeToString(digest[:])}, nil
}
