package typescript

import (
	"encoding/json"
	"fmt"

	adaptercollector "github.com/soulcodex/valado/internal/adapters/analysis/collector"
)

var (
	fileInputKeys      = []string{"path", "role", "state", "sha256"}
	missingInputKeys   = []string{"path", "role", "state"}
	symlinkInputKeys   = []string{"path", "role", "state", "linkTarget"}
	directoryInputKeys = []string{"path", "role", "state", "entries"}
	inputEntryTypes    = map[string]struct{}{"file": {}, "directory": {}, "symlink": {}, "other": {}}
)

func decodeInput(raw json.RawMessage) (collectorInput, error) {
	tag := struct {
		State string `json:"state"`
	}{}
	if err := json.Unmarshal(raw, &tag); err != nil {
		return collectorInput{}, fmt.Errorf("input: %w", err)
	}
	var (
		input collectorInput
		err   error
	)
	switch tag.State {
	case "file":
		input, err = decodeFileInput(raw)
	case "missing":
		input, err = decodeMissingInput(raw)
	case "symlink":
		input, err = decodeSymlinkInput(raw)
	case "directory":
		input, err = decodeDirectoryInput(raw)
	default:
		return collectorInput{}, fmt.Errorf("input has unsupported state %q", tag.State)
	}
	if err != nil {
		return collectorInput{}, err
	}
	if !isRootOrLogicalPath(input.Path) {
		return collectorInput{}, fmt.Errorf("input path %q is not repository-relative", input.Path)
	}
	return input, nil
}

func decodeFileInput(raw json.RawMessage) (collectorInput, error) {
	input := collectorInput{}
	if err := adaptercollector.DecodeExactObject(raw, fileInputKeys, fileInputKeys, &input); err != nil {
		return collectorInput{}, err
	}
	if !isLowerHex64(input.SHA256) {
		return collectorInput{}, fmt.Errorf("input %q has an invalid digest", input.Path)
	}
	if input.Role != "config" && input.Role != "package-manifest" {
		return collectorInput{}, fmt.Errorf("input %q file state is inconsistent", input.Path)
	}
	return input, nil
}

func decodeMissingInput(raw json.RawMessage) (collectorInput, error) {
	input := collectorInput{}
	if err := adaptercollector.DecodeExactObject(raw, missingInputKeys, missingInputKeys, &input); err != nil {
		return collectorInput{}, err
	}
	if input.Role != "config" && input.Role != "resolution-probe" {
		return collectorInput{}, fmt.Errorf("input %q missing state is inconsistent", input.Path)
	}
	return input, nil
}

func decodeSymlinkInput(raw json.RawMessage) (collectorInput, error) {
	input := collectorInput{}
	if err := adaptercollector.DecodeExactObject(raw, symlinkInputKeys, symlinkInputKeys, &input); err != nil {
		return collectorInput{}, err
	}
	if !isLogicalPath(input.LinkTarget) || input.Role != "workspace-link" {
		return collectorInput{}, fmt.Errorf("input %q symlink state is inconsistent", input.Path)
	}
	return input, nil
}

func decodeDirectoryInput(raw json.RawMessage) (collectorInput, error) {
	value := struct {
		Path    string            `json:"path"`
		Role    string            `json:"role"`
		State   string            `json:"state"`
		Entries []json.RawMessage `json:"entries"`
	}{}
	if err := adaptercollector.DecodeExactObject(raw, directoryInputKeys, directoryInputKeys, &value); err != nil {
		return collectorInput{}, err
	}
	if value.Role != "source-directory" {
		return collectorInput{}, fmt.Errorf("input %q directory state is inconsistent", value.Path)
	}
	entries, err := decodeEntries(value.Entries)
	if err != nil {
		return collectorInput{}, err
	}
	return collectorInput{Path: value.Path, Role: value.Role, State: value.State, entries: entries}, nil
}

func decodeEntries(raw []json.RawMessage) ([]collectorEntry, error) {
	entries := make([]collectorEntry, 0, len(raw))
	for _, item := range raw {
		entry := collectorEntry{}
		if err := adaptercollector.DecodeExactObject(
			item,
			[]string{"name", "type"},
			[]string{"name", "type"},
			&entry,
		); err != nil {
			return nil, fmt.Errorf("directory entry: %w", err)
		}
		if entry.Name == "" || entry.Name == "." || entry.Name == ".." {
			return nil, fmt.Errorf("directory entry has an invalid name")
		}
		if _, ok := inputEntryTypes[entry.Type]; !ok {
			return nil, fmt.Errorf("directory entry has an invalid type")
		}
		entries = append(entries, entry)
	}
	return entries, nil
}
