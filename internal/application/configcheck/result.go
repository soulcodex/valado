package configcheck

import (
	"fmt"
	"sort"

	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

// Location is safe repository-relative provenance for a baseline finding. The
// line is one-based. The column is one-based when known and zero otherwise.
type Location struct {
	path   domainpolicy.LogicalPath
	line   int
	column int
}

// NewLocation constructs safe finding provenance.
func NewLocation(path domainpolicy.LogicalPath, line, column int) (Location, error) {
	if path.IsZero() {
		return Location{}, fmt.Errorf("finding location path must not be zero")
	}
	if path.IsRoot() {
		return Location{}, fmt.Errorf("finding location path must name a file")
	}
	if line < 1 {
		return Location{}, fmt.Errorf("finding location line must be positive")
	}
	if column < 0 {
		return Location{}, fmt.Errorf("finding location column must not be negative")
	}
	return Location{path: path, line: line, column: column}, nil
}

func (l Location) Path() domainpolicy.LogicalPath { return l.path }

func (l Location) Line() int { return l.line }

func (l Location) Column() int { return l.column }

// FindingInput describes one safe baseline finding.
type FindingInput struct {
	State    domainanalysis.ResultState
	Code     domainanalysis.Code
	Message  domainanalysis.Message
	Location *Location
}

// Finding is a safe baseline finding without a semantic finding ID.
type Finding struct {
	state    domainanalysis.ResultState
	code     domainanalysis.Code
	message  domainanalysis.Message
	location *Location
}

// NewFinding constructs a safe non-pass baseline finding.
func NewFinding(input FindingInput) (Finding, error) {
	if input.State != domainanalysis.StateIncomplete && input.State != domainanalysis.StateInvalidPolicy {
		return Finding{}, fmt.Errorf("baseline finding state must be incomplete or invalid-policy")
	}
	if input.Code.IsZero() {
		return Finding{}, fmt.Errorf("baseline finding code must not be zero")
	}
	if input.Message.IsZero() {
		return Finding{}, fmt.Errorf("baseline finding message must not be zero")
	}
	finding := Finding{
		state:   input.State,
		code:    input.Code,
		message: input.Message,
	}
	if input.Location != nil {
		location := *input.Location
		finding.location = &location
	}
	return finding, nil
}

func (f Finding) State() domainanalysis.ResultState { return f.state }

func (f Finding) Code() domainanalysis.Code { return f.code }

func (f Finding) Message() domainanalysis.Message { return f.message }

func (f Finding) Location() (Location, bool) {
	if f.location == nil {
		return Location{}, false
	}
	return *f.location, true
}

// ResultInput describes one completed baseline config-check result.
type ResultInput struct {
	State      domainanalysis.ResultState
	PolicyHash domainpolicy.PolicyHash
	Config     domainpolicy.LogicalPath
	Summary    domainanalysis.ResultSummary
	Findings   []Finding
	Report     *Report
}

// Result is the typed baseline ConfigCheckResult envelope.
type Result struct {
	state      domainanalysis.ResultState
	policyHash domainpolicy.PolicyHash
	config     domainpolicy.LogicalPath
	summary    domainanalysis.ResultSummary
	findings   []Finding
	report     *Report
}

// NewResult constructs a baseline result that never claims an evaluated
// violation or a semantic finding ID.
func NewResult(input ResultInput) (Result, error) {
	if _, err := domainanalysis.ParseResultState(input.State.String()); err != nil {
		return Result{}, err
	}
	if input.State == domainanalysis.StateViolation {
		return Result{}, fmt.Errorf("baseline config check must not produce a violation")
	}
	if input.Summary.IsZero() {
		return Result{}, fmt.Errorf("baseline result summary must be set")
	}

	findings := append([]Finding{}, input.Findings...)
	for _, finding := range findings {
		if finding.Code().IsZero() || finding.Message().IsZero() {
			return Result{}, fmt.Errorf("baseline result contains a zero finding")
		}
	}
	if input.State == domainanalysis.StatePass {
		if len(findings) > 0 {
			return Result{}, fmt.Errorf("pass result must not contain findings")
		}
		counts := input.Summary.Counts()
		if counts.Violations != 0 || counts.Incomplete != 0 || counts.InvalidPolicy != 0 {
			return Result{}, fmt.Errorf("pass result must not report failure counts")
		}
	}
	sort.Slice(findings, func(i, j int) bool {
		return findingLess(findings[i], findings[j])
	})
	return Result{
		state:      input.State,
		policyHash: input.PolicyHash,
		config:     input.Config,
		summary:    input.Summary,
		findings:   findings,
		report:     cloneReport(input.Report),
	}, nil
}

func (r Result) State() domainanalysis.ResultState { return r.state }

func (r Result) PolicyHash() (domainpolicy.PolicyHash, bool) {
	return r.policyHash, !r.policyHash.IsZero()
}

func (r Result) Config() (domainpolicy.LogicalPath, bool) {
	return r.config, !r.config.IsZero()
}

func (r Result) Summary() domainanalysis.ResultSummary { return r.summary }

func (r Result) Findings() []Finding {
	return append([]Finding{}, r.findings...)
}

// Report returns the safe applicability report when verified analysis
// completed without diagnostics.
func (r Result) Report() (Report, bool) {
	if r.report == nil {
		return Report{}, false
	}
	return *cloneReport(r.report), true
}

func findingLess(left, right Finding) bool {
	if left.code.String() != right.code.String() {
		return left.code.String() < right.code.String()
	}
	leftPath, leftLine, leftColumn := findingLocationKey(left)
	rightPath, rightLine, rightColumn := findingLocationKey(right)
	if leftPath != rightPath {
		return leftPath < rightPath
	}
	if leftLine != rightLine {
		return leftLine < rightLine
	}
	if leftColumn != rightColumn {
		return leftColumn < rightColumn
	}
	return left.message.String() < right.message.String()
}

func findingLocationKey(finding Finding) (string, int, int) {
	location, ok := finding.Location()
	if !ok {
		return "", 0, 0
	}
	return location.Path().String(), location.Line(), location.Column()
}
