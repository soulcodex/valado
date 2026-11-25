package explain

import (
	"fmt"

	"github.com/soulcodex/valado/internal/application/check"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	"github.com/soulcodex/valado/internal/domain/policy"
)

// ResultInput describes one completed ExplainResult.
type ResultInput struct {
	State       domainanalysis.ResultState
	PolicyHash  policy.PolicyHash
	Config      policy.LogicalPath
	Summary     domainanalysis.ResultSummary
	Findings    []check.Finding
	Explanation *check.Explanation
}

// Result is the typed ExplainResult envelope. It either explains exactly the
// requested finding, preserves blocking non-pass evidence, or reports that the
// requested finding was not observed.
type Result struct {
	state       domainanalysis.ResultState
	policyHash  policy.PolicyHash
	config      policy.LogicalPath
	summary     domainanalysis.ResultSummary
	findings    []check.Finding
	explanation *check.Explanation
}

// NewResult constructs one validated explain result.
func NewResult(input ResultInput) (Result, error) {
	if _, err := domainanalysis.ParseResultState(input.State.String()); err != nil {
		return Result{}, err
	}
	if input.Summary.IsZero() {
		return Result{}, fmt.Errorf("explain result summary must be set")
	}
	findings := append([]check.Finding(nil), input.Findings...)
	for _, finding := range findings {
		if finding.Code().IsZero() || finding.Message().IsZero() {
			return Result{}, fmt.Errorf("explain result contains a zero finding")
		}
	}
	if input.State == domainanalysis.StatePass {
		if len(findings) > 0 {
			return Result{}, fmt.Errorf("pass explain result must not contain findings")
		}
		counts := input.Summary.Counts()
		if counts.Violations != 0 || counts.Incomplete != 0 || counts.InvalidPolicy != 0 {
			return Result{}, fmt.Errorf("pass explain result must not report failure counts")
		}
	}
	if input.Explanation != nil {
		if input.State != domainanalysis.StateViolation || len(findings) != 1 ||
			findings[0].State() != domainanalysis.StateViolation {
			return Result{}, fmt.Errorf("explanation requires exactly one violation finding")
		}
		if _, ok := findings[0].ID(); !ok {
			return Result{}, fmt.Errorf("explained finding must carry a stable ID")
		}
		if input.Explanation.IsZero() {
			return Result{}, fmt.Errorf("explanation evidence must not be empty")
		}
	}
	return Result{
		state:       input.State,
		policyHash:  input.PolicyHash,
		config:      input.Config,
		summary:     input.Summary,
		findings:    findings,
		explanation: input.Explanation,
	}, nil
}

// State returns the explain result state.
func (r Result) State() domainanalysis.ResultState { return r.state }

// PolicyHash returns the current policy hash when compilation succeeded.
func (r Result) PolicyHash() (policy.PolicyHash, bool) {
	return r.policyHash, !r.policyHash.IsZero()
}

// Config returns safe repository-relative config provenance when known.
func (r Result) Config() (policy.LogicalPath, bool) {
	return r.config, !r.config.IsZero()
}

// Summary returns exact counts for the shared full analysis run.
func (r Result) Summary() domainanalysis.ResultSummary { return r.summary }

// Findings returns the result findings in their established order.
func (r Result) Findings() []check.Finding {
	return append([]check.Finding(nil), r.findings...)
}

// Explanation returns targeted evidence only when the requested finding was
// observed in a completed, safe violation run.
func (r Result) Explanation() (check.Explanation, bool) {
	if r.explanation == nil || r.state != domainanalysis.StateViolation {
		return check.Explanation{}, false
	}
	return *r.explanation, true
}
