package textoutput

import (
	"io"
	"strings"

	"github.com/soulcodex/valado/internal/application/changeguard"
)

func (Renderer) RenderGuard(writer io.Writer, result changeguard.Result) error {
	if err := writef(writer, "guard: %s\n", result.State()); err != nil {
		return err
	}
	if err := writef(writer, "classification: %s\n", result.Classification()); err != nil {
		return err
	}
	if err := writef(writer, "base: %s\n", result.Base().OID); err != nil {
		return err
	}
	candidate := result.Candidate()
	if candidate.Kind == "staged" {
		if err := writef(writer, "candidate: staged %s index=%s\n", candidate.OID, candidate.IndexDigest); err != nil {
			return err
		}
	} else if err := writef(writer, "candidate: %s\n", candidate.OID); err != nil {
		return err
	}
	expected, observed := result.Expected(), result.Observed()
	if err := writef(
		writer,
		"context: expected go=%s goos=%s goarch=%s cgo=%t observed go=%s goos=%s goarch=%s cgo=%t verified=%t\n",
		expected.GoVersion, expected.GOOS, expected.GOARCH, expected.CGO,
		observed.GoVersion, observed.GOOS, observed.GOARCH, observed.CGO,
		result.ContextVerified(),
	); err != nil {
		return err
	}
	comparison := result.Policy()
	if err := writef(
		writer,
		"policy: path=%s comparable=%t equivalent=%t changes=%d truncated=%t\n",
		comparison.Path, comparison.Comparable, comparison.Equivalent,
		comparison.Count, comparison.Truncated,
	); err != nil {
		return err
	}
	for _, change := range comparison.Changes {
		if err := writef(writer, "- %s %s %s\n", change.Action, change.Entity, change.Identity); err != nil {
			return err
		}
	}
	if err := writePathSet(writer, "paths", result.ChangedPaths()); err != nil {
		return err
	}
	if err := writePathSet(writer, "controls", result.ChangedControls()); err != nil {
		return err
	}
	impact := result.Impact()
	if impact.ConfigAvailable {
		counts := impact.ConfigSummary.Counts()
		if err := writef(
			writer,
			"candidate-config: state=%s units=%d edges=%d incomplete=%d invalid-policy=%d truncated=%t\n",
			impact.ConfigState, counts.Units, counts.Edges, counts.Incomplete,
			counts.InvalidPolicy, impact.ConfigSummary.Truncated(),
		); err != nil {
			return err
		}
	}
	if impact.CheckAvailable {
		counts := impact.CheckSummary.Counts()
		if err := writef(
			writer,
			"candidate-check: state=%s units=%d edges=%d violations=%d incomplete=%d invalid-policy=%d truncated=%t\n",
			impact.CheckState, counts.Units, counts.Edges, counts.Violations, counts.Incomplete,
			counts.InvalidPolicy, impact.CheckSummary.Truncated(),
		); err != nil {
			return err
		}
	}
	if err := writef(
		writer,
		"technical-ready: %t\nproposal-reviewable: %t\nreview-required: %t\n",
		result.TechnicalReady(), result.ProposalReviewable(), result.ReviewRequired(),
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
		if err := writef(writer, "- %s %s: %s\n", finding.State, finding.Code, finding.Message); err != nil {
			return err
		}
	}
	return nil
}

func writePathSet(writer io.Writer, name string, set changeguard.PathSet) error {
	if err := writef(
		writer,
		"%s: count=%d truncated=%t paths=[%s]\n",
		name, set.Count, set.Truncated, strings.Join(set.Paths, ","),
	); err != nil {
		return err
	}
	return nil
}
