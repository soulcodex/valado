package configcheck

import (
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
)

const (
	codeAdapterCapabilityUnavailable = "adapter-capability-unavailable"
	codeCapabilityPackageMissing     = "capability-package-missing"
	codeCapabilityPackageAmbiguous   = "capability-package-ambiguous"
	codeCapabilityTargetMismatch     = "capability-target-mismatch"
	codeCapabilityFunctionMissing    = "capability-function-missing"
	codeCapabilityMemberNotFunction  = "capability-member-not-function"
	codeUnclassifiedFirstPartyUnit   = "unclassified-first-party-unit"
	codeUnclassifiedFirstPartyTarget = "unclassified-first-party-target"
	codeAmbiguousSourceRule          = "ambiguous-source-rule"
	codeUndeclaredContext            = "undeclared-context"
)

const (
	messageAdapterCapabilityUnavailable = "the analysis adapter does not support declared capabilities"
	messageCapabilityPackageMissing     = "the capability package is not selected in the build context"
	messageCapabilityPackageAmbiguous   = "the capability package identity is ambiguous"
	messageCapabilityTargetMismatch     = "the capability package does not belong to its target component"
	messageCapabilityFunctionMissing    = "a declared capability function was not found in the package"
	messageCapabilityMemberNotFunction  = "a declared capability member is not an exported package-level function"
	messageUnclassifiedFirstPartyUnit   = "the first-party source unit has no selected rule"
	messageUnclassifiedFirstPartyTarget = "the first-party dependency target has no declared component"
	messageAmbiguousSourceRule          = "the source unit matches more than one source rule"
	messageUndeclaredContext            = "the observed context is not declared"
)

func capabilityIssueContent(kind domainanalysis.CapabilityIssueKind) (string, string) {
	switch kind {
	case domainanalysis.CapabilityIssuePackageAmbiguous:
		return codeCapabilityPackageAmbiguous, messageCapabilityPackageAmbiguous
	case domainanalysis.CapabilityIssueTargetMismatch:
		return codeCapabilityTargetMismatch, messageCapabilityTargetMismatch
	case domainanalysis.CapabilityIssueMemberMissing:
		return codeCapabilityFunctionMissing, messageCapabilityFunctionMissing
	case domainanalysis.CapabilityIssueMemberNotFunction:
		return codeCapabilityMemberNotFunction, messageCapabilityMemberNotFunction
	default:
		return codeCapabilityPackageMissing, messageCapabilityPackageMissing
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
