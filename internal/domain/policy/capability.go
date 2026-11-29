package policy

import (
	"fmt"
	"sort"
	"time"
	"unicode"
	"unicode/utf8"
)

type Capability struct {
	name        CapabilityName
	target      ComponentName
	packagePath DependencyRef
	functions   []string
	reason      string
	owner       string
	reference   string
}

func NewCapability(
	name CapabilityName,
	target ComponentName,
	packagePath DependencyRef,
	functions []string,
	reason string,
	owner string,
	reference string,
) (Capability, error) {
	if name.IsZero() {
		return Capability{}, fmt.Errorf("capability name must not be zero")
	}
	if target.IsZero() {
		return Capability{}, fmt.Errorf("capability %q target must not be zero", name)
	}
	if packagePath.IsZero() {
		return Capability{}, fmt.Errorf("capability %q package must not be zero", name)
	}
	if len(functions) == 0 {
		return Capability{}, fmt.Errorf("capability %q must name at least one function", name)
	}
	functionCopy := append([]string(nil), functions...)
	seenFunctions := make(map[string]struct{}, len(functionCopy))
	for _, function := range functionCopy {
		if err := validateExportedFunctionName(function); err != nil {
			return Capability{}, fmt.Errorf("capability %q function: %w", name, err)
		}
		if _, duplicate := seenFunctions[function]; duplicate {
			return Capability{}, fmt.Errorf("capability %q contains duplicate function %q", name, function)
		}
		seenFunctions[function] = struct{}{}
	}
	sort.Strings(functionCopy)
	if err := validateText("capability reason", reason); err != nil {
		return Capability{}, fmt.Errorf("capability %q: %w", name, err)
	}
	if err := validateText("capability owner", owner); err != nil {
		return Capability{}, fmt.Errorf("capability %q: %w", name, err)
	}
	if err := validateText("capability reference", reference); err != nil {
		return Capability{}, fmt.Errorf("capability %q: %w", name, err)
	}
	return Capability{
		name:        name,
		target:      target,
		packagePath: packagePath,
		functions:   functionCopy,
		reason:      reason,
		owner:       owner,
		reference:   reference,
	}, nil
}

func (c Capability) Name() CapabilityName { return c.name }

func (c Capability) Target() ComponentName { return c.target }

func (c Capability) Package() DependencyRef { return c.packagePath }

func (c Capability) Functions() []string { return append([]string(nil), c.functions...) }

func (c Capability) Reason() string { return c.reason }

func (c Capability) Owner() string { return c.owner }

func (c Capability) Reference() string { return c.reference }

func (c Capability) IsZero() bool { return c.name.IsZero() }

func validateExportedFunctionName(value string) error {
	if value == "" {
		return fmt.Errorf("must not be empty")
	}
	if !utf8.ValidString(value) {
		return fmt.Errorf("must be valid UTF-8")
	}
	for index, char := range value {
		if index == 0 {
			if !unicode.IsUpper(char) {
				return fmt.Errorf("%q must be an exported identifier", value)
			}
			continue
		}
		if !unicode.IsLetter(char) && !unicode.IsDigit(char) && char != '_' {
			return fmt.Errorf("%q must be a Go identifier", value)
		}
	}
	return nil
}

type Exception struct {
	id          ExceptionID
	source      ComponentName
	dependency  DependencyRef
	reason      string
	owner       string
	reference   string
	expiresOn   string
	expiresDate time.Time
}

func NewException(
	id ExceptionID,
	source ComponentName,
	dependency DependencyRef,
	reason string,
	owner string,
	reference string,
	expiresOn string,
) (Exception, error) {
	if id.IsZero() {
		return Exception{}, fmt.Errorf("exception id must not be zero")
	}
	if source.IsZero() {
		return Exception{}, fmt.Errorf("exception %q source must not be zero", id)
	}
	if dependency.IsZero() {
		return Exception{}, fmt.Errorf("exception %q dependency must not be zero", id)
	}
	if err := validateText("exception reason", reason); err != nil {
		return Exception{}, fmt.Errorf("exception %q: %w", id, err)
	}
	if err := validateText("exception owner", owner); err != nil {
		return Exception{}, fmt.Errorf("exception %q: %w", id, err)
	}
	if err := validateText("exception reference", reference); err != nil {
		return Exception{}, fmt.Errorf("exception %q: %w", id, err)
	}
	expiresDate, err := time.Parse("2006-01-02", expiresOn)
	if err != nil {
		return Exception{}, fmt.Errorf("exception %q expiry: %w", id, err)
	}
	if expiresDate.Format("2006-01-02") != expiresOn {
		return Exception{}, fmt.Errorf("exception %q expiry must be YYYY-MM-DD", id)
	}
	return Exception{
		id:          id,
		source:      source,
		dependency:  dependency,
		reason:      reason,
		owner:       owner,
		reference:   reference,
		expiresOn:   expiresOn,
		expiresDate: expiresDate,
	}, nil
}

func (e Exception) ID() ExceptionID { return e.id }

func (e Exception) Source() ComponentName { return e.source }

func (e Exception) Dependency() DependencyRef { return e.dependency }

func (e Exception) Reason() string { return e.reason }

func (e Exception) Owner() string { return e.owner }

func (e Exception) Reference() string { return e.reference }

func (e Exception) ExpiresOn() string { return e.expiresOn }

func (e Exception) ActiveAt(now time.Time) bool {
	return now.UTC().Before(e.expiresDate.AddDate(0, 0, 1))
}

func (e Exception) IsZero() bool { return e.id.IsZero() }
