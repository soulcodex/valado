package textoutput

import (
	"fmt"
	"io"
)

func writef(writer io.Writer, format string, arguments ...any) error {
	if _, err := fmt.Fprintf(writer, format, arguments...); err != nil {
		return fmt.Errorf("write config check text: %w", err)
	}
	return nil
}
