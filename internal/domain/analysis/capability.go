package analysis

import (
	"fmt"
	"sort"
	"unicode"
	"unicode/utf8"

	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

// CapabilityObjectKind classifies one resolved Go object referenced through a
// capability package. Only package-level functions can satisfy a capability.
type CapabilityObjectKind string

const (
	CapabilityObjectFunction CapabilityObjectKind = "function"
	CapabilityObjectMethod   CapabilityObjectKind = "method"
	CapabilityObjectType     CapabilityObjectKind = "type"
	CapabilityObjectVariable CapabilityObjectKind = "variable"
	CapabilityObjectConstant CapabilityObjectKind = "constant"
	CapabilityObjectPackage  CapabilityObjectKind = "package"
	CapabilityObjectOther    CapabilityObjectKind = "other"
)

func ParseCapabilityObjectKind(value string) (CapabilityObjectKind, error) {
	kind := CapabilityObjectKind(value)
	switch kind {
	case CapabilityObjectFunction, CapabilityObjectMethod, CapabilityObjectType,
		CapabilityObjectVariable, CapabilityObjectConstant, CapabilityObjectPackage,
		CapabilityObjectOther:
		return kind, nil
	default:
		return "", fmt.Errorf("unsupported capability object kind %q", value)
	}
}

func (k CapabilityObjectKind) String() string { return string(k) }

type CapabilityMember struct {
	name string
	kind CapabilityObjectKind
}

func NewCapabilityMember(name string, kind CapabilityObjectKind) (CapabilityMember, error) {
	if err := validateCapabilityObjectName(name); err != nil {
		return CapabilityMember{}, fmt.Errorf("capability member: %w", err)
	}
	if kind == CapabilityObjectPackage {
		return CapabilityMember{}, fmt.Errorf("capability member %q must not be a package", name)
	}
	if _, err := ParseCapabilityObjectKind(kind.String()); err != nil {
		return CapabilityMember{}, err
	}
	return CapabilityMember{name: name, kind: kind}, nil
}

func (m CapabilityMember) Name() string { return m.name }

func (m CapabilityMember) Kind() CapabilityObjectKind { return m.kind }

// CapabilityPackage carries one resolved selected package identity and the
// declared member objects that exist in it.
type CapabilityPackage struct {
	packagePath domainpolicy.DependencyRef
	dependency  Dependency
	targetUnit  domainpolicy.LogicalPath
	members     []CapabilityMember
}

func NewCapabilityPackage(
	packagePath domainpolicy.DependencyRef,
	dependency Dependency,
	targetUnit domainpolicy.LogicalPath,
	members []CapabilityMember,
) (CapabilityPackage, error) {
	if packagePath.IsZero() {
		return CapabilityPackage{}, fmt.Errorf("capability package path must not be zero")
	}
	if dependency.IsZero() {
		return CapabilityPackage{}, fmt.Errorf("capability package dependency must not be zero")
	}
	if dependency.ID().String() != packagePath.String() {
		return CapabilityPackage{}, fmt.Errorf("capability package path %q does not match dependency %q", packagePath, dependency.ID())
	}
	if dependency.Kind() == DependencyProject && targetUnit.IsZero() {
		return CapabilityPackage{}, fmt.Errorf("capability project package must have a target unit")
	}
	if dependency.Kind() != DependencyProject && !targetUnit.IsZero() {
		return CapabilityPackage{}, fmt.Errorf("only capability project packages may carry a target unit")
	}
	copied := append([]CapabilityMember(nil), members...)
	sort.Slice(copied, func(i, j int) bool {
		if copied[i].name != copied[j].name {
			return copied[i].name < copied[j].name
		}
		return copied[i].kind.String() < copied[j].kind.String()
	})
	seen := make(map[string]struct{}, len(copied))
	for _, member := range copied {
		if member.name == "" {
			return CapabilityPackage{}, fmt.Errorf("capability package contains a zero member")
		}
		if _, duplicate := seen[member.name]; duplicate {
			return CapabilityPackage{}, fmt.Errorf("capability package contains duplicate member %q", member.name)
		}
		seen[member.name] = struct{}{}
	}
	return CapabilityPackage{
		packagePath: packagePath,
		dependency:  dependency,
		targetUnit:  targetUnit,
		members:     copied,
	}, nil
}

func (p CapabilityPackage) Package() domainpolicy.DependencyRef { return p.packagePath }

func (p CapabilityPackage) Dependency() Dependency { return p.dependency }

func (p CapabilityPackage) TargetUnit() (domainpolicy.LogicalPath, bool) {
	if p.targetUnit.IsZero() {
		return domainpolicy.LogicalPath{}, false
	}
	return p.targetUnit, true
}

func (p CapabilityPackage) Members() []CapabilityMember {
	return append([]CapabilityMember(nil), p.members...)
}

func (p CapabilityPackage) Member(name string) (CapabilityMember, bool) {
	for _, member := range p.members {
		if member.name == name {
			return member, true
		}
	}
	return CapabilityMember{}, false
}

func (p CapabilityPackage) IsZero() bool { return p.packagePath.IsZero() }

// CapabilityUse is one direct reference from a source unit to an object
// declared by a capability package.
type CapabilityUse struct {
	sourceUnit  domainpolicy.LogicalPath
	packagePath domainpolicy.DependencyRef
	location    Location
	name        string
	kind        CapabilityObjectKind
}

func NewCapabilityUse(
	sourceUnit domainpolicy.LogicalPath,
	packagePath domainpolicy.DependencyRef,
	location Location,
	name string,
	kind CapabilityObjectKind,
) (CapabilityUse, error) {
	if sourceUnit.IsZero() {
		return CapabilityUse{}, fmt.Errorf("capability use source unit must not be zero")
	}
	if packagePath.IsZero() {
		return CapabilityUse{}, fmt.Errorf("capability use package must not be zero")
	}
	if location.IsZero() {
		return CapabilityUse{}, fmt.Errorf("capability use location must not be zero")
	}
	if err := validateCapabilityObjectName(name); err != nil {
		return CapabilityUse{}, fmt.Errorf("capability use: %w", err)
	}
	if _, err := ParseCapabilityObjectKind(kind.String()); err != nil {
		return CapabilityUse{}, err
	}
	return CapabilityUse{
		sourceUnit:  sourceUnit,
		packagePath: packagePath,
		location:    location,
		name:        name,
		kind:        kind,
	}, nil
}

func (u CapabilityUse) SourceUnit() domainpolicy.LogicalPath { return u.sourceUnit }

func (u CapabilityUse) Package() domainpolicy.DependencyRef { return u.packagePath }

func (u CapabilityUse) Location() Location { return u.location }

func (u CapabilityUse) Name() string { return u.name }

func (u CapabilityUse) Kind() CapabilityObjectKind { return u.kind }

func (u CapabilityUse) IsZero() bool { return u.sourceUnit.IsZero() }

func validateCapabilityObjectName(value string) error {
	if value == "" {
		return fmt.Errorf("object name must not be empty")
	}
	if !utf8.ValidString(value) {
		return fmt.Errorf("object name must be valid UTF-8")
	}
	first := true
	for _, char := range value {
		if char == 0 || unicode.IsSpace(char) || unicode.IsControl(char) {
			return fmt.Errorf("object name must not contain spaces or control characters")
		}
		if first {
			if !unicode.IsLetter(char) && char != '_' {
				return fmt.Errorf("object name must be a Go identifier")
			}
			first = false
			continue
		}
		if !unicode.IsLetter(char) && !unicode.IsDigit(char) && char != '_' {
			return fmt.Errorf("object name must be a Go identifier")
		}
	}
	return nil
}

// CapabilityIssueKind identifies one definite capability policy mismatch.
type CapabilityIssueKind uint8

const (
	CapabilityIssuePackageMissing CapabilityIssueKind = iota + 1
	CapabilityIssuePackageAmbiguous
	CapabilityIssueTargetMismatch
	CapabilityIssueMemberMissing
	CapabilityIssueMemberNotFunction
)

type CapabilityIssue struct {
	capability domainpolicy.Capability
	kind       CapabilityIssueKind
	member     string
}

func (i CapabilityIssue) Capability() domainpolicy.Capability { return i.capability }

func (i CapabilityIssue) Kind() CapabilityIssueKind { return i.kind }

func (i CapabilityIssue) Member() string { return i.member }
