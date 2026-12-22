package policy_test

import (
	"testing"

	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

func TestRepositoryTargetSeparatesPhysicalPathsFromProvenance(t *testing.T) {
	target, err := domainpolicy.NewRepositoryTarget(
		"/work/service",
		"/work/service/policies/valado.yaml",
		"policies/valado.yaml",
	)
	if err != nil {
		t.Fatalf("NewRepositoryTarget: %v", err)
	}
	if target.Root() != "/work/service" {
		t.Fatalf("Root() = %q", target.Root())
	}
	if target.Config() != "/work/service/policies/valado.yaml" {
		t.Fatalf("Config() = %q", target.Config())
	}
	if target.ConfigProvenance().String() != "policies/valado.yaml" {
		t.Fatalf("ConfigProvenance() = %q", target.ConfigProvenance())
	}
}

func TestRepositoryTargetRejectsUnsafeInput(t *testing.T) {
	tests := []struct {
		name       string
		root       string
		config     string
		provenance string
	}{
		{name: "relative root", root: "service", config: "/work/service/valado.yaml", provenance: "valado.yaml"},
		{name: "relative config", root: "/work/service", config: "valado.yaml", provenance: "valado.yaml"},
		{name: "config outside root", root: "/work/service", config: "/work/other/valado.yaml", provenance: "valado.yaml"},
		{name: "mismatched provenance", root: "/work/service", config: "/work/service/policies/valado.yaml", provenance: "valado.yaml"},
		{name: "absolute provenance", root: "/work/service", config: "/work/service/valado.yaml", provenance: "/work/service/valado.yaml"},
		{name: "dot provenance", root: "/work/service", config: "/work/service/valado.yaml", provenance: "./valado.yaml"},
		{name: "root provenance", root: "/work/service", config: "/work/service/valado.yaml", provenance: "."},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := domainpolicy.NewRepositoryTarget(tt.root, tt.config, tt.provenance); err == nil {
				t.Fatal("NewRepositoryTarget succeeded")
			}
		})
	}
}
