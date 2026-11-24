package jsonoutput

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/gowebpki/jcs"
	"github.com/soulcodex/valado/internal/application/configcheck"
	"github.com/soulcodex/valado/internal/domain/policy"
)

const resultKind = "ConfigCheckResult"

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
