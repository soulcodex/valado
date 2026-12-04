package jsonoutput

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/gowebpki/jcs"
	"github.com/soulcodex/valado/internal/application/configcheck"
	"github.com/soulcodex/valado/internal/domain/policy"
)

const (
	resultKind        = "ConfigCheckResult"
	checkResultKind   = "CheckResult"
	diffResultKind    = "PolicyDiffResult"
	explainResultKind = "ExplainResult"
)

// Renderer writes the canonical machine ConfigCheckResult contract.
type Renderer struct{}

type resultDTO struct {
	APIVersion string       `json:"apiVersion"`
	Kind       string       `json:"kind"`
	Result     string       `json:"result"`
	PolicyHash string       `json:"policyHash,omitempty"`
	Config     *configDTO   `json:"config,omitempty"`
	Summary    summaryDTO   `json:"summary"`
	Report     *reportDTO   `json:"report,omitempty"`
	Findings   []findingDTO `json:"findings"`
}

type reportDTO struct {
	Components []componentReportDTO `json:"components"`
	Overlaps   overlapReportDTO     `json:"overlaps"`
	Contexts   contextReportDTO     `json:"contexts"`
	Coverage   coverageReportDTO    `json:"coverage"`
}

type componentReportDTO struct {
	Name          string `json:"name"`
	Kind          string `json:"kind"`
	SourceUnits   int    `json:"sourceUnits"`
	TargetUnits   int    `json:"targetUnits"`
	ImportMatches int    `json:"importMatches"`
	SelectedRule  string `json:"selectedRule,omitempty"`
}

type overlapReportDTO struct {
	Count int              `json:"count"`
	Units []overlapUnitDTO `json:"units"`
}

type overlapUnitDTO struct {
	Unit       string   `json:"unit"`
	Components []string `json:"components"`
}

type contextReportDTO struct {
	Mode            string   `json:"mode"`
	InferredCount   int      `json:"inferredCount"`
	Inferred        []string `json:"inferred"`
	DeclaredCount   int      `json:"declaredCount"`
	Declared        []string `json:"declared"`
	ObservedCount   int      `json:"observedCount"`
	Observed        []string `json:"observed"`
	DormantCount    int      `json:"dormantCount"`
	Dormant         []string `json:"dormant"`
	UndeclaredCount int      `json:"undeclaredCount"`
	Undeclared      []string `json:"undeclared"`
}

type coverageReportDTO struct {
	UnclassifiedSourceUnits unitListDTO `json:"unclassifiedSourceUnits"`
	UnclassifiedTargetUnits unitListDTO `json:"unclassifiedTargetUnits"`
	AmbiguousSourceUnits    unitListDTO `json:"ambiguousSourceUnits"`
}

type unitListDTO struct {
	Count int      `json:"count"`
	Units []string `json:"units"`
}

type configDTO struct {
	Path string `json:"path"`
}

type summaryDTO struct {
	Units         int  `json:"units"`
	Edges         int  `json:"edges"`
	Violations    int  `json:"violations"`
	Incomplete    int  `json:"incomplete"`
	InvalidPolicy int  `json:"invalidPolicy"`
	Truncated     bool `json:"truncated"`
}

type findingDTO struct {
	State    string       `json:"state"`
	Code     string       `json:"code"`
	Message  string       `json:"message"`
	Location *locationDTO `json:"location,omitempty"`
}

type locationDTO struct {
	Path   string `json:"path"`
	Line   int    `json:"line"`
	Column int    `json:"column,omitempty"`
}

