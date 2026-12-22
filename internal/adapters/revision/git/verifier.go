package gitrevision

import (
	"context"

	applicationchangeguard "github.com/soulcodex/valado/internal/application/changeguard"
)

type snapshotVerifier struct {
	workspace workspace
	source    gitPaths
	original  inventory
	selection indexSelection
	base      applicationchangeguard.Snapshot
	candidate applicationchangeguard.Snapshot
}

func (v snapshotVerifier) verify(ctx context.Context) error {
	current, err := captureInventory(v.source)
	if err != nil {
		return applicationchangeguard.ErrSnapshotUnavailable
	}
	if !v.original.equal(current) {
		return applicationchangeguard.ErrSnapshotUnsafe
	}
	if v.selection.path != "" {
		digest, err := v.selection.digest()
		if err != nil || digest != v.selection.sha256 {
			return applicationchangeguard.ErrSnapshotUnsafe
		}
	}
	if err := verifyMaterialized(ctx, v.workspace, v.source, v.base); err != nil {
		return err
	}
	return verifyMaterialized(ctx, v.workspace, v.source, v.candidate)
}
