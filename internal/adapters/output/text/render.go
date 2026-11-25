package textoutput

import (
	"fmt"
	"io"
	"strings"

	"github.com/soulcodex/valado/internal/application/check"
	"github.com/soulcodex/valado/internal/application/configcheck"
	"github.com/soulcodex/valado/internal/application/explain"
	"github.com/soulcodex/valado/internal/application/policydiff"
	"github.com/soulcodex/valado/internal/domain/policy"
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
	if report, ok := result.Report(); ok {
		if err := writeReport(writer, report); err != nil {
			return err
		}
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

func writeReport(writer io.Writer, report configcheck.Report) error {
	if err := writef(writer, "report:\n"); err != nil {
		return err
	}
	if len(report.Components) == 0 {
		if err := writef(writer, "  components: []\n"); err != nil {
			return err
		}
	} else {
		if err := writef(writer, "  components:\n"); err != nil {
			return err
		}
		for _, component := range report.Components {
			rule := ""
			if component.SelectedRule != nil {
				rule = " selected-rule=" + component.SelectedRule.String()
			}
			if err := writef(
				writer,
				"  - %s kind=%s source-units=%d target-units=%d import-matches=%d%s\n",
				component.Name,
				component.Kind,
				component.SourceUnits,
				component.TargetUnits,
				component.ImportMatches,
				rule,
			); err != nil {
				return err
			}
		}
	}
	if err := writef(writer, "  overlaps: count=%d\n", report.Overlaps.Count); err != nil {
		return err
	}
	for _, overlap := range report.Overlaps.Units {
		components := make([]string, 0, len(overlap.Components))
		for _, name := range overlap.Components {
			components = append(components, name.String())
		}
		if err := writef(
			writer,
			"  - %s components=[%s]\n",
			overlap.Unit,
			strings.Join(components, ","),
		); err != nil {
			return err
		}
	}
	if err := writef(
		writer,
		"  contexts: mode=%s inferred-count=%d inferred=%s declared-count=%d declared=%s observed-count=%d observed=%s dormant-count=%d dormant=%s undeclared-count=%d undeclared=%s\n",
		report.Contexts.Mode,
		report.Contexts.InferredCount,
		formatContextValues(report.Contexts.Inferred),
		report.Contexts.DeclaredCount,
		formatContextNames(report.Contexts.Declared),
		report.Contexts.ObservedCount,
		formatContextValues(report.Contexts.Observed),
		report.Contexts.DormantCount,
		formatContextNames(report.Contexts.Dormant),
		report.Contexts.UndeclaredCount,
		formatContextValues(report.Contexts.Undeclared),
	); err != nil {
		return err
	}
	if err := writef(writer, "  coverage:\n"); err != nil {
		return err
	}
	for _, list := range []struct {
		name string
		unit configcheck.UnitList
	}{
		{name: "unclassified-source-units", unit: report.Coverage.UnclassifiedSourceUnits},
		{name: "unclassified-target-units", unit: report.Coverage.UnclassifiedTargetUnits},
		{name: "tied-source-units", unit: report.Coverage.TiedSourceUnits},
	} {
		if err := writef(
			writer,
			"    %s: count=%d units=%s\n",
			list.name,
			list.unit.Count,
			formatUnits(list.unit.Units),
		); err != nil {
			return err
		}
	}
	return nil
}

func formatContextValues(values []policy.ContextValue) string {
	rendered := make([]string, 0, len(values))
	for _, value := range values {
		rendered = append(rendered, value.String())
	}
	return "[" + strings.Join(rendered, ",") + "]"
}

func formatContextNames(values []policy.ContextName) string {
	rendered := make([]string, 0, len(values))
	for _, value := range values {
		rendered = append(rendered, value.String())
	}
	return "[" + strings.Join(rendered, ",") + "]"
}

func formatUnits(units []policy.LogicalPath) string {
	rendered := make([]string, 0, len(units))
	for _, unit := range units {
		rendered = append(rendered, unit.String())
	}
	return "[" + strings.Join(rendered, ",") + "]"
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

// RenderExplain writes the human-readable form of the typed ExplainResult.
func (Renderer) RenderExplain(writer io.Writer, result explain.Result) error {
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

func writeExplainFinding(writer io.Writer, finding check.Finding) error {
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

func writeExplanation(writer io.Writer, explanation check.Explanation) error {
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
			"  rule: %s component=%s priority=%d kind=%s allowed-targets=%s allowed-kinds=%s\n",
			rule.ID(),
			rule.Component(),
			rule.Priority(),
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

func contextMode(context check.ContextExplanation) string {
	if context.DeclaredMode() {
		return "declared"
	}
	return "inferred"
}

func formatComponents(components []policy.ComponentName) string {
	rendered := make([]string, 0, len(components))
	for _, component := range components {
		rendered = append(rendered, component.String())
	}
	return formatStrings(rendered)
}

func formatStrings(values []string) string {
	return "[" + strings.Join(values, ",") + "]"
}

// RenderDiff writes the human-readable form of the typed PolicyDiffResult.
func (Renderer) RenderDiff(writer io.Writer, result policydiff.Result) error {
	if err := writeDifff(writer, "policy diff: %s\n", result.State()); err != nil {
		return err
	}
	if equivalent, ok := result.Equivalent(); ok {
		if err := writeDifff(writer, "equivalent: %t\n", equivalent); err != nil {
			return err
		}
	}
	if hash, ok := result.BasePolicyHash(); ok {
		if err := writeDifff(writer, "base: %s\n", hash); err != nil {
			return err
		}
	}
	if hash, ok := result.CandidatePolicyHash(); ok {
		if err := writeDifff(writer, "candidate: %s\n", hash); err != nil {
			return err
		}
	}
	if err := writeDifff(
		writer,
		"summary: changes=%d truncated=%t\n",
		result.Summary().Changes(),
		result.Summary().Truncated(),
	); err != nil {
		return err
	}
	changes := result.Changes()
	if len(changes) == 0 {
		if err := writeDifff(writer, "changes: none\n"); err != nil {
			return err
		}
	} else {
		if err := writeDifff(writer, "changes:\n"); err != nil {
			return err
		}
		for _, change := range changes {
			if err := writeDifff(
				writer,
				"- %s %s %s\n",
				change.Action,
				change.Entity,
				change.Identity,
			); err != nil {
				return err
			}
			if change.Before != nil {
				if err := writeDifff(writer, "  before: %s\n", fragmentText(change.Before)); err != nil {
					return err
				}
			}
			if change.After != nil {
				if err := writeDifff(writer, "  after: %s\n", fragmentText(change.After)); err != nil {
					return err
				}
			}
		}
	}
	findings := result.Findings()
	if len(findings) == 0 {
		return writeDifff(writer, "findings: none\n")
	}
	if err := writeDifff(writer, "findings:\n"); err != nil {
		return err
	}
	for _, finding := range findings {
		if err := writeDifff(
			writer,
			"- %s %s %s: %s\n",
			finding.Side,
			finding.State,
			finding.Code,
			finding.Message,
		); err != nil {
			return err
		}
		if finding.Location == nil {
			continue
		}
		if finding.Location.Column > 0 {
			if err := writeDifff(
				writer,
				"  at %s:%d:%d\n",
				finding.Location.Path,
				finding.Location.Line,
				finding.Location.Column,
			); err != nil {
				return err
			}
			continue
		}
		if err := writeDifff(writer, "  at %s:%d\n", finding.Location.Path, finding.Location.Line); err != nil {
			return err
		}
	}
	return nil
}

func fragmentText(fragment *policydiff.Fragment) string {
	switch {
	case fragment.Component != nil:
		component := fragment.Component
		if component.Imports != nil {
			return fmt.Sprintf("component name=%s imports.exact=%s", component.Name, component.Imports.Exact)
		}
		return fmt.Sprintf("component name=%s paths=%s", component.Name, formatTextList(component.Paths))
	case fragment.Rule != nil:
		return fmt.Sprintf(
			"rule from=%s priority=%d kind=%s",
			fragment.Rule.From,
			fragment.Rule.Priority,
			fragment.Rule.Kind,
		)
	case fragment.AllowEntry != nil:
		return allowEntryText(fragment.AllowEntry)
	case fragment.Capability != nil:
		capability := fragment.Capability
		return fmt.Sprintf(
			"capability name=%s target=%s package=%s functions=%s reason-sha256=%s owner-sha256=%s reference-sha256=%s",
			capability.Name,
			capability.Target,
			capability.Package,
			formatTextList(capability.Functions),
			capability.ReasonHash,
			capability.OwnerHash,
			capability.ReferenceHash,
		)
	case fragment.Exception != nil:
		exception := fragment.Exception
		return fmt.Sprintf(
			"exception id=%s source=%s dependency=%s expires-on=%s reason-sha256=%s owner-sha256=%s reference-sha256=%s",
			exception.ID,
			exception.Source,
			exception.Dependency,
			exception.ExpiresOn,
			exception.ReasonHash,
			exception.OwnerHash,
			exception.ReferenceHash,
		)
	case fragment.Contexts != nil:
		return fmt.Sprintf(
			"contexts mode=%s values=%s",
			fragment.Contexts.Mode,
			formatTextList(fragment.Contexts.Values),
		)
	case fragment.Limits != nil:
		return fmt.Sprintf("limits max-findings=%d", fragment.Limits.MaxFindings)
	default:
		return "unknown"
	}
}

func allowEntryText(entry *policydiff.AllowEntryFragment) string {
	switch {
	case entry.Target != nil:
		switch {
		case entry.Target.AllFirstParty:
			return "allow-entry target=*"
		case entry.Target.Same != "":
			return fmt.Sprintf("allow-entry target=same(%s)", entry.Target.Same)
		default:
			return fmt.Sprintf("allow-entry target=component(%s)", entry.Target.Component)
		}
	case entry.Capability != "":
		return fmt.Sprintf("allow-entry capability=%s", entry.Capability)
	default:
		return fmt.Sprintf("allow-entry kind=%s", entry.Kind)
	}
}

func formatTextList(values []string) string {
	return "[" + strings.Join(values, ",") + "]"
}

func writeDifff(writer io.Writer, format string, arguments ...any) error {
	if _, err := fmt.Fprintf(writer, format, arguments...); err != nil {
		return fmt.Errorf("write policy diff text: %w", err)
	}
	return nil
}
