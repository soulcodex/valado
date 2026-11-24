package jsonoutput

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/gowebpki/jcs"
	"github.com/soulcodex/valado/internal/application/check"
	"github.com/soulcodex/valado/internal/application/configcheck"
	"github.com/soulcodex/valado/internal/domain/policy"
)

const (
	resultKind      = "ConfigCheckResult"
	checkResultKind = "CheckResult"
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
	Findings   []findingDTO `json:"findings"`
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

type checkResultDTO struct {
	APIVersion string            `json:"apiVersion"`
	Kind       string            `json:"kind"`
	Result     string            `json:"result"`
	PolicyHash string            `json:"policyHash,omitempty"`
	Config     *configDTO        `json:"config,omitempty"`
	Summary    summaryDTO        `json:"summary"`
	Findings   []checkFindingDTO `json:"findings"`
}

type checkFindingDTO struct {
	ID         string              `json:"id,omitempty"`
	State      string              `json:"state"`
	Code       string              `json:"code"`
	Message    string              `json:"message"`
	Location   *locationDTO        `json:"location,omitempty"`
	Source     *sourceDTO          `json:"source,omitempty"`
	Dependency *checkDependencyDTO `json:"dependency,omitempty"`
	Rule       string              `json:"rule,omitempty"`
	Capability string              `json:"capability,omitempty"`
	Context    string              `json:"context,omitempty"`
}

type sourceDTO struct {
	Unit      string `json:"unit,omitempty"`
	Component string `json:"component,omitempty"`
}

type checkDependencyDTO struct {
	ID   string `json:"id"`
	Kind string `json:"kind"`
}

// RenderCheck writes the canonical machine CheckResult contract.
func (Renderer) RenderCheck(writer io.Writer, result check.Result) error {
	dto := checkResultDTO{
		APIVersion: policy.APIVersion,
		Kind:       checkResultKind,
		Result:     result.State().String(),
		Summary:    checkSummaryFor(result),
		Findings:   make([]checkFindingDTO, 0, len(result.Findings())),
	}
	if hash, ok := result.PolicyHash(); ok {
		dto.PolicyHash = hash.String()
	}
	if config, ok := result.Config(); ok {
		dto.Config = &configDTO{Path: config.String()}
	}
	for _, finding := range result.Findings() {
		entry := checkFindingDTO{
			State:   finding.State().String(),
			Code:    finding.Code().String(),
			Message: finding.Message().String(),
		}
		if id, ok := finding.ID(); ok {
			entry.ID = id.String()
		}
		if location, ok := finding.Location(); ok {
			entry.Location = &locationDTO{
				Path:   location.Path().String(),
				Line:   location.Line(),
				Column: location.Column(),
			}
		}
		subject := finding.Subject()
		if unit, ok := subject.SourceUnit(); ok {
			if entry.Source == nil {
				entry.Source = &sourceDTO{}
			}
			entry.Source.Unit = unit.String()
		}
		if component, ok := subject.SourceComponent(); ok {
			if entry.Source == nil {
				entry.Source = &sourceDTO{}
			}
			entry.Source.Component = component.String()
		}
		if dependency, ok := subject.Dependency(); ok {
			entry.Dependency = &checkDependencyDTO{
				ID:   dependency.ID().String(),
				Kind: dependency.Kind().String(),
			}
		}
		if rule, ok := subject.Rule(); ok {
			entry.Rule = rule.String()
		}
		if capability, ok := subject.Capability(); ok {
			entry.Capability = capability.String()
		}
		if context, ok := subject.Context(); ok {
			entry.Context = context.String()
		}
		dto.Findings = append(dto.Findings, entry)
	}

	encoded, err := json.Marshal(dto)
	if err != nil {
		return fmt.Errorf("marshal check result: %w", err)
	}
	canonical, err := jcs.Transform(encoded)
	if err != nil {
		return fmt.Errorf("canonicalize check result: %w", err)
	}
	output := append(canonical, '\n')
	written, err := writer.Write(output)
	if err != nil {
		return fmt.Errorf("write check result: %w", err)
	}
	if written != len(output) {
		return fmt.Errorf("write check result: %w", io.ErrShortWrite)
	}
	return nil
}

func checkSummaryFor(result check.Result) summaryDTO {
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
