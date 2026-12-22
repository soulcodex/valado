package analysis

import (
	"fmt"

	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

type CapabilityRequest struct {
	name      domainpolicy.CapabilityName
	target    domainpolicy.ComponentName
	pkg       domainpolicy.DependencyRef
	functions []string
}

func NewCapabilityRequest(
	name domainpolicy.CapabilityName,
	target domainpolicy.ComponentName,
	pkg domainpolicy.DependencyRef,
	functions []string,
) (CapabilityRequest, error) {
	if name.IsZero() {
		return CapabilityRequest{}, fmt.Errorf("capability request name must not be zero")
	}
	if target.IsZero() {
		return CapabilityRequest{}, fmt.Errorf("capability request target must not be zero")
	}
	if pkg.IsZero() {
		return CapabilityRequest{}, fmt.Errorf("capability request package must not be zero")
	}
	if len(functions) == 0 {
		return CapabilityRequest{}, fmt.Errorf("capability request %q must name at least one function", name)
	}
	return CapabilityRequest{
		name:      name,
		target:    target,
		pkg:       pkg,
		functions: append([]string(nil), functions...),
	}, nil
}

func (r CapabilityRequest) Name() domainpolicy.CapabilityName { return r.name }

func (r CapabilityRequest) Target() domainpolicy.ComponentName { return r.target }

func (r CapabilityRequest) Package() domainpolicy.DependencyRef { return r.pkg }

func (r CapabilityRequest) Functions() []string {
	return append([]string(nil), r.functions...)
}

type AnalysisRequest struct {
	target       domainpolicy.RepositoryTarget
	policyHash   domainpolicy.PolicyHash
	capabilities []CapabilityRequest
}

func NewAnalysisRequest(
	target domainpolicy.RepositoryTarget,
	policyHash domainpolicy.PolicyHash,
	capabilities []CapabilityRequest,
) (AnalysisRequest, error) {
	if target.IsZero() {
		return AnalysisRequest{}, fmt.Errorf("analysis target must not be zero")
	}
	if policyHash.IsZero() {
		return AnalysisRequest{}, fmt.Errorf("analysis policy hash must not be zero")
	}
	return AnalysisRequest{
		target:       target,
		policyHash:   policyHash,
		capabilities: append([]CapabilityRequest(nil), capabilities...),
	}, nil
}

func (r AnalysisRequest) Target() domainpolicy.RepositoryTarget { return r.target }

func (r AnalysisRequest) PolicyHash() domainpolicy.PolicyHash { return r.policyHash }

func (r AnalysisRequest) Capabilities() []CapabilityRequest {
	return append([]CapabilityRequest(nil), r.capabilities...)
}
