package goadapter

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"golang.org/x/mod/modfile"
)

const (
	codeWorkspaceUnresolvable           = "workspace-unresolvable"
	codeWorkspaceOutsideRoot            = "workspace-outside-root"
	codeWorkspaceNotFile                = "workspace-not-file"
	codeWorkspaceParseFailed            = "workspace-parse-failed"
	codeWorkspaceEmpty                  = "workspace-empty"
	codeWorkspaceModuleUnresolvable     = "workspace-module-unresolvable"
	codeWorkspaceModuleOutsideRoot      = "workspace-module-outside-root"
	codeWorkspaceModuleNotDirectory     = "workspace-module-not-directory"
	codeModuleFileMissing               = "module-file-missing"
	codeRootModuleMissing               = "root-module-missing"
	codeModuleUnresolvable              = "module-unresolvable"
	codeModuleOutsideRoot               = "module-outside-root"
	codeModuleNotFile                   = "module-not-file"
	codeModuleParseFailed               = "module-parse-failed"
	codeReplaceUnresolvable             = "replace-unresolvable"
	codeReplaceOutsideRoot              = "replace-outside-root"
	codeReplaceNotDirectory             = "replace-not-directory"
	codeToolchainUnavailable            = "toolchain-unavailable"
	codePackageLoadFailed               = "package-load-failed"
	codePackageListFailed               = "package-list-failed"
	codePackageTypeCheckFailed          = "package-type-check-failed"
	codeSourceParseFailed               = "source-parse-failed"
	codeSourceUnresolvable              = "source-unresolvable"
	codeSourceOutsideRoot               = "source-outside-root"
	codeSourceUnitOutsideRoot           = "source-unit-outside-root"
	codeSourceUnitUnrepresentable       = "source-unit-unrepresentable"
	codeDependencyTargetUnrepresentable = "dependency-target-unrepresentable"
	codeFirstPartyPackageIncomplete     = "first-party-package-incomplete"
	codeImportUnresolved                = "import-unresolved"
	codeCgoImportNotSupported           = "cgo-import-not-supported"
)

const (
	messageWorkspaceUnresolvable           = "the Go workspace file could not be resolved"
	messageWorkspaceOutsideRoot            = "the Go workspace file resolves outside the repository root"
	messageWorkspaceNotFile                = "the Go workspace path is not a regular file"
	messageWorkspaceParseFailed            = "the Go workspace file could not be parsed"
	messageWorkspaceEmpty                  = "the Go workspace declares no modules"
	messageWorkspaceModuleUnresolvable     = "a Go workspace module directory could not be resolved"
	messageWorkspaceModuleOutsideRoot      = "a Go workspace module directory resolves outside the repository root"
	messageWorkspaceModuleNotDirectory     = "a Go workspace module path is not a directory"
	messageModuleFileMissing               = "a repository module is missing its go.mod file"
	messageRootModuleMissing               = "the repository has no go.work or root go.mod file"
	messageModuleUnresolvable              = "a go.mod file could not be resolved"
	messageModuleOutsideRoot               = "a go.mod file resolves outside the repository root"
	messageModuleNotFile                   = "a go.mod path is not a regular file"
	messageModuleParseFailed               = "a go.mod file could not be parsed"
	messageReplaceUnresolvable             = "a local replacement directory could not be resolved"
	messageReplaceOutsideRoot              = "a local replacement directory resolves outside the repository root"
	messageReplaceNotDirectory             = "a local replacement path is not a directory"
	messageToolchainUnavailable            = "the local Go toolchain could not be resolved"
	messagePackageLoadFailed               = "Go packages could not be loaded"
	messagePackageListFailed               = "a Go package could not be listed"
	messagePackageTypeCheckFailed          = "a Go package could not be type checked"
	messageSourceParseFailed               = "a Go source file could not be parsed"
	messageSourceUnresolvable              = "a Go source file could not be resolved"
	messageSourceOutsideRoot               = "a Go source file resolves outside the repository root"
	messageSourceUnitOutsideRoot           = "a repository source directory resolves outside the repository root"
	messageSourceUnitUnrepresentable       = "a repository source directory cannot be represented as a logical unit"
	messageDependencyTargetUnrepresentable = "a Go dependency target directory cannot be represented as a logical unit"
	messageFirstPartyPackageIncomplete     = "a repository package could not be classified"
	messageImportUnresolved                = "a Go import could not be resolved"
	messageCgoImportNotSupported           = "a cgo import cannot be analyzed"
)

var errNotRegularFile = errors.New("path is not a regular file")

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

func messageForCode(code string) string {
	switch code {
	case codeModuleFileMissing:
		return messageModuleFileMissing
	case codeRootModuleMissing:
		return messageRootModuleMissing
	default:
		return "a repository module file could not be inspected"
	}
}

func containedPath(root, baseDirectory, value string) (string, error) {
	candidate := value
	if !filepath.IsAbs(candidate) {
		candidate = filepath.Join(baseDirectory, filepath.FromSlash(candidate))
	}
	candidate = filepath.Clean(candidate)
	if !lexicalWithin(root, candidate) {
		return "", errOutsideRoot
	}
	resolved, err := canonicalPath(candidate)
	if err != nil {
		return "", err
	}
	if !within(root, resolved) {
		return "", errOutsideRoot
	}
	return candidate, nil
}

func canonicalRegularFile(value string) (string, error) {
	resolved, err := canonicalPath(value)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(resolved)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", errNotRegularFile
	}
	return resolved, nil
}

func pathExists(value string) (bool, error) {
	_, err := os.Lstat(value)
	if err == nil {
		return true, nil
	}
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	return false, err
}

func hermeticEnvironment(gowork string) []string {
	var environment []string
	for _, key := range []string{"HOME", "PATH", "TMPDIR", "TEMP", "TMP"} {
		if value, ok := os.LookupEnv(key); ok {
			environment = append(environment, key+"="+value)
		}
	}
	return append(environment,
		"GOENV=off",
		"GOFLAGS=",
		"GOPROXY=off",
		"GOSUMDB=off",
		"GOTOOLCHAIN=local",
		"GOPACKAGESDRIVER=off",
		"GOWORK="+gowork,
	)
}
