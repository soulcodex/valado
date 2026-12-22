package textoutput

import (
	"fmt"
	"io"
	"strings"

	applicationpolicydiff "github.com/soulcodex/valado/internal/application/policydiff"
)

// RenderDiff writes the human-readable form of the typed PolicyDiffResult.
func (Renderer) RenderDiff(writer io.Writer, result applicationpolicydiff.Result) error {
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

func fragmentText(fragment *applicationpolicydiff.Fragment) string {
	switch {
	case fragment.Component != nil:
		component := fragment.Component
		if component.Imports != nil {
			return fmt.Sprintf("component name=%s imports.exact=%s", component.Name, component.Imports.Exact)
		}
		return fmt.Sprintf("component name=%s paths=%s", component.Name, formatTextList(component.Paths))
	case fragment.Rule != nil:
		return fmt.Sprintf(
			"rule from=%s kind=%s",
			fragment.Rule.From,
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

func allowEntryText(entry *applicationpolicydiff.AllowEntryFragment) string {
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
