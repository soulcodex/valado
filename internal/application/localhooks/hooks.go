package localhooks

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/soulcodex/valado/internal/application/changeguard"
	"github.com/soulcodex/valado/internal/application/port"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
)

// Dependencies are the application-owned ports consumed by managed hooks.
type Dependencies struct {
	Repository   Repository
	Snapshots    changeguard.Snapshotter
	Context      changeguard.ContextObserver
	ConfigChecks BaselineChecker
	Store        Store
	Executable   Executable
	Submission   Submission
}

// Hooks owns explicit managed local hook setup, removal and runtime checking.
type Hooks struct {
	repository   Repository
	snapshots    changeguard.Snapshotter
	context      changeguard.ContextObserver
	configChecks BaselineChecker
	store        Store
	executable   Executable
	submission   Submission
}

// New constructs the managed local hooks use case.
func New(dependencies Dependencies) (*Hooks, error) {
	if dependencies.Repository == nil ||
		dependencies.Snapshots == nil ||
		dependencies.Context == nil ||
		dependencies.ConfigChecks == nil ||
		dependencies.Store == nil ||
		dependencies.Executable == nil ||
		dependencies.Submission == nil {
		return nil, fmt.Errorf("managed hooks dependencies must be set")
	}
	return &Hooks{
		repository:   dependencies.Repository,
		snapshots:    dependencies.Snapshots,
		context:      dependencies.Context,
		configChecks: dependencies.ConfigChecks,
		store:        dependencies.Store,
		executable:   dependencies.Executable,
		submission:   dependencies.Submission,
	}, nil
}

// PrepareSetup validates the committed baseline and native context and inspects
// the existing owned state without writing.
func (h *Hooks) PrepareSetup(ctx context.Context, input SetupRequest) (PreparedSetup, error) {
	if err := ctx.Err(); err != nil {
		return PreparedSetup{}, err
	}
	layout, err := h.repository.Discover(ctx, input.Root)
	if err != nil {
		return PreparedSetup{}, err
	}
	if err := setupLocation(layout); err != nil {
		return PreparedSetup{}, err
	}
	observed, err := h.context.ObserveContext(ctx, layout.Root)
	if err != nil {
		return PreparedSetup{}, ErrBaselineInvalid
	}
	request, err := changeguard.NewRequest(changeguard.RequestInput{
		Root:     layout.Root,
		Base:     input.Base,
		Staged:   true,
		Config:   input.Config,
		Controls: input.Controls,
		Expected: expectedContext(observed),
	})
	if err != nil {
		return PreparedSetup{}, ErrInvalidInvocation
	}
	if err := h.validateBaseline(ctx, request); err != nil {
		return PreparedSetup{}, err
	}
	executable, err := h.executable.Resolve()
	if err != nil {
		return PreparedSetup{}, ErrExecutableUnavailable
	}
	receipt, err := NewReceipt(
		executable, request.Base(), request.PolicyPath(), request.Controls(), request.Expected(),
	)
	if err != nil {
		return PreparedSetup{}, ErrExecutableUnavailable
	}
	installation, err := h.store.Inspect(ctx, layout)
	if err != nil {
		return PreparedSetup{}, ErrInstallationInvalid
	}
	prepared := PreparedSetup{layout: layout, receipt: receipt}
	switch installation.State {
	case InstallationAbsent:
		return prepared, nil
	case InstallationOwned:
		if installation.Receipt.Equal(receipt) {
			prepared.already = true
			return prepared, nil
		}
		return PreparedSetup{}, ErrInstallationChanged
	default:
		return PreparedSetup{}, ErrInstallationChanged
	}
}

// Install writes the exact prepared owned pair after explicit authority.
func (h *Hooks) Install(ctx context.Context, prepared PreparedSetup) (SetupResult, error) {
	if err := ctx.Err(); err != nil {
		return SetupResult{}, err
	}
	if prepared.already {
		return SetupResult{state: SetupAlreadyInstalled, receipt: prepared.receipt}, nil
	}
	wrote, err := h.store.Install(ctx, prepared.layout, prepared.receipt)
	if err != nil {
		return SetupResult{}, err
	}
	state := SetupInstalled
	if !wrote {
		state = SetupAlreadyInstalled
	}
	return SetupResult{state: state, receipt: prepared.receipt}, nil
}

