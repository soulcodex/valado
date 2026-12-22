package policydiff

import (
	"context"
	"fmt"
	"time"

	applicationconfigcheck "github.com/soulcodex/valado/internal/application/configcheck"
	applicationpolicy "github.com/soulcodex/valado/internal/application/port"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

// Dependencies are the application-owned capabilities consumed by a policy
// comparison.
type Dependencies struct {
	Checks *applicationconfigcheck.ConfigCheck
}

// Request identifies two explicit repository roots and their optional config
// overrides.
type Request struct {
	BaseRoot        string
	CandidateRoot   string
	BaseConfig      string
	CandidateConfig string
}

// Diff validates and compares two semantic policies.
type Diff struct {
	checks *applicationconfigcheck.ConfigCheck
}

// New constructs the policy-diff use case.
func New(dependencies Dependencies) (*Diff, error) {
	if dependencies.Checks == nil {
		return nil, fmt.Errorf("policy diff config check must be set")
	}
	return &Diff{checks: dependencies.Checks}, nil
}

// Compare validates both roots at one instant and compares their semantic
// plans.
func (d *Diff) Compare(ctx context.Context, request Request) (Result, error) {
	return d.CompareAt(ctx, request, time.Now())
}

// CompareAt validates both roots at the supplied evaluation instant so
// exception expiry cannot depend on validation order.
func (d *Diff) CompareAt(ctx context.Context, request Request, at time.Time) (Result, error) {
	if request.BaseRoot == "" || request.CandidateRoot == "" {
		return Result{}, fmt.Errorf("compare policy targets: %w", applicationpolicy.ErrInvalidInvocation)
	}
	base, err := d.checks.ValidateAt(ctx, applicationpolicy.Request{
		Root:   request.BaseRoot,
		Config: request.BaseConfig,
	}, at)
	if err != nil {
		return Result{}, fmt.Errorf("validate base policy: %w", err)
	}
	candidate, err := d.checks.ValidateAt(ctx, applicationpolicy.Request{
		Root:   request.CandidateRoot,
		Config: request.CandidateConfig,
	}, at)
	if err != nil {
		return Result{}, fmt.Errorf("validate candidate policy: %w", err)
	}
	return buildResult(base, candidate)
}

func buildResult(base, candidate applicationconfigcheck.Validation) (Result, error) {
	baseResult := base.Result()
	candidateResult := candidate.Result()
	baseHash, baseHasHash := baseResult.PolicyHash()
	candidateHash, candidateHasHash := candidateResult.PolicyHash()
	input := ResultInput{
		State:         aggregateState(baseResult.State(), candidateResult.State()),
		BaseHash:      baseHash,
		CandidateHash: candidateHash,
		Findings:      append(findingsFor(SideBase, baseResult), findingsFor(SideCandidate, candidateResult)...),
	}
	if input.State == domainanalysis.StatePass {
		basePlan, ok := base.Plan()
		if !ok {
			return Result{}, fmt.Errorf("base policy passed without a validated plan")
		}
		candidatePlan, ok := candidate.Plan()
		if !ok {
			return Result{}, fmt.Errorf("candidate policy passed without a validated plan")
		}
		if !baseHasHash || !candidateHasHash {
			return Result{}, fmt.Errorf("completed policy comparison is missing a policy hash")
		}
		changes := comparePlans(basePlan, candidatePlan)
		equivalent := basePlan.Hash() == candidatePlan.Hash()
		input.Equivalent = &equivalent
		input.ChangeCount = len(changes)
		input.Changes = boundChanges(changes, comparisonLimit(basePlan, candidatePlan))
	}
	return NewResult(input)
}

func aggregateState(base, candidate domainanalysis.ResultState) domainanalysis.ResultState {
	if base == domainanalysis.StateInvalidPolicy || candidate == domainanalysis.StateInvalidPolicy {
		return domainanalysis.StateInvalidPolicy
	}
	if base == domainanalysis.StatePass && candidate == domainanalysis.StatePass {
		return domainanalysis.StatePass
	}
	return domainanalysis.StateIncomplete
}

func findingsFor(side Side, result applicationconfigcheck.Result) []Finding {
	if result.State() == domainanalysis.StatePass {
		return nil
	}
	findings := result.Findings()
	converted := make([]Finding, 0, len(findings))
	for _, finding := range findings {
		entry := Finding{
			Side:    side,
			State:   finding.State(),
			Code:    finding.Code(),
			Message: finding.Message(),
		}
		if location, ok := finding.Location(); ok {
			entry.Location = &Location{
				Path:   location.Path(),
				Line:   location.Line(),
				Column: location.Column(),
			}
		}
		converted = append(converted, entry)
	}
	return converted
}

func comparisonLimit(base, candidate domainpolicy.PolicyPlan) int {
	limit := base.Limits().MaxFindings()
	if candidateLimit := candidate.Limits().MaxFindings(); candidateLimit < limit {
		return candidateLimit
	}
	return limit
}

func boundChanges(changes []Change, limit int) []Change {
	if len(changes) <= limit {
		return changes
	}
	return changes[:limit]
}
