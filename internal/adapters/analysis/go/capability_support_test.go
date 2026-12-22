package goadapter_test

import (
	"testing"

	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

func mustCapabilityRequest(
	t *testing.T,
	name, target, packagePath string,
	functions []string,
) domainanalysis.CapabilityRequest {
	t.Helper()
	capabilityName, err := domainpolicy.NewCapabilityName(name)
	if err != nil {
		t.Fatalf("NewCapabilityName: %v", err)
	}
	componentName, err := domainpolicy.NewComponentName(target)
	if err != nil {
		t.Fatalf("NewComponentName: %v", err)
	}
	dependency, err := domainpolicy.NewDependencyRef(packagePath)
	if err != nil {
		t.Fatalf("NewDependencyRef: %v", err)
	}
	request, err := domainanalysis.NewCapabilityRequest(
		capabilityName,
		componentName,
		dependency,
		functions,
	)
	if err != nil {
		t.Fatalf("NewCapabilityRequest: %v", err)
	}
	return request
}

func capabilityUsesByUnit(result analysisResult) map[string][]domainanalysis.CapabilityUse {
	grouped := make(map[string][]domainanalysis.CapabilityUse)
	for _, use := range result.capabilityUses() {
		unit := use.SourceUnit().String()
		grouped[unit] = append(grouped[unit], use)
	}
	return grouped
}

func requireCapabilityUse(
	t *testing.T,
	uses []domainanalysis.CapabilityUse,
	name string,
	kind domainanalysis.CapabilityObjectKind,
	location string,
	line int,
) {
	t.Helper()
	for _, use := range uses {
		if use.Name() != name || use.Kind() != kind {
			continue
		}
		if use.Location().Path().String() != location || use.Location().Line() != line {
			t.Fatalf("capability use %s location = %s:%d, want %s:%d",
				name,
				use.Location().Path(),
				use.Location().Line(),
				location,
				line,
			)
		}
		return
	}
	t.Fatalf("missing capability use %s (%s) in %+v", name, kind, uses)
}
