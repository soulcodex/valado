package manifest

import "go.yaml.in/yaml/v3"

type manifestDocument struct {
	APIVersion   string                        `yaml:"apiVersion"`
	Components   map[string]componentDocument  `yaml:"components"`
	Rules        []ruleDocument                `yaml:"rules"`
	Capabilities map[string]capabilityDocument `yaml:"capabilities"`
	Exceptions   []exceptionDocument           `yaml:"exceptions"`
	Contexts     *[]string                     `yaml:"contexts"`
	Limits       limitsDocument                `yaml:"limits"`
}

type componentDocument struct {
	Paths   []string        `yaml:"paths"`
	Imports *importDocument `yaml:"imports"`
}

type importDocument struct {
	Exact string `yaml:"exact"`
}

type ruleDocument struct {
	ID       string        `yaml:"id"`
	From     string        `yaml:"from"`
	Priority int           `yaml:"priority"`
	Kind     string        `yaml:"kind"`
	Allow    allowDocument `yaml:"allow"`
}

type allowDocument struct {
	Components   []targetDocument `yaml:"components"`
	Capabilities []string         `yaml:"capabilities"`
	Kinds        []string         `yaml:"kinds"`
}

type targetDocument struct {
	wildcard  bool
	component string
	same      string
}

func (t *targetDocument) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind == yaml.ScalarNode {
		if node.Value == "*" {
			t.wildcard = true
			return nil
		}
		t.component = node.Value
		return nil
	}
	var value struct {
		Same string `yaml:"same"`
	}
	if err := node.Decode(&value); err != nil {
		return err
	}
	t.same = value.Same
	return nil
}

type capabilityDocument struct {
	Target    string     `yaml:"target"`
	Go        goDocument `yaml:"go"`
	Reason    string     `yaml:"reason"`
	Owner     string     `yaml:"owner"`
	Reference string     `yaml:"reference"`
}

type goDocument struct {
	Package   string   `yaml:"package"`
	Functions []string `yaml:"functions"`
}

type exceptionDocument struct {
	ID         string `yaml:"id"`
	Source     string `yaml:"source"`
	Dependency string `yaml:"dependency"`
	Reason     string `yaml:"reason"`
	Owner      string `yaml:"owner"`
	Reference  string `yaml:"reference"`
	ExpiresOn  string `yaml:"expires_on"`
}

type limitsDocument struct {
	MaxFindings int `yaml:"max_findings"`
}
