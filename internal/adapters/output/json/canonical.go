package jsonoutput

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/gowebpki/jcs"
)

type canonicalOutput interface {
	resultDTO | checkResultDTO | diffResultDTO | explainResultDTO | GuardResult
}

func writeCanonical[T canonicalOutput](writer io.Writer, value T, operation string) error {
	encoded, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("marshal %s: %w", operation, err)
	}
	canonical, err := jcs.Transform(encoded)
	if err != nil {
		return fmt.Errorf("canonicalize %s: %w", operation, err)
	}
	output := append(canonical, '\n')
	written, err := writer.Write(output)
	if err != nil {
		return fmt.Errorf("write %s: %w", operation, err)
	}
	if written != len(output) {
		return fmt.Errorf("write %s: %w", operation, io.ErrShortWrite)
	}
	return nil
}
