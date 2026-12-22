package jsonoutput

import (
	"encoding/json"
	"fmt"
	"io"

	applicationchangeguard "github.com/soulcodex/valado/internal/application/changeguard"
	applicationconfigcheck "github.com/soulcodex/valado/internal/application/configcheck"
	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

const guardResultKind = "GuardResult"

const guardOperation = "guard result"

type GuardResult struct {
	APIVersion         string         `json:"apiVersion"`
	Kind               string         `json:"kind"`
	Result             string         `json:"result"`
	Classification     string         `json:"classification"`
	Base               GuardRevision  `json:"base"`
	Candidate          GuardRevision  `json:"candidate"`
	Context            GuardContext   `json:"context"`
	Policy             GuardPolicy    `json:"policy"`
	Paths              GuardPathSet   `json:"paths"`
	Controls           GuardPathSet   `json:"controls"`
	CandidateImpact    *GuardImpact   `json:"candidateImpact,omitempty"`
	TechnicalReady     bool           `json:"technicalReady"`
	ProposalReviewable bool           `json:"proposalReviewable"`
	ReviewRequired     bool           `json:"reviewRequired"`
	Findings           []GuardFinding `json:"findings"`
}

type GuardRevision struct {
	Kind        string `json:"kind"`
	OID         string `json:"oid"`
	IndexDigest string `json:"indexDigest,omitempty"`
}

type GuardContext struct {
	Expected any  `json:"expected"`
	Observed any  `json:"observed,omitempty"`
	Verified bool `json:"verified"`
}

type GuardContextValue struct {
	GoVersion string `json:"goVersion"`
	GOOS      string `json:"goos"`
	GOARCH    string `json:"goarch"`
	CGO       bool   `json:"cgo"`
}

type GuardPolicy struct {
	Path        string          `json:"path"`
	Comparable  bool            `json:"comparable"`
	Equivalent  *bool           `json:"equivalent,omitempty"`
	ChangeCount int             `json:"changeCount"`
	Truncated   bool            `json:"truncated"`
	Changes     []diffChangeDTO `json:"changes"`
}

type GuardPathSet struct {
	Count     int      `json:"count"`
	Truncated bool     `json:"truncated"`
	Paths     []string `json:"paths"`
}

type GuardImpact struct {
	Config *GuardConfigImpact `json:"config,omitempty"`
	Check  *GuardCheckImpact  `json:"check,omitempty"`
}

type GuardConfigImpact struct {
	State    string       `json:"state"`
	Summary  summaryDTO   `json:"summary"`
	Findings []findingDTO `json:"findings"`
}

type GuardCheckImpact struct {
	State    string            `json:"state"`
	Summary  summaryDTO        `json:"summary"`
	Findings []checkFindingDTO `json:"findings"`
}

type GuardFinding struct {
	State   string `json:"state"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (Renderer) RenderGuard(writer io.Writer, result applicationchangeguard.Result) error {
	dto := GuardResult{
		APIVersion:         domainpolicy.APIVersion,
		Kind:               guardResultKind,
		Result:             result.State().String(),
		Classification:     string(result.Classification()),
		Base:               guardRevision(result.Base()),
		Candidate:          guardRevision(result.Candidate()),
		Context:            guardContext(result),
		Policy:             guardPolicy(result.Policy()),
		Paths:              guardPathSet(result.ChangedPaths()),
		Controls:           guardPathSet(result.ChangedControls()),
		TechnicalReady:     result.TechnicalReady(),
		ProposalReviewable: result.ProposalReviewable(),
		ReviewRequired:     result.ReviewRequired(),
		Findings:           make([]GuardFinding, 0, len(result.Findings())),
	}
	if impact := guardImpact(result.Impact()); impact != nil {
		dto.CandidateImpact = impact
	}
	for _, finding := range result.Findings() {
		dto.Findings = append(dto.Findings, GuardFinding{
			State:   finding.State.String(),
			Code:    finding.Code.String(),
			Message: finding.Message.String(),
		})
	}
	encoded, err := json.Marshal(dto)
	if err != nil {
		return fmt.Errorf("marshal %s: %w", guardOperation, err)
	}
	return writeCanonical(writer, encoded, guardOperation)
}

func guardRevision(revision applicationchangeguard.Revision) GuardRevision {
	return GuardRevision{
		Kind:        string(revision.Kind),
		OID:         revision.OID,
		IndexDigest: revision.IndexDigest,
	}
}

func guardContext(result applicationchangeguard.Result) GuardContext {
	expected := result.Expected()
	if goContext, ok := expected.Go(); ok {
		observed, _ := result.Observed().Go()
		return GuardContext{
			Expected: guardGoContextValue(goContext),
			Observed: guardGoContextValue(observed),
			Verified: result.ContextVerified(),
		}
	}
	context := GuardContext{Verified: result.ContextVerified()}
	if typeScript, ok := expected.TypeScript(); ok {
		context.Expected = guardTypeScriptExpectedValue(typeScript)
	}
	if observation, ok := result.Observed().TypeScript(); ok {
		context.Observed = guardTypeScriptObservedValue(observation)
	}
	return context
}

func guardGoContextValue(context applicationchangeguard.GoContext) GuardContextValue {
	return GuardContextValue{
		GoVersion: context.GoVersion,
		GOOS:      context.GOOS,
		GOARCH:    context.GOARCH,
		CGO:       context.CGO,
	}
}

func guardPolicy(comparison applicationchangeguard.PolicyComparison) GuardPolicy {
	dto := GuardPolicy{
		Path:        comparison.Path,
		Comparable:  comparison.Comparable,
		ChangeCount: comparison.Count,
		Truncated:   comparison.Truncated,
		Changes:     make([]diffChangeDTO, 0, len(comparison.Changes)),
	}
	if comparison.Comparable {
		equivalent := comparison.Equivalent
		dto.Equivalent = &equivalent
	}
	for _, change := range comparison.Changes {
		dto.Changes = append(dto.Changes, diffChangeDTO{
			Action:   string(change.Action),
			Entity:   string(change.Entity),
			Identity: change.Identity,
			Before:   diffFragment(change.Before),
			After:    diffFragment(change.After),
		})
	}
	return dto
}

func guardPathSet(set applicationchangeguard.PathSet) GuardPathSet {
	return GuardPathSet{
		Count:     set.Count,
		Truncated: set.Truncated,
		Paths:     append([]string{}, set.Paths...),
	}
}

func guardImpact(impact applicationchangeguard.Impact) *GuardImpact {
	if !impact.ConfigAvailable && !impact.CheckAvailable {
		return nil
	}
	dto := &GuardImpact{}
	if impact.ConfigAvailable {
		configFindings := make([]findingDTO, 0, len(impact.ConfigFindings))
		for _, finding := range impact.ConfigFindings {
			configFindings = append(configFindings, configFindingFor(finding))
		}
		dto.Config = &GuardConfigImpact{
			State:    impact.ConfigState.String(),
			Summary:  summaryFor(impact.ConfigSummary),
			Findings: configFindings,
		}
	}
	if impact.CheckAvailable {
		checkFindings := make([]checkFindingDTO, 0, len(impact.CheckFindings))
		for _, finding := range impact.CheckFindings {
			checkFindings = append(checkFindings, checkFindingFor(finding))
		}
		dto.Check = &GuardCheckImpact{
			State:    impact.CheckState.String(),
			Summary:  summaryFor(impact.CheckSummary),
			Findings: checkFindings,
		}
	}
	return dto
}

func configFindingFor(finding applicationconfigcheck.Finding) findingDTO {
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
	return entry
}
