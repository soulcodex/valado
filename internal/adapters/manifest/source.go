package manifest

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"strconv"

	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
	"go.yaml.in/yaml/v3"
)

type sourceDocument struct {
	root       *yaml.Node
	provenance domainpolicy.LogicalPath
}

func newSourceDocument(document *yaml.Node, provenance domainpolicy.LogicalPath) *sourceDocument {
	root := document
	if document.Kind == yaml.DocumentNode && len(document.Content) == 1 {
		root = document.Content[0]
	}
	return &sourceDocument{root: root, provenance: provenance}
}

func (s *sourceDocument) nodeAt(path []string) *yaml.Node {
	current := s.root
	for _, segment := range path {
		switch current.Kind {
		case yaml.MappingNode:
			found := false
			for index := 0; index+1 < len(current.Content); index += 2 {
				if current.Content[index].Value == segment {
					current = current.Content[index+1]
					found = true
					break
				}
			}
			if !found {
				return nil
			}
		case yaml.SequenceNode:
			index, err := strconv.Atoi(segment)
			if err != nil || index < 0 || index >= len(current.Content) {
				return nil
			}
			current = current.Content[index]
		default:
			return nil
		}
	}
	return current
}

func (s *sourceDocument) failure(path []string, code, message string, cause error) *Failure {
	line, column := 0, 0
	if node := s.nodeAt(path); node != nil {
		line, column = node.Line, node.Column
	}
	return s.failureAt(line, column, code, message, cause)
}

func (s *sourceDocument) failureAtNode(node *yaml.Node, code, message string, cause error) *Failure {
	line, column := 0, 0
	if node != nil {
		line, column = node.Line, node.Column
	}
	return s.failureAt(line, column, code, message, cause)
}

func (s *sourceDocument) failureAt(line, column int, code, message string, cause error) *Failure {
	return &Failure{
		diagnostic: Diagnostic{
			Code:       code,
			Message:    message,
			Provenance: s.provenance,
			Line:       line,
			Column:     column,
		},
		cause: cause,
	}
}

func parseStrict(data []byte, provenance domainpolicy.LogicalPath) (*sourceDocument, *Failure) {
	decoder := yaml.NewDecoder(bytes.NewReader(data))

	var document yaml.Node
	if err := decoder.Decode(&document); err != nil {
		if errors.Is(err, io.EOF) {
			return nil, newFailure(provenance, "empty-manifest", "policy manifest is empty", err)
		}
		return nil, newFailure(provenance, "invalid-yaml", "policy manifest is not valid YAML", err)
	}

	var extra yaml.Node
	switch err := decoder.Decode(&extra); {
	case err == nil:
		return nil, newFailure(provenance, "yaml-multiple-documents",
			"policy manifest must contain one document", nil)
	case !errors.Is(err, io.EOF):
		return nil, newFailure(provenance, "invalid-yaml", "policy manifest is not valid YAML", err)
	}

	if document.Kind != yaml.DocumentNode || len(document.Content) != 1 {
		return nil, newFailure(provenance, "yaml-shape", "policy manifest must be a mapping", nil)
	}
	source := newSourceDocument(&document, provenance)
	if alias := findAlias(source.root); alias != nil {
		return nil, source.failureAtNode(alias, "yaml-alias", "YAML aliases are not allowed", nil)
	}
	if failure := walkStrict(source.root, source); failure != nil {
		return nil, failure
	}
	return source, nil
}

func newFailure(provenance domainpolicy.LogicalPath, code, message string, cause error) *Failure {
	return (&sourceDocument{provenance: provenance}).
		failureAt(0, 0, code, message, cause)
}

func findAlias(node *yaml.Node) *yaml.Node {
	if node.Kind == yaml.AliasNode {
		return node
	}
	for _, child := range node.Content {
		if alias := findAlias(child); alias != nil {
			return alias
		}
	}
	return nil
}

func walkStrict(node *yaml.Node, source *sourceDocument) *Failure {
	if node.Anchor != "" {
		return source.failureAtNode(node, "yaml-anchor", "YAML anchors are not allowed", nil)
	}
	// The pinned yaml/v3 parser erases the non-specific bare "!" tag before
	// exposing Node, so only tags that set TaggedStyle remain detectable. The
	// erased form has ordinary implicit resolution and is accepted. All
	// detectable explicit tags are rejected below.
	if node.Style&yaml.TaggedStyle != 0 {
		return source.failureAtNode(node, "yaml-explicit-tag", "explicit YAML tags are not allowed", nil)
	}

	switch node.Kind {
	case yaml.DocumentNode:
		for _, child := range node.Content {
			if failure := walkStrict(child, source); failure != nil {
				return failure
			}
		}
	case yaml.MappingNode:
		seen := make(map[string]struct{}, len(node.Content)/2)
		for index := 0; index+1 < len(node.Content); index += 2 {
			key := node.Content[index]
			value := node.Content[index+1]
			if key.Kind != yaml.ScalarNode {
				return source.failureAtNode(key, "yaml-non-string-key",
					"mapping keys must be strings", nil)
			}
			if key.Anchor != "" {
				return source.failureAtNode(key, "yaml-anchor", "YAML anchors are not allowed", nil)
			}
			if key.Style&yaml.TaggedStyle != 0 {
				return source.failureAtNode(key, "yaml-explicit-tag",
					"explicit YAML tags are not allowed", nil)
			}
			if key.ShortTag() == "!!merge" {
				return source.failureAtNode(key, "yaml-merge-key", "YAML merge keys are not allowed", nil)
			}
			if key.ShortTag() != "!!str" {
				return source.failureAtNode(key, "yaml-non-string-key",
					"mapping keys must be strings", nil)
			}
			if _, duplicate := seen[key.Value]; duplicate {
				return source.failureAtNode(key, "yaml-duplicate-key",
					fmt.Sprintf("duplicate mapping key %q", key.Value), nil)
			}
			seen[key.Value] = struct{}{}
			if failure := walkStrict(value, source); failure != nil {
				return failure
			}
		}
	case yaml.SequenceNode:
		for _, child := range node.Content {
			if failure := walkStrict(child, source); failure != nil {
				return failure
			}
		}
	case yaml.ScalarNode:
		switch node.ShortTag() {
		case "!!str", "!!int", "!!bool", "!!null", "!!float":
			return nil
		default:
			return source.failureAtNode(node, "yaml-unsupported-scalar",
				"unsupported YAML scalar type", nil)
		}
	default:
		return source.failureAtNode(node, "yaml-shape", "unsupported YAML node", nil)
	}
	return nil
}
