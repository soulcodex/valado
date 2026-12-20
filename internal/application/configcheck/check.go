package configcheck

import (
	"context"
	"fmt"
	"time"

	appanalysis "github.com/soulcodex/valado/internal/application/analysis"
	"github.com/soulcodex/valado/internal/application/port"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	"github.com/soulcodex/valado/internal/domain/policy"
)

const verifierQueueLimit = 4096

// Dependencies are the application-owned ports consumed by a configuration
// check.
type Dependencies struct {
	Targets   TargetResolver
	Manifests ManifestCompiler
	Adapter   port.Adapter
}

// ConfigCheck orchestrates baseline policy compilation and stream-verified
// analysis without evaluating ordinary dependency policy.
type ConfigCheck struct {
	targets   TargetResolver
	manifests ManifestCompiler
	adapter   port.Adapter
}

// New constructs the baseline configuration-check use case.
func New(dependencies Dependencies) (*ConfigCheck, error) {
	if dependencies.Targets == nil {
		return nil, fmt.Errorf("config check target resolver must be set")
	}
	if dependencies.Manifests == nil {
		return nil, fmt.Errorf("config check manifest compiler must be set")
	}
	if dependencies.Adapter == nil {
		return nil, fmt.Errorf("config check analysis adapter must be set")
	}
	return &ConfigCheck{
		targets:   dependencies.Targets,
		manifests: dependencies.Manifests,
		adapter:   dependencies.Adapter,
	}, nil
}

// Check completes one read-only baseline policy and adapter-compatibility
// check. Ordinary dependency permissions are never evaluated.
func (c *ConfigCheck) Check(ctx context.Context, request Request) (Result, error) {
	validation, err := c.ValidateAt(ctx, request, time.Now())
	if err != nil {
		return Result{}, err
	}
	return validation.Result(), nil
}

// Validation couples the exact policy plan that passed the full baseline
// pipeline with its result. The plan is absent unless the result is a pass.
type Validation struct {
	result Result
	plan   policy.PolicyPlan
}

// Result returns the completed baseline result.
func (v Validation) Result() Result { return v.result }

// Plan returns the exact validated plan when the baseline result passed.
func (v Validation) Plan() (policy.PolicyPlan, bool) {
	return v.plan, !v.plan.Hash().IsZero()
}

// ValidateAt completes the baseline pipeline once at the supplied evaluation
// instant. It is the single operation that owns target, manifest, adapter, and
// applicability validation for a baseline result.
func (c *ConfigCheck) ValidateAt(ctx context.Context, request Request, at time.Time) (Validation, error) {
	target, failure := c.targets.ResolveRead(ctx, Request{
		Root:   request.Root,
		Config: request.Config,
	})
	if failure != nil {
		result, err := c.resultForFailure(*failure)
		return Validation{result: result}, err
	}

	plan, failure := c.manifests.Compile(ctx, target, at)
	if failure != nil {
		result, err := c.resultForFailure(*failure)
		return Validation{result: result}, err
	}
	if err := ctx.Err(); err != nil {
		result, err := c.analysisIncomplete(target, plan)
		return Validation{result: result}, err
	}

	capabilityResolution := false
	if len(plan.Capabilities()) > 0 {
		capabilities, err := c.adapter.Describe(ctx)
		if err != nil {
			result, err := c.analysisIncomplete(target, plan)
			return Validation{result: result}, err
		}
		capabilityResolution = capabilities.CapabilityResolution()
	}

	var requests []domainanalysis.CapabilityRequest
	if capabilityResolution {
		generated, err := capabilityRequests(plan)
		if err != nil {
			return Validation{}, err
		}
		requests = generated
	}
	analysisRequest, err := domainanalysis.NewAnalysisRequest(target, plan.Hash(), requests)
	if err != nil {
		result, err := c.analysisIncomplete(target, plan)
		return Validation{result: result}, err
	}
	collector := &evidenceCollector{
		limit:       plan.Limits().MaxFindings(),
		sourceUnits: make(map[string]policy.LogicalPath),
		targetUnits: make(map[string]policy.LogicalPath),
		imports:     make(map[string]domainanalysis.DependencyID),
	}
	verifier, err := appanalysis.NewVerifier(
		appanalysis.Options{QueueLimit: verifierQueueLimit},
		collector.consume,
	)
	if err != nil {
		result, err := c.analysisIncomplete(target, plan)
		return Validation{result: result}, err
	}
	summary, err := verifier.Verify(ctx, c.adapter, analysisRequest)
	if err != nil {
		result, err := c.analysisIncomplete(target, plan)
		return Validation{result: result}, err
	}
	result, err := c.verifiedResult(target, plan, at, summary, collector, capabilityResolution)
	if err != nil {
		return Validation{}, err
	}
	if result.State() != domainanalysis.StatePass {
		return Validation{result: result}, nil
	}
	return Validation{result: result, plan: plan}, nil
}
