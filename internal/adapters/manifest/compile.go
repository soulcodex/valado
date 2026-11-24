package manifest

import (
	"context"
	"fmt"
	"os"
	"sort"
	"strconv"
	"time"

	"github.com/soulcodex/valado/internal/domain/policy"
	"go.yaml.in/yaml/v3"
)

// Compile reads the target's already-resolved policy file, applies the strict
// YAML, bundled-schema, and semantic pipeline, and returns an immutable policy
// plan. The evaluation instant is explicit so exception expiry is deterministic.
func Compile(ctx context.Context, target policy.RepositoryTarget, now time.Time) (policy.PolicyPlan, error) {
	if err := ctx.Err(); err != nil {
		return policy.PolicyPlan{}, newFailure(target.ConfigProvenance(), "cancelled",
			"policy compilation was cancelled", err)
	}
	data, err := os.ReadFile(target.Config())
	if err != nil {
		return policy.PolicyPlan{}, newFailure(target.ConfigProvenance(), "config-unreadable",
			"policy file could not be read", err)
	}
	if err := ctx.Err(); err != nil {
		return policy.PolicyPlan{}, newFailure(target.ConfigProvenance(), "cancelled",
			"policy compilation was cancelled", err)
	}

	source, failure := parseStrict(data, target.ConfigProvenance())
	if failure != nil {
		return policy.PolicyPlan{}, failure
	}

	var value any
	if err := source.root.Decode(&value); err != nil {
		return policy.PolicyPlan{}, source.failureAt(0, 0, "invalid-yaml",
			"policy manifest is not valid YAML", err)
	}
	schema, err := compilePolicySchema()
	if err != nil {
		return policy.PolicyPlan{}, source.failureAt(0, 0, "schema-unavailable",
			"policy schema is unavailable", err)
	}
	if err := schema.Validate(value); err != nil {
		return policy.PolicyPlan{}, schemaFailure(err, source)
	}

	var document manifestDocument
	if err := source.root.Decode(&document); err != nil {
		return policy.PolicyPlan{}, source.failureAt(0, 0, "invalid-policy-shape",
			"policy does not match the published schema", err)
	}
	return compileDocument(source, document, now)
}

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

func compileDocument(source *sourceDocument, document manifestDocument, now time.Time) (policy.PolicyPlan, error) {
	if document.APIVersion != policy.APIVersion {
		return policy.PolicyPlan{}, source.failure([]string{"apiVersion"},
			"unsupported-api-version", "unsupported apiVersion", nil)
	}

	components, componentByName, failure := compileComponents(source, document.Components)
	if failure != nil {
		return policy.PolicyPlan{}, failure
	}
	capabilities, capabilityByName, failure := compileCapabilities(source, document.Capabilities)
	if failure != nil {
		return policy.PolicyPlan{}, failure
	}
	rules, failure := compileRules(source, document.Rules, componentByName, capabilityByName)
	if failure != nil {
		return policy.PolicyPlan{}, failure
	}
	exceptions, failure := compileExceptions(source, document.Exceptions, now)
	if failure != nil {
		return policy.PolicyPlan{}, failure
	}
	contexts, failure := compileContexts(source, document.Contexts, components)
	if failure != nil {
		return policy.PolicyPlan{}, failure
	}
	limits, err := policy.NewLimits(document.Limits.MaxFindings)
	if err != nil {
		return policy.PolicyPlan{}, source.failure([]string{"limits", "max_findings"},
			"invalid-limit", err.Error(), err)
	}

	plan, err := policy.NewPolicyPlan(policy.PolicyPlanInput{
		Components:   components,
		Rules:        rules,
		Capabilities: capabilities,
		Exceptions:   exceptions,
		Contexts:     contexts,
		Limits:       limits,
	})
	if err != nil {
		return policy.PolicyPlan{}, source.failure(nil, "invalid-policy", err.Error(), err)
	}
	return plan, nil
}

