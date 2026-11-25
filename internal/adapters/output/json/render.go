package jsonoutput

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/gowebpki/jcs"
	"github.com/soulcodex/valado/internal/application/check"
	"github.com/soulcodex/valado/internal/application/configcheck"
	"github.com/soulcodex/valado/internal/application/explain"
	"github.com/soulcodex/valado/internal/application/policydiff"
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
	TiedSourceUnits         unitListDTO `json:"tiedSourceUnits"`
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
			TiedSourceUnits:         unitList(report.Coverage.TiedSourceUnits),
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
		dto.Findings = append(dto.Findings, checkFindingFor(finding))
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

func checkFindingFor(finding check.Finding) checkFindingDTO {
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
