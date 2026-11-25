// Package infrastructure persists example domain values.
package infrastructure

import "example.com/valado-example/internal/domain"

// Save stores an order. The body is intentionally empty for this example.
func Save(order domain.Order) {
	_ = order
}
