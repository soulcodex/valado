package policy

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

const APIVersion = "valado.soulcodex.link/v1alpha1"

type ComponentName struct {
	value string
}

func NewComponentName(value string) (ComponentName, error) {
	if err := validateKebabName(value); err != nil {
		return ComponentName{}, fmt.Errorf("component name %q: %w", value, err)
	}
	return ComponentName{value: value}, nil
}

func (n ComponentName) String() string { return n.value }

func (n ComponentName) IsZero() bool { return n.value == "" }

type RuleID struct {
	value string
}

func NewRuleID(value string) (RuleID, error) {
	if err := validateKebabName(value); err != nil {
		return RuleID{}, fmt.Errorf("rule id %q: %w", value, err)
	}
	return RuleID{value: value}, nil
}

func (id RuleID) String() string { return id.value }

func (id RuleID) IsZero() bool { return id.value == "" }

type CapabilityName struct {
	value string
}

func NewCapabilityName(value string) (CapabilityName, error) {
	if err := validateKebabName(value); err != nil {
		return CapabilityName{}, fmt.Errorf("capability name %q: %w", value, err)
	}
	return CapabilityName{value: value}, nil
}

func (n CapabilityName) String() string { return n.value }

func (n CapabilityName) IsZero() bool { return n.value == "" }

type ContextName struct {
	value string
}

func NewContextName(value string) (ContextName, error) {
	if err := validateKebabName(value); err != nil {
		return ContextName{}, fmt.Errorf("context name %q: %w", value, err)
	}
	return ContextName{value: value}, nil
}

func (n ContextName) String() string { return n.value }

func (n ContextName) IsZero() bool { return n.value == "" }

// ContextValue is one observed logical-path segment captured by a {context}
// selector. It preserves the observed value and is not restricted to the
// lower-kebab declaration grammar.
type ContextValue struct {
	value string
}

func NewContextValue(value string) (ContextValue, error) {
	if value == "" {
		return ContextValue{}, fmt.Errorf("context value must not be empty")
	}
	if !utf8.ValidString(value) {
		return ContextValue{}, fmt.Errorf("context value must be valid UTF-8")
	}
	if !norm.NFC.IsNormalString(value) {
		return ContextValue{}, fmt.Errorf("context value must be NFC")
	}
	if strings.ContainsAny(value, "/\\") {
		return ContextValue{}, fmt.Errorf("context value must be one logical-path segment")
	}
	if value == "." || value == ".." {
		return ContextValue{}, fmt.Errorf("context value must not be a dot segment")
	}
	for _, char := range value {
		if char == 0 || unicode.IsControl(char) {
			return ContextValue{}, fmt.Errorf("context value must not contain control characters")
		}
	}
	return ContextValue{value: value}, nil
}

func (v ContextValue) String() string { return v.value }

func (v ContextValue) IsZero() bool { return v.value == "" }

type ExceptionID struct {
	value string
}

func NewExceptionID(value string) (ExceptionID, error) {
	if err := validateKebabName(value); err != nil {
		return ExceptionID{}, fmt.Errorf("exception id %q: %w", value, err)
	}
	return ExceptionID{value: value}, nil
}

func (id ExceptionID) String() string { return id.value }

func (id ExceptionID) IsZero() bool { return id.value == "" }

func validateKebabName(value string) error {
	if value == "" {
		return fmt.Errorf("must not be empty")
	}
	previousDash := true
	for index, char := range value {
		switch {
		case char >= 'a' && char <= 'z':
			previousDash = false
		case char >= '0' && char <= '9':
			if previousDash {
				return fmt.Errorf("must start a segment with a letter")
			}
		case char == '-':
			if previousDash {
				return fmt.Errorf("must not contain consecutive or leading hyphens")
			}
			previousDash = true
		default:
			return fmt.Errorf("must be lower-kebab ASCII")
		}
		if index == 0 && previousDash {
			return fmt.Errorf("must start with a letter")
		}
	}
	if previousDash {
		return fmt.Errorf("must not end with a hyphen")
	}
	return nil
}

func validateText(label, value string) error {
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("%s must not be empty", label)
	}
	if !utf8.ValidString(value) {
		return fmt.Errorf("%s must be valid UTF-8", label)
	}
	if !norm.NFC.IsNormalString(value) {
		return fmt.Errorf("%s must be NFC", label)
	}
	for _, char := range value {
		if char == 0 || (char < 0x20 && char != '\t') || char == 0x7f {
			return fmt.Errorf("%s must not contain control characters", label)
		}
	}
	return nil
}
