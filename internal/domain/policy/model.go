package policy

import (
	"fmt"
	"sort"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

type DependencyRef struct {
	value string
}

func NewDependencyRef(value string) (DependencyRef, error) {
	if err := validateDependencyRef(value); err != nil {
		return DependencyRef{}, fmt.Errorf("dependency %q: %w", value, err)
	}
	return DependencyRef{value: value}, nil
}

func (r DependencyRef) String() string { return r.value }

func (r DependencyRef) IsZero() bool { return r.value == "" }

func validateDependencyRef(value string) error {
	if value == "" {
		return fmt.Errorf("must not be empty")
	}
	if !utf8.ValidString(value) {
		return fmt.Errorf("must be valid UTF-8")
	}
	if strings.ContainsRune(value, '\\') {
		return fmt.Errorf("must use slash separators")
	}
	if strings.ContainsRune(value, ':') {
		return fmt.Errorf("must not contain a drive or scheme separator")
	}
	if strings.ContainsAny(value, "*?[]{}!") {
		return fmt.Errorf("must be an exact identifier")
	}
	segments := strings.Split(value, "/")
	for _, segment := range segments {
		if segment == "" || segment == "." || segment == ".." {
			return fmt.Errorf("must not contain empty or dot segments")
		}
		for _, char := range segment {
			if char == 0 || unicode.IsSpace(char) || unicode.IsControl(char) {
				return fmt.Errorf("must not contain spaces or control characters")
			}
		}
	}
	return nil
}

type AllowedKind string

const (
	AllowedKindProject         AllowedKind = "project"
	AllowedKindExternal        AllowedKind = "external"
	AllowedKindStandardLibrary AllowedKind = "standard-library"
)

func ParseAllowedKind(value string) (AllowedKind, error) {
	kind := AllowedKind(value)
	switch kind {
	case AllowedKindProject, AllowedKindExternal, AllowedKindStandardLibrary:
		return kind, nil
	default:
		return "", fmt.Errorf("unsupported allowed kind %q", value)
	}
}

type targetRefKind uint8

const (
	componentTarget targetRefKind = iota + 1
	sameTarget
	allFirstPartyTarget
)

type TargetRef struct {
	kind      targetRefKind
	component ComponentName
}

func NewComponentTargetRef(component ComponentName) TargetRef {
	return TargetRef{kind: componentTarget, component: component}
}

func NewSameTargetRef(component ComponentName) TargetRef {
	return TargetRef{kind: sameTarget, component: component}
}

// NewAllFirstPartyTargetRef returns the wildcard target shared by composition
// and technical rules. It expands to declared path components only.
func NewAllFirstPartyTargetRef() TargetRef {
	return TargetRef{kind: allFirstPartyTarget}
}

func (r TargetRef) Component() ComponentName { return r.component }

func (r TargetRef) IsSame() bool { return r.kind == sameTarget }

func (r TargetRef) IsAllFirstParty() bool { return r.kind == allFirstPartyTarget }

func (r TargetRef) IsZero() bool {
	switch r.kind {
	case componentTarget, sameTarget:
		return r.component.IsZero()
	case allFirstPartyTarget:
		return false
	default:
		return true
	}
}

func (r TargetRef) canonicalKey() string {
	switch r.kind {
	case componentTarget:
		return "component:" + r.component.String()
	case sameTarget:
		return "same:" + r.component.String()
	case allFirstPartyTarget:
		return "all-first-party"
	default:
		return "zero"
	}
}

func (r TargetRef) describe() string {
	switch r.kind {
	case componentTarget:
		return r.component.String()
	case sameTarget:
		return "same(" + r.component.String() + ")"
	case allFirstPartyTarget:
		return "*"
	default:
		return "zero"
	}
}

type Allow struct {
	components   []TargetRef
	capabilities []CapabilityName
	kinds        []AllowedKind
}

func NewAllow(components []TargetRef, capabilities []CapabilityName, kinds []AllowedKind) (Allow, error) {
	componentCopy := append([]TargetRef(nil), components...)
	seenComponents := make(map[string]struct{}, len(componentCopy))
	for _, ref := range componentCopy {
		if ref.IsZero() {
			return Allow{}, fmt.Errorf("allowed component must not be zero")
		}
		key := ref.canonicalKey()
		if _, duplicate := seenComponents[key]; duplicate {
			return Allow{}, fmt.Errorf("duplicate allowed target %q", ref.describe())
		}
		seenComponents[key] = struct{}{}
	}
	sort.Slice(componentCopy, func(i, j int) bool {
		return componentCopy[i].canonicalKey() < componentCopy[j].canonicalKey()
	})

	capabilityCopy := append([]CapabilityName(nil), capabilities...)
	seenCapabilities := make(map[string]struct{}, len(capabilityCopy))
	for _, name := range capabilityCopy {
		if name.IsZero() {
			return Allow{}, fmt.Errorf("allowed capability must not be zero")
		}
		if _, duplicate := seenCapabilities[name.String()]; duplicate {
			return Allow{}, fmt.Errorf("duplicate allowed capability %q", name)
		}
		seenCapabilities[name.String()] = struct{}{}
	}
	sort.Slice(capabilityCopy, func(i, j int) bool {
		return capabilityCopy[i].String() < capabilityCopy[j].String()
	})

	kindCopy := append([]AllowedKind(nil), kinds...)
	seenKinds := make(map[AllowedKind]struct{}, len(kindCopy))
	for _, kind := range kindCopy {
		if _, err := ParseAllowedKind(string(kind)); err != nil {
			return Allow{}, err
		}
		if _, duplicate := seenKinds[kind]; duplicate {
			return Allow{}, fmt.Errorf("duplicate allowed kind %q", kind)
		}
		seenKinds[kind] = struct{}{}
	}
	sort.Slice(kindCopy, func(i, j int) bool {
		return kindCopy[i] < kindCopy[j]
	})

	return Allow{
		components:   componentCopy,
		capabilities: capabilityCopy,
		kinds:        kindCopy,
	}, nil
}

func (a Allow) Components() []TargetRef {
	return append([]TargetRef(nil), a.components...)
}

func (a Allow) Capabilities() []CapabilityName {
	return append([]CapabilityName(nil), a.capabilities...)
}

func (a Allow) Kinds() []AllowedKind {
	return append([]AllowedKind(nil), a.kinds...)
}

type Component struct {
	name        ComponentName
	selectors   []Selector
	exactImport DependencyRef
	isExact     bool
}

func NewPathComponent(name ComponentName, selectors []Selector) (Component, error) {
	if name.IsZero() {
		return Component{}, fmt.Errorf("path component name must not be zero")
	}
	if len(selectors) == 0 {
		return Component{}, fmt.Errorf("path component %q must have at least one selector", name)
	}
	selectorCopy := append([]Selector(nil), selectors...)
	seen := make(map[string]struct{}, len(selectorCopy))
	for _, selector := range selectorCopy {
		if selector.IsZero() {
			return Component{}, fmt.Errorf("path component %q contains a zero selector", name)
		}
		if _, duplicate := seen[selector.String()]; duplicate {
			return Component{}, fmt.Errorf("path component %q contains duplicate selector %q", name, selector)
		}
		seen[selector.String()] = struct{}{}
	}
	sort.Slice(selectorCopy, func(i, j int) bool {
		return selectorCopy[i].String() < selectorCopy[j].String()
	})
	return Component{name: name, selectors: selectorCopy}, nil
}

func NewExactImportComponent(name ComponentName, exactImport DependencyRef) (Component, error) {
	if name.IsZero() {
		return Component{}, fmt.Errorf("import component name must not be zero")
	}
	if exactImport.IsZero() {
		return Component{}, fmt.Errorf("import component %q must have an exact import", name)
	}
	return Component{name: name, exactImport: exactImport, isExact: true}, nil
}

func (c Component) Name() ComponentName { return c.name }

func (c Component) Selectors() []Selector {
	return append([]Selector(nil), c.selectors...)
}

func (c Component) ExactImport() (DependencyRef, bool) {
	return c.exactImport, c.isExact
}

func (c Component) IsExactImport() bool { return c.isExact }

func (c Component) IsZero() bool { return c.name.IsZero() }

func (c Component) hasContextCapture() bool {
	for _, selector := range c.selectors {
		for _, capture := range selector.Captures() {
			if capture.String() == "context" {
				return true
			}
		}
	}
	return false
}

type RuleKind string

const (
	RuleKindStandard    RuleKind = "standard"
	RuleKindComposition RuleKind = "composition"
	RuleKindTechnical   RuleKind = "technical"
)

func ParseRuleKind(value string) (RuleKind, error) {
	kind := RuleKind(value)
	switch kind {
	case RuleKindStandard, RuleKindComposition, RuleKindTechnical:
		return kind, nil
	default:
		return "", fmt.Errorf("unsupported rule kind %q", value)
	}
}

func (k RuleKind) String() string { return string(k) }

func (k RuleKind) allowsWildcardTarget() bool {
	return k == RuleKindComposition || k == RuleKindTechnical
}

type Rule struct {
	id       RuleID
	from     ComponentName
	priority int
	kind     RuleKind
	allow    Allow
}

func NewRule(id RuleID, from ComponentName, priority int, kind RuleKind, allow Allow) (Rule, error) {
	if id.IsZero() {
		return Rule{}, fmt.Errorf("rule id must not be zero")
	}
	if from.IsZero() {
		return Rule{}, fmt.Errorf("rule %q source must not be zero", id)
	}
	if priority < 0 {
		return Rule{}, fmt.Errorf("rule %q priority must not be negative", id)
	}
	if _, err := ParseRuleKind(kind.String()); err != nil {
		return Rule{}, fmt.Errorf("rule %q: %w", id, err)
	}
	return Rule{id: id, from: from, priority: priority, kind: kind, allow: allow}, nil
}

func (r Rule) ID() RuleID { return r.id }

func (r Rule) From() ComponentName { return r.from }

func (r Rule) Priority() int { return r.priority }

func (r Rule) Kind() RuleKind { return r.kind }

func (r Rule) Allow() Allow { return r.allow }

func (r Rule) IsZero() bool { return r.id.IsZero() }

type Capability struct {
	name        CapabilityName
	target      ComponentName
	packagePath DependencyRef
	functions   []string
	reason      string
	owner       string
	reference   string
}

func NewCapability(
	name CapabilityName,
	target ComponentName,
	packagePath DependencyRef,
	functions []string,
	reason string,
	owner string,
	reference string,
) (Capability, error) {
	if name.IsZero() {
		return Capability{}, fmt.Errorf("capability name must not be zero")
	}
	if target.IsZero() {
		return Capability{}, fmt.Errorf("capability %q target must not be zero", name)
	}
	if packagePath.IsZero() {
		return Capability{}, fmt.Errorf("capability %q package must not be zero", name)
	}
	if len(functions) == 0 {
		return Capability{}, fmt.Errorf("capability %q must name at least one function", name)
	}
	functionCopy := append([]string(nil), functions...)
	seenFunctions := make(map[string]struct{}, len(functionCopy))
	for _, function := range functionCopy {
		if err := validateExportedFunctionName(function); err != nil {
			return Capability{}, fmt.Errorf("capability %q function: %w", name, err)
		}
		if _, duplicate := seenFunctions[function]; duplicate {
			return Capability{}, fmt.Errorf("capability %q contains duplicate function %q", name, function)
		}
		seenFunctions[function] = struct{}{}
	}
	sort.Strings(functionCopy)
	if err := validateText("capability reason", reason); err != nil {
		return Capability{}, fmt.Errorf("capability %q: %w", name, err)
	}
	if err := validateText("capability owner", owner); err != nil {
		return Capability{}, fmt.Errorf("capability %q: %w", name, err)
	}
	if err := validateText("capability reference", reference); err != nil {
		return Capability{}, fmt.Errorf("capability %q: %w", name, err)
	}
	return Capability{
		name:        name,
		target:      target,
		packagePath: packagePath,
		functions:   functionCopy,
		reason:      reason,
		owner:       owner,
		reference:   reference,
	}, nil
}

func (c Capability) Name() CapabilityName { return c.name }

func (c Capability) Target() ComponentName { return c.target }

func (c Capability) Package() DependencyRef { return c.packagePath }

func (c Capability) Functions() []string { return append([]string(nil), c.functions...) }

func (c Capability) Reason() string { return c.reason }

func (c Capability) Owner() string { return c.owner }

func (c Capability) Reference() string { return c.reference }

func (c Capability) IsZero() bool { return c.name.IsZero() }

func validateExportedFunctionName(value string) error {
	if value == "" {
		return fmt.Errorf("must not be empty")
	}
	if !utf8.ValidString(value) {
		return fmt.Errorf("must be valid UTF-8")
	}
	for index, char := range value {
		if index == 0 {
			if !unicode.IsUpper(char) {
				return fmt.Errorf("%q must be an exported identifier", value)
			}
			continue
		}
		if !unicode.IsLetter(char) && !unicode.IsDigit(char) && char != '_' {
			return fmt.Errorf("%q must be a Go identifier", value)
		}
	}
	return nil
}

type Exception struct {
	id          ExceptionID
	source      ComponentName
	dependency  DependencyRef
	reason      string
	owner       string
	reference   string
	expiresOn   string
	expiresDate time.Time
}

func NewException(
	id ExceptionID,
	source ComponentName,
	dependency DependencyRef,
	reason string,
	owner string,
	reference string,
	expiresOn string,
) (Exception, error) {
	if id.IsZero() {
		return Exception{}, fmt.Errorf("exception id must not be zero")
	}
	if source.IsZero() {
		return Exception{}, fmt.Errorf("exception %q source must not be zero", id)
	}
	if dependency.IsZero() {
		return Exception{}, fmt.Errorf("exception %q dependency must not be zero", id)
	}
	if err := validateText("exception reason", reason); err != nil {
		return Exception{}, fmt.Errorf("exception %q: %w", id, err)
	}
	if err := validateText("exception owner", owner); err != nil {
		return Exception{}, fmt.Errorf("exception %q: %w", id, err)
	}
	if err := validateText("exception reference", reference); err != nil {
		return Exception{}, fmt.Errorf("exception %q: %w", id, err)
	}
	expiresDate, err := time.Parse("2006-01-02", expiresOn)
	if err != nil {
		return Exception{}, fmt.Errorf("exception %q expiry: %w", id, err)
	}
	if expiresDate.Format("2006-01-02") != expiresOn {
		return Exception{}, fmt.Errorf("exception %q expiry must be YYYY-MM-DD", id)
	}
	return Exception{
		id:          id,
		source:      source,
		dependency:  dependency,
		reason:      reason,
		owner:       owner,
		reference:   reference,
		expiresOn:   expiresOn,
		expiresDate: expiresDate,
	}, nil
}

func (e Exception) ID() ExceptionID { return e.id }

func (e Exception) Source() ComponentName { return e.source }

func (e Exception) Dependency() DependencyRef { return e.dependency }

func (e Exception) Reason() string { return e.reason }

func (e Exception) Owner() string { return e.owner }

func (e Exception) Reference() string { return e.reference }

func (e Exception) ExpiresOn() string { return e.expiresOn }

func (e Exception) ActiveAt(now time.Time) bool {
	return now.UTC().Before(e.expiresDate.AddDate(0, 0, 1))
}

func (e Exception) IsZero() bool { return e.id.IsZero() }

type Contexts struct {
	declared bool
	values   []ContextName
}

func InferContexts() Contexts {
	return Contexts{}
}

func DeclareContexts(values []ContextName) (Contexts, error) {
	if len(values) == 0 {
		return Contexts{}, fmt.Errorf("declared contexts must not be empty")
	}
	valueCopy := append([]ContextName(nil), values...)
	seen := make(map[string]struct{}, len(valueCopy))
	for _, value := range valueCopy {
		if value.IsZero() {
			return Contexts{}, fmt.Errorf("declared context must not be zero")
		}
		if _, duplicate := seen[value.String()]; duplicate {
			return Contexts{}, fmt.Errorf("duplicate declared context %q", value)
		}
		seen[value.String()] = struct{}{}
	}
	sort.Slice(valueCopy, func(i, j int) bool {
		return valueCopy[i].String() < valueCopy[j].String()
	})
	return Contexts{declared: true, values: valueCopy}, nil
}

func (c Contexts) IsDeclared() bool { return c.declared }

func (c Contexts) Values() []ContextName {
	return append([]ContextName(nil), c.values...)
}

// Declares reports exact, case-sensitive membership of an observed value in the
// authoritative declaration list.
func (c Contexts) Declares(value ContextValue) bool {
	for _, declared := range c.values {
		if declared.String() == value.String() {
			return true
		}
	}
	return false
}

func (c Contexts) IsZero() bool { return !c.declared && len(c.values) == 0 }

type Limits struct {
	maxFindings int
}

func NewLimits(maxFindings int) (Limits, error) {
	if maxFindings <= 0 {
		return Limits{}, fmt.Errorf("max findings must be positive")
	}
	return Limits{maxFindings: maxFindings}, nil
}

func (l Limits) MaxFindings() int { return l.maxFindings }

func (l Limits) IsZero() bool { return l.maxFindings == 0 }

type PolicyPlanInput struct {
	Components   []Component
	Rules        []Rule
	Capabilities []Capability
	Exceptions   []Exception
	Contexts     Contexts
	Limits       Limits
}

type PolicyPlan struct {
	components   []Component
	rules        []Rule
	capabilities []Capability
	exceptions   []Exception
	contexts     Contexts
	limits       Limits
	hash         PolicyHash
}

func NewPolicyPlan(input PolicyPlanInput) (PolicyPlan, error) {
	plan := PolicyPlan{
		components:   append([]Component(nil), input.Components...),
		rules:        append([]Rule(nil), input.Rules...),
		capabilities: append([]Capability(nil), input.Capabilities...),
		exceptions:   append([]Exception(nil), input.Exceptions...),
		contexts:     input.Contexts,
		limits:       input.Limits,
	}
	if err := plan.validateAndCanonicalize(); err != nil {
		return PolicyPlan{}, err
	}
	hash, err := hashPolicy(plan)
	if err != nil {
		return PolicyPlan{}, fmt.Errorf("hash policy: %w", err)
	}
	plan.hash = hash
	return plan, nil
}

func (p PolicyPlan) Components() []Component {
	return append([]Component(nil), p.components...)
}

func (p PolicyPlan) Rules() []Rule {
	return append([]Rule(nil), p.rules...)
}

func (p PolicyPlan) Capabilities() []Capability {
	return append([]Capability(nil), p.capabilities...)
}

func (p PolicyPlan) Exceptions() []Exception {
	return append([]Exception(nil), p.exceptions...)
}

func (p PolicyPlan) Contexts() Contexts { return p.contexts }

func (p PolicyPlan) Limits() Limits { return p.limits }

func (p PolicyPlan) Hash() PolicyHash { return p.hash }

// FirstPartyComponents returns the declared path components that an
// all-first-party target expands to. Exact external-import components are
// target classifiers and are never first-party targets.
func (p PolicyPlan) FirstPartyComponents() []ComponentName {
	names := make([]ComponentName, 0, len(p.components))
	for _, component := range p.components {
		if !component.IsExactImport() {
			names = append(names, component.Name())
		}
	}
	return names
}

func (p *PolicyPlan) validateAndCanonicalize() error {
	if p.limits.IsZero() {
		return fmt.Errorf("policy limits must be set")
	}

	components := make(map[string]Component, len(p.components))
	exactImports := make(map[string]struct{}, len(p.components))
	for _, component := range p.components {
		if component.IsZero() {
			return fmt.Errorf("policy contains a zero component")
		}
		name := component.Name().String()
		if _, duplicate := components[name]; duplicate {
			return fmt.Errorf("duplicate component %q", name)
		}
		components[name] = component
		if exactImport, ok := component.ExactImport(); ok {
			if _, duplicate := exactImports[exactImport.String()]; duplicate {
				return fmt.Errorf("duplicate exact import %q", exactImport)
			}
			exactImports[exactImport.String()] = struct{}{}
		}
	}
	sort.Slice(p.components, func(i, j int) bool {
		return p.components[i].Name().String() < p.components[j].Name().String()
	})

	capabilities := make(map[string]Capability, len(p.capabilities))
	for _, capability := range p.capabilities {
		if capability.IsZero() {
			return fmt.Errorf("policy contains a zero capability")
		}
		if _, duplicate := capabilities[capability.Name().String()]; duplicate {
			return fmt.Errorf("duplicate capability %q", capability.Name())
		}
		if _, exists := components[capability.Target().String()]; !exists {
			return fmt.Errorf("capability %q targets unknown component %q", capability.Name(), capability.Target())
		}
		capabilities[capability.Name().String()] = capability
	}
	sort.Slice(p.capabilities, func(i, j int) bool {
		return p.capabilities[i].Name().String() < p.capabilities[j].Name().String()
	})

	rules := make(map[string]Rule, len(p.rules))
	topPriority := make(map[string]int, len(p.rules))
	topPriorityCount := make(map[string]int, len(p.rules))
	for _, rule := range p.rules {
		if rule.IsZero() {
			return fmt.Errorf("policy contains a zero rule")
		}
		if _, duplicate := rules[rule.ID().String()]; duplicate {
			return fmt.Errorf("duplicate rule %q", rule.ID())
		}
		rules[rule.ID().String()] = rule

		source, exists := components[rule.From().String()]
		if !exists {
			return fmt.Errorf("rule %q references unknown source component %q", rule.ID(), rule.From())
		}
		if source.IsExactImport() {
			return fmt.Errorf("rule %q source %q must be a path component", rule.ID(), rule.From())
		}
		for _, ref := range rule.Allow().Components() {
			if ref.IsAllFirstParty() {
				if !rule.Kind().allowsWildcardTarget() {
					return fmt.Errorf("rule %q wildcard target requires a composition or technical rule", rule.ID())
				}
				continue
			}
			resolved := ref.Component()
			if ref.IsSame() {
				if resolved != rule.From() {
					return fmt.Errorf("rule %q same target must name its source component", rule.ID())
				}
			} else if _, exists := components[resolved.String()]; !exists {
				return fmt.Errorf("rule %q allows unknown component %q", rule.ID(), resolved)
			}
		}
		for _, name := range rule.Allow().Capabilities() {
			capability, exists := capabilities[name.String()]
			if !exists {
				return fmt.Errorf("rule %q references unknown capability %q", rule.ID(), name)
			}
			for _, ref := range rule.Allow().Components() {
				if ref.IsAllFirstParty() {
					target, exists := components[capability.Target().String()]
					if exists && !target.IsExactImport() {
						return fmt.Errorf("rule %q broadly allows capability %q target %q", rule.ID(), name, capability.Target())
					}
					continue
				}
				resolved := ref.Component()
				if ref.IsSame() {
					resolved = rule.From()
				}
				if resolved == capability.Target() {
					return fmt.Errorf("rule %q broadly allows capability %q target %q", rule.ID(), name, capability.Target())
				}
			}
		}

		currentTop, seenTop := topPriority[rule.From().String()]
		if !seenTop || rule.Priority() > currentTop {
			topPriority[rule.From().String()] = rule.Priority()
			topPriorityCount[rule.From().String()] = 1
		} else if rule.Priority() == currentTop {
			topPriorityCount[rule.From().String()]++
		}
	}
	for component, count := range topPriorityCount {
		if count > 1 {
			return fmt.Errorf("component %q has a top-priority rule tie", component)
		}
	}
	sort.Slice(p.rules, func(i, j int) bool {
		return p.rules[i].ID().String() < p.rules[j].ID().String()
	})

	exceptions := make(map[string]Exception, len(p.exceptions))
	for _, exception := range p.exceptions {
		if exception.IsZero() {
			return fmt.Errorf("policy contains a zero exception")
		}
		if _, duplicate := exceptions[exception.ID().String()]; duplicate {
			return fmt.Errorf("duplicate exception %q", exception.ID())
		}
		exceptions[exception.ID().String()] = exception
		source, exists := components[exception.Source().String()]
		if !exists {
			return fmt.Errorf("exception %q references unknown source component %q", exception.ID(), exception.Source())
		}
		if source.IsExactImport() {
			return fmt.Errorf("exception %q source %q must be a path component", exception.ID(), exception.Source())
		}
	}
	sort.Slice(p.exceptions, func(i, j int) bool {
		return p.exceptions[i].ID().String() < p.exceptions[j].ID().String()
	})

	if p.contexts.IsDeclared() {
		hasContext := false
		for _, component := range p.components {
			if !component.IsExactImport() && component.hasContextCapture() {
				hasContext = true
				break
			}
		}
		if !hasContext {
			return fmt.Errorf("declared contexts require a path selector with a context capture")
		}
	}

	return nil
}
