package policy

import (
	"fmt"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

type DependencyRef struct {
	value string
}

func NewDependencyRef(value string) (DependencyRef, error) {
	if err := validateDependencyRef(value); err != nil {
		return DependencyRef{}, fmt.Errorf("dependency %q: %w", value, err)
	}
	return DependencyRef{value: value}, nil
}

func (r DependencyRef) String() string { return r.value }

func (r DependencyRef) IsZero() bool { return r.value == "" }

func validateDependencyRef(value string) error {
	if value == "" {
		return fmt.Errorf("must not be empty")
	}
	if !utf8.ValidString(value) {
		return fmt.Errorf("must be valid UTF-8")
	}
	if strings.ContainsRune(value, '\\') {
		return fmt.Errorf("must use slash separators")
	}
	if strings.ContainsRune(value, ':') {
		return fmt.Errorf("must not contain a drive or scheme separator")
	}
	if strings.ContainsAny(value, "*?[]{}!") {
		return fmt.Errorf("must be an exact identifier")
	}
	segments := strings.Split(value, "/")
	for _, segment := range segments {
		if segment == "" || segment == "." || segment == ".." {
			return fmt.Errorf("must not contain empty or dot segments")
		}
		for _, char := range segment {
			if char == 0 || unicode.IsSpace(char) || unicode.IsControl(char) {
				return fmt.Errorf("must not contain spaces or control characters")
			}
		}
	}
	return nil
}

type AllowedKind string

const (
	AllowedKindProject         AllowedKind = "project"
	AllowedKindExternal        AllowedKind = "external"
	AllowedKindStandardLibrary AllowedKind = "standard-library"
)

func ParseAllowedKind(value string) (AllowedKind, error) {
	kind := AllowedKind(value)
	switch kind {
	case AllowedKindProject, AllowedKindExternal, AllowedKindStandardLibrary:
		return kind, nil
	default:
		return "", fmt.Errorf("unsupported allowed kind %q", value)
	}
}

type targetRefKind uint8

const (
	componentTarget targetRefKind = iota + 1
	sameTarget
	allFirstPartyTarget
)

type TargetRef struct {
	kind      targetRefKind
	component ComponentName
}

func NewComponentTargetRef(component ComponentName) TargetRef {
	return TargetRef{kind: componentTarget, component: component}
}

func NewSameTargetRef(component ComponentName) TargetRef {
	return TargetRef{kind: sameTarget, component: component}
}

// NewAllFirstPartyTargetRef returns the wildcard target shared by composition
// and technical rules. It expands to declared path components only.
func NewAllFirstPartyTargetRef() TargetRef {
	return TargetRef{kind: allFirstPartyTarget}
}

func (r TargetRef) Component() ComponentName { return r.component }

func (r TargetRef) IsSame() bool { return r.kind == sameTarget }

func (r TargetRef) IsAllFirstParty() bool { return r.kind == allFirstPartyTarget }

func (r TargetRef) IsZero() bool {
	switch r.kind {
	case componentTarget, sameTarget:
		return r.component.IsZero()
	case allFirstPartyTarget:
		return false
	default:
		return true
	}
}

func (r TargetRef) canonicalKey() string {
	switch r.kind {
	case componentTarget:
		return "component:" + r.component.String()
	case sameTarget:
		return "same:" + r.component.String()
	case allFirstPartyTarget:
		return "all-first-party"
	default:
		return "zero"
	}
}

func (r TargetRef) describe() string {
	switch r.kind {
	case componentTarget:
		return r.component.String()
	case sameTarget:
		return "same(" + r.component.String() + ")"
	case allFirstPartyTarget:
		return "*"
	default:
		return "zero"
	}
}

type Allow struct {
	components   []TargetRef
	capabilities []CapabilityName
	kinds        []AllowedKind
}

func NewAllow(components []TargetRef, capabilities []CapabilityName, kinds []AllowedKind) (Allow, error) {
	componentCopy := append([]TargetRef(nil), components...)
	seenComponents := make(map[string]struct{}, len(componentCopy))
	for _, ref := range componentCopy {
		if ref.IsZero() {
			return Allow{}, fmt.Errorf("allowed component must not be zero")
		}
		key := ref.canonicalKey()
		if _, duplicate := seenComponents[key]; duplicate {
			return Allow{}, fmt.Errorf("duplicate allowed target %q", ref.describe())
		}
		seenComponents[key] = struct{}{}
	}
	sort.Slice(componentCopy, func(i, j int) bool {
		return componentCopy[i].canonicalKey() < componentCopy[j].canonicalKey()
	})

	capabilityCopy := append([]CapabilityName(nil), capabilities...)
	seenCapabilities := make(map[string]struct{}, len(capabilityCopy))
	for _, name := range capabilityCopy {
		if name.IsZero() {
			return Allow{}, fmt.Errorf("allowed capability must not be zero")
		}
		if _, duplicate := seenCapabilities[name.String()]; duplicate {
			return Allow{}, fmt.Errorf("duplicate allowed capability %q", name)
		}
		seenCapabilities[name.String()] = struct{}{}
	}
	sort.Slice(capabilityCopy, func(i, j int) bool {
		return capabilityCopy[i].String() < capabilityCopy[j].String()
	})

	kindCopy := append([]AllowedKind(nil), kinds...)
	seenKinds := make(map[AllowedKind]struct{}, len(kindCopy))
	for _, kind := range kindCopy {
		if _, err := ParseAllowedKind(string(kind)); err != nil {
			return Allow{}, err
		}
		if _, duplicate := seenKinds[kind]; duplicate {
			return Allow{}, fmt.Errorf("duplicate allowed kind %q", kind)
		}
		seenKinds[kind] = struct{}{}
	}
	sort.Slice(kindCopy, func(i, j int) bool {
		return kindCopy[i] < kindCopy[j]
	})

	return Allow{
		components:   componentCopy,
		capabilities: capabilityCopy,
		kinds:        kindCopy,
	}, nil
}

func (a Allow) Components() []TargetRef {
	return append([]TargetRef(nil), a.components...)
}

func (a Allow) Capabilities() []CapabilityName {
	return append([]CapabilityName(nil), a.capabilities...)
}

func (a Allow) Kinds() []AllowedKind {
	return append([]AllowedKind(nil), a.kinds...)
}
