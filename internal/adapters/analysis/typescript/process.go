package typescript

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sync"
)

const maxStderrBytes = 64 * 1024

type childProcess struct {
	cmd     *exec.Cmd
	stdout  *bufio.Reader
	waitErr error
}

type collectorRequest struct {
	Schema   string   `json:"schema"`
	Profile  string   `json:"profile"`
	Root     string   `json:"root"`
	Projects []string `json:"projects"`
}

func (a *Adapter) startChild(ctx context.Context, root string) (*childProcess, error) {
	if err := a.checkSubjectRoots(root); err != nil {
		return nil, err
	}
	request, err := json.Marshal(collectorRequest{
		Schema:   protocolName,
		Profile:  profileName,
		Root:     root,
		Projects: a.projects,
	})
	if err != nil {
		return nil, fmt.Errorf("encode typescript request: %w", err)
	}
	request = append(request, '\n')
	if len(request) > maxRequestBytes {
		return nil, fmt.Errorf("typescript request exceeds the admitted limit")
	}
	cmd := exec.CommandContext(ctx, a.admission.executable, "collect")
	cmd.Dir = root
	cmd.Env = []string{}
	cmd.Stdin = bytes.NewReader(request)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("open typescript collector stdout: %w", err)
	}
	cmd.Stderr = &boundedBuffer{limit: maxStderrBytes}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start typescript collector: %w", err)
	}
	return &childProcess{cmd: cmd, stdout: bufio.NewReader(stdout)}, nil
}

func (p *childProcess) nextLine(limit int) ([]byte, error) {
	line := make([]byte, 0, 512)
	for {
		chunk, err := p.stdout.ReadSlice('\n')
		line = append(line, chunk...)
		if len(line) > limit {
			return nil, fmt.Errorf("typescript collector frame exceeds the admitted limit")
		}
		switch {
		case errors.Is(err, bufio.ErrBufferFull):
			continue
		case errors.Is(err, io.EOF):
			if len(line) == 0 {
				return nil, io.EOF
			}
			return nil, fmt.Errorf("typescript collector output is truncated")
		case err != nil:
			return nil, fmt.Errorf("read typescript collector output: %w", err)
		}
		return line[:len(line)-1], nil
	}
}

func (p *childProcess) wait() error {
	p.waitErr = p.cmd.Wait()
	return p.waitErr
}

func (p *childProcess) terminate() error {
	var killErr error
	if p.cmd.Process != nil {
		killErr = p.cmd.Process.Kill()
	}
	if waitErr := p.cmd.Wait(); waitErr != nil {
		return waitErr
	}
	if killErr != nil && !errors.Is(killErr, os.ErrProcessDone) {
		return fmt.Errorf("stop typescript collector: %w", killErr)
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