func compileComponents(source *sourceDocument, definitions map[string]componentDocument) ([]policy.Component, map[string]policy.Component, *Failure) {
	names := sortedKeys(definitions)
	components := make([]policy.Component, 0, len(names))
	byName := make(map[string]policy.Component, len(names))
	exactImports := make(map[string]string, len(names))

	for _, name := range names {
		definition := definitions[name]
		componentName, err := policy.NewComponentName(name)
		if err != nil {
			return nil, nil, source.failure([]string{"components", name}, "invalid-policy", err.Error(), err)
		}

		var component policy.Component
		if definition.Imports != nil {
			dependency, err := policy.NewDependencyRef(definition.Imports.Exact)
			if err != nil {
				return nil, nil, source.failure([]string{"components", name, "imports", "exact"},
					"invalid-policy", err.Error(), err)
			}
			if previous, duplicate := exactImports[dependency.String()]; duplicate {
				return nil, nil, source.failure([]string{"components", name, "imports", "exact"},
					"duplicate-exact-import",
					fmt.Sprintf("duplicate exact import %q also declared by %q", dependency.String(), previous),
					nil)
			}
			exactImports[dependency.String()] = name
			component, err = policy.NewExactImportComponent(componentName, dependency)
			if err != nil {
				return nil, nil, source.failure([]string{"components", name}, "invalid-policy", err.Error(), err)
			}
		} else {
			selectors := make([]policy.Selector, 0, len(definition.Paths))
			for index, value := range definition.Paths {
				selector, err := policy.ParseSelector(value)
				if err != nil {
					return nil, nil, source.failure([]string{"components", name, "paths", strconv.Itoa(index)},
						"invalid-selector", err.Error(), err)
				}
				selectors = append(selectors, selector)
			}
			component, err = policy.NewPathComponent(componentName, selectors)
			if err != nil {
				return nil, nil, source.failure([]string{"components", name}, "invalid-policy", err.Error(), err)
			}
		}

		components = append(components, component)
		byName[name] = component
	}
	return components, byName, nil
}

func compileCapabilities(source *sourceDocument, definitions map[string]capabilityDocument) ([]policy.Capability, map[string]policy.Capability, *Failure) {
	names := sortedKeys(definitions)
	capabilities := make([]policy.Capability, 0, len(names))
	byName := make(map[string]policy.Capability, len(names))

	for _, name := range names {
		definition := definitions[name]
		capabilityName, err := policy.NewCapabilityName(name)
		if err != nil {
			return nil, nil, source.failure([]string{"capabilities", name}, "invalid-capability", err.Error(), err)
		}
		target, err := policy.NewComponentName(definition.Target)
		if err != nil {
			return nil, nil, source.failure([]string{"capabilities", name, "target"}, "invalid-capability", err.Error(), err)
		}
		packagePath, err := policy.NewDependencyRef(definition.Go.Package)
		if err != nil {
			return nil, nil, source.failure([]string{"capabilities", name, "go", "package"}, "invalid-capability", err.Error(), err)
		}
		capability, err := policy.NewCapability(capabilityName, target, packagePath,
			definition.Go.Functions, definition.Reason, definition.Owner, definition.Reference)
		if err != nil {
			return nil, nil, source.failure([]string{"capabilities", name}, "invalid-capability", err.Error(), err)
		}
		capabilities = append(capabilities, capability)
		byName[name] = capability
	}
	return capabilities, byName, nil
}

