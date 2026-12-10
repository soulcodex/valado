package changeguard

import (
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"path"
	"regexp"
	"strings"
)

const defaultPolicyPath = "valado.yaml"

var goVersionPattern = regexp.MustCompile(`^go1\.[0-9]+\.[0-9]+$`)

type RequestInput struct {
	Root      string
	Base      string
	Candidate string
	Staged    bool
	Config    string
	Controls  []string
	Expected  ExpectedContext
}

type Request struct {
	input      RequestInput
	policyPath string
}

func NewRequest(input RequestInput) (Request, error) {
	if input.Base == "" || !fullLowerHex(input.Base) {
		return Request{}, fmt.Errorf("%w: base revision must be a full lowercase hexadecimal object id", ErrInvalidInvocation)
	}
	if input.Staged && input.Candidate != "" {
		return Request{}, fmt.Errorf("%w: staged and candidate are mutually exclusive", ErrInvalidInvocation)
	}
	if !input.Staged && (input.Candidate == "" || !fullLowerHex(input.Candidate)) {
		return Request{}, fmt.Errorf("%w: candidate revision must be a full lowercase hexadecimal object id", ErrInvalidInvocation)
	}
	if input.Config != "" {
		if _, ok := safeRelativePath(input.Config); !ok {
			return Request{}, fmt.Errorf("%w: config must be a safe repository-relative path", ErrInvalidInvocation)
		}
	}
	selectedPolicy := policyPath(input.Config)
	for _, control := range input.Controls {
		if _, ok := safeRelativePath(control); !ok {
			return Request{}, fmt.Errorf("%w: control must be a safe repository-relative path", ErrInvalidInvocation)
		}
		if control == selectedPolicy {
			return Request{}, fmt.Errorf("%w: configured policy cannot also be a trusted control", ErrInvalidInvocation)
		}
	}
	if err := validateExpectedContext(input.Expected); err != nil {
		return Request{}, err
	}
	input.Controls = append([]string{}, input.Controls...)
	return Request{input: input, policyPath: selectedPolicy}, nil
}

func (r Request) Root() string { return r.input.Root }

func (r Request) Base() string { return r.input.Base }

func (r Request) Candidate() string { return r.input.Candidate }

func (r Request) Staged() bool { return r.input.Staged }

func (r Request) Config() string { return r.input.Config }

func (r Request) Controls() []string { return append([]string{}, r.input.Controls...) }

func (r Request) Expected() ExpectedContext { return r.input.Expected }

func (r Request) PolicyPath() string { return r.policyPath }

func validateExpectedContext(expected ExpectedContext) error {
	switch expected.Language() {
	case ContextLanguageGo:
		context, _ := expected.Go()
		if !goVersionPattern.MatchString(context.GoVersion) {
			return fmt.Errorf("%w: expected go version is invalid", ErrInvalidInvocation)
		}
		if !safeIdentifier(context.GOOS) || !safeIdentifier(context.GOARCH) {
			return fmt.Errorf("%w: expected goos and goarch are invalid", ErrInvalidInvocation)
		}
	case ContextLanguageTypeScript:
	default:
		return fmt.Errorf("%w: expected context is not set", ErrInvalidInvocation)
	}
	return nil
}

func policyPath(config string) string {
	if config == "" {
		return defaultPolicyPath
	}
	return config
}

func fullLowerHex(value string) bool {
	if len(value) != hex.EncodedLen(sha1.Size) && len(value) != hex.EncodedLen(sha256.Size) {
		return false
	}
	for _, character := range value {
		if (character < '0' || character > '9') && (character < 'a' || character > 'f') {
			return false
		}
	}
	return true
}

func safeIdentifier(value string) bool {
	if value == "" {
		return false
	}
	for _, character := range value {
		if (character < 'a' || character > 'z') && (character < '0' || character > '9') {
			return false
		}
	}
	return true
}

func safeRelativePath(value string) (string, bool) {
	if value == "" || strings.ContainsAny(value, "\x00\r\n\t\\") || path.IsAbs(value) {
		return "", false
	}
	cleaned := path.Clean(value)
	if cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../") {
		return "", false
	}
	if cleaned != value {
		return "", false
	}
	for _, segment := range strings.Split(cleaned, "/") {
		if segment == "" || segment == "." || segment == ".." || segment == ".git" {
			return "", false
		}
	}
	return cleaned, true
}
