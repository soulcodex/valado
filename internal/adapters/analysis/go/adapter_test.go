package goadapter_test

import (
	"context"
	"testing"

	adaptergoanalysis "github.com/soulcodex/valado/internal/adapters/analysis/go"
	applicationanalysisport "github.com/soulcodex/valado/internal/application/port"
)

var _ applicationanalysisport.Adapter = adaptergoanalysis.Adapter{}

func TestAdapterDescribeAdvertisesGoIdentityAndCapabilityResolution(t *testing.T) {
	t.Helper()
	capabilities, err := (adaptergoanalysis.Adapter{}).Describe(context.Background())
	if err != nil {
		t.Fatalf("Describe: %v", err)
	}
	identity := capabilities.Identity()
	if identity.ID() != "go" || identity.Version() != "v1" {
		t.Fatalf("adapter identity = %s/%s, want go/v1", identity.ID(), identity.Version())
	}
	if !capabilities.CapabilityResolution() {
		t.Fatal("adapter does not advertise implemented capability resolution")
	}
}
