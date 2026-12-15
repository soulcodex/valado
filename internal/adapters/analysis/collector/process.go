package collector

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
)

// ProcessInput describes one admitted collector child and its bounded exchange.
type ProcessInput struct {
	Executable      string
	Arguments       []string
	Directory       string
	Environment     []string
	Request         []byte
	MaxRequestBytes int
	MaxStderrBytes  int
}

type Process struct {
	cmd     *exec.Cmd
	stdout  *bufio.Reader
	waitErr error
}

// Start launches one collector child bound to ctx for its lifetime.
func Start(ctx context.Context, input ProcessInput) (*Process, error) {
	if input.Executable == "" || !filepath.IsAbs(input.Executable) {
		return nil, fmt.Errorf("collector executable must be an absolute path")
	}
	if input.Environment == nil {
		return nil, fmt.Errorf("collector environment must be complete")
	}
	if input.MaxRequestBytes <= 0 {
		return nil, fmt.Errorf("collector request bound must be positive")
	}
	if input.MaxStderrBytes <= 0 {
		return nil, fmt.Errorf("collector stderr bound must be positive")
	}
	if len(input.Request) > input.MaxRequestBytes {
		return nil, fmt.Errorf("collector request exceeds the admitted limit")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	cmd := exec.CommandContext(ctx, input.Executable, input.Arguments...)
	cmd.Dir = input.Directory
	cmd.Env = input.Environment
	cmd.Stdin = bytes.NewReader(input.Request)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("open collector stdout: %w", err)
	}
	cmd.Stderr = &boundedBuffer{limit: input.MaxStderrBytes}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start collector: %w", err)
	}
	return &Process{cmd: cmd, stdout: bufio.NewReader(stdout)}, nil
}

// NextLine returns one newline-framed line within limit bytes without its newline.
func (p *Process) NextLine(limit int) ([]byte, error) {
	line := make([]byte, 0, 512)
	for {
		chunk, err := p.stdout.ReadSlice('\n')
		line = append(line, chunk...)
		if len(line) > limit {
			return nil, fmt.Errorf("collector frame exceeds the admitted limit")
		}
		switch {
		case errors.Is(err, bufio.ErrBufferFull):
			continue
		case errors.Is(err, io.EOF):
			if len(line) == 0 {
				return nil, io.EOF
			}
			return nil, fmt.Errorf("collector output is truncated")
		case err != nil:
			return nil, fmt.Errorf("read collector output: %w", err)
		}
		return line[:len(line)-1], nil
	}
}

func (p *Process) Wait() error {
	p.waitErr = p.cmd.Wait()
	return p.waitErr
}

func (p *Process) Terminate() error {
	var killErr error
	if p.cmd.Process != nil {
		killErr = p.cmd.Process.Kill()
	}
	if waitErr := p.cmd.Wait(); waitErr != nil {
		return waitErr
	}
	if killErr != nil && !errors.Is(killErr, os.ErrProcessDone) {
		return fmt.Errorf("stop collector: %w", killErr)
	}
	return nil
}

type boundedBuffer struct {
	mu    sync.Mutex
	limit int
	buf   bytes.Buffer
}

func (b *boundedBuffer) Write(chunk []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if remaining := b.limit - b.buf.Len(); remaining > 0 {
		if len(chunk) < remaining {
			remaining = len(chunk)
		}
		b.buf.Write(chunk[:remaining])
	}
	return len(chunk), nil
}
