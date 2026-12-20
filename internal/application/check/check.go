package check

import (
	"context"
	"fmt"
	"time"

	appanalysis "github.com/soulcodex/valado/internal/application/analysis"
	"github.com/soulcodex/valado/internal/application/port"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
)

const verifierQueueLimit = 4096

// Dependencies are the application-owned ports consumed by a dependency check.
type Dependencies struct {
	Targets   port.TargetResolver
	Manifests port.ManifestCompiler
	Adapter   port.Adapter
}

// Check evaluates verified direct dependency evidence against one policy plan.
type Check struct {
	targets   port.TargetResolver
	manifests port.ManifestCompiler
	adapter   port.Adapter
}

// New constructs the dependency-check use case.
func New(dependencies Dependencies) (*Check, error) {
	if dependencies.Targets == nil {
		return nil, fmt.Errorf("check target resolver must be set")
	}
	if dependencies.Manifests == nil {
		return nil, fmt.Errorf("check manifest compiler must be set")
	}
	if dependencies.Adapter == nil {
		return nil, fmt.Errorf("check analysis adapter must be set")
	}
	return &Check{
		targets:   dependencies.Targets,
		manifests: dependencies.Manifests,
		adapter:   dependencies.Adapter,
	}, nil
}

// Check completes one read-only dependency policy evaluation.
func (c *Check) Check(ctx context.Context, request port.Request) (Result, error) {
	return c.CheckAt(ctx, request, time.Now())
}

// CheckAt completes one read-only dependency policy evaluation at the supplied
// evaluation instant so expiry-sensitive work can share one coherent instant.
func (c *Check) CheckAt(ctx context.Context, request port.Request, at time.Time) (Result, error) {
	execution, err := c.executeAt(ctx, request, nil, at)
	return execution.Result(), err
}

// Observe completes the same full dependency policy evaluation as Check and
// retains the canonical observation for one requested finding ID. The finding ID
// never narrows the target, analysis request, adapter scope, or verifier run.
func (c *Check) Observe(
	ctx context.Context,
	request port.Request,
	target domainanalysis.FindingID,
) (Execution, error) {
	if target.IsZero() {
		return Execution{}, fmt.Errorf("observed finding id must not be zero")
	}
	return c.executeAt(ctx, request, &target, time.Now())
}

func (c *Check) executeAt(
	ctx context.Context,
	request port.Request,
	target *domainanalysis.FindingID,
	at time.Time,
) (Execution, error) {
	repositoryTarget, failure := c.targets.ResolveRead(ctx, request)
	if failure != nil {
		return executionForResult(baselineForFailure(*failure))
	}

	plan, failure := c.manifests.Compile(ctx, repositoryTarget, at)
	if failure != nil {
		return executionForResult(baselineForFailure(*failure))
	}

	capabilities, err := c.adapter.Describe(ctx)
	if err != nil {
		return executionForResult(c.descriptionIncomplete(repositoryTarget))
	}
	identity := capabilities.Identity()

	if err := ctx.Err(); err != nil {
		return executionForResult(c.analysisIncomplete(repositoryTarget, plan, identity))
	}

	var requests []domainanalysis.CapabilityRequest
	if capabilities.CapabilityResolution() {
		generated, requestErr := capabilityRequests(plan)
		if requestErr != nil {
			return executionForResult(c.analysisIncomplete(repositoryTarget, plan, identity))
		}
		requests = generated
	}
	analysisRequest, err := domainanalysis.NewAnalysisRequest(repositoryTarget, plan.Hash(), requests)
	if err != nil {
		return executionForResult(c.analysisIncomplete(repositoryTarget, plan, identity))
	}
	evaluator := domainanalysis.NewEvaluator(plan, at)
	evaluation := newEvaluation(plan, identity, target, capabilities.CapabilityResolution())
	verifier, err := appanalysis.NewVerifier(
		appanalysis.Options{QueueLimit: verifierQueueLimit},
		evaluation.consume(evaluator),
	)
	if err != nil {
		return executionForResult(c.analysisIncomplete(repositoryTarget, plan, identity))
	}
	summary, err := verifier.Verify(ctx, c.adapter, analysisRequest)
	if err != nil {
		return executionForResult(c.analysisIncomplete(repositoryTarget, plan, identity))
	}
	if err := evaluation.assessCapabilities(evaluator); err != nil {
		return executionForResult(c.analysisIncomplete(repositoryTarget, plan, identity))
	}
	result, err := evaluation.finish(repositoryTarget, plan, summary)
	if err != nil {
		return Execution{}, err
	}
	return Execution{result: result, observation: evaluation.observation}, nil
}
