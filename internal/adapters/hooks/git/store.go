package githooks

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"os"

	applicationlocalhooks "github.com/soulcodex/valado/internal/application/localhooks"
)

var (
	_               applicationlocalhooks.Store = Hooks{}
	errFileTooLarge                             = errors.New("managed hook file exceeds its bound")
)

type inspection struct {
	state         applicationlocalhooks.InstallationState
	receipt       applicationlocalhooks.Receipt
	digest        string
	receiptBytes  []byte
	launcherBytes []byte
}

// Inspect reports only an exact unchanged owned pair as owned.
func (Hooks) Inspect(ctx context.Context, layout applicationlocalhooks.Layout) (applicationlocalhooks.Installation, error) {
	if err := ctx.Err(); err != nil {
		return applicationlocalhooks.Installation{}, err
	}
	observed, err := inspect(ctx, layout)
	if err != nil {
		return applicationlocalhooks.Installation{}, err
	}
	return applicationlocalhooks.Installation{
		State:   observed.state,
		Receipt: observed.receipt,
		Digest:  observed.digest,
	}, nil
}

// Install publishes the strict receipt first and the launcher last.
func (Hooks) Install(
	ctx context.Context,
	layout applicationlocalhooks.Layout,
	receipt applicationlocalhooks.Receipt,
) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	target := encodeReceipt(receipt)
	if target == nil {
		return false, applicationlocalhooks.ErrInstallationInvalid
	}
	fresh, err := Hooks{}.Discover(ctx, layout.Root)
	if err != nil {
		return false, err
	}
	if fresh != layout && !sameLocation(fresh, layout) {
		return false, applicationlocalhooks.ErrHooksUnsupported
	}
	if err := installable(fresh); err != nil {
		return false, err
	}
	root, err := openHooks(fresh, true)
	if err != nil {
		return false, err
	}
	defer closeQuietly(root)
	existing, err := inspectRoot(ctx, root)
	if err != nil {
		return false, err
	}
	switch existing.state {
	case applicationlocalhooks.InstallationAbsent:
	case applicationlocalhooks.InstallationOwned:
		if existing.receipt.Equal(receipt) {
			return false, nil
		}
		return false, applicationlocalhooks.ErrInstallationChanged
	default:
		return false, applicationlocalhooks.ErrInstallationChanged
	}
	digest := receiptDigest(target)
	launch := launcher(receipt, digest)
	if err := createExclusive(root, receiptName, target, 0o600); err != nil {
		return false, applicationlocalhooks.ErrInstallationFailed
	}
	if err := createExclusive(root, preCommitName, launch, 0o755); err != nil {
		removeIfBytes(root, receiptName, target)
		return false, applicationlocalhooks.ErrInstallationFailed
	}
	return true, nil
}

// Remove deletes only an exact unchanged owned pair.
func (Hooks) Remove(
	ctx context.Context,
	layout applicationlocalhooks.Layout,
	expected applicationlocalhooks.Receipt,
) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	fresh, err := Hooks{}.Discover(ctx, layout.Root)
	if err != nil {
		return false, err
	}
	if fresh != layout && !sameLocation(fresh, layout) {
		return false, applicationlocalhooks.ErrHooksUnsupported
	}
	if fresh.HooksPathConfigured || !fresh.DefaultHooks ||
		fresh.HooksDirectoryKind == "unsupported" {
		return false, applicationlocalhooks.ErrHooksUnsupported
	}
	if fresh.HooksDirectoryKind == "absent" {
		return false, nil
	}
	if fresh.HooksDirectoryKind != "directory" {
		return false, applicationlocalhooks.ErrHooksUnsupported
	}
	root, err := openHooks(fresh, false)
	if err != nil {
		return false, err
	}
	defer closeQuietly(root)
	existing, err := inspectRoot(ctx, root)
	if err != nil {
		return false, err
	}
	switch existing.state {
	case applicationlocalhooks.InstallationAbsent:
		return false, nil
	case applicationlocalhooks.InstallationOwned:
		if !existing.receipt.Equal(expected) {
			return false, applicationlocalhooks.ErrInstallationChanged
		}
		if err := removeExact(root, preCommitName, existing.launcherBytes, 0o755); err != nil {
			return false, applicationlocalhooks.ErrInstallationChanged
		}
		if err := removeExact(root, receiptName, existing.receiptBytes, 0o600); err != nil {
			return false, applicationlocalhooks.ErrInstallationFailed
		}
		return true, nil
	default:
		return false, applicationlocalhooks.ErrInstallationChanged
	}
}

func inspect(ctx context.Context, layout applicationlocalhooks.Layout) (inspection, error) {
	if layout.HooksPathConfigured || !layout.DefaultHooks ||
		layout.HooksDirectoryKind == "unsupported" {
		return inspection{state: applicationlocalhooks.InstallationChanged}, nil
	}
	if layout.HooksDirectoryKind == "absent" {
		return inspection{state: applicationlocalhooks.InstallationAbsent}, nil
	}
	if layout.HooksDirectoryKind != "directory" {
		return inspection{state: applicationlocalhooks.InstallationChanged}, nil
	}
	root, err := openHooks(layout, false)
	if err != nil {
		return inspection{}, err
	}
	defer closeQuietly(root)
	return inspectRoot(ctx, root)
}

func inspectRoot(ctx context.Context, root *os.Root) (inspection, error) {
	if err := ctx.Err(); err != nil {
		return inspection{}, err
	}
	receiptInfo, receiptErr := root.Lstat(receiptName)
	launcherInfo, launcherErr := root.Lstat(preCommitName)
	receiptAbsent := errors.Is(receiptErr, fs.ErrNotExist)
	launcherAbsent := errors.Is(launcherErr, fs.ErrNotExist)
	if receiptErr != nil && !receiptAbsent {
		return inspection{}, applicationlocalhooks.ErrHooksUnavailable
	}
	if launcherErr != nil && !launcherAbsent {
		return inspection{}, applicationlocalhooks.ErrHooksUnavailable
	}
	if receiptAbsent && launcherAbsent {
		return inspection{state: applicationlocalhooks.InstallationAbsent}, nil
	}
	if receiptAbsent || launcherAbsent {
		return inspection{state: applicationlocalhooks.InstallationChanged}, nil
	}
	if !regularNotSymlink(receiptInfo) || receiptInfo.Mode().Perm() != 0o600 {
		return inspection{state: applicationlocalhooks.InstallationChanged}, nil
	}
	if !regularNotSymlink(launcherInfo) || launcherInfo.Mode().Perm() != 0o755 {
		return inspection{state: applicationlocalhooks.InstallationChanged}, nil
	}
	receiptBytes, err := readBytes(root, receiptName, maxReceiptBytes)
	if err != nil {
		return inspection{state: applicationlocalhooks.InstallationChanged}, nil
	}
	receipt, err := decodeReceipt(receiptBytes)
	if err != nil {
		return inspection{state: applicationlocalhooks.InstallationChanged}, nil
	}
	digest := receiptDigest(receiptBytes)
	expectedLauncher := launcher(receipt, digest)
	launcherBytes, err := readBytes(root, preCommitName, int64(len(expectedLauncher)))
	if err != nil || !bytes.Equal(launcherBytes, expectedLauncher) {
		return inspection{state: applicationlocalhooks.InstallationChanged}, nil
	}
	return inspection{
		state:         applicationlocalhooks.InstallationOwned,
		receipt:       receipt,
		digest:        digest,
		receiptBytes:  receiptBytes,
		launcherBytes: launcherBytes,
	}, nil
}
