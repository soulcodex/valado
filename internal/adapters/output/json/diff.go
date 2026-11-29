package jsonoutput

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/gowebpki/jcs"
	"github.com/soulcodex/valado/internal/application/policydiff"
	"github.com/soulcodex/valado/internal/domain/policy"
)

type diffResultDTO struct {
	APIVersion string           `json:"apiVersion"`
	Kind       string           `json:"kind"`
	Result     string           `json:"result"`
	Equivalent *bool            `json:"equivalent,omitempty"`
	Base       *diffSideDTO     `json:"base,omitempty"`
	Candidate  *diffSideDTO     `json:"candidate,omitempty"`
	Summary    diffSummaryDTO   `json:"summary"`
	Changes    []diffChangeDTO  `json:"changes"`
	Findings   []diffFindingDTO `json:"findings"`
}

type diffSideDTO struct {
	PolicyHash string `json:"policyHash"`
}

type diffSummaryDTO struct {
	Changes   int  `json:"changes"`
	Truncated bool `json:"truncated"`
}

type diffChangeDTO struct {
	Action   string           `json:"action"`
	Entity   string           `json:"entity"`
	Identity string           `json:"identity"`
	Before   *diffFragmentDTO `json:"before,omitempty"`
	After    *diffFragmentDTO `json:"after,omitempty"`
}

type diffFragmentDTO struct {
	Component  *diffComponentFragmentDTO  `json:"component,omitempty"`
	Rule       *diffRuleFragmentDTO       `json:"rule,omitempty"`
	AllowEntry *diffAllowEntryFragmentDTO `json:"allow-entry,omitempty"`
	Capability *diffCapabilityFragmentDTO `json:"capability,omitempty"`
	Exception  *diffExceptionFragmentDTO  `json:"exception,omitempty"`
	Contexts   *diffContextsFragmentDTO   `json:"contexts,omitempty"`
	Limits     *diffLimitsFragmentDTO     `json:"limits,omitempty"`
}

type diffComponentFragmentDTO struct {
	Name    string                 `json:"name"`
	Paths   []string               `json:"paths,omitempty"`
	Imports *diffImportFragmentDTO `json:"imports,omitempty"`
}

type diffImportFragmentDTO struct {
	Exact string `json:"exact"`
}

type diffRuleFragmentDTO struct {
	From     string `json:"from"`
	Priority int    `json:"priority"`
	Kind     string `json:"kind"`
}

type diffAllowEntryFragmentDTO struct {
	Target     *diffTargetFragmentDTO `json:"target,omitempty"`
	Capability string                 `json:"capability,omitempty"`
	Kind       string                 `json:"kind,omitempty"`
}

type diffTargetFragmentDTO struct {
	Same          string `json:"same,omitempty"`
	Component     string `json:"component,omitempty"`
	AllFirstParty bool   `json:"allFirstParty,omitempty"`
}

type diffCapabilityFragmentDTO struct {
	Name          string   `json:"name"`
	Target        string   `json:"target"`
	Package       string   `json:"package"`
	Functions     []string `json:"functions"`
	ReasonHash    string   `json:"reasonHash"`
	OwnerHash     string   `json:"ownerHash"`
	ReferenceHash string   `json:"referenceHash"`
}

type diffExceptionFragmentDTO struct {
	ID            string `json:"id"`
	Source        string `json:"source"`
	Dependency    string `json:"dependency"`
	ReasonHash    string `json:"reasonHash"`
	OwnerHash     string `json:"ownerHash"`
	ReferenceHash string `json:"referenceHash"`
	ExpiresOn     string `json:"expiresOn"`
}

type diffContextsFragmentDTO struct {
	Mode   string   `json:"mode"`
	Values []string `json:"values"`
}

type diffLimitsFragmentDTO struct {
	MaxFindings int `json:"maxFindings"`
}

type diffFindingDTO struct {
	Side     string       `json:"side"`
	State    string       `json:"state"`
	Code     string       `json:"code"`
	Message  string       `json:"message"`
	Location *locationDTO `json:"location,omitempty"`
}

