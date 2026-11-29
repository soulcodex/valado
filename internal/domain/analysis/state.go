package analysis

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

type ResultState string

const (
	StatePass          ResultState = "pass"
	StateViolation     ResultState = "violation"
	StateIncomplete    ResultState = "incomplete"
	StateInvalidPolicy ResultState = "invalid-policy"
)

func ParseResultState(value string) (ResultState, error) {
	state := ResultState(value)
	switch state {
	case StatePass, StateViolation, StateIncomplete, StateInvalidPolicy:
		return state, nil
	default:
		return "", fmt.Errorf("unsupported result state %q", value)
	}
}

func (s ResultState) String() string { return string(s) }

func (s ResultState) IsNonPass() bool {
	return s == StateViolation || s == StateIncomplete || s == StateInvalidPolicy
}

type Code struct {
	value string
}

func NewCode(value string) (Code, error) {
	if err := validateKebab(value); err != nil {
		return Code{}, fmt.Errorf("code %q: %w", value, err)
	}
	return Code{value: value}, nil
}

func (c Code) String() string { return c.value }

func (c Code) IsZero() bool { return c.value == "" }

type Message struct {
	value string
}

func NewMessage(value string) (Message, error) {
	if value == "" {
		return Message{}, fmt.Errorf("message must not be empty")
	}
	if !utf8.ValidString(value) {
		return Message{}, fmt.Errorf("message must be valid UTF-8")
	}
	if strings.ContainsRune(value, '\\') {
		return Message{}, fmt.Errorf("message must not contain path separators")
	}
	for _, char := range value {
		if char == 0 || unicode.IsControl(char) {
			return Message{}, fmt.Errorf("message must not contain control characters")
		}
	}
	if containsAbsolutePath(value) {
		return Message{}, fmt.Errorf("message must not contain an absolute path")
	}
	return Message{value: value}, nil
}

func (m Message) String() string { return m.value }

func (m Message) IsZero() bool { return m.value == "" }

func containsAbsolutePath(value string) bool {
	for index := range value {
		if index != 0 {
			previous, _ := utf8.DecodeLastRuneInString(value[:index])
			if !isPathDelimiter(previous) {
				continue
			}
		}
		if containsAbsolutePathAt(value, index) {
			return true
		}
	}
	return false
}

func isPathDelimiter(char rune) bool {
	return unicode.IsSpace(char) || strings.ContainsRune("\"'`()[]{}<>=,:;|", char)
}

func containsAbsolutePathAt(value string, start int) bool {
	rest := value[start:]
	lowerRest := strings.ToLower(rest)
	if strings.HasPrefix(lowerRest, "file:") {
		afterScheme := rest[len("file:"):]
		if strings.HasPrefix(afterScheme, "/") || hasDriveAbsolutePrefix(afterScheme) {
			return true
		}
	}
	if strings.HasPrefix(rest, "~/") || hasDriveAbsolutePrefix(rest) {
		return true
	}
	if !strings.HasPrefix(rest, "/") {
		return false
	}
	if start >= 1 && value[start-1] == ':' {
		if scheme := uriSchemeBefore(value, start-1); strings.EqualFold(scheme, "file") {
			return true
		}
	}
	if strings.HasPrefix(rest, "//") && start >= 2 && value[start-1] == ':' &&
		uriSchemeBefore(value, start-1) != "" {
		return false
	}
	return true
}

func uriSchemeBefore(value string, colon int) string {
	index := colon - 1
	for index >= 0 && isURISchemeChar(value[index]) {
		index--
	}
	if index == colon-1 {
		return ""
	}
	scheme := value[index+1 : colon]
	if !isASCIIAlpha(scheme[0]) {
		return ""
	}
	return scheme
}

func isURISchemeChar(char byte) bool {
	return isASCIIAlpha(char) || (char >= '0' && char <= '9') || char == '+' || char == '-' || char == '.'
}

func isASCIIAlpha(char byte) bool {
	return (char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z')
}

func hasDriveAbsolutePrefix(value string) bool {
	return len(value) >= 3 && value[1] == ':' && (value[2] == '/' || value[2] == '\\') &&
		((value[0] >= 'a' && value[0] <= 'z') || (value[0] >= 'A' && value[0] <= 'Z'))
}

func validateKebab(value string) error {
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
