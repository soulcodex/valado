package check

import (
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

const (
	codeDependencyNotAllowed         = "dependency-not-allowed"
	codeUnclassifiedFirstPartyUnit   = "unclassified-first-party-unit"
	codeUnclassifiedFirstPartyTarget = "unclassified-first-party-target"
	codeAmbiguousSourceRule          = "ambiguous-source-rule"
	codeUndeclaredContext            = "undeclared-context"
	codeAnalysisIncomplete           = "analysis-incomplete"
	codeAdapterCapabilityUnavailable = "adapter-capability-unavailable"
	codeCapabilityPackageMissing     = "capability-package-missing"
	codeCapabilityPackageAmbiguous   = "capability-package-ambiguous"
	codeCapabilityTargetMismatch     = "capability-target-mismatch"
	codeCapabilityFunctionMissing    = "capability-function-missing"
	codeCapabilityMemberNotFunction  = "capability-member-not-function"
)

const (
	messageDependencyNotAllowed         = "the dependency is not allowed"
	messageUnclassifiedFirstPartyUnit   = "the first-party source unit has no selected rule"
	messageUnclassifiedFirstPartyTarget = "the first-party dependency target has no declared component"
	messageAmbiguousSourceRule          = "the source unit matches more than one source rule"
	messageUndeclaredContext            = "the observed context is not declared"
	messageAnalysisIncomplete           = "the analysis evidence is incomplete"
	messageAdapterCapabilityUnavailable = "the analysis adapter does not support declared capabilities"
	messageCapabilityPackageMissing     = "the capability package is not selected in the build context"
	messageCapabilityPackageAmbiguous   = "the capability package identity is ambiguous"
	messageCapabilityTargetMismatch     = "the capability package does not belong to its target component"
	messageCapabilityFunctionMissing    = "a declared capability function was not found in the package"
	messageCapabilityMemberNotFunction  = "a declared capability member is not an exported package-level function"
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

// BaselineFindingInput describes one safe pre-compilation or
// adapter-description finding that deliberately has no ID.
type BaselineFindingInput struct {
	State    domainanalysis.ResultState
	Code     string
	Message  string
	Location *Location
}

// NewBaselineFinding constructs a safe finding that cannot carry a finding ID.
func NewBaselineFinding(input BaselineFindingInput) (Finding, error) {
	return baselineFinding(input.State, input.Code, input.Message, input.Location)
}

func baselineFinding(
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
	return Finding{
		state:    state,
		code:     code,
		message:  message,
		location: copyLocation(location),
	}, nil
}

func semanticFinding(
	identity domainanalysis.AdapterIdentity,
	policyHash domainpolicy.PolicyHash,
	state domainanalysis.ResultState,
	codeValue, messageValue string,
	subject domainanalysis.Subject,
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
	var domainLocation *domainanalysis.Location
	if location != nil {
		candidate, err := domainanalysis.NewLocation(location.Path(), location.Line())
		if err != nil {
			return Finding{}, err
		}
		domainLocation = &candidate
	}
	finding, err := domainanalysis.NewFinding(domainanalysis.FindingInput{
		Adapter:    identity,
		PolicyHash: policyHash,
		State:      state,
		Code:       code,
		Subject:    subject,
		Location:   domainLocation,
		Message:    &message,
	})
	if err != nil {
		return Finding{}, err
	}
	return NewFinding(finding), nil
}

func copyLocation(location *Location) *Location {
	if location == nil {
		return nil
	}
	value := *location
	return &value
}

func locationForEdge(edge domainanalysis.DependencyEdge) (*Location, error) {
	edgeLocation := edge.Location()
	value, err := NewLocation(edgeLocation.Path(), edgeLocation.Line(), 0)
	if err != nil {
		return nil, err
	}
	return &value, nil
}

func locationForDiagnostic(diagnostic domainanalysis.Diagnostic) (*Location, error) {
	diagnosticLocation, ok := diagnostic.Location()
	if !ok {
		return nil, nil
	}
	value, err := NewLocation(diagnosticLocation.Path(), diagnosticLocation.Line(), 0)
	if err != nil {
		return nil, err
	}
	return &value, nil
}
