package policy

import (
	"fmt"
	"path"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

type CaptureName struct {
	value string
}

func NewCaptureName(value string) (CaptureName, error) {
	if err := validateKebabName(value); err != nil {
		return CaptureName{}, fmt.Errorf("capture name %q: %w", value, err)
	}
	return CaptureName{value: value}, nil
}

func (n CaptureName) String() string { return n.value }

func (n CaptureName) IsZero() bool { return n.value == "" }

type segmentKind uint8

const (
	literalSegment segmentKind = iota + 1
	starSegment
	globstarSegment
	captureSegment
)

type selectorSegment struct {
	kind    segmentKind
	literal string
	capture CaptureName
}

type Selector struct {
	value    string
	segments []selectorSegment
	captures []CaptureName
}

// ParseSelector parses one anchored path selector. A complete "." selects only
// the repository root unit, while "**" also matches the root's zero segments.
func ParseSelector(value string) (Selector, error) {
	if value == "" {
		return Selector{}, fmt.Errorf("selector must not be empty")
	}
	if value == "." {
		return Selector{value: value}, nil
	}
	if !utf8.ValidString(value) {
		return Selector{}, fmt.Errorf("selector %q must be valid UTF-8", value)
	}
	if !norm.NFC.IsNormalString(value) {
		return Selector{}, fmt.Errorf("selector %q must be NFC", value)
	}
	if strings.ContainsRune(value, '\\') {
		return Selector{}, fmt.Errorf("selector %q must use slash separators", value)
	}
	if path.IsAbs(value) || hasDrivePrefix(value) {
		return Selector{}, fmt.Errorf("selector %q must be repository-relative", value)
	}
	for _, char := range value {
		if char == 0 || unicode.IsControl(char) {
			return Selector{}, fmt.Errorf("selector %q must not contain control characters", value)
		}
	}

	rawSegments := strings.Split(value, "/")
	segments := make([]selectorSegment, 0, len(rawSegments))
	captures := make([]CaptureName, 0)
	seenCaptures := make(map[string]struct{})

	for _, raw := range rawSegments {
		if raw == "" {
			return Selector{}, fmt.Errorf("selector %q must not contain empty segments", value)
		}
		if raw == "." || raw == ".." {
			return Selector{}, fmt.Errorf("selector %q must not contain dot segments", value)
		}

		switch raw {
		case "*":
			segments = append(segments, selectorSegment{kind: starSegment})
		case "**":
			segments = append(segments, selectorSegment{kind: globstarSegment})
		default:
			if strings.ContainsAny(raw, "{}") {
				capture, err := parseCaptureSegment(raw)
				if err != nil {
					return Selector{}, fmt.Errorf("selector %q: %w", value, err)
				}
				if _, duplicate := seenCaptures[capture.String()]; duplicate {
					return Selector{}, fmt.Errorf("selector %q: duplicate capture %q", value, capture)
				}
				seenCaptures[capture.String()] = struct{}{}
				captures = append(captures, capture)
				segments = append(segments, selectorSegment{kind: captureSegment, capture: capture})
				continue
			}
			if strings.ContainsAny(raw, "*?[]!") {
				return Selector{}, fmt.Errorf("selector %q contains unsupported glob syntax in segment %q", value, raw)
			}
			segments = append(segments, selectorSegment{kind: literalSegment, literal: raw})
		}
	}

	return Selector{value: value, segments: segments, captures: captures}, nil
}

func parseCaptureSegment(value string) (CaptureName, error) {
	if len(value) < 3 || value[0] != '{' || value[len(value)-1] != '}' {
		return CaptureName{}, fmt.Errorf("capture segment %q must be complete", value)
	}
	inner := value[1 : len(value)-1]
	if strings.ContainsAny(inner, "{}") {
		return CaptureName{}, fmt.Errorf("capture segment %q must contain one name", value)
	}
	capture, err := NewCaptureName(inner)
	if err != nil {
		return CaptureName{}, err
	}
	return capture, nil
}

func (s Selector) String() string { return s.value }

func (s Selector) IsZero() bool { return s.value == "" }

func (s Selector) Captures() []CaptureName {
	return append([]CaptureName(nil), s.captures...)
}

func (s Selector) Match(value LogicalPath) (SelectorMatch, bool) {
	if value.IsZero() {
		return SelectorMatch{}, false
	}
	captures, ok := matchSegments(s.segments, value.Segments())
	if !ok {
		return SelectorMatch{}, false
	}
	return SelectorMatch{captures: captures}, true
}

func matchSegments(pattern []selectorSegment, segments []string) ([]Capture, bool) {
	if len(pattern) == 0 {
		return nil, len(segments) == 0
	}

	segment := pattern[0]
	switch segment.kind {
	case literalSegment:
		if len(segments) == 0 || segments[0] != segment.literal {
			return nil, false
		}
		return matchSegments(pattern[1:], segments[1:])
	case starSegment:
		if len(segments) == 0 {
			return nil, false
		}
		return matchSegments(pattern[1:], segments[1:])
	case captureSegment:
		if len(segments) == 0 {
			return nil, false
		}
		captures, ok := matchSegments(pattern[1:], segments[1:])
		if !ok {
			return nil, false
		}
		return append([]Capture{{name: segment.capture, value: segments[0]}}, captures...), true
	case globstarSegment:
		for consumed := 0; consumed <= len(segments); consumed++ {
			if captures, ok := matchSegments(pattern[1:], segments[consumed:]); ok {
				return captures, true
			}
		}
		return nil, false
	default:
		return nil, false
	}
}

type Capture struct {
	name  CaptureName
	value string
}

func (c Capture) Name() CaptureName { return c.name }

func (c Capture) Value() string { return c.value }

type SelectorMatch struct {
	captures []Capture
}

func (m SelectorMatch) Captures() []Capture {
	return append([]Capture(nil), m.captures...)
}

func (m SelectorMatch) Capture(name string) (string, bool) {
	for _, capture := range m.captures {
		if capture.name.String() == name {
			return capture.value, true
		}
	}
	return "", false
}

func (m SelectorMatch) Context() (ContextValue, bool) {
	value, ok := m.Capture("context")
	if !ok {
		return ContextValue{}, false
	}
	context, err := NewContextValue(value)
	if err != nil {
		return ContextValue{}, false
	}
	return context, true
}