// PrepareRemoval inspects the existing owned state without removing anything.
func (h *Hooks) PrepareRemoval(ctx context.Context, input RemovalRequest) (PreparedRemoval, error) {
	if err := ctx.Err(); err != nil {
		return PreparedRemoval{}, err
	}
	layout, err := h.repository.Discover(ctx, input.Root)
	if err != nil {
		return PreparedRemoval{}, err
	}
	if !layout.DefaultHooks || layout.HooksPathConfigured ||
		(layout.HooksDirectoryKind != "absent" && layout.HooksDirectoryKind != "directory") {
		return PreparedRemoval{}, ErrHooksUnsupported
	}
	installation, err := h.store.Inspect(ctx, layout)
	if err != nil {
		return PreparedRemoval{}, ErrInstallationInvalid
	}
	switch installation.State {
	case InstallationAbsent:
		return PreparedRemoval{layout: layout, absent: true}, nil
	case InstallationOwned:
		return PreparedRemoval{layout: layout, receipt: installation.Receipt}, nil
	default:
		return PreparedRemoval{}, ErrInstallationChanged
	}
}

// Remove deletes only the exact unchanged owned pair after explicit authority.
func (h *Hooks) Remove(ctx context.Context, prepared PreparedRemoval) (RemovalResult, error) {
	if err := ctx.Err(); err != nil {
		return RemovalResult{}, err
	}
	if prepared.absent {
		return RemovalResult{state: RemovalNothing}, nil
	}
	removed, err := h.store.Remove(ctx, prepared.layout, prepared.receipt)
	if err != nil {
		return RemovalResult{}, err
	}
	state := RemovalNothing
	if removed {
		state = RemovalRemoved
	}
	return RemovalResult{state: state}, nil
}

// Check verifies the runtime receipt and runs the shared typed guard on the
// exact caller index.
func (h *Hooks) Check(ctx context.Context, request CheckRequest) (CheckResult, error) {
	if err := ctx.Err(); err != nil {
		return CheckResult{}, err
	}
	if !validDigest(request.Digest) {
		return CheckResult{}, ErrInvalidInvocation
	}
	layout, err := h.repository.Discover(ctx, request.Root)
	if err != nil {
		return CheckResult{}, ErrCheckFailed
	}
	installation, err := h.store.Inspect(ctx, layout)
	if err != nil {
		return CheckResult{}, ErrCheckFailed
	}
	if installation.State != InstallationOwned {
		return CheckResult{}, ErrInstallationInvalid
	}
	if installation.Digest != request.Digest {
		return CheckResult{}, ErrCheckFailed
	}
	current, err := h.executable.Resolve()
	if err != nil || current != installation.Receipt.Executable {
		return CheckResult{}, ErrCheckFailed
	}
	receipt := installation.Receipt
	guardRequest, err := changeguard.NewRequest(changeguard.RequestInput{
		Root:     layout.Root,
		Base:     receipt.Base,
		Staged:   true,
		Config:   receipt.Policy,
		Controls: receipt.Controls,
		Expected: receipt.Context,
	})
	if err != nil {
		return CheckResult{}, ErrCheckFailed
	}
	result, err := h.submission.Guard(ctx, guardRequest)
	if err != nil {
		return CheckResult{}, ErrCheckFailed
	}
	return CheckResult{result: result}, nil
}

func (h *Hooks) validateBaseline(ctx context.Context, request changeguard.Request) error {
	pair, err := h.snapshots.Snapshots(ctx, changeguard.SnapshotRequest{
		Root:      request.Root(),
		Base:      request.Base(),
		Candidate: "HEAD",
	})
	if err != nil {
		return baselineFailure(err)
	}
	if pair.Cleanup != nil {
		defer pair.Cleanup()
	}
	validation, err := h.configChecks.ValidateAt(ctx, port.Request{
		Root:   pair.Base.Directory,
		Config: request.Config(),
	}, time.Now())
	if err != nil {
		return ErrBaselineInvalid
	}
	if validation.Result().State() != domainanalysis.StatePass {
		return ErrBaselineInvalid
	}
	if pair.Verify != nil {
		if err := pair.Verify(); err != nil {
			return ErrBaselineInvalid
		}
	}
	return nil
}

func baselineFailure(err error) error {
	if errors.Is(err, changeguard.ErrInvalidInvocation) {
		return ErrInvalidInvocation
	}
	return ErrBaselineInvalid
}

func setupLocation(layout Layout) error {
	if layout.HooksPathConfigured || !layout.DefaultHooks {
		return ErrHooksUnsupported
	}
	if layout.HooksDirectoryKind != "absent" && layout.HooksDirectoryKind != "directory" {
		return ErrHooksUnsupported
	}
	if layout.PreCommitKind != "absent" && layout.ReceiptKind == "absent" {
		return ErrHooksUnsupported
	}
	return nil
}

func expectedContext(observed changeguard.NativeContext) changeguard.ExpectedContext {
	return changeguard.ExpectedContext(observed)
}

func validDigest(value string) bool {
	if len(value) != 64 {
		return false
	}
	for _, character := range value {
		if (character < '0' || character > '9') && (character < 'a' || character > 'f') {
			return false
		}
	}
	return true
}
