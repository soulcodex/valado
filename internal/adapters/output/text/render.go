package textoutput

import (
	"fmt"
	"io"

	"github.com/soulcodex/valado/internal/application/configcheck"
)

// Renderer writes the human-readable form of the typed ConfigCheckResult.
type Renderer struct{}

func (Renderer) Render(writer io.Writer, result configcheck.Result) error {
	if err := writef(writer, "config check: %s\n", result.State()); err != nil {
		return err
	}
	if config, ok := result.Config(); ok {
		if err := writef(writer, "config: %s\n", config); err != nil {
			return err
		}
	}
	if hash, ok := result.PolicyHash(); ok {
		if err := writef(writer, "policy: %s\n", hash); err != nil {
			return err
		}
	}
	summary := result.Summary()
	counts := summary.Counts()
	if err := writef(
		writer,
		"summary: units=%d edges=%d violations=%d incomplete=%d invalid-policy=%d truncated=%t\n",
		counts.Units,
		counts.Edges,
		counts.Violations,
		counts.Incomplete,
		counts.InvalidPolicy,
		summary.Truncated(),
	); err != nil {
		return err
	}
	findings := result.Findings()
	if len(findings) == 0 {
		return writef(writer, "findings: none\n")
	}
	if err := writef(writer, "findings:\n"); err != nil {
		return err
	}
	for _, finding := range findings {
		if err := writef(
			writer,
			"- %s %s: %s\n",
			finding.State(),
			finding.Code(),
			finding.Message(),
		); err != nil {
			return err
		}
		location, ok := finding.Location()
		if !ok {
			continue
		}
		if location.Column() > 0 {
			if err := writef(
				writer,
				"  at %s:%d:%d\n",
				location.Path(),
				location.Line(),
				location.Column(),
			); err != nil {
				return err
			}
			continue
		}
		if err := writef(writer, "  at %s:%d\n", location.Path(), location.Line()); err != nil {
			return err
		}
	}
	return nil
}

func writef(writer io.Writer, format string, arguments ...any) error {
	if _, err := fmt.Fprintf(writer, format, arguments...); err != nil {
		return fmt.Errorf("write config check text: %w", err)
	}
	return nil
}
