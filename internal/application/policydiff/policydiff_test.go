package policydiff

import (
	"strings"
	"testing"
)

const basePolicy = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  application: {paths: ["internal/app/**"]}
  domain: {paths: ["internal/{context}/domain/**"]}
  infrastructure: {paths: ["internal/infrastructure/**"]}
  criteria: {imports: {exact: example.com/criteria}}
  shared: {paths: ["pkg/shared/**"]}
  unused: {paths: ["pkg/unused/**"]}
capabilities:
  shared-utils:
    target: shared
    go: {package: example.com/app/pkg/shared, functions: [Run, Format]}
    reason: Shared utilities are the supported value boundary.
    owner: platform-team
    reference: ARCH-1
  audit-utils:
    target: shared
    go: {package: example.com/app/pkg/shared, functions: [Audit]}
    reason: Audit helpers are reviewed separately.
    owner: platform-team
    reference: ARCH-3
rules:
  - id: app-deps
    from: application
    priority: 10
    allow:
      components: [domain, infrastructure, criteria]
      capabilities: [shared-utils]
      kinds: [project, external, standard-library]
  - id: domain-pure
    from: domain
    priority: 20
    allow:
      components: [{same: domain}]
      kinds: [standard-library]
exceptions:
  - id: legacy-import
    source: application
    dependency: example.com/legacy
    reason: Temporary legacy dependency.
    owner: platform-team
    reference: ARCH-2
    expires_on: "2099-12-31"
contexts: [accounts, identity]
limits: {max_findings: 10}
`

func mutate(t *testing.T, old, replacement string) string {
	t.Helper()
	if !strings.Contains(basePolicy, old) {
		t.Fatalf("base policy does not contain mutation target %q", old)
	}
	return strings.Replace(basePolicy, old, replacement, 1)
}

func TestEquivalentReorderedAndCommentedManifestsHaveNoChanges(t *testing.T) {
	first := compilePolicy(t, `apiVersion: valado.soulcodex.link/v1alpha1
components:
  application: {paths: ["internal/app/**"]}
  domain: {paths: ["internal/domain/**"]}
rules:
  - id: app-deps
    from: application
    allow: {components: [domain], kinds: [project]}
limits: {max_findings: 10}
`)
	second := compilePolicy(t, `# Comments and map order do not change semantics.
limits:
  max_findings: 10
components:
  domain:
    paths:
      - 'internal/domain/**'
  application:
    paths: ["internal/app/**"]
rules:
  - allow:
      kinds:
        - project
      components:
        - domain
    from: application
    id: app-deps
    kind: standard
