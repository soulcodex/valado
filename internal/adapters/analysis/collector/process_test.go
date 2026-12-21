package collector

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"
)

const (
	helperGuard         = "VALADO_COLLECTOR_PROCESS_HELPER"
	helperModeEnv       = "VALADO_COLLECTOR_MODE"
	helperMarkerEnv     = "VALADO_COLLECTOR_MARKER"
	helperStderrSecret  = "collector-private-stderr-"
	helperStderrRepeats = 1 << 16
)

func TestProcessHelper(_ *testing.T) {
	if os.Getenv(helperGuard) != "1" || os.Getenv(helperModeEnv) == "" {
		return
	}
	switch os.Getenv(helperModeEnv) {
	case "observe":
		helperObserve()
	case "marker":
		if marker := os.Getenv(helperMarkerEnv); marker != "" {
			if err := os.WriteFile(marker, []byte("started"), 0o600); err != nil {
				os.Exit(2)
			}
		}
	case "lines":
		helperWrite("alpha\nbeta\n")
	case "long":
		helperWrite(strings.Repeat("x", 5000) + "\n")
	case "overflow":
		helperWrite(strings.Repeat("x", 10000) + "\n")
	case "partial":
		helperWrite("alpha\nbeta")
	case "stderr-success":
		helperWriteStderr(strings.Repeat(helperStderrSecret, helperStderrRepeats))
		helperWrite("marker\n")
	case "stderr-failure":
		helperWriteStderr(strings.Repeat(helperStderrSecret, helperStderrRepeats))
		helperWrite("marker\n")
		os.Exit(5)
	case "ready":
		helperWrite(fmt.Sprintf("pid:%d\n", os.Getpid()))
		time.Sleep(time.Hour)
	case "fail":
		os.Exit(3)
	}
	os.Exit(0)
}

func helperObserve() {
	args := os.Args
	for index, arg := range args {
		if arg == "--" {
			args = args[index+1:]
			break
		}
	}
	directory, err := os.Getwd()
	if err != nil {
		os.Exit(2)
	}
	environment := os.Environ()
	sort.Strings(environment)
	request, err := io.ReadAll(os.Stdin)
	if err != nil {
		os.Exit(2)
	}
	helperWrite(fmt.Sprintf("argv:%s\n", strings.Join(args, ",")))
	helperWrite(fmt.Sprintf("cwd:%s\n", directory))
	helperWrite(fmt.Sprintf("env:%s\n", strings.Join(environment, ";")))
	helperWrite(fmt.Sprintf("request:%q\n", string(request)))
}

func helperWrite(text string) {
	if _, err := io.WriteString(os.Stdout, text); err != nil {
		os.Exit(2)
	}
}

func helperWriteStderr(text string) {
	if _, err := io.WriteString(os.Stderr, text); err != nil {
		os.Exit(2)
	}
}

func helperExecutable(t *testing.T) string {
	t.Helper()
	executable, err := os.Executable()
	if err != nil {
		t.Fatalf("resolve test executable: %v", err)
	}
	return executable
}

func canonicalDirectory(t *testing.T, directory string) string {
	t.Helper()
	resolved, err := filepath.EvalSymlinks(directory)
	if err != nil {
		t.Fatalf("canonicalize directory: %v", err)
	}
	return resolved
}

func TestProcessShouldExposeExplicitInputs(t *testing.T) {
	directory := canonicalDirectory(t, t.TempDir())
	request := []byte("request-bytes\n")
	child, err := Start(context.Background(), ProcessInput{
		Executable:      helperExecutable(t),
		Arguments:       []string{"-test.run=^TestProcessHelper$", "--", "alpha", "beta"},
		Directory:       directory,
		Environment:     []string{helperGuard + "=1", helperModeEnv + "=observe", "VALADO_COLLECTOR_VALUE=exact"},
		Request:         request,
		MaxRequestBytes: 64,
	})
	if err != nil {
		t.Fatalf("start helper: %v", err)
	}
	var lines []string
	for {
		line, err := child.NextLine(4096)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatalf("read line: %v", err)
		}
		lines = append(lines, string(line))
	}
	if err := child.Wait(); err != nil {
		t.Fatalf("wait helper: %v", err)
	}
	expected := strings.Join([]string{
		"argv:alpha,beta",
		"cwd:" + directory,
		"env:VALADO_COLLECTOR_MODE=observe;VALADO_COLLECTOR_PROCESS_HELPER=1;VALADO_COLLECTOR_VALUE=exact",
		fmt.Sprintf("request:%q", string(request)),
	}, "\n")
	if got := strings.Join(lines, "\n"); got != expected {
		t.Fatalf("helper observation = %q, want %q", got, expected)
	}
}

