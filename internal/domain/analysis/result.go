package analysis

import (
	"fmt"
	"sort"

	"github.com/soulcodex/valado/internal/domain/policy"
)

type ResultCounts struct {
	Units         int
	Edges         int
	Violations    int
	Incomplete    int
	InvalidPolicy int
}

type ResultSummary struct {
	valid     bool
	counts    ResultCounts
	truncated bool
}

func NewResultSummary(counts ResultCounts, truncated bool) (ResultSummary, error) {
	if counts.Units < 0 || counts.Edges < 0 || counts.Violations < 0 ||
		counts.Incomplete < 0 || counts.InvalidPolicy < 0 {
		return ResultSummary{}, fmt.Errorf("result counts must not be negative")
	}
	return ResultSummary{valid: true, counts: counts, truncated: truncated}, nil
}

func (s ResultSummary) Counts() ResultCounts { return s.counts }

func (s ResultSummary) Truncated() bool { return s.truncated }

func (s ResultSummary) IsZero() bool { return !s.valid }

type Provenance struct {
	configPath policy.LogicalPath
}

func NewProvenance(configPath policy.LogicalPath) (Provenance, error) {
	if configPath.IsZero() {
		return Provenance{}, fmt.Errorf("provenance config path must not be zero")
	}
	if configPath.IsRoot() {
		return Provenance{}, fmt.Errorf("provenance config path must name a file")
	}
	return Provenance{configPath: configPath}, nil
}

func (p Provenance) ConfigPath() policy.LogicalPath { return p.configPath }

func (p Provenance) IsZero() bool { return p.configPath.IsZero() }

type ResultInput struct {
	State      ResultState
	PolicyHash policy.PolicyHash
	Summary    ResultSummary
	Findings   []Finding
	Provenance Provenance
}

type Result struct {
	state      ResultState
	policyHash policy.PolicyHash
	summary    ResultSummary
	findings   []Finding
	provenance Provenance
}

func NewResult(input ResultInput) (Result, error) {
	if _, err := ParseResultState(input.State.String()); err != nil {
		return Result{}, err
	}
	if input.PolicyHash.IsZero() {
		return Result{}, fmt.Errorf("result policy hash must not be zero")
	}
	if input.Summary.IsZero() {
		return Result{}, fmt.Errorf("result summary must be set")
	}
	if input.Provenance.IsZero() {
		return Result{}, fmt.Errorf("result provenance must be set")
	}

	findings := append([]Finding(nil), input.Findings...)
	for _, finding := range findings {
		if finding.ID().IsZero() {
			return Result{}, fmt.Errorf("result contains a zero finding")
		}
	}
	if input.State == StatePass {
		if len(findings) > 0 {
			return Result{}, fmt.Errorf("pass result must not contain findings")
		}
		counts := input.Summary.Counts()
		if counts.Violations != 0 || counts.Incomplete != 0 || counts.InvalidPolicy != 0 {
			return Result{}, fmt.Errorf("pass result must not report failure counts")
		}
	}
	sort.Slice(findings, func(i, j int) bool {
		return findings[i].ID().String() < findings[j].ID().String()
	})

	return Result{
		state:      input.State,
		policyHash: input.PolicyHash,
		summary:    input.Summary,
		findings:   findings,
		provenance: input.Provenance,
	}, nil
}

func (r Result) State() ResultState { return r.state }

func (r Result) PolicyHash() policy.PolicyHash { return r.policyHash }

func (r Result) Summary() ResultSummary { return r.summary }

func (r Result) Findings() []Finding {
	return append([]Finding(nil), r.findings...)
}

func (r Result) Provenance() Provenance { return r.provenance }
