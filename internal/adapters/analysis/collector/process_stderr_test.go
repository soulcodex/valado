package collector

import (
	"context"
	"io"
	"os/exec"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestProcessShouldDiscardLargeStderrOnSuccess(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	child, err := Start(ctx, ProcessInput{
		Executable:      helperExecutable(t),
		Arguments:       []string{"-test.run=^TestProcessHelper$", "--"},
		Environment:     []string{helperGuard + "=1", helperModeEnv + "=stderr-success"},
		Request:         []byte("request\n"),
		MaxRequestBytes: 64,
	})
	require.NoError(t, err)
	waited := false
	t.Cleanup(func() {
		if waited {
			return
		}
		if err := child.Terminate(); err != nil {
			t.Logf("terminate helper: %v", err)
		}
	})
	line, err := child.NextLine(64)
	require.NoError(t, err)
	require.Equal(t, "marker", string(line))
	_, err = child.NextLine(64)
	require.ErrorIs(t, err, io.EOF)
	waitErr := child.Wait()
	waited = true
	require.NoError(t, waitErr)
}

func TestProcessShouldDiscardLargeStderrOnFailure(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	child, err := Start(ctx, ProcessInput{
		Executable:      helperExecutable(t),
		Arguments:       []string{"-test.run=^TestProcessHelper$", "--"},
		Environment:     []string{helperGuard + "=1", helperModeEnv + "=stderr-failure"},
		Request:         []byte("request\n"),
		MaxRequestBytes: 64,
	})
	require.NoError(t, err)
	waited := false
	t.Cleanup(func() {
		if waited {
			return
		}
		if err := child.Terminate(); err != nil {
			t.Logf("terminate helper: %v", err)
		}
	})
	line, err := child.NextLine(64)
	require.NoError(t, err)
	require.Equal(t, "marker", string(line))
	_, err = child.NextLine(64)
	require.ErrorIs(t, err, io.EOF)
	waitErr := child.Wait()
	waited = true
	require.Error(t, waitErr)
	require.NotContains(t, waitErr.Error(), helperStderrSecret)
	var exitErr *exec.ExitError
	require.ErrorAs(t, waitErr, &exitErr)
	require.Equal(t, 5, exitErr.ExitCode())
}
