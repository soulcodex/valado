package typescript

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"

	"github.com/gowebpki/jcs"
	"github.com/soulcodex/valado/internal/domain/policy"
)

func decodeExactObject(data []byte, allowed, required []string, target any) error {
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

func isLowerHex64(value string) bool {
	if len(value) != 64 {
		return false
	}
	for _, char := range value {
		if (char < '0' || char > '9') && (char < 'a' || char > 'f') {
			return false
		}
	}
	return true
}

func isLogicalPath(value string) bool {
	_, err := policy.NewLogicalPath(value)
	return err == nil
}

func isRootOrLogicalPath(value string) bool {
	return value == "." || isLogicalPath(value)
}
