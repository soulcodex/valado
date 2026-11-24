package alpha_test

import (
	"strings"
	"testing"

	"example.com/module/internal/alpha"
	"example.com/module/internal/beta"
)

func TestExternal(t *testing.T) {
	_ = strings.TrimSpace(alpha.Value() + beta.Value())
}
