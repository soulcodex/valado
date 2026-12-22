package check_test

import (
	"testing"

	applicationcheck "github.com/soulcodex/valado/internal/application/check"
	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

func TestCheckLocationRejectsRootUnit(t *testing.T) {
	if _, err := applicationcheck.NewLocation(domainpolicy.NewRootLogicalPath(), 1, 0); err == nil {
		t.Fatal("check location accepted the repository root unit")
	}
}
