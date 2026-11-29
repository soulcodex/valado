package goadapter

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"golang.org/x/tools/go/packages"
)

func buildPatterns(root string, moduleRoots []string) ([]string, error) {
	patterns := make(map[string]bool)
	for _, moduleRoot := range moduleRoots {
		if !lexicalWithin(root, moduleRoot) {
			return nil, fmt.Errorf("module root is outside the repository root")
		}
		relative, err := filepath.Rel(root, moduleRoot)
		if err != nil {
			return nil, fmt.Errorf("resolve module pattern: %w", err)
		}
		pattern := "./..."
		if relative != "." {
			pattern = "./" + filepath.ToSlash(relative) + "/..."
		}
		patterns[pattern] = true
	}
	if len(patterns) == 0 {
		return nil, fmt.Errorf("no module roots were resolved")
	}
	result := make([]string, 0, len(patterns))
	for pattern := range patterns {
		result = append(result, pattern)
	}
	sort.Strings(result)
	return result, nil
}

func toolchainSourceRoot(ctx context.Context, root, gowork string) (string, error) {
	command := exec.CommandContext(ctx, "go", "env", "GOROOT")
	command.Dir = root
	command.Env = hermeticEnvironment(gowork)
	var stdout bytes.Buffer
	command.Stdout = &stdout
	if err := command.Run(); err != nil {
		return "", fmt.Errorf("run go env GOROOT: %w", err)
	}
	value := strings.TrimSpace(stdout.String())
	if value == "" {
		return "", fmt.Errorf("go env GOROOT returned no path")
	}
	goroot, err := canonicalPath(value)
	if err != nil {
		return "", fmt.Errorf("canonicalize GOROOT: %w", err)
	}
	source := filepath.Join(goroot, "src")
	info, err := os.Stat(source)
	if err != nil {
		return "", fmt.Errorf("locate toolchain source: %w", err)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("toolchain source is not a directory")
	}
	return source, nil
}

func loadPackages(
	ctx context.Context,
	root string,
	gowork string,
	patterns []string,
) ([]*packages.Package, error) {
	config := &packages.Config{
		Mode: packages.NeedName |
			packages.NeedFiles |
			packages.NeedCompiledGoFiles |
			packages.NeedImports |
			packages.NeedDeps |
			packages.NeedModule |
			packages.NeedForTest,
		Context:    ctx,
		Dir:        root,
		Env:        hermeticEnvironment(gowork),
		BuildFlags: []string{"-mod=readonly"},
		Tests:      true,
	}
	// Source locations come from parsing each repository GoFiles entry. Loading
	// dependency syntax or type information here would analyze third-party code
	// that direct import evidence does not require.
	return packages.Load(config, patterns...)
}
