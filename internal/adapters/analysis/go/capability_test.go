package goadapter_test

import (
	"path/filepath"
	"testing"

	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
)

func TestAnalyzeRootCapabilityPackageAndSourceUses(t *testing.T) {
	result := analyzeWithCapabilities(t, copyFixture(t, "root-package"), []domainanalysis.CapabilityRequest{
		mustCapabilityRequest(t, "root-functions", "root", "example.com/rootpkg", []string{"Value"}),
		mustCapabilityRequest(t, "leaf-functions", "leaf", "example.com/rootpkg/leaf", []string{"Value"}),
	})
	if len(result.diagnostics()) != 0 {
		t.Fatalf("diagnostics = %v", diagnosticCodes(result))
	}
	packages := result.capabilityPackages()
	if len(packages) != 2 {
		t.Fatalf("capability packages = %+v, want two", packages)
	}
	var rootPackage, leafPackage domainanalysis.CapabilityPackage
	for _, candidate := range packages {
		switch candidate.Package().String() {
		case "example.com/rootpkg":
			rootPackage = candidate
		case "example.com/rootpkg/leaf":
			leafPackage = candidate
		}
	}
	if rootPackage.IsZero() || leafPackage.IsZero() {
		t.Fatalf("capability packages = %+v", packages)
	}
	rootTarget, ok := rootPackage.TargetUnit()
	if !ok || rootTarget.String() != "." {
		t.Fatalf("root capability target unit = %q, %v", rootTarget, ok)
	}
	leafTarget, ok := leafPackage.TargetUnit()
	if !ok || leafTarget.String() != "leaf" {
		t.Fatalf("leaf capability target unit = %q, %v", leafTarget, ok)
	}

	uses := capabilityUsesByUnit(result)
	requireCapabilityUse(t, uses["."], "Value", domainanalysis.CapabilityObjectFunction, "root.go", 5)
	requireCapabilityUse(t, uses["app"], "Value", domainanalysis.CapabilityObjectFunction, "app/app.go", 5)
	requireCapabilityUse(t, uses["consumer"], "Value", domainanalysis.CapabilityObjectFunction,
		"consumer/consumer_external_test.go", 5)
}

func TestAnalyzeResolvesCapabilityPackageAndObjectUses(t *testing.T) {
	root := copyFixture(t, "capability")
	result := analyzeWithCapabilities(t, root, []domainanalysis.CapabilityRequest{
		mustCapabilityRequest(
			t,
			"domain-utility-functions",
			"utilities",
			"example.com/capability/internal/util",
			[]string{"Allowed", "Missing", "Thing", "Method", "Value", "Constant"},
		),
		mustCapabilityRequest(
			t,
			"unused-utility-functions",
			"utilities",
			"example.com/capability/internal/unused",
			[]string{"Spare"},
		),
	})
	if len(result.diagnostics()) != 0 {
		t.Fatalf("diagnostics = %v", diagnosticCodes(result))
	}

	packages := result.capabilityPackages()
	if len(packages) != 2 {
		t.Fatalf("capability packages = %+v, want exactly two", packages)
	}
	var capabilityPackage domainanalysis.CapabilityPackage
	var unusedPackage domainanalysis.CapabilityPackage
	for _, candidate := range packages {
		switch candidate.Package().String() {
		case "example.com/capability/internal/util":
			capabilityPackage = candidate
		case "example.com/capability/internal/unused":
			unusedPackage = candidate
		}
	}
	if capabilityPackage.IsZero() || unusedPackage.IsZero() {
		t.Fatalf("capability packages = %+v", packages)
	}
	if capabilityPackage.Dependency().Kind() != domainanalysis.DependencyProject {
		t.Fatalf("capability package identity = %+v", capabilityPackage)
	}
	targetUnit, ok := capabilityPackage.TargetUnit()
	if !ok || targetUnit.String() != "internal/util" {
		t.Fatalf("capability package target unit = %q, %v", targetUnit, ok)
	}
	spare, ok := unusedPackage.Member("Spare")
	if !ok || spare.Kind() != domainanalysis.CapabilityObjectFunction {
		t.Fatalf("unused capability package member = %+v, %v", spare, ok)
	}
	members := make(map[string]domainanalysis.CapabilityObjectKind)
	for _, member := range capabilityPackage.Members() {
		members[member.Name()] = member.Kind()
	}
	if members["Allowed"] != domainanalysis.CapabilityObjectFunction ||
		members["Thing"] != domainanalysis.CapabilityObjectType ||
		members["Value"] != domainanalysis.CapabilityObjectVariable ||
		members["Constant"] != domainanalysis.CapabilityObjectConstant {
		t.Fatalf("capability package members = %+v", members)
	}
	if _, ok := members["Missing"]; ok {
		t.Fatal("missing function was reported as a resolved member")
	}
	if _, ok := members["Method"]; ok {
		t.Fatal("method was reported as a package-level member")
	}

	uses := capabilityUsesByUnit(result)
	requireCapabilityUse(t, uses["aliasapp"], "Allowed", domainanalysis.CapabilityObjectFunction, "aliasapp/alias.go", 5)
	requireCapabilityUse(t, uses["dotapp"], "Allowed", domainanalysis.CapabilityObjectFunction, "dotapp/dot.go", 5)
	requireCapabilityUse(t, uses["blankapp"], "_", domainanalysis.CapabilityObjectPackage, "blankapp/blank.go", 3)
	requireCapabilityUse(t, uses["badapp"], "Thing", domainanalysis.CapabilityObjectType, "badapp/bad.go", 6)
	requireCapabilityUse(t, uses["badapp"], "Method", domainanalysis.CapabilityObjectMethod, "badapp/bad.go", 7)
	requireCapabilityUse(t, uses["badapp"], "Value", domainanalysis.CapabilityObjectVariable, "badapp/bad.go", 8)
	requireCapabilityUse(t, uses["badapp"], "Constant", domainanalysis.CapabilityObjectConstant, "badapp/bad.go", 9)
	requireCapabilityUse(t, uses["otherapp"], "Other", domainanalysis.CapabilityObjectFunction, "otherapp/other.go", 5)
	if len(uses["siblingapp"]) != 0 {
		t.Fatalf("sibling package produced capability uses: %+v", uses["siblingapp"])
	}
	if len(uses["sameapp"]) != 0 {
		t.Fatalf("same-name different package produced capability uses: %+v", uses["sameapp"])
	}
	for _, use := range result.capabilityUses() {
		if filepath.IsAbs(use.Location().Path().String()) {
			t.Fatalf("capability use location is absolute: %q", use.Location().Path())
		}
	}
}

