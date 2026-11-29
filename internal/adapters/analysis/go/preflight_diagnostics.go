package goadapter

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
