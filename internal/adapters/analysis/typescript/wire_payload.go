package typescript

import (
	"encoding/json"
	"fmt"
	"slices"
)

var (
	contextKeys    = []string{"id", "references", "module", "preset", "importConditions", "requireConditions"}
	sourceKeys     = []string{"path", "sha256", "media", "contexts", "parseGoal", "format"}
	occurrenceKeys = []string{
		"source", "span", "raw", "specifier", "form", "typeOnly", "line", "column", "target",
	}
	spanKeys       = []string{"start", "end"}
	diagnosticKeys = []string{"code", "path", "line", "column"}
	endKeys        = []string{
		"requiredSources", "completedSources", "contexts", "inputs", "sources", "occurrences", "diagnostics",
	}
)

func decodeContext(raw json.RawMessage) (nativeContext, error) {
	payload := nativeContext{}
	if err := decodeExactObject(raw, contextKeys, contextKeys, &payload); err != nil {
		return nativeContext{}, err
	}
	return payload, validateContext(payload)
}

func decodeSource(raw json.RawMessage) (nativeSource, error) {
	payload := nativeSource{}
	if err := decodeExactObject(
		raw,
		sourceKeys,
		[]string{"path", "sha256", "media", "contexts"},
		&payload,
	); err != nil {
		return nativeSource{}, err
	}
	return payload, validateSource(payload)
}

func decodeOccurrence(raw json.RawMessage) (nativeOccurrence, error) {
	payload := nativeOccurrence{}
	if err := decodeExactObject(raw, occurrenceKeys, occurrenceKeys, &payload); err != nil {
		return nativeOccurrence{}, err
	}
	if err := decodeExactObject(payload.Span, spanKeys, spanKeys, &payload.span); err != nil {
		return nativeOccurrence{}, fmt.Errorf("occurrence span: %w", err)
	}
	target, err := decodeTarget(payload.Target)
	if err != nil {
		return nativeOccurrence{}, fmt.Errorf("occurrence target: %w", err)
	}
	payload.target = target
	return payload, validateOccurrence(payload)
}

func decodeDiagnostic(raw json.RawMessage) (nativeDiagnostic, error) {
	payload := nativeDiagnostic{}
	if err := decodeExactObject(
		raw,
		diagnosticKeys,
		[]string{"code"},
		&payload,
	); err != nil {
		return nativeDiagnostic{}, err
	}
	return payload, validateDiagnostic(payload)
}

func decodeEnd(raw json.RawMessage) (nativeEnd, error) {
	payload := nativeEnd{}
	return payload, decodeExactObject(raw, endKeys, endKeys, &payload)
}

func validateContext(payload nativeContext) error {
	if !isLogicalPath(payload.ID) {
		return fmt.Errorf("context id %q is not repository-relative", payload.ID)
	}
	if payload.Module == "" || len(payload.ImportConditions) == 0 || len(payload.RequireConditions) == 0 {
		return fmt.Errorf("context %q is incomplete", payload.ID)
	}
	switch payload.Preset {
	case "node16", "nodenext", "bundler":
	default:
		return fmt.Errorf("context %q has unsupported preset %q", payload.ID, payload.Preset)
	}
	for _, reference := range payload.References {
		if !isLogicalPath(reference) {
			return fmt.Errorf("context reference %q is not repository-relative", reference)
		}
	}
	return nil
}

func validateSource(payload nativeSource) error {
	if !isLogicalPath(payload.Path) || !isLowerHex64(payload.SHA256) {
		return fmt.Errorf("source %q is not admitted", payload.Path)
	}
	if len(payload.Contexts) == 0 {
		return fmt.Errorf("source %q has no context", payload.Path)
	}
	for _, context := range payload.Contexts {
		if !isLogicalPath(context) {
			return fmt.Errorf("source %q has an invalid context", payload.Path)
		}
	}
	switch payload.Media {
	case "JSON":
		if payload.ParseGoal != nil || payload.Format != nil {
			return fmt.Errorf("source %q JSON goal is inconsistent", payload.Path)
		}
	case "script", "declaration":
		if payload.ParseGoal == nil || payload.Format == nil ||
			!slices.Contains([]string{"module", "commonjs", "unambiguous"}, *payload.ParseGoal) ||
			!slices.Contains([]string{"module", "commonjs", "json"}, *payload.Format) {
			return fmt.Errorf("source %q goal is inconsistent", payload.Path)
		}
	default:
		return fmt.Errorf("source %q has unsupported media %q", payload.Path, payload.Media)
	}
	return nil
}

func validateOccurrence(payload nativeOccurrence) error {
	if !isLogicalPath(payload.Source) || payload.span.Start >= payload.span.End {
		return fmt.Errorf("occurrence span is invalid")
	}
	if _, ok := nativeForms[payload.Form]; !ok {
		return fmt.Errorf("occurrence form %q is unsupported", payload.Form)
	}
	if payload.Line < 1 || payload.Column < 1 || payload.Specifier == "" {
		return fmt.Errorf("occurrence location is invalid")
	}
	return nil
}

func validateDiagnostic(payload nativeDiagnostic) error {
	if _, ok := nativeDiagnosticMessages[payload.Code]; !ok {
		return fmt.Errorf("diagnostic code %q is unsupported", payload.Code)
	}
	if payload.Path != nil && !isLogicalPath(*payload.Path) {
		return fmt.Errorf("diagnostic path is not repository-relative")
	}
	if payload.Line != nil && *payload.Line < 1 {
		return fmt.Errorf("diagnostic line is invalid")
	}
	if payload.Column != nil && *payload.Column < 1 {
		return fmt.Errorf("diagnostic column is invalid")
	}
	return nil
}
