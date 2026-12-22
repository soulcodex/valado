package changeguard

import (
	"context"
	"fmt"
	"time"

	applicationcheck "github.com/soulcodex/valado/internal/application/check"
	applicationconfigcheck "github.com/soulcodex/valado/internal/application/configcheck"
	applicationpolicydiff "github.com/soulcodex/valado/internal/application/policydiff"
	applicationpolicy "github.com/soulcodex/valado/internal/application/port"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	domainchangeguard "github.com/soulcodex/valado/internal/domain/changeguard"
	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

type policyAssessor struct {
	configChecks *applicationconfigcheck.ConfigCheck
	checks       *applicationcheck.Check
	targets      applicationpolicy.TargetResolver
	manifests    applicationpolicy.ManifestCompiler
}

type policyEvidence struct {
	baseline   domainchangeguard.Baseline
	candidate  domainchangeguard.Candidate
	comparison PolicyComparison
	impact     Impact
}

func newPolicyAssessor(dependencies Dependencies) (*policyAssessor, error) {
	if dependencies.ConfigChecks == nil {
		return nil, fmt.Errorf("guard configuration check must be set")
	}
	if dependencies.Checks == nil {
		return nil, fmt.Errorf("guard dependency check must be set")
	}
	if dependencies.Targets == nil {
		return nil, fmt.Errorf("guard target resolver must be set")
	}
	if dependencies.Manifests == nil {
		return nil, fmt.Errorf("guard manifest compiler must be set")
	}
	return &policyAssessor{
		configChecks: dependencies.ConfigChecks,
		checks:       dependencies.Checks,
		targets:      dependencies.Targets,
		manifests:    dependencies.Manifests,
	}, nil
}

func (a *policyAssessor) assess(
	ctx context.Context,
	pair SnapshotPair,
	request Request,
	at time.Time,
) (policyEvidence, error) {
	baselineResult, baselinePlan, hasPlan, err := a.validateBaseline(ctx, pair, request, at)
	if err != nil {
		return policyEvidence{}, err
	}
	baseline := domainchangeguard.NewBaseline(baselineResult)
	if baseline.Ready() && !hasPlan {
		return policyEvidence{}, fmt.Errorf("baseline pass is missing a compiled plan")
	}
	comparison := PolicyComparison{Path: request.PolicyPath()}
	candidatePlan, compiled := a.compileCandidate(ctx, pair.Candidate.Directory, request.Config(), at)
	if baseline.Ready() && compiled {
		changes := applicationpolicydiff.ComparePlans(baselinePlan, candidatePlan)
		comparison.Comparable = true
		comparison.Equivalent = baselinePlan.Hash() == candidatePlan.Hash()
		comparison.Count = len(changes)
		limit := min(baselinePlan.Limits().MaxFindings(), candidatePlan.Limits().MaxFindings())
		if len(changes) > limit {
			changes = changes[:limit]
			comparison.Truncated = true
		}
		comparison.Changes = changes
	}

	impact, err := a.candidateImpact(ctx, pair.Candidate.Directory, request.Config(), at)
	if err != nil {
		return policyEvidence{}, err
	}
	candidateOutcome := domainchangeguard.CandidateOutcome(impact.ConfigState, impact.CheckState)
	candidateImpact, err := domainchangeguard.NewCandidateImpact(candidateOutcome, candidateComplete(impact))
	if err != nil {
		return policyEvidence{}, err
	}
	return policyEvidence{
		baseline:   baseline,
		candidate:  domainchangeguard.NewCandidate(compiled, candidateImpact),
		comparison: comparison,
		impact:     impact,
	}, nil
}

func (a *policyAssessor) validateBaseline(
	ctx context.Context,
	pair SnapshotPair,
	request Request,
	at time.Time,
) (domainanalysis.ResultState, domainpolicy.PolicyPlan, bool, error) {
	baseline, err := a.configChecks.ValidateAt(ctx, applicationpolicy.Request{
		Root:   pair.Base.Directory,
		Config: request.Config(),
	}, at)
	if err != nil {
		return "", domainpolicy.PolicyPlan{}, false, err
	}
	plan, hasPlan := baseline.Plan()
	return baseline.Result().State(), plan, hasPlan, nil
}

func (a *policyAssessor) compileCandidate(
	ctx context.Context,
	root, config string,
	at time.Time,
) (domainpolicy.PolicyPlan, bool) {
	target, failure := a.targets.ResolveRead(ctx, applicationpolicy.Request{Root: root, Config: config})
	if failure != nil {
		return domainpolicy.PolicyPlan{}, false
	}
	plan, failure := a.manifests.Compile(ctx, target, at)
	return plan, failure == nil
}

func (a *policyAssessor) candidateImpact(
	ctx context.Context,
	root, config string,
	at time.Time,
) (Impact, error) {
	configResult, err := a.configChecks.ValidateAt(ctx, applicationpolicy.Request{Root: root, Config: config}, at)
	if err != nil {
		return Impact{}, err
	}
	checkResult, err := a.checks.CheckAt(ctx, applicationpolicy.Request{Root: root, Config: config}, at)
	if err != nil {
		return Impact{}, err
	}
	return Impact{
		ConfigAvailable: true,
		ConfigState:     configResult.Result().State(),
		ConfigSummary:   configResult.Result().Summary(),
		ConfigFindings:  configResult.Result().Findings(),
		CheckAvailable:  true,
		CheckState:      checkResult.State(),
		CheckSummary:    checkResult.Summary(),
		CheckFindings:   checkResult.Findings(),
	}, nil
}

func candidateComplete(impact Impact) bool {
	if !impact.ConfigAvailable || !impact.CheckAvailable {
		return false
	}
	if impact.ConfigState == domainanalysis.StateIncomplete ||
		impact.CheckState == domainanalysis.StateIncomplete {
		return false
	}
	if impact.CheckSummary.Counts().Incomplete != 0 {
		return false
	}
	for _, finding := range impact.ConfigFindings {
		if incompleteFinding(finding.State(), finding.Code().String()) {
			return false
		}
	}
	for _, finding := range impact.CheckFindings {
		if incompleteFinding(finding.State(), finding.Code().String()) {
			return false
		}
	}
	return true
}

func incompleteFinding(state domainanalysis.ResultState, code string) bool {
	const capabilityUnavailable = "adapter-capability-unavailable"
	return state == domainanalysis.StateIncomplete || code == capabilityUnavailable
}
