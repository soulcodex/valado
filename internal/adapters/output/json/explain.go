package jsonoutput

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/gowebpki/jcs"
	"github.com/soulcodex/valado/internal/application/check"
	"github.com/soulcodex/valado/internal/application/explain"
	"github.com/soulcodex/valado/internal/domain/policy"
)

type explainResultDTO struct {
	APIVersion  string            `json:"apiVersion"`
	Kind        string            `json:"kind"`
	Result      string            `json:"result"`
	PolicyHash  string            `json:"policyHash,omitempty"`
	Config      *configDTO        `json:"config,omitempty"`
	Summary     summaryDTO        `json:"summary"`
	Findings    []checkFindingDTO `json:"findings"`
	Explanation *explanationDTO   `json:"explanation,omitempty"`
}

type explanationDTO struct {
	Source   *explanationSourceDTO   `json:"source,omitempty"`
	Rule     *explanationRuleDTO     `json:"rule,omitempty"`
	Target   *explanationTargetDTO   `json:"target,omitempty"`
	Decision *explanationDecisionDTO `json:"decision,omitempty"`
}

type explanationSourceDTO struct {
	Unit       string                 `json:"unit,omitempty"`
	Components []string               `json:"components"`
	Context    *explanationContextDTO `json:"context,omitempty"`
}

type explanationContextDTO struct {
	Value    string `json:"value"`
	Mode     string `json:"mode"`
	Declared *bool  `json:"declared,omitempty"`
}

type explanationRuleDTO struct {
	ID             string   `json:"id"`
	Component      string   `json:"component"`
	Priority       int      `json:"priority"`
	Kind           string   `json:"kind"`
	AllowedTargets []string `json:"allowedTargets"`
	AllowedKinds   []string `json:"allowedKinds"`
}

type explanationTargetDTO struct {
	Unit       string   `json:"unit,omitempty"`
	Kind       string   `json:"kind"`
	Components []string `json:"components"`
}

type explanationDecisionDTO struct {
	Verdict    string                    `json:"verdict"`
	Capability *explanationCapabilityDTO `json:"capability,omitempty"`
	Exception  *explanationExceptionDTO  `json:"exception,omitempty"`
}

type explanationCapabilityDTO struct {
	Name      string   `json:"name"`
	Target    string   `json:"target"`
	Package   string   `json:"package"`
	Functions []string `json:"functions"`
}

type explanationExceptionDTO struct {
	ID        string `json:"id"`
	ExpiresOn string `json:"expiresOn"`
}

// RenderExplain writes the canonical machine ExplainResult contract.
func (Renderer) RenderExplain(writer io.Writer, result explain.Result) error {
	dto := explainResultDTO{
		APIVersion: policy.APIVersion,
		Kind:       explainResultKind,
		Result:     result.State().String(),
		Summary:    explainSummaryFor(result),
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
	if explanation, ok := result.Explanation(); ok {
		dto.Explanation = explanationFor(explanation)
	}

	encoded, err := json.Marshal(dto)
	if err != nil {
		return fmt.Errorf("marshal explain result: %w", err)
	}
	canonical, err := jcs.Transform(encoded)
	if err != nil {
		return fmt.Errorf("canonicalize explain result: %w", err)
	}
	output := append(canonical, '\n')
	written, err := writer.Write(output)
	if err != nil {
		return fmt.Errorf("write explain result: %w", err)
	}
	if written != len(output) {
		return fmt.Errorf("write explain result: %w", io.ErrShortWrite)
	}
	return nil
}

func explainSummaryFor(result explain.Result) summaryDTO {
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

func explanationFor(explanation check.Explanation) *explanationDTO {
	dto := &explanationDTO{}
	if unit, ok := explanation.SourceUnit(); ok || len(explanation.SourceComponents()) > 0 {
		source := &explanationSourceDTO{Components: componentNames(explanation.SourceComponents())}
		if ok {
			source.Unit = unit.String()
		}
		if context, ok := explanation.Context(); ok {
			entry := &explanationContextDTO{
				Value: context.Value().String(),
				Mode:  "inferred",
			}
			if context.DeclaredMode() {
				entry.Mode = "declared"
				declared := context.Declared()
				entry.Declared = &declared
			}
			source.Context = entry
		}
		dto.Source = source
	}
	if rule, ok := explanation.Rule(); ok {
		allowedKinds := rule.AllowedKinds()
		kinds := make([]string, 0, len(allowedKinds))
		for _, kind := range allowedKinds {
			kinds = append(kinds, string(kind))
		}
		dto.Rule = &explanationRuleDTO{
			ID:             rule.ID().String(),
			Component:      rule.Component().String(),
			Priority:       rule.Priority(),
			Kind:           rule.Kind().String(),
			AllowedTargets: rule.AllowedTargets(),
			AllowedKinds:   kinds,
		}
	}
	if target, ok := explanation.Target(); ok {
		entry := &explanationTargetDTO{
			Kind:       target.Kind().String(),
			Components: componentNames(target.Components()),
		}
		if unit, ok := target.Unit(); ok {
			entry.Unit = unit.String()
		}
		dto.Target = entry
	}
	if decision, ok := explanation.Decision(); ok {
		entry := &explanationDecisionDTO{Verdict: decision.Verdict().String()}
		if capability, ok := decision.Capability(); ok {
			entry.Capability = &explanationCapabilityDTO{
				Name:      capability.Name().String(),
				Target:    capability.Target().String(),
				Package:   capability.Package().String(),
				Functions: capability.Functions(),
			}
		}
		if exception, ok := decision.Exception(); ok {
			entry.Exception = &explanationExceptionDTO{
				ID:        exception.ID().String(),
				ExpiresOn: exception.ExpiresOn(),
			}
		}
		dto.Decision = entry
	}
	return dto
}

func componentNames(components []policy.ComponentName) []string {
	rendered := make([]string, 0, len(components))
	for _, component := range components {
		rendered = append(rendered, component.String())
	}
	return rendered
}