func (Renderer) Render(writer io.Writer, result configcheck.Result) error {
	dto := resultDTO{
		APIVersion: policy.APIVersion,
		Kind:       resultKind,
		Result:     result.State().String(),
		Summary:    summaryFor(result),
		Findings:   make([]findingDTO, 0, len(result.Findings())),
	}
	if hash, ok := result.PolicyHash(); ok {
		dto.PolicyHash = hash.String()
	}
	if config, ok := result.Config(); ok {
		dto.Config = &configDTO{Path: config.String()}
	}
	if report, ok := result.Report(); ok {
		dto.Report = reportFor(report)
	}
	for _, finding := range result.Findings() {
		entry := findingDTO{
			State:   finding.State().String(),
			Code:    finding.Code().String(),
			Message: finding.Message().String(),
		}
		if location, ok := finding.Location(); ok {
			entry.Location = &locationDTO{
				Path:   location.Path().String(),
				Line:   location.Line(),
				Column: location.Column(),
			}
		}
		dto.Findings = append(dto.Findings, entry)
	}

	encoded, err := json.Marshal(dto)
	if err != nil {
		return fmt.Errorf("marshal config check result: %w", err)
	}
	canonical, err := jcs.Transform(encoded)
	if err != nil {
		return fmt.Errorf("canonicalize config check result: %w", err)
	}
	output := append(canonical, '\n')
	written, err := writer.Write(output)
	if err != nil {
		return fmt.Errorf("write config check result: %w", err)
	}
	if written != len(output) {
		return fmt.Errorf("write config check result: %w", io.ErrShortWrite)
	}
	return nil
}

func summaryFor(result configcheck.Result) summaryDTO {
	summary := result.Summary()
	counts := summary.Counts()
	return summaryDTO{
		Units:         counts.Units,
		Edges:         counts.Edges,
		Violations:    counts.Violations,
		Incomplete:    counts.Incomplete,
		InvalidPolicy: counts.InvalidPolicy,
		Truncated:     summary.Truncated(),
	}
}

func reportFor(report configcheck.Report) *reportDTO {
	dto := &reportDTO{
		Components: make([]componentReportDTO, 0, len(report.Components)),
		Overlaps: overlapReportDTO{
			Count: report.Overlaps.Count,
			Units: make([]overlapUnitDTO, 0, len(report.Overlaps.Units)),
		},
		Contexts: contextReportDTO{
			Mode:            string(report.Contexts.Mode),
			InferredCount:   report.Contexts.InferredCount,
			Inferred:        contextValues(report.Contexts.Inferred),
			DeclaredCount:   report.Contexts.DeclaredCount,
			Declared:        contextNames(report.Contexts.Declared),
			ObservedCount:   report.Contexts.ObservedCount,
			Observed:        contextValues(report.Contexts.Observed),
			DormantCount:    report.Contexts.DormantCount,
			Dormant:         contextNames(report.Contexts.Dormant),
			UndeclaredCount: report.Contexts.UndeclaredCount,
			Undeclared:      contextValues(report.Contexts.Undeclared),
		},
		Coverage: coverageReportDTO{
			UnclassifiedSourceUnits: unitList(report.Coverage.UnclassifiedSourceUnits),
			UnclassifiedTargetUnits: unitList(report.Coverage.UnclassifiedTargetUnits),
			AmbiguousSourceUnits:    unitList(report.Coverage.AmbiguousSourceUnits),
		},
	}
	for _, component := range report.Components {
		entry := componentReportDTO{
			Name:          component.Name.String(),
			Kind:          string(component.Kind),
			SourceUnits:   component.SourceUnits,
			TargetUnits:   component.TargetUnits,
			ImportMatches: component.ImportMatches,
		}
		if component.SelectedRule != nil {
			entry.SelectedRule = component.SelectedRule.String()
		}
		dto.Components = append(dto.Components, entry)
	}
	for _, overlap := range report.Overlaps.Units {
		components := make([]string, 0, len(overlap.Components))
		for _, name := range overlap.Components {
			components = append(components, name.String())
		}
		dto.Overlaps.Units = append(dto.Overlaps.Units, overlapUnitDTO{
			Unit:       overlap.Unit.String(),
			Components: components,
		})
	}
	return dto
}

func contextValues(values []policy.ContextValue) []string {
	rendered := make([]string, 0, len(values))
	for _, value := range values {
		rendered = append(rendered, value.String())
	}
	return rendered
}

func contextNames(values []policy.ContextName) []string {
	rendered := make([]string, 0, len(values))
	for _, value := range values {
		rendered = append(rendered, value.String())
	}
	return rendered
}

func unitList(list configcheck.UnitList) unitListDTO {
	units := make([]string, 0, len(list.Units))
	for _, unit := range list.Units {
		units = append(units, unit.String())
	}
	return unitListDTO{Count: list.Count, Units: units}
}
