package textoutput

import (
	"fmt"
	"io"

	"github.com/soulcodex/valado/internal/application/check"
	"github.com/soulcodex/valado/internal/application/configcheck"
)

// Renderer writes the human-readable form of the typed ConfigCheckResult and
// CheckResult.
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

// RenderCheck writes the human-readable form of the typed CheckResult.
func (Renderer) RenderCheck(writer io.Writer, result check.Result) error {
	if err := writef(writer, "check: %s\n", result.State()); err != nil {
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
		if id, ok := finding.ID(); ok {
			if err := writef(writer, "  id: %s\n", id); err != nil {
				return err
			}
		}
		if err := writeCheckSubject(writer, finding); err != nil {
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

func writeCheckSubject(writer io.Writer, finding check.Finding) error {
	subject := finding.Subject()
	unit, hasUnit := subject.SourceUnit()
	component, hasComponent := subject.SourceComponent()
	switch {
	case hasUnit && hasComponent:
		if err := writef(writer, "  source: %s (%s)\n", unit, component); err != nil {
			return err
		}
	case hasUnit:
		if err := writef(writer, "  source: %s\n", unit); err != nil {
			return err
		}
	case hasComponent:
		if err := writef(writer, "  source: component %s\n", component); err != nil {
			return err
		}
	}
	if dependency, ok := subject.Dependency(); ok {
		if err := writef(writer, "  dependency: %s (%s)\n", dependency.ID(), dependency.Kind()); err != nil {
			return err
		}
	}
	if rule, ok := subject.Rule(); ok {
		if err := writef(writer, "  rule: %s\n", rule); err != nil {
			return err
		}
	}
	if capability, ok := subject.Capability(); ok {
		if err := writef(writer, "  capability: %s\n", capability); err != nil {
			return err
		}
	}
	if context, ok := subject.Context(); ok {
		if err := writef(writer, "  context: %s\n", context); err != nil {
			return err
		}
	}
	return nil
}