func TestAnalyzeResolvesUnusedDeclaredCapabilityInLocalReplacement(t *testing.T) {
	result := analyzeWithCapabilities(t, copyFixture(t, "capability-replacement"), []domainanalysis.CapabilityRequest{
		mustCapabilityRequest(
			t,
			"replacement-functions",
			"dep",
			"example.com/dep/pkg",
			[]string{"Spare"},
		),
	})
	if len(result.diagnostics()) != 0 {
		t.Fatalf("diagnostics = %v", diagnosticCodes(result))
	}
	packages := result.capabilityPackages()
	if len(packages) != 1 {
		t.Fatalf("capability packages = %+v, want one", packages)
	}
	capabilityPackage := packages[0]
	if capabilityPackage.Package().String() != "example.com/dep/pkg" ||
		capabilityPackage.Dependency().Kind() != domainanalysis.DependencyProject {
		t.Fatalf("capability package = %+v", capabilityPackage)
	}
	targetUnit, ok := capabilityPackage.TargetUnit()
	if !ok || targetUnit.String() != "dep/pkg" {
		t.Fatalf("capability target unit = %q, %v", targetUnit, ok)
	}
	member, ok := capabilityPackage.Member("Spare")
	if !ok || member.Kind() != domainanalysis.CapabilityObjectFunction {
		t.Fatalf("capability member = %+v, %v", member, ok)
	}
}

func TestAnalyzeMissingDeclaredCapabilityPackageIsAbsentEvidence(t *testing.T) {
	result := analyzeWithCapabilities(t, copyFixture(t, "capability"), []domainanalysis.CapabilityRequest{
		mustCapabilityRequest(
			t,
			"missing-functions",
			"utilities",
			"example.com/capability/internal/missing",
			[]string{"Missing"},
		),
	})
	if len(result.diagnostics()) != 0 {
		t.Fatalf("diagnostics = %v", diagnosticCodes(result))
	}
	if len(result.capabilityPackages()) != 0 {
		t.Fatalf("missing package produced capability evidence: %+v", result.capabilityPackages())
	}
}

func TestAnalyzeResolvesExternalCapabilityPackageAndUses(t *testing.T) {
	result := analyzeWithCapabilities(t, copyFixture(t, "capability-external"), []domainanalysis.CapabilityRequest{
		mustCapabilityRequest(
			t,
			"library-functions",
			"library",
			"example.com/lib",
			[]string{"Run"},
		),
	})
	if len(result.diagnostics()) != 0 {
		t.Fatalf("diagnostics = %v", diagnosticCodes(result))
	}
	packages := result.capabilityPackages()
	if len(packages) != 1 {
		t.Fatalf("capability packages = %+v, want one", packages)
	}
	capabilityPackage := packages[0]
	if capabilityPackage.Package().String() != "example.com/lib" ||
		capabilityPackage.Dependency().Kind() != domainanalysis.DependencyExternal {
		t.Fatalf("capability package = %+v, want external example.com/lib", capabilityPackage)
	}
	if targetUnit, ok := capabilityPackage.TargetUnit(); ok {
		t.Fatalf("external capability package carries target unit %s", targetUnit)
	}
	member, ok := capabilityPackage.Member("Run")
	if !ok || member.Kind() != domainanalysis.CapabilityObjectFunction {
		t.Fatalf("capability member = %+v, %v", member, ok)
	}

	uses := capabilityUsesByUnit(result)
	requireCapabilityUse(t, uses["app"], "Run", domainanalysis.CapabilityObjectFunction, "app/app.go", 5)
	requireCapabilityUse(t, uses["bad"], "Other", domainanalysis.CapabilityObjectFunction, "bad/bad.go", 6)
	requireCapabilityUse(t, uses["bad"], "Thing", domainanalysis.CapabilityObjectType, "bad/bad.go", 7)
}

func TestAnalyzeCapabilityTypeResolutionFailureIsIncomplete(t *testing.T) {
	result := analyzeWithCapabilities(t, copyFixture(t, "capability-broken"), []domainanalysis.CapabilityRequest{
		mustCapabilityRequest(
			t,
			"broken-entrypoint",
			"app",
			"example.com/broken/internal/util",
			[]string{"Run"},
		),
	})
	requireDiagnosticCode(t, result, "package-type-check-failed")
}

func TestAnalyzeWithoutCapabilitiesEmitsNoCapabilityEvidence(t *testing.T) {
	result := analyze(t, copyFixture(t, "capability"))
	if len(result.capabilityPackages()) != 0 || len(result.capabilityUses()) != 0 {
		t.Fatalf("capability evidence without declared capabilities: %+v %+v",
			result.capabilityPackages(),
			result.capabilityUses(),
		)
	}
}
