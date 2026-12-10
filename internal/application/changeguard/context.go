package changeguard

import (
	"fmt"
	"slices"
	"strings"
)

// TypeScriptAdapterIdentity is the fixed released TypeScript adapter identity.
const (
	TypeScriptAdapterIdentity = "typescript/v1"
	TypeScriptProtocol        = "valado-typescript-facts/v1"
	TypeScriptProfile         = "oxc-static-v1"
)

type ContextLanguage string

const (
	ContextLanguageGo         ContextLanguage = "go"
	ContextLanguageTypeScript ContextLanguage = "typescript"
)

type GoContext struct {
	GoVersion string
	GOOS      string
	GOARCH    string
	CGO       bool
}

type TypeScriptContext struct {
	Protocol         string
	Profile          string
	Projects         []string
	BuildID          string
	LockSHA256       string
	Target           string
	ExecutableSHA256 string
}

// ExpectedContext is one closed language-specific trusted expectation.
type ExpectedContext struct {
	language  ContextLanguage
	goContext GoContext
	tsContext TypeScriptContext
}

func NewGoExpectedContext(context GoContext) ExpectedContext {
	return ExpectedContext{language: ContextLanguageGo, goContext: context}
}

func NewTypeScriptExpectedContext(context TypeScriptContext) (ExpectedContext, error) {
	if err := validateTypeScriptContext(context); err != nil {
		return ExpectedContext{}, err
	}
	context.Projects = append([]string{}, context.Projects...)
	return ExpectedContext{language: ContextLanguageTypeScript, tsContext: context}, nil
}

func (c ExpectedContext) Language() ContextLanguage { return c.language }

func (c ExpectedContext) IsZero() bool { return c.language == "" }

func (c ExpectedContext) Go() (GoContext, bool) {
	return c.goContext, c.language == ContextLanguageGo
}

func (c ExpectedContext) TypeScript() (TypeScriptContext, bool) {
	context := c.tsContext
	context.Projects = append([]string{}, context.Projects...)
	return context, c.language == ContextLanguageTypeScript
}

func (c ExpectedContext) Equal(other ExpectedContext) bool {
	if c.language != other.language {
		return false
	}
	if c.language == ContextLanguageGo {
		return c.goContext == other.goContext
	}
	if c.language != ContextLanguageTypeScript {
		return true
	}
	return typeScriptContextsEqual(c.tsContext, other.tsContext)
}

// TypeScriptSnapshotObservation is the immutable digest summary of one exact
// TypeScript snapshot. Digests are computed over already validated facts.
type TypeScriptSnapshotObservation struct {
	ConfigurationDigest   string
	RequiredSourceDigest  string
	ResolutionInputDigest string
}

type TypeScriptObservation struct {
	Protocol         string
	Profile          string
	Projects         []string
	BuildID          string
	LockSHA256       string
	Target           string
	ExecutableSHA256 string
	Baseline         TypeScriptSnapshotObservation
	Candidate        TypeScriptSnapshotObservation
}

// ObservedContext is one closed language-specific observation.
type ObservedContext struct {
	language  ContextLanguage
	goContext GoContext
	tsContext TypeScriptObservation
}

func NewGoObservedContext(context GoContext) ObservedContext {
	return ObservedContext{language: ContextLanguageGo, goContext: context}
}

func NewTypeScriptObservedContext(observation TypeScriptObservation) (ObservedContext, error) {
	if err := validateTypeScriptObservation(observation); err != nil {
		return ObservedContext{}, err
	}
	observation.Projects = append([]string{}, observation.Projects...)
	return ObservedContext{language: ContextLanguageTypeScript, tsContext: observation}, nil
}

func (o ObservedContext) Language() ContextLanguage { return o.language }

func (o ObservedContext) Go() (GoContext, bool) {
	return o.goContext, o.language == ContextLanguageGo
}

func (o ObservedContext) TypeScript() (TypeScriptObservation, bool) {
	observation := o.tsContext
	observation.Projects = append([]string{}, observation.Projects...)
	return observation, o.language == ContextLanguageTypeScript
}

