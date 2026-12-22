package jsonoutput

import (
	"encoding/json"
	"fmt"
	"io"

	applicationcheck "github.com/soulcodex/valado/internal/application/check"
	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

const checkOperation = "check result"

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
func (Renderer) RenderCheck(writer io.Writer, result applicationcheck.Result) error {
	dto := checkResultDTO{
		APIVersion: domainpolicy.APIVersion,
		Kind:       checkResultKind,
		Result:     result.State().String(),
		Summary:    summaryFor(result.Summary()),
		Findings:   make([]checkFindingDTO, 0, len(result.Findings())),
	}
	if hash, ok := result.PolicyHash(); ok {
		dto.PolicyHash = hash.String()
	}
	if config, ok := result.Config(); ok {
		dto.Config = &configDTO{Path: config.String()}
	}
	for _, finding := range result.Findings() {
		dto.Findings = append(dto.Findings, checkFindingFor(finding))
	}

	encoded, err := json.Marshal(dto)
	if err != nil {
		return fmt.Errorf("marshal %s: %w", checkOperation, err)
	}
	return writeCanonical(writer, encoded, checkOperation)
}

func checkFindingFor(finding applicationcheck.Finding) checkFindingDTO {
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
	return entry
}
