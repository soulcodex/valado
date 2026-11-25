// Package platform provides local process helpers for the example.
package platform

import "time"

// ClockLabel returns the layout used for example timestamps.
func ClockLabel() string {
	return time.RFC3339
}