func TestProcessShouldRejectOversizedRequestBeforeStart(t *testing.T) {
	marker := filepath.Join(t.TempDir(), "started")
	_, err := Start(context.Background(), ProcessInput{
		Executable:      helperExecutable(t),
		Arguments:       []string{"-test.run=^TestProcessHelper$", "--"},
		Environment:     []string{helperGuard + "=1", helperModeEnv + "=marker", helperMarkerEnv + "=" + marker},
		Request:         bytes.Repeat([]byte("x"), 64),
		MaxRequestBytes: 63,
	})
	if err == nil {
		t.Fatal("Start accepted an oversized request")
	}
	if _, err := os.Stat(marker); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("oversized request started the collector: %v", err)
	}
}

func TestProcessShouldRequireExplicitInputs(t *testing.T) {
	base := ProcessInput{
		Executable:      helperExecutable(t),
		Arguments:       []string{"-test.run=^TestProcessHelper$", "--"},
		Directory:       t.TempDir(),
		Environment:     []string{},
		MaxRequestBytes: 16,
	}
	cases := []struct {
		name   string
		mutate func(*ProcessInput)
	}{
		{"should reject a missing executable", func(input *ProcessInput) { input.Executable = "" }},
		{"should reject a relative executable", func(input *ProcessInput) { input.Executable = "collector" }},
		{"should reject a nil environment", func(input *ProcessInput) { input.Environment = nil }},
		{"should reject a zero request bound", func(input *ProcessInput) { input.MaxRequestBytes = 0 }},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			input := base
			test.mutate(&input)
			child, err := Start(context.Background(), input)
			if err == nil {
				if stopErr := child.Terminate(); stopErr != nil {
					t.Fatalf("stop unexpectedly started collector: %v", stopErr)
				}
				t.Fatal("Start accepted invalid process input")
			}
		})
	}
}

func TestProcessShouldReturnContextErrorOnCanceledStart(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := Start(ctx, ProcessInput{
		Executable:      helperExecutable(t),
		Arguments:       []string{"-test.run=^TestProcessHelper$", "--"},
		Environment:     []string{helperGuard + "=1", helperModeEnv + "=ready"},
		MaxRequestBytes: 16,
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Start error = %v, want cancellation", err)
	}
}

func startHelper(t *testing.T, mode string) *Process {
	t.Helper()
	child, err := Start(context.Background(), ProcessInput{
		Executable:      helperExecutable(t),
		Arguments:       []string{"-test.run=^TestProcessHelper$", "--"},
		Environment:     []string{helperGuard + "=1", helperModeEnv + "=" + mode},
		MaxRequestBytes: 64,
	})
	if err != nil {
		t.Fatalf("start helper: %v", err)
	}
	return child
}

func terminateHelper(t *testing.T, child *Process) {
	t.Helper()
	if err := child.Terminate(); err != nil {
		t.Logf("terminate helper: %v", err)
	}
}

func TestProcessShouldReadBoundedLines(t *testing.T) {
	t.Run("should read newline framed lines through EOF", func(t *testing.T) {
		child := startHelper(t, "lines")
		first, err := child.NextLine(64)
		if err != nil || string(first) != "alpha" {
			t.Fatalf("first line = %q, %v", first, err)
		}
		second, err := child.NextLine(64)
		if err != nil || string(second) != "beta" {
			t.Fatalf("second line = %q, %v", second, err)
		}
		if _, err := child.NextLine(64); !errors.Is(err, io.EOF) {
			t.Fatalf("third line error = %v, want EOF", err)
		}
		if err := child.Wait(); err != nil {
			t.Fatalf("wait helper: %v", err)
		}
	})

	t.Run("should read a long line across the buffer", func(t *testing.T) {
		child := startHelper(t, "long")
		line, err := child.NextLine(6000)
		if err != nil || string(line) != strings.Repeat("x", 5000) {
			t.Fatalf("long line = %d bytes, %v", len(line), err)
		}
		if _, err := child.NextLine(6000); !errors.Is(err, io.EOF) {
			t.Fatalf("line after long line error = %v, want EOF", err)
		}
		if err := child.Wait(); err != nil {
			t.Fatalf("wait helper: %v", err)
		}
	})

	t.Run("should reject a truncated line", func(t *testing.T) {
		child := startHelper(t, "partial")
		line, err := child.NextLine(64)
		if err != nil || string(line) != "alpha" {
			t.Fatalf("first line = %q, %v", line, err)
		}
		if _, err := child.NextLine(64); err == nil || errors.Is(err, io.EOF) {
			t.Fatalf("truncated line error = %v, want truncation", err)
		}
		terminateHelper(t, child)
	})

	t.Run("should reject an oversized line", func(t *testing.T) {
		child := startHelper(t, "overflow")
		if _, err := child.NextLine(4); err == nil {
			t.Fatal("NextLine accepted a line beyond its limit")
		}
		terminateHelper(t, child)
	})
}
