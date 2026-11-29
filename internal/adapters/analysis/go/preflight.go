package goadapter

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"golang.org/x/mod/modfile"
)

type configuration struct {
	gowork      string
	moduleRoots []string
}

func inspectConfiguration(ctx context.Context, root, configProvenance string) (configuration, []issue) {
	settings := configuration{gowork: "off"}
	var issues []issue
	add := func(code, message string) {
		issues = append(issues, issue{code: code, message: message})
	}
	if err := ctx.Err(); err != nil {
		return settings, issues
	}

	workPath := filepath.Join(root, "go.work")
	workPresent, err := pathExists(workPath)
	if err != nil {
		add(codeWorkspaceUnresolvable, messageWorkspaceUnresolvable)
		return settings, issues
	}

	if workPresent {
		resolvedWork, err := canonicalRegularFile(workPath)
		if err != nil {
			switch {
			case errors.Is(err, fs.ErrNotExist):
				add(codeWorkspaceUnresolvable, messageWorkspaceUnresolvable)
			case errors.Is(err, errNotRegularFile):
				add(codeWorkspaceNotFile, messageWorkspaceNotFile)
			default:
				add(codeWorkspaceUnresolvable, messageWorkspaceUnresolvable)
			}
			return settings, issues
		}
		if !within(root, resolvedWork) {
			add(codeWorkspaceOutsideRoot, messageWorkspaceOutsideRoot)
			return settings, issues
		}
		content, err := os.ReadFile(resolvedWork)
		if err != nil {
			add(codeWorkspaceUnresolvable, messageWorkspaceUnresolvable)
			return settings, issues
		}
		workspace, err := modfile.ParseWork(resolvedWork, content, nil)
		if err != nil {
			add(codeWorkspaceParseFailed, messageWorkspaceParseFailed)
			return settings, issues
		}
		if len(workspace.Use) == 0 {
			add(codeWorkspaceEmpty, messageWorkspaceEmpty)
			return settings, issues
		}

		settings.gowork = workPath
		seenModules := make(map[string]bool)
		for _, use := range workspace.Use {
			moduleDirectory, err := containedPath(root, root, use.Path)
			if err != nil {
				if errors.Is(err, errOutsideRoot) {
					add(codeWorkspaceModuleOutsideRoot, messageWorkspaceModuleOutsideRoot)
				} else {
					add(codeWorkspaceModuleUnresolvable, messageWorkspaceModuleUnresolvable)
				}
				continue
			}
			info, err := os.Stat(moduleDirectory)
			if err != nil {
				add(codeWorkspaceModuleUnresolvable, messageWorkspaceModuleUnresolvable)
				continue
			}
			if !info.IsDir() {
				add(codeWorkspaceModuleNotDirectory, messageWorkspaceModuleNotDirectory)
				continue
			}
			if !seenModules[moduleDirectory] {
				seenModules[moduleDirectory] = true
				settings.moduleRoots = append(settings.moduleRoots, moduleDirectory)
			}
			inspectModuleFile(
				root,
				moduleDirectory,
				filepath.Join(moduleDirectory, "go.mod"),
				codeModuleFileMissing,
				&issues,
			)
		}
		inspectReplaces(root, root, workspace.Replace, &issues)
	}

	if !workPresent {
		rootModuleFile := filepath.Join(root, "go.mod")
		present, err := pathExists(rootModuleFile)
		if err != nil {
			add(codeModuleUnresolvable, messageModuleUnresolvable)
			return settings, issues
		}
		if !present {
			empty, inspectErr := emptyRepository(ctx, root, configProvenance)
			if inspectErr != nil || !empty {
				add(codeRootModuleMissing, messageRootModuleMissing)
				return settings, issues
			}
			return settings, issues
		}
		settings.moduleRoots = append(settings.moduleRoots, root)
		inspectModuleFile(root, root, rootModuleFile, codeRootModuleMissing, &issues)
		return settings, issues
	}

	rootModuleFile := filepath.Join(root, "go.mod")
	present, err := pathExists(rootModuleFile)
	if err != nil {
		add(codeModuleUnresolvable, messageModuleUnresolvable)
		return settings, issues
	}
	if present {
		inspectModuleFile(root, root, rootModuleFile, "", &issues)
	}
	return settings, issues
}

func inspectModuleFile(root, baseDirectory, moduleFile, missingCode string, issues *[]issue) {
	add := func(code, message string) {
		*issues = append(*issues, issue{code: code, message: message})
	}
	present, err := pathExists(moduleFile)
	if err != nil {
		add(codeModuleUnresolvable, messageModuleUnresolvable)
		return
	}
	if !present {
		if missingCode != "" {
			add(missingCode, messageForCode(missingCode))
		}
		return
	}
	resolved, err := canonicalRegularFile(moduleFile)
	if err != nil {
		switch {
		case errors.Is(err, fs.ErrNotExist):
			add(codeModuleUnresolvable, messageModuleUnresolvable)
		case errors.Is(err, errNotRegularFile):
			add(codeModuleNotFile, messageModuleNotFile)
		default:
			add(codeModuleUnresolvable, messageModuleUnresolvable)
		}
		return
	}
	if !within(root, resolved) {
		add(codeModuleOutsideRoot, messageModuleOutsideRoot)
		return
	}
	content, err := os.ReadFile(resolved)
	if err != nil {
		add(codeModuleUnresolvable, messageModuleUnresolvable)
		return
	}
	file, err := modfile.Parse(resolved, content, nil)
	if err != nil {
		add(codeModuleParseFailed, messageModuleParseFailed)
		return
	}
	inspectReplaces(root, baseDirectory, file.Replace, issues)
}

func inspectReplaces(root, baseDirectory string, replaces []*modfile.Replace, issues *[]issue) {
	add := func(code, message string) {
		*issues = append(*issues, issue{code: code, message: message})
	}
	for _, replace := range replaces {
		if replace.New.Version != "" || replace.New.Path == "" {
			continue
		}
		target, err := containedPath(root, baseDirectory, replace.New.Path)
		if err != nil {
			if errors.Is(err, errOutsideRoot) {
				add(codeReplaceOutsideRoot, messageReplaceOutsideRoot)
			} else {
				add(codeReplaceUnresolvable, messageReplaceUnresolvable)
			}
			continue
		}
		info, err := os.Stat(target)
		if err != nil {
			add(codeReplaceUnresolvable, messageReplaceUnresolvable)
			continue
		}
		if !info.IsDir() {
			add(codeReplaceNotDirectory, messageReplaceNotDirectory)
		}
	}
}
