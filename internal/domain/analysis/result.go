package analysis

import "fmt"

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