func compileRules(
	source *sourceDocument,
	definitions []ruleDocument,
	components map[string]policy.Component,
	capabilities map[string]policy.Capability,
) ([]policy.Rule, *Failure) {
	rules := make([]policy.Rule, 0, len(definitions))
	ruleIDs := make(map[string]struct{}, len(definitions))

	for index, definition := range definitions {
		path := []string{"rules", strconv.Itoa(index)}
		id, err := policy.NewRuleID(definition.ID)
		if err != nil {
			return nil, source.failure(append(path, "id"), "invalid-policy", err.Error(), err)
		}
		if _, duplicate := ruleIDs[id.String()]; duplicate {
			return nil, source.failure(append(path, "id"), "invalid-policy",
				fmt.Sprintf("duplicate rule %q", id), nil)
		}
		ruleIDs[id.String()] = struct{}{}
		from, err := policy.NewComponentName(definition.From)
		if err != nil {
			return nil, source.failure(append(path, "from"), "invalid-policy", err.Error(), err)
		}
		kind := policy.RuleKindStandard
		if definition.Kind != "" {
			kind, err = policy.ParseRuleKind(definition.Kind)
			if err != nil {
				return nil, source.failure(append(path, "kind"), "invalid-policy", err.Error(), err)
			}
		}

		targets := make([]policy.TargetRef, 0, len(definition.Allow.Components))
		for targetIndex, targetDefinition := range definition.Allow.Components {
			targetPath := append(append([]string(nil), path...), "allow", "components", strconv.Itoa(targetIndex))
			target, failure := compileTargetRef(source, targetDefinition, targetPath)
			if failure != nil {
				return nil, failure
			}
			if target.IsAllFirstParty() && kind != policy.RuleKindComposition && kind != policy.RuleKindTechnical {
				return nil, source.failure(targetPath, "wildcard-rule-kind",
					`"*" is allowed only in a composition or technical rule`, nil)
			}
			targets = append(targets, target)
		}
		capabilityNames := make([]policy.CapabilityName, 0, len(definition.Allow.Capabilities))
		for capabilityIndex, value := range definition.Allow.Capabilities {
			name, err := policy.NewCapabilityName(value)
			if err != nil {
				return nil, source.failure(
					append(append([]string(nil), path...), "allow", "capabilities", strconv.Itoa(capabilityIndex)),
					"invalid-policy", err.Error(), err)
			}
			capabilityNames = append(capabilityNames, name)
		}
		kinds := make([]policy.AllowedKind, 0, len(definition.Allow.Kinds))
		for kindIndex, value := range definition.Allow.Kinds {
			allowedKind, err := policy.ParseAllowedKind(value)
			if err != nil {
				return nil, source.failure(
					append(append([]string(nil), path...), "allow", "kinds", strconv.Itoa(kindIndex)),
					"invalid-policy", err.Error(), err)
			}
			kinds = append(kinds, allowedKind)
		}
		allow, err := policy.NewAllow(targets, capabilityNames, kinds)
		if err != nil {
			return nil, source.failure(append(path, "allow"), "invalid-policy", err.Error(), err)
		}
		rule, err := policy.NewRule(id, from, definition.Priority, kind, allow)
		if err != nil {
			return nil, source.failure(path, "invalid-policy", err.Error(), err)
		}
		if failure := checkCapabilityShadowing(source, path, rule, allow, components, capabilities); failure != nil {
			return nil, failure
		}
		rules = append(rules, rule)
	}

	if failure := checkPriorityTies(source, rules); failure != nil {
		return nil, failure
	}
	return rules, nil
}

func compileTargetRef(source *sourceDocument, definition targetDocument, path []string) (policy.TargetRef, *Failure) {
	switch {
	case definition.wildcard:
		return policy.NewAllFirstPartyTargetRef(), nil
	case definition.same != "":
		name, err := policy.NewComponentName(definition.same)
		if err != nil {
			return policy.TargetRef{}, source.failure(path, "invalid-policy", err.Error(), err)
		}
		return policy.NewSameTargetRef(name), nil
	default:
		name, err := policy.NewComponentName(definition.component)
		if err != nil {
			return policy.TargetRef{}, source.failure(path, "invalid-policy", err.Error(), err)
		}
		return policy.NewComponentTargetRef(name), nil
	}
}

func checkCapabilityShadowing(
	source *sourceDocument,
	path []string,
	rule policy.Rule,
	allow policy.Allow,
	components map[string]policy.Component,
	capabilities map[string]policy.Capability,
) *Failure {
	for _, name := range allow.Capabilities() {
		capability, exists := capabilities[name.String()]
		if !exists {
			return source.failure(append(path, "allow", "capabilities"), "invalid-policy",
				fmt.Sprintf("rule %q references unknown capability %q", rule.ID(), name), nil)
		}
		if broadlyAllows(allow, rule.From(), capability.Target(), components) {
			return source.failure(append(path, "allow"), "capability-shadowed",
				fmt.Sprintf("rule %q broadly allows capability %q target %q",
					rule.ID(), name, capability.Target()), nil)
		}
	}
	return nil
}