// Verify compares stable compatibility and selection. Per-snapshot digests are
// operation evidence, not part of stable expected-context equality.
func (o ObservedContext) Verify(expected ExpectedContext) bool {
	if o.language == "" || o.language != expected.language {
		return false
	}
	if o.language == ContextLanguageGo {
		return o.goContext == expected.goContext
	}
	expectedTS, expectedOK := expected.TypeScript()
	observedTS, observedOK := o.TypeScript()
	if !expectedOK || !observedOK {
		return false
	}
	if observedTS.Protocol != expectedTS.Protocol ||
		observedTS.Profile != expectedTS.Profile ||
		observedTS.LockSHA256 != expectedTS.LockSHA256 ||
		observedTS.Target != expectedTS.Target ||
		observedTS.ExecutableSHA256 != expectedTS.ExecutableSHA256 ||
		!slices.Equal(observedTS.Projects, expectedTS.Projects) {
		return false
	}
	return expectedTS.BuildID == "" || observedTS.BuildID == expectedTS.BuildID
}

// Expected derives the closed trusted expectation for an observed context.
func (o ObservedContext) Expected() ExpectedContext {
	switch o.language {
	case ContextLanguageGo:
		return NewGoExpectedContext(o.goContext)
	case ContextLanguageTypeScript:
		expected, err := NewTypeScriptExpectedContext(TypeScriptContext{
			Protocol:         o.tsContext.Protocol,
			Profile:          o.tsContext.Profile,
			Projects:         o.tsContext.Projects,
			BuildID:          o.tsContext.BuildID,
			LockSHA256:       o.tsContext.LockSHA256,
			Target:           o.tsContext.Target,
			ExecutableSHA256: o.tsContext.ExecutableSHA256,
		})
		if err == nil {
			return expected
		}
	}
	return ExpectedContext{}
}

func validateTypeScriptContext(context TypeScriptContext) error {
	if context.Protocol == "" || context.Profile == "" {
		return fmt.Errorf("typescript protocol and profile must be set")
	}
	if err := validateProjects(context.Projects); err != nil {
		return err
	}
	if context.LockSHA256 != "" && !lowerHex64(context.LockSHA256) {
		return fmt.Errorf("typescript lock digest is invalid")
	}
	if context.ExecutableSHA256 != "" && !lowerHex64(context.ExecutableSHA256) {
		return fmt.Errorf("typescript executable digest is invalid")
	}
	if context.Target != "" && !safeTarget(context.Target) {
		return fmt.Errorf("typescript target is invalid")
	}
	return nil
}

func validateTypeScriptObservation(observation TypeScriptObservation) error {
	if err := validateTypeScriptContext(TypeScriptContext{
		Protocol:         observation.Protocol,
		Profile:          observation.Profile,
		Projects:         observation.Projects,
		BuildID:          observation.BuildID,
		LockSHA256:       observation.LockSHA256,
		Target:           observation.Target,
		ExecutableSHA256: observation.ExecutableSHA256,
	}); err != nil {
		return err
	}
	if err := validateSnapshotDigests(observation.Baseline); err != nil {
		return fmt.Errorf("baseline %w", err)
	}
	return validateSnapshotDigests(observation.Candidate)
}

func validateSnapshotDigests(observation TypeScriptSnapshotObservation) error {
	if !lowerHex64(observation.ConfigurationDigest) ||
		!lowerHex64(observation.RequiredSourceDigest) ||
		!lowerHex64(observation.ResolutionInputDigest) {
		return fmt.Errorf("typescript snapshot digests are invalid")
	}
	return nil
}

func validateProjects(projects []string) error {
	if len(projects) == 0 {
		return fmt.Errorf("typescript projects must be set")
	}
	previous := ""
	for _, project := range projects {
		if _, ok := safeRelativePath(project); !ok {
			return fmt.Errorf("typescript project is invalid")
		}
		if previous >= project {
			return fmt.Errorf("typescript projects must be sorted and unique")
		}
		previous = project
	}
	return nil
}

func safeTarget(value string) bool {
	os, arch, ok := strings.Cut(value, "/")
	return ok && safeIdentifier(os) && safeIdentifier(arch)
}

func lowerHex64(value string) bool {
	if len(value) != 64 {
		return false
	}
	for _, character := range value {
		if (character < '0' || character > '9') && (character < 'a' || character > 'f') {
			return false
		}
	}
	return true
}

func typeScriptContextsEqual(left, right TypeScriptContext) bool {
	return left.Protocol == right.Protocol &&
		left.Profile == right.Profile &&
		slices.Equal(left.Projects, right.Projects) &&
		left.BuildID == right.BuildID &&
		left.LockSHA256 == right.LockSHA256 &&
		left.Target == right.Target &&
		left.ExecutableSHA256 == right.ExecutableSHA256
}
