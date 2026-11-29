package analysis

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

type DependencyKind string

const (
	DependencyProject         DependencyKind = "project"
	DependencyExternal        DependencyKind = "external"
	DependencyStandardLibrary DependencyKind = "standard-library"
)

func ParseDependencyKind(value string) (DependencyKind, error) {
	kind := DependencyKind(value)
	switch kind {
	case DependencyProject, DependencyExternal, DependencyStandardLibrary:
		return kind, nil
	default:
		return "", fmt.Errorf("unsupported dependency kind %q", value)
	}
}

func (k DependencyKind) String() string { return string(k) }

type DependencyID struct {
	value string
}

func NewDependencyID(value string) (DependencyID, error) {
	if err := validateDependencyID(value); err != nil {
		return DependencyID{}, fmt.Errorf("dependency id %q: %w", value, err)
	}
	return DependencyID{value: value}, nil
}

func (id DependencyID) String() string { return id.value }

func (id DependencyID) IsZero() bool { return id.value == "" }

func validateDependencyID(value string) error {
	if value == "" {
		return fmt.Errorf("must not be empty")
	}
	if !utf8.ValidString(value) {
		return fmt.Errorf("must be valid UTF-8")
	}
	if strings.ContainsAny(value, "\\:") {
		return fmt.Errorf("must use canonical slash separators")
	}
	if strings.ContainsAny(value, "*?[]{}!") {
		return fmt.Errorf("must be an exact identifier")
	}
	for _, segment := range strings.Split(value, "/") {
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

type Dependency struct {
	id   DependencyID
	kind DependencyKind
}

func NewDependency(id DependencyID, kind DependencyKind) (Dependency, error) {
	if id.IsZero() {
		return Dependency{}, fmt.Errorf("dependency id must not be zero")
	}
	if _, err := ParseDependencyKind(kind.String()); err != nil {
		return Dependency{}, err
	}
	return Dependency{id: id, kind: kind}, nil
}

func (d Dependency) ID() DependencyID { return d.id }

func (d Dependency) Kind() DependencyKind { return d.kind }

func (d Dependency) IsZero() bool { return d.id.IsZero() }
