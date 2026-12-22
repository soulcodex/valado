package typescript

import (
	"encoding/json"
	"fmt"

	adaptercollector "github.com/soulcodex/valado/internal/adapters/analysis/collector"
)

var (
	projectTargetKeys  = []string{"kind", "unit", "lexicalPath", "realPath"}
	externalTargetKeys = []string{"kind", "identity", "lexicalPath", "realPath"}
	libraryTargetKeys  = []string{"kind", "identity"}
)

func decodeTarget(raw json.RawMessage) (collectorTarget, error) {
	tag := struct {
		Kind string `json:"kind"`
	}{}
	if err := json.Unmarshal(raw, &tag); err != nil {
		return collectorTarget{}, fmt.Errorf("target: %w", err)
	}
	target := collectorTarget{}
	switch tag.Kind {
	case "project":
		value := collectorProjectTarget{}
		if err := adaptercollector.DecodeExactObject(raw, projectTargetKeys, projectTargetKeys, &value); err != nil {
			return collectorTarget{}, fmt.Errorf("project target: %w", err)
		}
		target.project = &value
	case "external":
		value := collectorExternalTarget{}
		if err := adaptercollector.DecodeExactObject(raw, externalTargetKeys, externalTargetKeys, &value); err != nil {
			return collectorTarget{}, fmt.Errorf("external target: %w", err)
		}
		target.external = &value
	case "standard-library":
		value := struct {
			Identity string `json:"identity"`
		}{}
		if err := adaptercollector.DecodeExactObject(raw, libraryTargetKeys, libraryTargetKeys, &value); err != nil {
			return collectorTarget{}, fmt.Errorf("standard-library target: %w", err)
		}
		target.standardLibrary = value.Identity
	default:
		return collectorTarget{}, fmt.Errorf("target kind %q is unsupported", tag.Kind)
	}
	if err := target.validate(); err != nil {
		return collectorTarget{}, err
	}
	return target, nil
}

func (t collectorTarget) validate() error {
	switch {
	case t.project != nil:
		if !isLogicalPath(t.project.Unit) || !isLogicalPath(t.project.LexicalPath) ||
			!isLogicalPath(t.project.RealPath) || t.project.Unit != t.project.RealPath {
			return fmt.Errorf("project target is inconsistent")
		}
	case t.external != nil:
		if t.external.Identity == "" || !isLogicalPath(t.external.LexicalPath) ||
			!isLogicalPath(t.external.RealPath) {
			return fmt.Errorf("external target is inconsistent")
		}
	case t.standardLibrary != "":
	default:
		return fmt.Errorf("target is missing")
	}
	return nil
}
