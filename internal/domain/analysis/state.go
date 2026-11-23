package analysis

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/soulcodex/valado/internal/domain/policy"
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

type AdapterIdentity struct {
	id      string
	version string
}

func NewAdapterIdentity(id, version string) (AdapterIdentity, error) {
	if err := validateKebab(id); err != nil {
		return AdapterIdentity{}, fmt.Errorf("adapter id %q: %w", id, err)
	}
	if len(version) < 2 || version[0] != 'v' {
		return AdapterIdentity{}, fmt.Errorf("adapter version %q must be v followed by digits", version)
	}
	for _, char := range version[1:] {
		if char < '0' || char > '9' {
			return AdapterIdentity{}, fmt.Errorf("adapter version %q must be v followed by digits", version)
		}
	}
	return AdapterIdentity{id: id, version: version}, nil
}

func (a AdapterIdentity) ID() string { return a.id }

func (a AdapterIdentity) Version() string { return a.version }

func (a AdapterIdentity) IsZero() bool { return a.id == "" && a.version == "" }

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

type CapabilityRequest struct {
	name      policy.CapabilityName
	target    policy.ComponentName
	pkg       policy.DependencyRef
	functions []string
}

func NewCapabilityRequest(
	name policy.CapabilityName,
	target policy.ComponentName,
	pkg policy.DependencyRef,
	functions []string,
) (CapabilityRequest, error) {
	if name.IsZero() {
		return CapabilityRequest{}, fmt.Errorf("capability request name must not be zero")
	}
	if target.IsZero() {
		return CapabilityRequest{}, fmt.Errorf("capability request target must not be zero")
	}
	if pkg.IsZero() {
		return CapabilityRequest{}, fmt.Errorf("capability request package must not be zero")
	}
	if len(functions) == 0 {
		return CapabilityRequest{}, fmt.Errorf("capability request %q must name at least one function", name)
	}
	return CapabilityRequest{
		name:      name,
		target:    target,
		pkg:       pkg,
		functions: append([]string(nil), functions...),
	}, nil
}

func (r CapabilityRequest) Name() policy.CapabilityName { return r.name }

func (r CapabilityRequest) Target() policy.ComponentName { return r.target }

func (r CapabilityRequest) Package() policy.DependencyRef { return r.pkg }

func (r CapabilityRequest) Functions() []string {
	return append([]string(nil), r.functions...)
}

type AnalysisRequest struct {
	target       policy.RepositoryTarget
	policyHash   policy.PolicyHash
	capabilities []CapabilityRequest
}

func NewAnalysisRequest(
	target policy.RepositoryTarget,
	policyHash policy.PolicyHash,
	capabilities []CapabilityRequest,
) (AnalysisRequest, error) {
	if target.IsZero() {
		return AnalysisRequest{}, fmt.Errorf("analysis target must not be zero")
	}
	if policyHash.IsZero() {
		return AnalysisRequest{}, fmt.Errorf("analysis policy hash must not be zero")
	}
	return AnalysisRequest{
		target:       target,
		policyHash:   policyHash,
		capabilities: append([]CapabilityRequest(nil), capabilities...),
	}, nil
}

func (r AnalysisRequest) Target() policy.RepositoryTarget { return r.target }

func (r AnalysisRequest) PolicyHash() policy.PolicyHash { return r.policyHash }

func (r AnalysisRequest) Capabilities() []CapabilityRequest {
	return append([]CapabilityRequest(nil), r.capabilities...)
}
