package policy

import (
	"fmt"
	"path"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

type LogicalPath struct {
	value string
}

func NewLogicalPath(value string) (LogicalPath, error) {
	if err := validateLogicalValue(value); err != nil {
		return LogicalPath{}, fmt.Errorf("logical path %q: %w", value, err)
	}
	return LogicalPath{value: value}, nil
}

// NewRootLogicalPath returns the selected repository root as a logical unit or
// project target. It is not an ordinary file path, and NewLogicalPath rejects
// the same spelling so a file location cannot collide with it.
func NewRootLogicalPath() LogicalPath { return LogicalPath{value: "."} }

func (p LogicalPath) String() string { return p.value }

func (p LogicalPath) IsZero() bool { return p.value == "" }

func (p LogicalPath) IsRoot() bool { return p.value == "." }

func (p LogicalPath) Segments() []string {
	if p.value == "" || p.IsRoot() {
		return nil
	}
	return strings.Split(p.value, "/")
}

func validateLogicalValue(value string) error {
	if value == "" {
		return fmt.Errorf("must not be empty")
	}
	if !utf8.ValidString(value) {
		return fmt.Errorf("must be valid UTF-8")
	}
	if !norm.NFC.IsNormalString(value) {
		return fmt.Errorf("must be NFC")
	}
	if strings.ContainsAny(value, "\\") {
		return fmt.Errorf("must use slash separators")
	}
	if path.IsAbs(value) || hasDrivePrefix(value) {
		return fmt.Errorf("must be repository-relative")
	}
	for _, char := range value {
		if char == 0 || unicode.IsControl(char) {
			return fmt.Errorf("must not contain control characters")
		}
	}
	segments := strings.Split(value, "/")
	for _, segment := range segments {
		if segment == "" {
			return fmt.Errorf("must not contain empty segments")
		}
		if segment == "." || segment == ".." {
			return fmt.Errorf("must not contain dot segments")
		}
	}
	return nil
}

func hasDrivePrefix(value string) bool {
	return len(value) >= 2 && value[1] == ':' &&
		((value[0] >= 'a' && value[0] <= 'z') || (value[0] >= 'A' && value[0] <= 'Z'))
}
