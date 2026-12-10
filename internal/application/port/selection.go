package port

import (
	"fmt"
	"sort"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

type AnalysisLanguage string

const (
	AnalysisLanguageGo         AnalysisLanguage = "go"
	AnalysisLanguageTypeScript AnalysisLanguage = "typescript"
)

const defaultTypeScriptProject = "tsconfig.json"

// AnalysisSelection is the closed language and project choice applied to one
// checking operation. Go accepts no project selector and remains the default.
type AnalysisSelection struct {
	language AnalysisLanguage
	projects []string
}

func NewAnalysisSelection(language AnalysisLanguage, projects []string) (AnalysisSelection, error) {
	switch language {
	case AnalysisLanguageGo:
		if len(projects) != 0 {
			return AnalysisSelection{}, fmt.Errorf("go analysis selection does not accept projects")
		}
		return AnalysisSelection{language: language}, nil
	case AnalysisLanguageTypeScript:
		selected := projects
		if len(selected) == 0 {
			selected = []string{defaultTypeScriptProject}
		}
		normalized := make([]string, 0, len(selected))
		identities := make(map[string]struct{}, len(selected))
		for _, project := range selected {
			identity, err := normalizedProject(project)
			if err != nil {
				return AnalysisSelection{}, fmt.Errorf("typescript project %q: %w", project, err)
			}
			if _, duplicate := identities[identity]; duplicate {
				return AnalysisSelection{}, fmt.Errorf("typescript project %q is duplicated", project)
			}
			identities[identity] = struct{}{}
			normalized = append(normalized, identity)
		}
		sort.Strings(normalized)
		return AnalysisSelection{language: language, projects: normalized}, nil
	default:
		return AnalysisSelection{}, fmt.Errorf("unsupported analysis language %q", language)
	}
}

func (s AnalysisSelection) Language() AnalysisLanguage { return s.language }

func (s AnalysisSelection) Projects() []string {
	return append([]string(nil), s.projects...)
}

func (s AnalysisSelection) IsZero() bool { return s.language == "" }

func normalizedProject(value string) (string, error) {
	if !utf8.ValidString(value) {
		return "", fmt.Errorf("must be valid UTF-8")
	}
	normalized := norm.NFC.String(value)
	if err := validateProjectPath(normalized); err != nil {
		return "", err
	}
	return normalized, nil
}

func validateProjectPath(value string) error {
	if value == "" {
		return fmt.Errorf("must not be empty")
	}
	if strings.HasPrefix(value, "/") {
		return fmt.Errorf("must be repository-relative")
	}
	if strings.ContainsAny(value, "\\") {
		return fmt.Errorf("must use slash separators")
	}
	for _, char := range value {
		if char < 0x20 || char == 0x7f {
			return fmt.Errorf("must not contain control characters")
		}
	}
	for _, segment := range strings.Split(value, "/") {
		if segment == "" || segment == "." || segment == ".." {
			return fmt.Errorf("must not contain empty or dot segments")
		}
	}
	return nil
}
