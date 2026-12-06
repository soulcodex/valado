package gitrevision

import (
	"context"

	"github.com/soulcodex/valado/internal/application/changeguard"
)

type snapshotVerifier struct {
	workspace workspace
	source    gitPaths
	original  inventory
	selection indexSelection
	base      changeguard.Snapshot
	candidate changeguard.Snapshot
}

func (v snapshotVerifier) verify(ctx context.Context) error {
	current, err := captureInventory(v.source)
	if err != nil {
		return changeguard.ErrSnapshotUnavailable
	}
	if !v.original.equal(current) {
		return changeguard.ErrSnapshotUnsafe
	}
	if v.selection.path != "" {
		digest, err := v.selection.digest()
		if err != nil || digest != v.selection.sha256 {
			return changeguard.ErrSnapshotUnsafe
		}
	}
	if err := verifyMaterialized(ctx, v.workspace, v.source, v.base); err != nil {
		return err
	}
	return verifyMaterialized(ctx, v.workspace, v.source, v.candidate)
}
