package changeguard

import (
	"context"
	"fmt"
	"time"

	"github.com/soulcodex/valado/internal/application/check"
	"github.com/soulcodex/valado/internal/application/configcheck"
	"github.com/soulcodex/valado/internal/application/port"
	changeguarddomain "github.com/soulcodex/valado/internal/domain/changeguard"
)

type Dependencies struct {
	Snapshots    Snapshotter
	Context      ContextObserver
	Controls     ControlInspector
	ConfigChecks *configcheck.ConfigCheck
	Checks       *check.Check
	Targets      port.TargetResolver
	Manifests    port.ManifestCompiler
}

type Guard struct {
	snapshots Snapshotter
	context   ContextObserver
	policy    *policyAssessor
	controls  *controlAssessor
}

func New(dependencies Dependencies) (*Guard, error) {
	if dependencies.Snapshots == nil {
		return nil, fmt.Errorf("guard revision snapshotter must be set")
	}
	if dependencies.Context == nil {
		return nil, fmt.Errorf("guard context observer must be set")
	}
	policy, err := newPolicyAssessor(dependencies)
	if err != nil {
		return nil, err
	}
	controls, err := newControlAssessor(dependencies)
	if err != nil {
		return nil, err
	}
	return &Guard{
		snapshots: dependencies.Snapshots,
		context:   dependencies.Context,
		policy:    policy,
		controls:  controls,
	}, nil
}

func (g *Guard) Guard(ctx context.Context, request Request) (Result, error) {
	at := time.Now()
	pair, err := g.snapshots.Snapshots(ctx, SnapshotRequest{
		Root:      request.Root(),
		Base:      request.Base(),
		Candidate: request.Candidate(),
		Staged:    request.Staged(),
	})
	if err != nil {
		return g.unavailable(request, err)
	}
	if pair.Cleanup != nil {
		defer pair.Cleanup()
	}

	policy, err := g.policy.assess(ctx, pair, request, at)
	if err != nil {
		return Result{}, mapExecutionError("assess policy", err)
	}
	controls, err := g.controls.assess(ctx, pair, request)
	if err != nil {
		return Result{}, fmt.Errorf("assess controls: %w", err)
	}
	observed, contextErr := g.context.ObserveContext(ctx, pair.Candidate.Directory)
	contextVerified := contextErr == nil && observed == expectedNative(request.Expected())
	if pair.Verify != nil {
		if err := pair.Verify(); err != nil {
			return g.rejected(request, pair)
		}
	}

	changed := diffSnapshots(pair.Base, pair.Candidate)
	otherChanged := excludePolicy(changed, request.PolicyPath())
	decision, err := decide(policy, controls, contextVerified, len(otherChanged))
	if err != nil {
		return Result{}, fmt.Errorf("decide guard outcome: %w", err)
	}
	return assessment{
		decision:     decision,
		revisions:    revisionEvidence{base: revisionFor(pair, false), candidate: revisionFor(pair, true)},
		context:      contextEvidence{expected: request.Expected(), observed: observed, verified: contextVerified},
		policy:       policy,
		controls:     controls,
		changedPaths: boundPaths(changed),
	}.result()
}

func decide(
	policy policyEvidence,
	controls controlEvidence,
	contextVerified bool,
	otherChanged int,
) (changeguarddomain.Decision, error) {
	change, err := changeguarddomain.NewChange(
		policy.comparison.Comparable && !policy.comparison.Equivalent,
		otherChanged,
		controls.changed.Count,
	)
	if err != nil {
		return changeguarddomain.Decision{}, err
	}
	verification := changeguarddomain.NewVerification(contextVerified, controls.complete)
	return changeguarddomain.NewEvidence(
		policy.baseline,
		policy.candidate,
		verification,
		change,
	).Decision(), nil
}

func revisionFor(pair SnapshotPair, candidate bool) Revision {
	if !candidate {
		return Revision{Kind: RevisionCommit, OID: pair.BaseCommit}
	}
	if pair.Staged {
		return Revision{
			Kind:        RevisionStaged,
			OID:         pair.CandidateCommit,
			IndexDigest: pair.CandidateIndexDigest,
		}
	}
	return Revision{Kind: RevisionCommit, OID: pair.CandidateCommit}
}

func expectedNative(expected ExpectedContext) NativeContext {
	return NativeContext(expected)
}
