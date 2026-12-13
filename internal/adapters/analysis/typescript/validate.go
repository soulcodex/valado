package typescript

import "fmt"

func validateStream(stream *collectorStream) error {
	if stream.start.Schema != protocolName || stream.start.Profile != profileName {
		return fmt.Errorf("typescript stream has no admitted start")
	}
	if stream.start.ContextCount != uint64(len(stream.contexts)) {
		return fmt.Errorf("typescript context count is inconsistent")
	}
	if stream.end.RequiredSources != stream.start.RequiredSources {
		return fmt.Errorf("typescript required source count changed")
	}
	completed := uint64(len(stream.sources))
	if completed > stream.end.RequiredSources {
		return fmt.Errorf("typescript completed source count exceeds the required set")
	}
	if completed < stream.end.RequiredSources && !hasSourceFailureEvidence(stream.diagnostics) {
		return fmt.Errorf("typescript missing required sources have no collector evidence")
	}
	if stream.end.CompletedSources != completed ||
		stream.end.Sources != uint64(len(stream.sources)) ||
		stream.end.Contexts != uint64(len(stream.contexts)) ||
		stream.end.Inputs != uint64(len(stream.inputs)) ||
		stream.end.Occurrences != uint64(len(stream.occurrences)) ||
		stream.end.Diagnostics != uint64(len(stream.diagnostics)) {
		return fmt.Errorf("typescript terminal counts are inconsistent")
	}
	contexts, err := validateContexts(stream)
	if err != nil {
		return err
	}
	if err := validateSources(stream, contexts); err != nil {
		return err
	}
	if err := validateInputs(stream); err != nil {
		return err
	}
	return validateOccurrenceOrder(stream)
}

func hasSourceFailureEvidence(diagnostics []collectorDiagnostic) bool {
	for _, diagnostic := range diagnostics {
		switch diagnostic.Code {
		case "missing-required-source", "unsupported-source", "input-read", "limit-exceeded", "unrepresentable-path":
			return true
		}
	}
	return false
}

func validateContexts(stream *collectorStream) (map[string]struct{}, error) {
	contexts := make(map[string]struct{}, len(stream.contexts))
	previous := ""
	for _, context := range stream.contexts {
		if previous >= context.ID {
			return nil, fmt.Errorf("typescript contexts are not sorted or unique")
		}
		previous = context.ID
		contexts[context.ID] = struct{}{}
	}
	return contexts, nil
}

func validateSources(stream *collectorStream, contexts map[string]struct{}) error {
	previous := ""
	for _, source := range stream.sources {
		if previous >= source.Path {
			return fmt.Errorf("typescript sources are not sorted or unique")
		}
		previous = source.Path
		for _, context := range source.Contexts {
			if _, ok := contexts[context]; !ok {
				return fmt.Errorf("typescript source %q names an undeclared context", source.Path)
			}
		}
	}
	return nil
}

func validateInputs(stream *collectorStream) error {
	previous := ""
	for _, input := range stream.inputs {
		key := input.Role + "\x00" + input.State + "\x00" + input.Path
		if previous >= key {
			return fmt.Errorf("typescript inputs are not sorted or unique")
		}
		previous = key
	}
	return nil
}

func validateOccurrenceOrder(stream *collectorStream) error {
	sources := make(map[string]struct{}, len(stream.sources))
	for _, source := range stream.sources {
		sources[source.Path] = struct{}{}
	}
	var previousSource string
	var previousStart, previousEnd uint64
	for index, occurrence := range stream.occurrences {
		if _, ok := sources[occurrence.Source]; !ok {
			return fmt.Errorf("typescript occurrence source %q is not declared", occurrence.Source)
		}
		if occurrence.target.project != nil {
			if _, ok := sources[occurrence.target.project.Unit]; !ok {
				return fmt.Errorf("typescript project target %q is not declared", occurrence.target.project.Unit)
			}
		}
		if index > 0 {
			if previousSource > occurrence.Source ||
				(previousSource == occurrence.Source && previousStart > occurrence.span.Start) ||
				(previousSource == occurrence.Source && previousStart == occurrence.span.Start &&
					previousEnd > occurrence.span.End) {
				return fmt.Errorf("typescript occurrences are not ordered")
			}
		}
		previousSource, previousStart, previousEnd = occurrence.Source, occurrence.span.Start, occurrence.span.End
	}
	return nil
}
