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

// SemanticPolicy is the canonical semantic projection that owns the policy
// hash. Every field that participates in evaluation and hashing appears here
// exactly once.
type SemanticPolicy struct {
	APIVersion   string               `json:"apiVersion"`
	Components   []SemanticComponent  `json:"components"`
	Rules        []SemanticRule       `json:"rules"`
	Capabilities []SemanticCapability `json:"capabilities"`
	Exceptions   []SemanticException  `json:"exceptions"`
	Contexts     SemanticContexts     `json:"contexts"`
	Limits       SemanticLimits       `json:"limits"`
}

type SemanticComponent struct {
	Name    string          `json:"name"`
	Paths   []string        `json:"paths,omitempty"`
	Imports *SemanticImport `json:"imports,omitempty"`
}

type SemanticImport struct {
	Exact string `json:"exact"`
}

type SemanticRule struct {
	ID       string        `json:"id"`
	From     string        `json:"from"`
	Priority int           `json:"priority"`
	Kind     string        `json:"kind"`
	Allow    SemanticAllow `json:"allow"`
}

type SemanticAllow struct {
	Components   []SemanticTarget `json:"components"`
	Capabilities []string         `json:"capabilities"`
	Kinds        []string         `json:"kinds"`
}

type SemanticTarget struct {
	Same          string `json:"same,omitempty"`
	Component     string `json:"component,omitempty"`
	AllFirstParty bool   `json:"allFirstParty,omitempty"`
}

type SemanticCapability struct {
	Name      string   `json:"name"`
	Target    string   `json:"target"`
	Package   string   `json:"package"`
	Functions []string `json:"functions"`
	Reason    string   `json:"reason"`
	Owner     string   `json:"owner"`
	Reference string   `json:"reference"`
}

type SemanticException struct {
	ID         string `json:"id"`
	Source     string `json:"source"`
	Dependency string `json:"dependency"`
	Reason     string `json:"reason"`
	Owner      string `json:"owner"`
	Reference  string `json:"reference"`
	ExpiresOn  string `json:"expiresOn"`
}

type SemanticContexts struct {
	Mode   string   `json:"mode"`
	Values []string `json:"values,omitempty"`
}

type SemanticLimits struct {
	MaxFindings int `json:"maxFindings"`
}

// Semantic returns a fresh canonical projection of the immutable plan. The
// projection is the sole owner of policy semantics, so hashing and comparison
// cannot drift.
func (p PolicyPlan) Semantic() SemanticPolicy {
	semantic := SemanticPolicy{
		APIVersion:   APIVersion,
		Components:   make([]SemanticComponent, 0, len(p.components)),
		Rules:        make([]SemanticRule, 0, len(p.rules)),
		Capabilities: make([]SemanticCapability, 0, len(p.capabilities)),
		Exceptions:   make([]SemanticException, 0, len(p.exceptions)),
		Contexts:     SemanticContexts{Mode: "inferred"},
		Limits:       SemanticLimits{MaxFindings: p.limits.MaxFindings()},
	}

	for _, component := range p.components {
		entry := SemanticComponent{Name: component.Name().String()}
		if exactImport, ok := component.ExactImport(); ok {
			entry.Imports = &SemanticImport{Exact: exactImport.String()}
		} else {
			entry.Paths = make([]string, 0, len(component.selectors))
			for _, selector := range component.selectors {
				entry.Paths = append(entry.Paths, selector.String())
			}
		}
		semantic.Components = append(semantic.Components, entry)
	}

	for _, rule := range p.rules {
		allow := SemanticAllow{
			Components:   make([]SemanticTarget, 0, len(rule.allow.components)),
			Capabilities: make([]string, 0, len(rule.allow.capabilities)),
			Kinds:        make([]string, 0, len(rule.allow.kinds)),
		}
		for _, target := range rule.allow.components {
			switch {
			case target.IsAllFirstParty():
				allow.Components = append(allow.Components, SemanticTarget{AllFirstParty: true})
			case target.IsSame():
				allow.Components = append(allow.Components, SemanticTarget{Same: target.Component().String()})
			default:
				allow.Components = append(allow.Components, SemanticTarget{Component: target.Component().String()})
			}
		}
		for _, capability := range rule.allow.capabilities {
			allow.Capabilities = append(allow.Capabilities, capability.String())
		}
		for _, kind := range rule.allow.kinds {
			allow.Kinds = append(allow.Kinds, string(kind))
		}
		semantic.Rules = append(semantic.Rules, SemanticRule{
			ID:       rule.id.String(),
			From:     rule.from.String(),
			Priority: rule.priority,
			Kind:     rule.kind.String(),
			Allow:    allow,
		})
	}

	for _, capability := range p.capabilities {
		semantic.Capabilities = append(semantic.Capabilities, SemanticCapability{
			Name:      capability.name.String(),
			Target:    capability.target.String(),
			Package:   capability.packagePath.String(),
			Functions: capability.Functions(),
			Reason:    capability.reason,
			Owner:     capability.owner,
			Reference: capability.reference,
		})
	}

	for _, exception := range p.exceptions {
		semantic.Exceptions = append(semantic.Exceptions, SemanticException{
			ID:         exception.id.String(),
			Source:     exception.source.String(),
			Dependency: exception.dependency.String(),
			Reason:     exception.reason,
			Owner:      exception.owner,
			Reference:  exception.reference,
			ExpiresOn:  exception.expiresOn,
		})
	}

	if p.contexts.IsDeclared() {
		semantic.Contexts.Mode = "declared"
		semantic.Contexts.Values = make([]string, 0, len(p.contexts.values))
		for _, value := range p.contexts.values {
			semantic.Contexts.Values = append(semantic.Contexts.Values, value.String())
		}
	}

	return semantic
}

func hashPolicy(plan PolicyPlan) (PolicyHash, error) {
	encoded, err := json.Marshal(plan.Semantic())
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
