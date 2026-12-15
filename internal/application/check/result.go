package check

import (
	"fmt"
	"sort"

	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	"github.com/soulcodex/valado/internal/domain/policy"
)

// Location is safe repository-relative provenance for a check finding. The
// line is one-based. The column is one-based when known and zero otherwise.
type Location struct {
	path   policy.LogicalPath
	line   int
	column int
}

// NewLocation constructs safe finding provenance.
func NewLocation(path policy.LogicalPath, line, column int) (Location, error) {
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

// Path returns the repository-relative logical location path.
func (l Location) Path() policy.LogicalPath { return l.path }

// Line returns the one-based logical location line.
func (l Location) Line() int { return l.line }

// Column returns the one-based logical location column when known.
func (l Location) Column() int { return l.column }

// Finding is one safe check finding. Semantic findings carry a stable ID, while
// pre-compilation and adapter-description failures deliberately do not.
type Finding struct {
	id       domainanalysis.FindingID
	state    domainanalysis.ResultState
	code     domainanalysis.Code
	message  domainanalysis.Message
	location *Location
	subject  domainanalysis.Subject
}

// ID returns the stable semantic finding ID when one exists.
func (f Finding) ID() (domainanalysis.FindingID, bool) {
	return f.id, !f.id.IsZero()
}

// State returns the finding result state.
func (f Finding) State() domainanalysis.ResultState { return f.state }

// Code returns the stable machine code.
func (f Finding) Code() domainanalysis.Code { return f.code }

// Message returns the fixed safe human message.
func (f Finding) Message() domainanalysis.Message { return f.message }

// Location returns safe logical provenance when known.
func (f Finding) Location() (Location, bool) {
	if f.location == nil {
		return Location{}, false
	}
	return *f.location, true
}

// Subject returns the structured semantic subject.
func (f Finding) Subject() domainanalysis.Subject { return f.subject }

// NewFinding converts one validated domain finding into its CheckResult
// presentation form.
func NewFinding(finding domainanalysis.Finding) Finding {
	return findingFromDomain(finding)
}

// ResultInput describes one check result.
type ResultInput struct {
	State      domainanalysis.ResultState
	PolicyHash policy.PolicyHash
	Config     policy.LogicalPath
	Summary    domainanalysis.ResultSummary
	Findings   []Finding
}

// Result is the typed CheckResult envelope.
type Result struct {
	state      domainanalysis.ResultState
	policyHash policy.PolicyHash
	config     policy.LogicalPath
	summary    domainanalysis.ResultSummary
	findings   []Finding
}

// NewResult constructs a compiled result whose findings all carry stable IDs.
func NewResult(input ResultInput) (Result, error) {
	if input.PolicyHash.IsZero() {
		return Result{}, fmt.Errorf("compiled result policy hash must not be zero")
	}
	for _, finding := range input.Findings {
		if finding.id.IsZero() {
			return Result{}, fmt.Errorf("compiled result contains a finding without an ID")
		}
	}
	return newResult(input, true)
}

// NewBaselineResult constructs a pre-compilation or adapter-description result
// whose findings deliberately carry no ID.
func NewBaselineResult(input ResultInput) (Result, error) {
	for _, finding := range input.Findings {
		if !finding.id.IsZero() {
			return Result{}, fmt.Errorf("baseline result contains a finding with an ID")
		}
	}
	return newResult(input, false)
}

func newResult(input ResultInput, compiled bool) (Result, error) {
	if _, err := domainanalysis.ParseResultState(input.State.String()); err != nil {
		return Result{}, err
	}
	if input.Summary.IsZero() {
		return Result{}, fmt.Errorf("result summary must be set")
	}
	findings := append([]Finding(nil), input.Findings...)
	for _, finding := range findings {
		if finding.code.IsZero() || finding.message.IsZero() {
			return Result{}, fmt.Errorf("result contains a zero finding")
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
	if compiled {
		if input.Config.IsZero() {
			return Result{}, fmt.Errorf("compiled result config provenance must be set")
		}
		findings = dedupeFindings(findings)
		sort.Slice(findings, func(i, j int) bool {
			return findings[i].id.String() < findings[j].id.String()
		})
	} else {
		sort.Slice(findings, func(i, j int) bool {
			return findingLess(findings[i], findings[j])
		})
	}
	return Result{
		state:      input.State,
		policyHash: input.PolicyHash,
		config:     input.Config,
		summary:    input.Summary,
		findings:   findings,
	}, nil
}

// State returns the completed result state.
func (r Result) State() domainanalysis.ResultState { return r.state }

// PolicyHash returns the policy hash when the policy compiled.
func (r Result) PolicyHash() (policy.PolicyHash, bool) {
	return r.policyHash, !r.policyHash.IsZero()
}

// Config returns safe repository-relative config provenance when known.
func (r Result) Config() (policy.LogicalPath, bool) {
	return r.config, !r.config.IsZero()
}

// Summary returns exact result counts.
func (r Result) Summary() domainanalysis.ResultSummary { return r.summary }

// Findings returns the retained findings in canonical order.
func (r Result) Findings() []Finding {
	return append([]Finding(nil), r.findings...)
}

func dedupeFindings(findings []Finding) []Finding {
	seen := make(map[string]struct{}, len(findings))
	unique := make([]Finding, 0, len(findings))
	for _, finding := range findings {
		key := finding.id.String()
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		unique = append(unique, finding)
	}
	return unique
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

func findingFromDomain(finding domainanalysis.Finding) Finding {
	converted := Finding{
		id:      finding.ID(),
		state:   finding.State(),
		code:    finding.Code(),
		subject: finding.Subject(),
	}
	if message, ok := finding.Message(); ok {
		converted.message = message
	}
	if location, ok := finding.Location(); ok {
		if value, err := NewLocation(location.Path(), location.Line(), 0); err == nil {
			converted.location = &value
		}
	}
	return converted
}
