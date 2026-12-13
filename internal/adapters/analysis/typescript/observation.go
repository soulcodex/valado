package typescript

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"path"
	"sort"
	"strings"

	"github.com/gowebpki/jcs"
)

// snapshotObservation is the operation-owned summary retained from one
// completed analysis of one exact snapshot root. It holds only immutable
// digests, stable compatibility and reached control paths.
type snapshotObservation struct {
	protocol              string
	profile               string
	buildID               string
	lockSHA256            string
	target                string
	executableSHA256      string
	projects              []string
	configurationDigest   string
	requiredSourceDigest  string
	resolutionInputDigest string
	controls              []string
}

type configContextProjection struct {
	ID                string   `json:"id"`
	References        []string `json:"references"`
	Module            string   `json:"module"`
	Preset            string   `json:"preset"`
	ImportConditions  []string `json:"importConditions"`
	RequireConditions []string `json:"requireConditions"`
}

type configInputProjection struct {
	Path   string `json:"path"`
	State  string `json:"state"`
	SHA256 string `json:"sha256,omitempty"`
}

type configProjection struct {
	Contexts []configContextProjection `json:"contexts"`
	Inputs   []configInputProjection   `json:"inputs"`
}

type sourceProjection struct {
	RequiredSources  uint64          `json:"requiredSources"`
	CompletedSources uint64          `json:"completedSources"`
	Sources          []sourceFact    `json:"sources"`
	Directories      []directoryFact `json:"directories"`
}

type sourceFact struct {
	Path      string   `json:"path"`
	SHA256    string   `json:"sha256"`
	Media     string   `json:"media"`
	Contexts  []string `json:"contexts"`
	ParseGoal *string  `json:"parseGoal"`
	Format    *string  `json:"format"`
}

type directoryFact struct {
	Path    string      `json:"path"`
	Entries []entryFact `json:"entries"`
}

type entryFact struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

type resolutionProjection struct {
	Manifests      []manifestFact `json:"manifests"`
	WorkspaceLinks []linkFact     `json:"workspaceLinks"`
	MissingProbes  []probeFact    `json:"missingProbes"`
}

type manifestFact struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}

type linkFact struct {
	Path       string `json:"path"`
	LinkTarget string `json:"linkTarget"`
}

type probeFact struct {
	Path string `json:"path"`
}

func observeSnapshot(
	stream *collectorStream,
	admission profileAdmission,
) (snapshotObservation, error) {
	configurationDigest, err := digestJSON(configProjectionOf(stream))
	if err != nil {
		return snapshotObservation{}, err
	}
	requiredSourceDigest, err := digestJSON(sourceProjectionOf(stream))
	if err != nil {
		return snapshotObservation{}, err
	}
	resolutionInputDigest, err := digestJSON(resolutionProjectionOf(stream))
	if err != nil {
		return snapshotObservation{}, err
	}
	return snapshotObservation{
		protocol:              stream.start.Schema,
		profile:               stream.start.Profile,
		buildID:               stream.start.BuildID,
		lockSHA256:            stream.start.LockSHA256,
		target:                stream.start.target.String(),
		executableSHA256:      admission.executableSHA256,
		projects:              append([]string{}, stream.start.Projects...),
		configurationDigest:   configurationDigest,
		requiredSourceDigest:  requiredSourceDigest,
		resolutionInputDigest: resolutionInputDigest,
		controls:              controlPaths(stream.inputs),
	}, nil
}

func configProjectionOf(stream *collectorStream) configProjection {
	projection := configProjection{
		Contexts: make([]configContextProjection, 0, len(stream.contexts)),
		Inputs:   make([]configInputProjection, 0, len(stream.inputs)),
	}
	for _, context := range stream.contexts {
		projection.Contexts = append(projection.Contexts, configContextProjection{
			ID:                context.ID,
			References:        append([]string{}, context.References...),
			Module:            context.Module,
			Preset:            context.Preset,
			ImportConditions:  append([]string{}, context.ImportConditions...),
			RequireConditions: append([]string{}, context.RequireConditions...),
		})
	}
	for _, input := range stream.inputs {
		if input.Role != "config" {
			continue
		}
		entry := configInputProjection{Path: input.Path, State: input.State}
		if input.State == "file" {
			entry.SHA256 = input.SHA256
		}
		projection.Inputs = append(projection.Inputs, entry)
	}
	return projection
}

