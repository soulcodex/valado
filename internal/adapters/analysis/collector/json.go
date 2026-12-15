package collector

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"

	"github.com/gowebpki/jcs"
)

// DecodeExactObject admits one strict JSON object matching allowed and required keys.
func DecodeExactObject(data []byte, allowed, required []string, target any) error {
	if _, err := jcs.Transform(data); err != nil {
		return fmt.Errorf("strict JSON: %w", err)
	}
	fields := map[string]json.RawMessage{}
	if err := json.Unmarshal(data, &fields); err != nil {
		return fmt.Errorf("object: %w", err)
	}
	for key := range fields {
		if !slices.Contains(allowed, key) {
			return fmt.Errorf("unknown field %q", key)
		}
	}
	for _, key := range required {
		value, ok := fields[key]
		if !ok {
			return fmt.Errorf("missing field %q", key)
		}
		if bytes.Equal(bytes.TrimSpace(value), []byte("null")) {
			return fmt.Errorf("field %q must not be null", key)
		}
	}
	if target != nil {
		if err := json.Unmarshal(data, target); err != nil {
			return fmt.Errorf("field types: %w", err)
		}
	}
	return nil
}
