package goadapter

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	applicationchangeguard "github.com/soulcodex/valado/internal/application/changeguard"
)

func (Adapter) ObserveContext(ctx context.Context, _, candidateRoot string) (applicationchangeguard.ObservedContext, error) {
	command := exec.CommandContext(ctx, "go", "env", "-json", "GOVERSION", "GOOS", "GOARCH", "CGO_ENABLED")
	command.Dir = candidateRoot
	command.Env = hermeticEnvironment("off")
	var stdout bytes.Buffer
	command.Stdout = &stdout
	if err := command.Run(); err != nil {
		return applicationchangeguard.ObservedContext{}, fmt.Errorf("observe native go context: %w", err)
	}
	var values struct {
		GoVersion  string `json:"GOVERSION"`
		GOOS       string `json:"GOOS"`
		GOARCH     string `json:"GOARCH"`
		CGOEnabled string `json:"CGO_ENABLED"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &values); err != nil {
		return applicationchangeguard.ObservedContext{}, fmt.Errorf("decode native go context: %w", err)
	}
	if values.GoVersion == "" || values.GOOS == "" || values.GOARCH == "" {
		return applicationchangeguard.ObservedContext{}, fmt.Errorf("native go context is incomplete")
	}
	return applicationchangeguard.NewGoObservedContext(applicationchangeguard.GoContext{
		GoVersion: values.GoVersion,
		GOOS:      values.GOOS,
		GOARCH:    values.GOARCH,
		CGO:       values.CGOEnabled == "1",
	}), nil
}

func (Adapter) ReachedInputs(ctx context.Context, root string) ([]string, error) {
	inputs := make([]string, 0)
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if entry.IsDir() {
			if path == root {
				return nil
			}
			name := entry.Name()
			if name == ".git" || name == "testdata" || strings.HasPrefix(name, ".") ||
				strings.HasPrefix(name, "_") {
				return filepath.SkipDir
			}
			return nil
		}
		if !entry.Type().IsRegular() {
			return nil
		}
		relative, err := filepath.Rel(root, path)
		if err != nil {
			return fmt.Errorf("resolve reached input path: %w", err)
		}
		relative = filepath.ToSlash(relative)
		if !reachedInputPath(relative) {
			return nil
		}
		inputs = append(inputs, relative)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("inspect reached inputs: %w", err)
	}
	sort.Strings(inputs)
	return inputs, nil
}

func reachedInputPath(relative string) bool {
	switch filepath.Base(relative) {
	case "go.mod", "go.sum", "go.work", "go.work.sum":
		return true
	case "modules.txt":
		return relative == "vendor/modules.txt"
	default:
		return false
	}
}
