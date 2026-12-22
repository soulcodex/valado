package manifest

import (
	"context"
	"os"
	"time"

	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

// Compile reads the target's already-resolved policy file, applies the strict
// YAML, bundled-schema, and semantic pipeline, and returns an immutable policy
// plan. The evaluation instant is explicit so exception expiry is deterministic.
func Compile(ctx context.Context, target domainpolicy.RepositoryTarget, now time.Time) (domainpolicy.PolicyPlan, error) {
	if err := ctx.Err(); err != nil {
		return domainpolicy.PolicyPlan{}, newFailure(target.ConfigProvenance(), "cancelled",
			"policy compilation was cancelled", err)
	}
	data, err := os.ReadFile(target.Config())
	if err != nil {
		return domainpolicy.PolicyPlan{}, newFailure(target.ConfigProvenance(), "config-unreadable",
			"policy file could not be read", err)
	}
	if err := ctx.Err(); err != nil {
		return domainpolicy.PolicyPlan{}, newFailure(target.ConfigProvenance(), "cancelled",
			"policy compilation was cancelled", err)
	}

	source, failure := parseStrict(data, target.ConfigProvenance())
	if failure != nil {
		return domainpolicy.PolicyPlan{}, failure
	}

	var value any
	if err := source.root.Decode(&value); err != nil {
		return domainpolicy.PolicyPlan{}, source.failureAt(0, 0, "invalid-yaml",
			"policy manifest is not valid YAML", err)
	}
	schema, err := compilePolicySchema()
	if err != nil {
		return domainpolicy.PolicyPlan{}, source.failureAt(0, 0, "schema-unavailable",
			"policy schema is unavailable", err)
	}
	if err := schema.Validate(value); err != nil {
		return domainpolicy.PolicyPlan{}, schemaFailure(err, source)
	}

	var document manifestDocument
	if err := source.root.Decode(&document); err != nil {
		return domainpolicy.PolicyPlan{}, source.failureAt(0, 0, "invalid-policy-shape",
			"policy does not match the published schema", err)
	}
	return compileDocument(source, document, now)
}

func compileDocument(source *sourceDocument, document manifestDocument, now time.Time) (domainpolicy.PolicyPlan, error) {
	if document.APIVersion != domainpolicy.APIVersion {
		return domainpolicy.PolicyPlan{}, source.failure([]string{"apiVersion"},
			"unsupported-api-version", "unsupported apiVersion", nil)
	}

	components, componentByName, failure := compileComponents(source, document.Components)
	if failure != nil {
		return domainpolicy.PolicyPlan{}, failure
	}
	capabilities, capabilityByName, failure := compileCapabilities(source, document.Capabilities)
	if failure != nil {
		return domainpolicy.PolicyPlan{}, failure
	}
	rules, failure := compileRules(source, document.Rules, componentByName, capabilityByName)
	if failure != nil {
		return domainpolicy.PolicyPlan{}, failure
	}
	exceptions, failure := compileExceptions(source, document.Exceptions, now)
	if failure != nil {
		return domainpolicy.PolicyPlan{}, failure
	}
	contexts, failure := compileContexts(source, document.Contexts, components)
	if failure != nil {
		return domainpolicy.PolicyPlan{}, failure
	}
	limits, err := domainpolicy.NewLimits(document.Limits.MaxFindings)
	if err != nil {
		return domainpolicy.PolicyPlan{}, source.failure([]string{"limits", "max_findings"},
			"invalid-limit", err.Error(), err)
	}

	plan, err := domainpolicy.NewPolicyPlan(domainpolicy.PolicyPlanInput{
		Components:   components,
		Rules:        rules,
		Capabilities: capabilities,
		Exceptions:   exceptions,
		Contexts:     contexts,
		Limits:       limits,
	})
	if err != nil {
		return domainpolicy.PolicyPlan{}, source.failure(nil, "invalid-policy", err.Error(), err)
	}
	return plan, nil
}