apiVersion: "valado.soulcodex.link/v1alpha1"
`)
	if first.Hash() != second.Hash() {
		t.Fatalf("equivalent policies hash differently: %s != %s", first.Hash(), second.Hash())
	}
	if changes := comparePlans(first, second); len(changes) != 0 {
		t.Fatalf("equivalent policies produced changes: %+v", changes)
	}
}

func TestSemanticChangesCoverEveryEntityClass(t *testing.T) {
	tests := []struct {
		name        string
		old         string
		replacement string
		entity      EntityType
		action      Action
	}{
		{
			name:        "component path",
			old:         `application: {paths: ["internal/app/**"]}`,
			replacement: `application: {paths: ["cmd/app/**"]}`,
			entity:      EntityComponent,
			action:      ActionChanged,
		},
		{
			name:        "component added",
			old:         "components:\n",
			replacement: "components:\n  extra: {paths: [\"pkg/extra/**\"]}\n",
			entity:      EntityComponent,
			action:      ActionAdded,
		},
		{
			name:        "component removed",
			old:         "  unused: {paths: [\"pkg/unused/**\"]}\n",
			replacement: "",
			entity:      EntityComponent,
			action:      ActionRemoved,
		},
		{
			name:        "rule priority",
			old:         "priority: 10",
			replacement: "priority: 11",
			entity:      EntityRule,
			action:      ActionChanged,
		},
		{
			name:        "allow component added",
			old:         "components: [domain, infrastructure, criteria]",
			replacement: "components: [domain, infrastructure, criteria, unused]",
			entity:      EntityAllowEntry,
			action:      ActionAdded,
		},
		{
			name:        "allow same and component distinction",
			old:         "components: [domain, infrastructure, criteria]",
			replacement: "components: [{same: application}, infrastructure, criteria]",
			entity:      EntityAllowEntry,
			action:      ActionAdded,
		},
		{
			name:        "allow capability added",
			old:         "capabilities: [shared-utils]",
			replacement: "capabilities: [shared-utils, audit-utils]",
			entity:      EntityAllowEntry,
			action:      ActionAdded,
		},
		{
			name:        "allow kind removed",
			old:         "kinds: [project, external, standard-library]",
			replacement: "kinds: [project, external]",
			entity:      EntityAllowEntry,
			action:      ActionRemoved,
		},
		{
			name:        "capability reason",
			old:         "reason: Shared utilities are the supported value boundary.",
			replacement: "reason: Candidate reason metadata.",
			entity:      EntityCapability,
			action:      ActionChanged,
		},
		{
			name:        "exception expiry",
			old:         `expires_on: "2099-12-31"`,
			replacement: `expires_on: "2099-12-30"`,
			entity:      EntityException,
			action:      ActionChanged,
		},
		{
			name:        "contexts",
			old:         "contexts: [accounts, identity]",
			replacement: "contexts: [accounts]",
			entity:      EntityContexts,
			action:      ActionChanged,
		},
		{
			name:        "limits",
			old:         "limits: {max_findings: 10}",
			replacement: "limits: {max_findings: 11}",
			entity:      EntityLimits,
			action:      ActionChanged,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			base := compilePolicy(t, basePolicy)
			candidate := compilePolicy(t, mutate(t, test.old, test.replacement))
			if base.Hash() == candidate.Hash() {
				t.Fatal("mutation did not change the semantic policy hash")
			}
			changes := comparePlans(base, candidate)
			if len(changes) == 0 {
				t.Fatal("semantic hash difference produced no change record")
			}
			found := false
			for _, change := range changes {
				if change.Entity == test.entity && change.Action == test.action {
					found = true
				}
			}
			if !found {
				t.Fatalf("changes = %+v, want %s %s", changes, test.action, test.entity)
			}
		})
	}
}

func TestRuleFragmentDoesNotDuplicateAllowEntries(t *testing.T) {
	base := compilePolicy(t, basePolicy)
	candidate := compilePolicy(t, mutate(t,
		"components: [domain, infrastructure, criteria]",
		"components: [{same: application}, infrastructure, criteria]",
	))
	changes := comparePlans(base, candidate)
	foundSame := false
	for _, change := range changes {
		switch change.Entity {
		case EntityRule:
			if change.Before != nil && change.Before.Rule == nil {
				t.Fatalf("rule change carries a non-rule fragment: %+v", change)
			}
		case EntityAllowEntry:
			if change.After != nil && change.After.AllowEntry != nil &&
				change.After.AllowEntry.Target != nil &&
				change.After.AllowEntry.Target.Same == "application" {
				foundSame = true
			}
		}
	}
	if !foundSame {
		t.Fatalf("changes = %+v, want an added same(application) allow entry", changes)
	}
}

func TestComparisonIsDeterministic(t *testing.T) {
	base := compilePolicy(t, basePolicy)
	candidate := compilePolicy(t, mutate(t,
		"components: [domain, infrastructure, criteria]",
		"components: [domain, infrastructure, criteria, unused]",
	))
	first := comparePlans(base, candidate)
	second := comparePlans(base, candidate)
	if len(first) != len(second) {
		t.Fatalf("change counts differ: %d != %d", len(first), len(second))
	}
	for index := range first {
		if first[index].Entity != second[index].Entity ||
			first[index].Identity != second[index].Identity ||
			first[index].Action != second[index].Action {
			t.Fatalf("change %d differs: %+v != %+v", index, first[index], second[index])
		}
	}
	for index := 1; index < len(first); index++ {
		if changeLess(first[index], first[index-1]) {
			t.Fatalf("changes are not sorted at %d: %+v", index, first)
		}
	}
}
