package configcheck

import domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"

func failureMessage(failure Failure) string {
	switch failure.code.String() {
	case "working-directory":
		return "the process working directory is unavailable"
	case "root-missing":
		return "the repository root does not exist"
	case "root-not-directory":
		return "the repository root is not a directory"
	case "root-unreadable":
		return "the repository root is not readable"
	case "root-unresolvable":
		return "the repository root could not be resolved"
	case "config-missing":
		return "the policy file does not exist"
	case "config-unreadable":
		return "the policy file could not be read"
	case "config-not-file":
		return "the policy path is not a regular file"
	case "config-outside-root":
		return "the policy file resolves outside the repository root"
	case "config-symlink-unresolved":
		return "the policy file symlink could not be resolved"
	case "config-unresolvable":
		return "the policy file could not be resolved"
	case "config-parent-not-directory":
		return "the policy file parent is not a directory"
	case "config-parent-unresolvable":
		return "the policy file parent could not be resolved"
	case "git-discovery-failed":
		return "the repository root could not be discovered"
	case "git-result-invalid":
		return "repository discovery returned an invalid root"
	case "git-root-outside-start":
		return "repository discovery returned a root outside the starting directory"
	case "git-marker-depth-exceeded":
		return "repository discovery exceeded its search bound"
	case "git-marker-unreadable":
		return "repository discovery could not inspect a marker"
	case "target-invariant":
		return "the repository target is invalid"
	case "target-unavailable":
		return "the repository target could not be resolved"
	case "empty-manifest":
		return "the policy manifest is empty"
	case "invalid-yaml":
		return "the policy manifest is not valid YAML"
	case "yaml-multiple-documents":
		return "the policy manifest must contain one document"
	case "yaml-shape":
		return "the policy manifest must be a mapping"
	case "yaml-alias":
		return "YAML aliases are not allowed"
	case "yaml-anchor":
		return "YAML anchors are not allowed"
	case "yaml-explicit-tag":
		return "explicit YAML tags are not allowed"
	case "yaml-non-string-key":
		return "mapping keys must be strings"
	case "yaml-merge-key":
		return "YAML merge keys are not allowed"
	case "yaml-duplicate-key":
		return "duplicate mapping keys are not allowed"
	case "yaml-unsupported-scalar":
		return "the policy manifest contains an unsupported scalar"
	case "unsupported-api-version":
		return "the policy apiVersion is not supported"
	case "unknown-key":
		return "the policy manifest contains an unknown key"
	case "missing-key":
		return "the policy manifest is missing a required key"
	case "invalid-type":
		return "a policy value has the wrong type"
	case "invalid-value":
		return "a policy value is not supported"
	case "invalid-policy-shape":
		return "the policy manifest does not match the published schema"
	case "invalid-selector":
		return "a policy selector is invalid"
	case "invalid-limit":
		return "the finding limit is invalid"
	case "invalid-contexts":
		return "the declared contexts are invalid"
	case "invalid-capability":
		return "a capability declaration is invalid"
	case "duplicate-exact-import":
		return "an exact import is declared by more than one component"
	case "capability-shadowed":
		return "a capability is broadly allowed by its rule"
	case "wildcard-rule-kind":
		return "the wildcard target is not allowed for this rule kind"
	case "priority-tie":
		return "a component has a tied top-priority rule"
	case "invalid-exception":
		return "an exception declaration is invalid"
	case "exception-expired":
		return "an exception has expired"
	case "invalid-policy":
		return "the policy is invalid"
	case "schema-unavailable":
		return "the policy schema is unavailable"
	case "cancelled":
		return "policy compilation was cancelled"
	case "manifest-unavailable":
		return "the policy manifest could not be compiled"
	default:
		return failureFallbackMessage(failure.class)
	}
}

func failureFallbackMessage(class FailureClass) string {
	switch class {
	case FailureIncomplete:
		return "the configuration check could not be completed"
	case FailureInvalidPolicy:
		return "the policy is invalid"
	default:
		return "the invocation is invalid"
	}
}

func safeFinding(
	state domainanalysis.ResultState,
	codeValue, messageValue string,
	location *Location,
) (Finding, error) {
	code, err := domainanalysis.NewCode(codeValue)
	if err != nil {
		return Finding{}, err
	}
	message, err := domainanalysis.NewMessage(messageValue)
	if err != nil {
		return Finding{}, err
	}
	return NewFinding(FindingInput{
		State:    state,
		Code:     code,
		Message:  message,
		Location: location,
	})
}
