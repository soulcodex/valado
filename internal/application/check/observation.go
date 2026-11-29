package check

import (
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
)

// Execution is one complete shared check run plus an optional observation for a
// requested finding ID. The observation is released only for a completed
// violation result; incomplete or invalid evidence never becomes explanation.
type Execution struct {
	result      Result
	observation *Observation
}

// Result returns the ordinary check result for the same run.
func (e Execution) Result() Result { return e.result }

// Observation returns the targeted finding and its policy evidence when the run
// completed with ordinary violations and the requested ID was observed.
func (e Execution) Observation() (Observation, bool) {
	if e.observation == nil || e.result.State() != domainanalysis.StateViolation {
		return Observation{}, false
	}
	return *e.observation, true
}

// Observation is one finding matched by stable ID during a complete run.
type Observation struct {
	finding     Finding
	explanation Explanation
}

// Finding returns the matched finding with its canonical location.
func (o Observation) Finding() Finding { return o.finding }

// Explanation returns the safe policy evidence for the matched finding.
func (o Observation) Explanation() Explanation { return o.explanation }

func (e *evaluation) observe(finding domainanalysis.Finding, explanation Explanation) {
	if e.target == nil || finding.ID() != *e.target {
		return
	}
	if e.observation == nil {
		converted := findingFromDomain(finding)
		e.observation = &Observation{finding: converted, explanation: explanation}
		return
	}
	candidate := findingFromDomain(finding)
	if observationLess(candidate, e.observation.finding) {
		e.observation.finding = candidate
		e.observation.explanation = explanation
	}
}

func observationLess(candidate, current Finding) bool {
	candidatePath, candidateLine, candidateColumn, candidateLocated := observationLocation(candidate)
	currentPath, currentLine, currentColumn, currentLocated := observationLocation(current)
	if candidateLocated != currentLocated {
		return candidateLocated
	}
	if candidateLocated {
		if candidatePath != currentPath {
			return candidatePath < currentPath
		}
		if candidateLine != currentLine {
			return candidateLine < currentLine
		}
		if candidateColumn != currentColumn {
			return candidateColumn < currentColumn
		}
	}
	candidateUnit := findingSourceUnit(candidate)
	currentUnit := findingSourceUnit(current)
	return candidateUnit < currentUnit
}

func observationLocation(finding Finding) (string, int, int, bool) {
	location, ok := finding.Location()
	if !ok {
		return "", 0, 0, false
	}
	return location.Path().String(), location.Line(), location.Column(), true
}

func findingSourceUnit(finding Finding) string {
	unit, ok := finding.Subject().SourceUnit()
	if !ok {
		return ""
	}
	return unit.String()
}