func sourceProjectionOf(stream *collectorStream) sourceProjection {
	projection := sourceProjection{
		RequiredSources:  stream.end.RequiredSources,
		CompletedSources: stream.end.CompletedSources,
		Sources:          make([]sourceFact, 0, len(stream.sources)),
		Directories:      make([]directoryFact, 0, len(stream.inputs)),
	}
	for _, source := range stream.sources {
		projection.Sources = append(projection.Sources, sourceFact{
			Path:      source.Path,
			SHA256:    source.SHA256,
			Media:     source.Media,
			Contexts:  append([]string{}, source.Contexts...),
			ParseGoal: source.ParseGoal,
			Format:    source.Format,
		})
	}
	for _, input := range stream.inputs {
		if input.Role != "source-directory" || input.State != "directory" {
			continue
		}
		entries := make([]entryFact, 0, len(input.entries))
		for _, entry := range input.entries {
			entries = append(entries, entryFact(entry))
		}
		projection.Directories = append(projection.Directories, directoryFact{
			Path:    input.Path,
			Entries: entries,
		})
	}
	return projection
}

func resolutionProjectionOf(stream *collectorStream) resolutionProjection {
	projection := resolutionProjection{
		Manifests:      make([]manifestFact, 0),
		WorkspaceLinks: make([]linkFact, 0),
		MissingProbes:  make([]probeFact, 0),
	}
	for _, input := range stream.inputs {
		switch {
		case input.Role == "package-manifest" && input.State == "file":
			projection.Manifests = append(projection.Manifests, manifestFact{
				Path:   input.Path,
				SHA256: input.SHA256,
			})
		case input.Role == "workspace-link" && input.State == "symlink":
			projection.WorkspaceLinks = append(projection.WorkspaceLinks, linkFact{
				Path:       input.Path,
				LinkTarget: input.LinkTarget,
			})
		case input.Role == "resolution-probe" && input.State == "missing":
			projection.MissingProbes = append(projection.MissingProbes, probeFact{Path: input.Path})
		}
	}
	return projection
}

// controlPaths selects the actually reached configs, manifests, workspace
// links and manifest/link binding probes. Ordinary source-target probes and
// source directories are not controls.
func controlPaths(inputs []collectorInput) []string {
	seen := make(map[string]struct{})
	for _, input := range inputs {
		if !controlInput(input) {
			continue
		}
		seen[input.Path] = struct{}{}
	}
	paths := make([]string, 0, len(seen))
	for entry := range seen {
		paths = append(paths, entry)
	}
	sort.Strings(paths)
	return paths
}

func controlInput(input collectorInput) bool {
	switch input.Role {
	case "config":
		return input.State == "file" || input.State == "missing"
	case "package-manifest":
		return input.State == "file"
	case "workspace-link":
		return input.State == "symlink"
	case "resolution-probe":
		return input.State == "missing" && bindingProbe(input.Path)
	default:
		return false
	}
}

// bindingProbe selects manifest and dependency-storage probes. Ordinary source
// target probes remain observation evidence, not controls.
func bindingProbe(value string) bool {
	return path.Base(value) == "package.json" ||
		value == "node_modules" ||
		strings.HasPrefix(value, "node_modules/") ||
		strings.Contains(value, "/node_modules/")
}

func digestJSON(value any) (string, error) {
	encoded, err := json.Marshal(value)
	if err != nil {
		return "", fmt.Errorf("encode observation projection: %w", err)
	}
	canonical, err := jcs.Transform(encoded)
	if err != nil {
		return "", fmt.Errorf("canonicalize observation projection: %w", err)
	}
	sum := sha256.Sum256(canonical)
	return hex.EncodeToString(sum[:]), nil
}
