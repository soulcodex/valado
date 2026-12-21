package localhooks

import (
	"context"
	"fmt"

	applicationchangeguard "github.com/soulcodex/valado/internal/application/changeguard"
)

// Dependencies are the application-owned ports consumed by managed hooks.
type Dependencies struct {
	Repository Repository
	Snapshots  applicationchangeguard.Snapshotter
	Selector   Selector
	Store      Store
	Executable Executable
}

// Hooks owns explicit managed local hook setup, removal and runtime checking.
type Hooks struct {
	repository Repository
	snapshots  applicationchangeguard.Snapshotter
	selector   Selector
	store      Store
	executable Executable
}

// New constructs the managed local hooks use case.
func New(dependencies Dependencies) (*Hooks, error) {
	if dependencies.Repository == nil ||
		dependencies.Snapshots == nil ||
		dependencies.Selector == nil ||
		dependencies.Store == nil ||
		dependencies.Executable == nil {
		return nil, fmt.Errorf("managed hooks dependencies must be set")
	}
	return &Hooks{
		repository: dependencies.Repository,
		snapshots:  dependencies.Snapshots,
		selector:   dependencies.Selector,
		store:      dependencies.Store,
		executable: dependencies.Executable,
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
	if input.Selection.IsZero() {
		return PreparedSetup{}, ErrInvalidInvocation
	}
	selected, err := h.selector.SelectHooks(input.Selection, []string{layout.Root})
	if err != nil {
		return PreparedSetup{}, ErrHooksUnsupported
	}
	initial, err := h.initialExpected(ctx, layout.Root, input.Selection, selected)
	if err != nil {
		return PreparedSetup{}, ErrBaselineInvalid
	}
	shape, err := applicationchangeguard.NewRequest(applicationchangeguard.RequestInput{
		Root:     layout.Root,
		Base:     input.Base,
		Staged:   true,
		Config:   input.Config,
		Controls: input.Controls,
		Expected: initial,
	})
	if err != nil {
		return PreparedSetup{}, ErrInvalidInvocation
	}
	expected, err := h.validateBaseline(ctx, shape, selected, initial)
	if err != nil {
		return PreparedSetup{}, err
	}
	request, err := applicationchangeguard.NewRequest(applicationchangeguard.RequestInput{
		Root:     shape.Root(),
		Base:     shape.Base(),
		Staged:   true,
		Config:   shape.Config(),
		Controls: shape.Controls(),
		Expected: expected,
	})
	if err != nil {
		return PreparedSetup{}, ErrInvalidInvocation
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
		return SetupResult{state: SetupAlreadyInstalled}, nil
	}
	wrote, err := h.store.Install(ctx, prepared.layout, prepared.receipt)
	if err != nil {
		return SetupResult{}, err
	}
	state := SetupInstalled
	if !wrote {
		state = SetupAlreadyInstalled
	}
	return SetupResult{state: state}, nil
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
	selection, err := receiptSelection(receipt.Context)
	if err != nil {
		return CheckResult{}, ErrCheckFailed
	}
	selected, err := h.selector.SelectHooks(selection, []string{layout.Root})
	if err != nil {
		return CheckResult{}, ErrCheckFailed
	}
	guardRequest, err := applicationchangeguard.NewRequest(applicationchangeguard.RequestInput{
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
	result, err := selected.Submission.Guard(ctx, guardRequest)
	if err != nil {
		return CheckResult{}, ErrCheckFailed
	}
	return CheckResult{result: result}, nil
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
