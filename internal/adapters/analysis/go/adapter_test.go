package goadapter_test

import (
	"context"
	"testing"

	goadapter "github.com/soulcodex/valado/internal/adapters/analysis/go"
	"github.com/soulcodex/valado/internal/application/port"
)

var _ port.Adapter = goadapter.Adapter{}

func TestAdapterDescribeAdvertisesGoIdentityAndCapabilityResolution(t *testing.T) {
	t.Helper()
	capabilities, err := (goadapter.Adapter{}).Describe(context.Background())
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
