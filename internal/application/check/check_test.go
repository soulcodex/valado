package check_test

import (
	"testing"

	"github.com/soulcodex/valado/internal/application/check"
	"github.com/soulcodex/valado/internal/domain/policy"
)

func TestCheckLocationRejectsRootUnit(t *testing.T) {
	if _, err := check.NewLocation(policy.NewRootLogicalPath(), 1, 0); err == nil {
		t.Fatal("check location accepted the repository root unit")
	}
}
