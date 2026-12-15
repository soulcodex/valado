package collector

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"syscall"
	"testing"
)

func startBlockingHelper(t *testing.T, ctx context.Context) (*Process, int) {
	t.Helper()
	child, err := Start(ctx, ProcessInput{
		Executable:      helperExecutable(t),
		Arguments:       []string{"-test.run=^TestProcessHelper$", "--"},
		Environment:     []string{helperGuard + "=1", helperModeEnv + "=ready"},
		MaxRequestBytes: 64,
		MaxStderrBytes:  1024,
	})
	if err != nil {
		t.Fatalf("start helper: %v", err)
	}
	line, err := child.NextLine(64)
	if err != nil {
		t.Fatalf("read helper pid: %v", err)
	}
	pid, err := strconv.Atoi(strings.TrimPrefix(string(line), "pid:"))
	if err != nil {
		t.Fatalf("parse helper pid %q: %v", line, err)
	}
	return child, pid
}

func TestProcessCanceledSessionWaitReapsChild(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	child, pid := startBlockingHelper(t, ctx)
	cancel()
	if err := child.Wait(); err == nil {
		t.Fatal("Wait reported success after cancellation killed the child")
	}
	if err := syscall.Kill(pid, 0); !errors.Is(err, syscall.ESRCH) {
		t.Fatalf("child %d still exists after Wait: %v", pid, err)
	}
}

func TestProcessTerminateReapsBlockedChild(t *testing.T) {
	child, pid := startBlockingHelper(t, context.Background())
	if err := child.Terminate(); err == nil {
		t.Fatal("Terminate reported success after killing the child")
	}
	if err := syscall.Kill(pid, 0); !errors.Is(err, syscall.ESRCH) {
		t.Fatalf("child %d still exists after Terminate: %v", pid, err)
	}
}

func TestProcessWaitReportsUnsuccessfulExit(t *testing.T) {
	child := startHelper(t, "fail")
	if err := child.Wait(); err == nil {
		t.Fatal("Wait reported success for an unsuccessful exit")
	}
}
