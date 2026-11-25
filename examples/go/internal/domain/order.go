// Package domain holds the example's dependency-boundary-safe domain code.
package domain

import (
	"fmt"

	"example.com/valado-example/internal/platform"
)

// Order is a sample domain value.
type Order struct {
	ID string
}

// Describe returns a human-readable summary. It intentionally reaches into the
// platform component, which the example policy does not allow.
func Describe(order Order) string {
	return fmt.Sprintf("order %s at %s", order.ID, platform.ClockLabel())
}
