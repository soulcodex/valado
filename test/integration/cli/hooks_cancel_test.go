package cli_test

import (
	"bytes"
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/soulcodex/valado/cmd/di"
)

func TestHooksSetupCanceledContextDoesNotWrite(t *testing.T) {
	root, base := hooksRepository(t)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	var stdout, stderr bytes.Buffer
	status := di.Run(
		ctx,
		[]string{"hooks", "setup", root, "--base", base, "--yes"},
		bytes.NewReader(nil),
		&stdout,
		&stderr,
		testVersion,
	)
	require.Equal(t, 2, status, "stderr=%s", stderr.String())
	require.Empty(t, stdout.String())
	require.Contains(t, stderr.String(), "valado:")
	requireHookAbsent(t, root)
}
