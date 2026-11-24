package manifest

import (
	"bytes"
	"errors"
	"fmt"
	"strings"

	"github.com/santhosh-tekuri/jsonschema/v6"
	schemakind "github.com/santhosh-tekuri/jsonschema/v6/kind"
	"github.com/soulcodex/valado/schemas"
	"go.yaml.in/yaml/v3"
)

const policySchemaURL = "https://valado.soulcodex.link/schemas/valado.schema.json"

type denySchemaLoader struct{}

func (denySchemaLoader) Load(string) (any, error) {
	return nil, errors.New("external schema loading is disabled")
}

func compilePolicySchema() (*jsonschema.Schema, error) {
	document, err := jsonschema.UnmarshalJSON(bytes.NewReader(schemas.PolicyJSON()))
	if err != nil {
		return nil, fmt.Errorf("decode embedded policy schema: %w", err)
	}
	compiler := jsonschema.NewCompiler()
	compiler.DefaultDraft(jsonschema.Draft2020)
	compiler.UseLoader(denySchemaLoader{})
	if err := compiler.AddResource(policySchemaURL, document); err != nil {
		return nil, fmt.Errorf("register embedded policy schema: %w", err)
	}
	schema, err := compiler.Compile(policySchemaURL)
	if err != nil {
		return nil, fmt.Errorf("compile embedded policy schema: %w", err)
	}
	return schema, nil
}

func schemaFailure(err error, source *sourceDocument) *Failure {
	var validation *jsonschema.ValidationError
	if !errors.As(err, &validation) {
		return source.failureAt(0, 0, "invalid-policy-shape",
			"policy does not match the published schema", err)
	}

	leaf := leafValidation(validation)
	path := leaf.InstanceLocation
	switch lastSegment(path) {
	case "apiVersion":
		return source.failure(path, "unsupported-api-version", "unsupported apiVersion", nil)
	case "max_findings":
		return source.failure(path, "invalid-limit", "max_findings is outside the allowed range", nil)
	case "contexts":
		return source.failure(path, "invalid-contexts", "contexts are invalid", nil)
	}

	switch errorKind := leaf.ErrorKind.(type) {
	case *schemakind.AdditionalProperties:
		if len(errorKind.Properties) > 0 {
			key := errorKind.Properties[0]
			node := keyNode(source, path, key)
			return source.failureAtNode(node, "unknown-key", fmt.Sprintf("unknown key %q", key), nil)
		}
	case *schemakind.Required:
		if len(errorKind.Missing) > 0 {
			return source.failure(path, "missing-key",
				fmt.Sprintf("missing required key %q", errorKind.Missing[0]), nil)
		}
	case *schemakind.Type:
		return source.failure(path, "invalid-type",
			fmt.Sprintf("value must be %s", strings.Join(errorKind.Want, " or ")), nil)
	case *schemakind.Const, *schemakind.Enum:
		return source.failure(path, "invalid-value", "value is not supported", nil)
	case *schemakind.Pattern:
		return source.failure(path, "invalid-value", "value has an invalid format", nil)
	case *schemakind.MinItems, *schemakind.MaxItems, *schemakind.UniqueItems:
		return source.failure(path, "invalid-value", "array length or uniqueness is invalid", nil)
	case *schemakind.Minimum, *schemakind.Maximum:
		return source.failure(path, "invalid-value", "value is outside the allowed range", nil)
	}

	return source.failure(path, "invalid-policy-shape",
		"policy does not match the published schema", nil)
}

func leafValidation(validation *jsonschema.ValidationError) *jsonschema.ValidationError {
	current := validation
	for len(current.Causes) > 0 {
		current = current.Causes[0]
	}
	return current
}

func lastSegment(path []string) string {
	if len(path) == 0 {
		return ""
	}
	return path[len(path)-1]
}

func keyNode(source *sourceDocument, path []string, key string) *yaml.Node {
	mapping := source.nodeAt(path)
	if mapping == nil || mapping.Kind != yaml.MappingNode {
		return mapping
	}
	for index := 0; index+1 < len(mapping.Content); index += 2 {
		if mapping.Content[index].Value == key {
			return mapping.Content[index]
		}
	}
	return mapping
}
