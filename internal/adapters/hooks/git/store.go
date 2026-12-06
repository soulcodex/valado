package githooks

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"os"

	"github.com/soulcodex/valado/internal/application/localhooks"
)

var (
	_               localhooks.Store = Hooks{}
	errFileTooLarge                  = errors.New("managed hook file exceeds its bound")
)

type inspection struct {
	state         localhooks.InstallationState
	receipt       localhooks.Receipt
	digest        string
	receiptBytes  []byte
	launcherBytes []byte
}

// Inspect reports only an exact unchanged owned pair as owned.
func (Hooks) Inspect(ctx context.Context, layout localhooks.Layout) (localhooks.Installation, error) {
	if err := ctx.Err(); err != nil {
		return localhooks.Installation{}, err
	}
	observed, err := inspect(ctx, layout)
	if err != nil {
		return localhooks.Installation{}, err
	}
	return localhooks.Installation{
		State:   observed.state,
		Receipt: observed.receipt,
		Digest:  observed.digest,
	}, nil
}

// Install publishes the strict receipt first and the launcher last.
func (Hooks) Install(
	ctx context.Context,
	layout localhooks.Layout,
	receipt localhooks.Receipt,
) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	target := encodeReceipt(receipt)
	if target == nil {
		return false, localhooks.ErrInstallationInvalid
	}
	fresh, err := Hooks{}.Discover(ctx, layout.Root)
	if err != nil {
		return false, err
	}
	if fresh != layout && !sameLocation(fresh, layout) {
		return false, localhooks.ErrHooksUnsupported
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
	case localhooks.InstallationAbsent:
	case localhooks.InstallationOwned:
		if existing.receipt.Equal(receipt) {
			return false, nil
		}
		return false, localhooks.ErrInstallationChanged
	default:
		return false, localhooks.ErrInstallationChanged
	}
	digest := receiptDigest(target)
	launch := launcher(receipt, digest)
	if err := createExclusive(root, receiptName, target, 0o600); err != nil {
		return false, localhooks.ErrInstallationFailed
	}
	if err := createExclusive(root, preCommitName, launch, 0o755); err != nil {
		removeIfBytes(root, receiptName, target)
		return false, localhooks.ErrInstallationFailed
	}
	return true, nil
}

// Remove deletes only an exact unchanged owned pair.
func (Hooks) Remove(
	ctx context.Context,
	layout localhooks.Layout,
	expected localhooks.Receipt,
) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	fresh, err := Hooks{}.Discover(ctx, layout.Root)
	if err != nil {
		return false, err
	}
	if fresh != layout && !sameLocation(fresh, layout) {
		return false, localhooks.ErrHooksUnsupported
	}
	if fresh.HooksPathConfigured || !fresh.DefaultHooks ||
		fresh.HooksDirectoryKind == "unsupported" {
		return false, localhooks.ErrHooksUnsupported
	}
	if fresh.HooksDirectoryKind == "absent" {
		return false, nil
	}
	if fresh.HooksDirectoryKind != "directory" {
		return false, localhooks.ErrHooksUnsupported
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
	case localhooks.InstallationAbsent:
		return false, nil
	case localhooks.InstallationOwned:
		if !existing.receipt.Equal(expected) {
			return false, localhooks.ErrInstallationChanged
		}
		if err := removeExact(root, preCommitName, existing.launcherBytes, 0o755); err != nil {
			return false, localhooks.ErrInstallationChanged
		}
		if err := removeExact(root, receiptName, existing.receiptBytes, 0o600); err != nil {
			return false, localhooks.ErrInstallationFailed
		}
		return true, nil
	default:
		return false, localhooks.ErrInstallationChanged
	}
}

func inspect(ctx context.Context, layout localhooks.Layout) (inspection, error) {
	if layout.HooksPathConfigured || !layout.DefaultHooks ||
		layout.HooksDirectoryKind == "unsupported" {
		return inspection{state: localhooks.InstallationChanged}, nil
	}
	if layout.HooksDirectoryKind == "absent" {
		return inspection{state: localhooks.InstallationAbsent}, nil
	}
	if layout.HooksDirectoryKind != "directory" {
		return inspection{state: localhooks.InstallationChanged}, nil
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
		return inspection{}, localhooks.ErrHooksUnavailable
	}
	if launcherErr != nil && !launcherAbsent {
		return inspection{}, localhooks.ErrHooksUnavailable
	}
	if receiptAbsent && launcherAbsent {
		return inspection{state: localhooks.InstallationAbsent}, nil
	}
	if receiptAbsent || launcherAbsent {
		return inspection{state: localhooks.InstallationChanged}, nil
	}
	if !regularNotSymlink(receiptInfo) || receiptInfo.Mode().Perm() != 0o600 {
		return inspection{state: localhooks.InstallationChanged}, nil
	}
	if !regularNotSymlink(launcherInfo) || launcherInfo.Mode().Perm() != 0o755 {
		return inspection{state: localhooks.InstallationChanged}, nil
	}
	receiptBytes, err := readBytes(root, receiptName, maxReceiptBytes)
	if err != nil {
		return inspection{state: localhooks.InstallationChanged}, nil
	}
	receipt, err := decodeReceipt(receiptBytes)
	if err != nil {
		return inspection{state: localhooks.InstallationChanged}, nil
	}
	digest := receiptDigest(receiptBytes)
	expectedLauncher := launcher(receipt, digest)
	launcherBytes, err := readBytes(root, preCommitName, int64(len(expectedLauncher)))
	if err != nil || !bytes.Equal(launcherBytes, expectedLauncher) {
		return inspection{state: localhooks.InstallationChanged}, nil
	}
	return inspection{
		state:         localhooks.InstallationOwned,
		receipt:       receipt,
		digest:        digest,
		receiptBytes:  receiptBytes,
		launcherBytes: launcherBytes,
	}, nil
}