func broadlyAllows(allow policy.Allow, from, target policy.ComponentName, components map[string]policy.Component) bool {
	for _, ref := range allow.Components() {
		if ref.IsAllFirstParty() {
			component, exists := components[target.String()]
			if exists && !component.IsExactImport() {
				return true
			}
			continue
		}
		resolved := ref.Component()
		if ref.IsSame() {
			resolved = from
		}
		if resolved == target {
			return true
		}
	}
	return false
}

func checkPriorityTies(source *sourceDocument, rules []policy.Rule) *Failure {
	topPriority := make(map[string]int, len(rules))
	for _, rule := range rules {
		from := rule.From().String()
		if priority, exists := topPriority[from]; !exists || rule.Priority() > priority {
			topPriority[from] = rule.Priority()
		}
	}
	seenTop := make(map[string]struct{}, len(rules))
	for index, rule := range rules {
		from := rule.From().String()
		if rule.Priority() != topPriority[from] {
			continue
		}
		if _, seen := seenTop[from]; seen {
			return source.failure([]string{"rules", strconv.Itoa(index), "priority"},
				"priority-tie", fmt.Sprintf("component %q has a top-priority rule tie", from), nil)
		}
		seenTop[from] = struct{}{}
	}
	return nil
}

func compileExceptions(source *sourceDocument, definitions []exceptionDocument, now time.Time) ([]policy.Exception, *Failure) {
	exceptions := make([]policy.Exception, 0, len(definitions))
	for index, definition := range definitions {
		path := []string{"exceptions", strconv.Itoa(index)}
		id, err := policy.NewExceptionID(definition.ID)
		if err != nil {
			return nil, source.failure(append(path, "id"), "invalid-exception", err.Error(), err)
		}
		sourceName, err := policy.NewComponentName(definition.Source)
		if err != nil {
			return nil, source.failure(append(path, "source"), "invalid-exception", err.Error(), err)
		}
		dependency, err := policy.NewDependencyRef(definition.Dependency)
		if err != nil {
			return nil, source.failure(append(path, "dependency"), "invalid-exception", err.Error(), err)
		}
		exception, err := policy.NewException(id, sourceName, dependency,
			definition.Reason, definition.Owner, definition.Reference, definition.ExpiresOn)
		if err != nil {
			return nil, source.failure(path, "invalid-exception", err.Error(), err)
		}
		if !exception.ActiveAt(now) {
			return nil, source.failure(append(path, "expires_on"), "exception-expired",
				fmt.Sprintf("exception %q has expired", id), nil)
		}
		exceptions = append(exceptions, exception)
	}
	return exceptions, nil
}

func compileContexts(source *sourceDocument, values *[]string, components []policy.Component) (policy.Contexts, *Failure) {
	if values == nil {
		return policy.InferContexts(), nil
	}
	contexts := make([]policy.ContextName, 0, len(*values))
	for index, value := range *values {
		name, err := policy.NewContextName(value)
		if err != nil {
			return policy.Contexts{}, source.failure([]string{"contexts", strconv.Itoa(index)},
				"invalid-contexts", err.Error(), err)
		}
		contexts = append(contexts, name)
	}
	declared, err := policy.DeclareContexts(contexts)
	if err != nil {
		return policy.Contexts{}, source.failure([]string{"contexts"}, "invalid-contexts", err.Error(), err)
	}
	if !hasContextCapture(components) {
		return policy.Contexts{}, source.failure([]string{"contexts"}, "invalid-contexts",
			"declared contexts require a path selector with a context capture", nil)
	}
	return declared, nil
}

func hasContextCapture(components []policy.Component) bool {
	for _, component := range components {
		if component.IsExactImport() {
			continue
		}
		for _, selector := range component.Selectors() {
			for _, capture := range selector.Captures() {
				if capture.String() == "context" {
					return true
				}
			}
		}
	}
	return false
}

func sortedKeys[V any](values map[string]V) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}
