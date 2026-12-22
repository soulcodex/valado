package textoutput

import (
	"io"
	"strings"

	applicationcheck "github.com/soulcodex/valado/internal/application/check"
	applicationexplain "github.com/soulcodex/valado/internal/application/explain"
	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

// RenderExplain writes the human-readable form of the typed ExplainResult.
func (Renderer) RenderExplain(writer io.Writer, result applicationexplain.Result) error {
	if err := writef(writer, "explain: %s\n", result.State()); err != nil {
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
		if err := writef(writer, "findings: none\n"); err != nil {
			return err
		}
	} else {
		if err := writef(writer, "findings:\n"); err != nil {
			return err
		}
		for _, finding := range findings {
			if err := writeExplainFinding(writer, finding); err != nil {
				return err
			}
		}
	}
	explanation, ok := result.Explanation()
	if !ok {
		return nil
	}
	return writeExplanation(writer, explanation)
}

func writeExplainFinding(writer io.Writer, finding applicationcheck.Finding) error {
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
		return nil
	}
	if location.Column() > 0 {
		return writef(writer, "  at %s:%d:%d\n", location.Path(), location.Line(), location.Column())
	}
	return writef(writer, "  at %s:%d\n", location.Path(), location.Line())
}

func writeExplanation(writer io.Writer, explanation applicationcheck.Explanation) error {
	if err := writef(writer, "explanation:\n"); err != nil {
		return err
	}
	if unit, ok := explanation.SourceUnit(); ok {
		if err := writef(
			writer,
			"  source: %s components=%s\n",
			unit,
			formatComponents(explanation.SourceComponents()),
		); err != nil {
			return err
		}
	} else if components := explanation.SourceComponents(); len(components) > 0 {
		if err := writef(writer, "  source: components=%s\n", formatComponents(components)); err != nil {
			return err
		}
	}
	if context, ok := explanation.Context(); ok {
		if err := writef(
			writer,
			"  context: value=%s mode=%s\n",
			context.Value(),
			contextMode(context),
		); err != nil {
			return err
		}
		if context.DeclaredMode() {
			if err := writef(writer, "  context-declared: %t\n", context.Declared()); err != nil {
				return err
			}
		}
	}
	if rule, ok := explanation.Rule(); ok {
		kinds := rule.AllowedKinds()
		renderedKinds := make([]string, 0, len(kinds))
		for _, kind := range kinds {
			renderedKinds = append(renderedKinds, string(kind))
		}
		if err := writef(
			writer,
			"  rule: %s component=%s kind=%s allowed-targets=%s allowed-kinds=%s\n",
			rule.ID(),
			rule.Component(),
			rule.Kind(),
			formatStrings(rule.AllowedTargets()),
			formatStrings(renderedKinds),
		); err != nil {
			return err
		}
	}
	if target, ok := explanation.Target(); ok {
		if unit, ok := target.Unit(); ok {
			if err := writef(
				writer,
				"  target: %s kind=%s components=%s\n",
				unit,
				target.Kind(),
				formatComponents(target.Components()),
			); err != nil {
				return err
			}
		} else if err := writef(
			writer,
			"  target: kind=%s components=%s\n",
			target.Kind(),
			formatComponents(target.Components()),
		); err != nil {
			return err
		}
	}
	if decision, ok := explanation.Decision(); ok {
		if err := writef(writer, "  decision: %s\n", decision.Verdict()); err != nil {
			return err
		}
		if capability, ok := decision.Capability(); ok {
			if err := writef(
				writer,
				"  capability: %s target=%s package=%s functions=%s\n",
				capability.Name(),
				capability.Target(),
				capability.Package(),
				formatStrings(capability.Functions()),
			); err != nil {
				return err
			}
		}
		if exception, ok := decision.Exception(); ok {
			if err := writef(
				writer,
				"  exception: %s expires-on=%s\n",
				exception.ID(),
				exception.ExpiresOn(),
			); err != nil {
				return err
			}
		}
	}
	return nil
}

func contextMode(context applicationcheck.ContextExplanation) string {
	if context.DeclaredMode() {
		return "declared"
	}
	return "inferred"
}

func formatComponents(components []domainpolicy.ComponentName) string {
	rendered := make([]string, 0, len(components))
	for _, component := range components {
		rendered = append(rendered, component.String())
	}
	return formatStrings(rendered)
}

func formatStrings(values []string) string {
	return "[" + strings.Join(values, ",") + "]"
}
