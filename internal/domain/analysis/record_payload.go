package analysis

import (
	"fmt"

	"github.com/soulcodex/valado/internal/domain/policy"
)

type Unit struct {
	logicalPath policy.LogicalPath
}

func NewUnit(logicalPath policy.LogicalPath) (Unit, error) {
	if logicalPath.IsZero() {
		return Unit{}, fmt.Errorf("unit logical path must not be zero")
	}
	return Unit{logicalPath: logicalPath}, nil
}

func (u Unit) LogicalPath() policy.LogicalPath { return u.logicalPath }

func (u Unit) IsZero() bool { return u.logicalPath.IsZero() }

type Location struct {
	path policy.LogicalPath
	line int
}

func NewLocation(path policy.LogicalPath, line int) (Location, error) {
	if path.IsZero() {
		return Location{}, fmt.Errorf("location path must not be zero")
	}
	if path.IsRoot() {
		return Location{}, fmt.Errorf("location path must name a file")
	}
	if line < 1 {
		return Location{}, fmt.Errorf("location line must be positive")
	}
	return Location{path: path, line: line}, nil
}

func (l Location) Path() policy.LogicalPath { return l.path }

func (l Location) Line() int { return l.line }

func (l Location) IsZero() bool { return l.path.IsZero() }

type DependencyEdge struct {
	sourceUnit policy.LogicalPath
	dependency Dependency
	targetUnit policy.LogicalPath
	location   Location
}

func NewDependencyEdge(
	sourceUnit policy.LogicalPath,
	dependency Dependency,
	targetUnit policy.LogicalPath,
	location Location,
) (DependencyEdge, error) {
	if sourceUnit.IsZero() {
		return DependencyEdge{}, fmt.Errorf("dependency edge source unit must not be zero")
	}
	if dependency.IsZero() {
		return DependencyEdge{}, fmt.Errorf("dependency edge dependency must not be zero")
	}
	if location.IsZero() {
		return DependencyEdge{}, fmt.Errorf("dependency edge location must not be zero")
	}
	if dependency.Kind() == DependencyProject && targetUnit.IsZero() {
		return DependencyEdge{}, fmt.Errorf("project dependency edge target unit must not be zero")
	}
	if dependency.Kind() != DependencyProject && !targetUnit.IsZero() {
		return DependencyEdge{}, fmt.Errorf("only project dependency edges may carry a target unit")
	}
	return DependencyEdge{
		sourceUnit: sourceUnit,
		dependency: dependency,
		targetUnit: targetUnit,
		location:   location,
	}, nil
}

func (e DependencyEdge) SourceUnit() policy.LogicalPath { return e.sourceUnit }

func (e DependencyEdge) Dependency() Dependency { return e.dependency }

func (e DependencyEdge) TargetUnit() (policy.LogicalPath, bool) {
	if e.targetUnit.IsZero() {
		return policy.LogicalPath{}, false
	}
	return e.targetUnit, true
}

func (e DependencyEdge) Location() Location { return e.location }

type Diagnostic struct {
	code     Code
	message  Message
	location *Location
}

func NewDiagnostic(code Code, message Message, location *Location) (Diagnostic, error) {
	if code.IsZero() {
		return Diagnostic{}, fmt.Errorf("diagnostic code must not be zero")
	}
	if message.IsZero() {
		return Diagnostic{}, fmt.Errorf("diagnostic message must not be zero")
	}
	diagnostic := Diagnostic{code: code, message: message}
	if location != nil && !location.IsZero() {
		copied := *location
		diagnostic.location = &copied
	}
	return diagnostic, nil
}

func (d Diagnostic) Code() Code { return d.code }

func (d Diagnostic) Message() Message { return d.message }

func (d Diagnostic) Location() (Location, bool) {
	if d.location == nil {
		return Location{}, false
	}
	return *d.location, true
}
