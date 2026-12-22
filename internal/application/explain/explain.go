package explain

import (
	"context"
	"fmt"

	applicationcheck "github.com/soulcodex/valado/internal/application/check"
	applicationpolicy "github.com/soulcodex/valado/internal/application/port"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
)

const (
	codeFindingNotObserved    = "finding-not-observed"
	messageFindingNotObserved = "the requested finding was not observed"
)

// Request identifies one finding ID plus the same optional root and config
// override accepted by check.
type Request struct {
	FindingID string
	Root      string
	Config    string
}

// Dependencies are the application-owned use cases consumed by explain.
type Dependencies struct {
	Check *applicationcheck.Check
}

// Explain replays one complete check run and explains a stable finding ID.
type Explain struct {
	check *applicationcheck.Check
}

// New constructs the explain use case.
func New(dependencies Dependencies) (*Explain, error) {
	if dependencies.Check == nil {
		return nil, fmt.Errorf("explain dependency check must be set")
	}
	return &Explain{check: dependencies.Check}, nil
}

// Explain parses the exact finding-ID syntax before target resolution, then
// replays the same full analysis as check without narrowing it to the target.
func (e *Explain) Explain(ctx context.Context, request Request) (Result, error) {
	target, err := domainanalysis.ParseFindingID(request.FindingID)
	if err != nil {
		return Result{}, fmt.Errorf("%w: parse finding id", applicationpolicy.ErrInvalidInvocation)
	}
	execution, err := e.check.Observe(ctx, applicationpolicy.Request{
		Root:   request.Root,
		Config: request.Config,
	}, target)
	if err != nil {
		return Result{}, err
	}
	result := execution.Result()
	switch result.State() {
	case domainanalysis.StateInvalidPolicy, domainanalysis.StateIncomplete:
		return resultFromCheck(result)
	case domainanalysis.StatePass, domainanalysis.StateViolation:
	default:
		return Result{}, fmt.Errorf("unsupported explain source state %q", result.State())
	}

	observation, observed := execution.Observation()
	if !observed {
		return notObserved(result)
	}
	return explained(result, observation)
}

func resultFromCheck(result applicationcheck.Result) (Result, error) {
	policyHash, _ := result.PolicyHash()
	config, _ := result.Config()
	return NewResult(ResultInput{
		State:      result.State(),
		PolicyHash: policyHash,
		Config:     config,
		Summary:    result.Summary(),
		Findings:   result.Findings(),
	})
}

func notObserved(result applicationcheck.Result) (Result, error) {
	finding, err := applicationcheck.NewBaselineFinding(applicationcheck.BaselineFindingInput{
		State:   domainanalysis.StateIncomplete,
		Code:    codeFindingNotObserved,
		Message: messageFindingNotObserved,
	})
	if err != nil {
		return Result{}, err
	}
	counts := result.Summary().Counts()
	counts.Incomplete++
	summary, err := domainanalysis.NewResultSummary(counts, result.Summary().Truncated())
	if err != nil {
		return Result{}, err
	}
	policyHash, _ := result.PolicyHash()
	config, _ := result.Config()
	return NewResult(ResultInput{
		State:      domainanalysis.StateIncomplete,
		PolicyHash: policyHash,
		Config:     config,
		Summary:    summary,
		Findings:   []applicationcheck.Finding{finding},
	})
}

func explained(result applicationcheck.Result, observation applicationcheck.Observation) (Result, error) {
	policyHash, _ := result.PolicyHash()
	config, _ := result.Config()
	explanation := observation.Explanation()
	return NewResult(ResultInput{
		State:       domainanalysis.StateViolation,
		PolicyHash:  policyHash,
		Config:      config,
		Summary:     result.Summary(),
		Findings:    []applicationcheck.Finding{observation.Finding()},
		Explanation: &explanation,
	})
}