// RenderDiff writes the canonical machine PolicyDiffResult contract.
func (Renderer) RenderDiff(writer io.Writer, result policydiff.Result) error {
	dto := diffResultDTO{
		APIVersion: policy.APIVersion,
		Kind:       diffResultKind,
		Result:     result.State().String(),
		Summary: diffSummaryDTO{
			Changes:   result.Summary().Changes(),
			Truncated: result.Summary().Truncated(),
		},
		Changes:  make([]diffChangeDTO, 0, len(result.Changes())),
		Findings: make([]diffFindingDTO, 0, len(result.Findings())),
	}
	if equivalent, ok := result.Equivalent(); ok {
		dto.Equivalent = &equivalent
	}
	if hash, ok := result.BasePolicyHash(); ok {
		dto.Base = &diffSideDTO{PolicyHash: hash.String()}
	}
	if hash, ok := result.CandidatePolicyHash(); ok {
		dto.Candidate = &diffSideDTO{PolicyHash: hash.String()}
	}
	for _, change := range result.Changes() {
		dto.Changes = append(dto.Changes, diffChangeDTO{
			Action:   string(change.Action),
			Entity:   string(change.Entity),
			Identity: change.Identity,
			Before:   diffFragment(change.Before),
			After:    diffFragment(change.After),
		})
	}
	for _, finding := range result.Findings() {
		entry := diffFindingDTO{
			Side:    string(finding.Side),
			State:   finding.State.String(),
			Code:    finding.Code.String(),
			Message: finding.Message.String(),
		}
		if finding.Location != nil {
			entry.Location = &locationDTO{
				Path:   finding.Location.Path.String(),
				Line:   finding.Location.Line,
				Column: finding.Location.Column,
			}
		}
		dto.Findings = append(dto.Findings, entry)
	}

	encoded, err := json.Marshal(dto)
	if err != nil {
		return fmt.Errorf("marshal policy diff result: %w", err)
	}
	canonical, err := jcs.Transform(encoded)
	if err != nil {
		return fmt.Errorf("canonicalize policy diff result: %w", err)
	}
	output := append(canonical, '\n')
	written, err := writer.Write(output)
	if err != nil {
		return fmt.Errorf("write policy diff result: %w", err)
	}
	if written != len(output) {
		return fmt.Errorf("write policy diff result: %w", io.ErrShortWrite)
	}
	return nil
}

func diffFragment(fragment *policydiff.Fragment) *diffFragmentDTO {
	if fragment == nil {
		return nil
	}
	dto := &diffFragmentDTO{}
	if fragment.Component != nil {
		component := &diffComponentFragmentDTO{
			Name:  fragment.Component.Name,
			Paths: append([]string(nil), fragment.Component.Paths...),
		}
		if fragment.Component.Imports != nil {
			component.Imports = &diffImportFragmentDTO{Exact: fragment.Component.Imports.Exact}
		}
		dto.Component = component
	}
	if fragment.Rule != nil {
		dto.Rule = &diffRuleFragmentDTO{
			From:     fragment.Rule.From,
			Priority: fragment.Rule.Priority,
			Kind:     fragment.Rule.Kind,
		}
	}
	if fragment.AllowEntry != nil {
		allowEntry := &diffAllowEntryFragmentDTO{
			Capability: fragment.AllowEntry.Capability,
			Kind:       fragment.AllowEntry.Kind,
		}
		if fragment.AllowEntry.Target != nil {
			allowEntry.Target = &diffTargetFragmentDTO{
				Same:          fragment.AllowEntry.Target.Same,
				Component:     fragment.AllowEntry.Target.Component,
				AllFirstParty: fragment.AllowEntry.Target.AllFirstParty,
			}
		}
		dto.AllowEntry = allowEntry
	}
	if fragment.Capability != nil {
		dto.Capability = &diffCapabilityFragmentDTO{
			Name:          fragment.Capability.Name,
			Target:        fragment.Capability.Target,
			Package:       fragment.Capability.Package,
			Functions:     append([]string(nil), fragment.Capability.Functions...),
			ReasonHash:    fragment.Capability.ReasonHash,
			OwnerHash:     fragment.Capability.OwnerHash,
			ReferenceHash: fragment.Capability.ReferenceHash,
		}
	}
	if fragment.Exception != nil {
		dto.Exception = &diffExceptionFragmentDTO{
			ID:            fragment.Exception.ID,
			Source:        fragment.Exception.Source,
			Dependency:    fragment.Exception.Dependency,
			ReasonHash:    fragment.Exception.ReasonHash,
			OwnerHash:     fragment.Exception.OwnerHash,
			ReferenceHash: fragment.Exception.ReferenceHash,
			ExpiresOn:     fragment.Exception.ExpiresOn,
		}
	}
	if fragment.Contexts != nil {
		dto.Contexts = &diffContextsFragmentDTO{
			Mode:   fragment.Contexts.Mode,
			Values: append([]string{}, fragment.Contexts.Values...),
		}
	}
	if fragment.Limits != nil {
		dto.Limits = &diffLimitsFragmentDTO{MaxFindings: fragment.Limits.MaxFindings}
	}
	return dto
}
