package check_test

import (
	"testing"

	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	"github.com/soulcodex/valado/internal/domain/policy"
)

func capabilityCheckPlan(t *testing.T) policy.PolicyPlan {
	t.Helper()
	return mustPlan(t, 10,
		[]policy.Component{
			mustPathComponent(t, "app", "internal/app/**"),
			mustPathComponent(t, "other", "internal/other/**"),
			mustPathComponent(t, "cmd", "cmd/**"),
		},
		[]policy.Rule{
			mustCapabilityRule(t, "cmd-run", "cmd",
				[]string{"run-entrypoint"},
				[]policy.AllowedKind{policy.AllowedKindProject}),
		},
		[]policy.Capability{
			mustCapability(t, "run-entrypoint", "app",
				"example.com/app/internal/app", []string{"Run"}),
		},
	)
}

func externalCapabilityCheckPlan(t *testing.T) policy.PolicyPlan {
	t.Helper()
	return mustPlan(t, 10,
		[]policy.Component{
			mustPathComponent(t, "app", "internal/app/**"),
			mustPathComponent(t, "cmd", "cmd/**"),
			mustExactImportComponent(t, "library", "example.com/library"),
			mustExactImportComponent(t, "other", "example.com/other"),
		},
		[]policy.Rule{
			mustCapabilityRule(t, "cmd-external", "cmd",
				[]string{"library-functions"},
				[]policy.AllowedKind{policy.AllowedKindExternal}),
		},
		[]policy.Capability{
			mustCapability(t, "library-functions", "library",
				"example.com/library", []string{"Run"}),
		},
	)
}

func capabilityPassBody(t *testing.T) []domainanalysis.AnalysisRecord {
	t.Helper()
	return []domainanalysis.AnalysisRecord{
		domainanalysis.NewAnalysisStartRecord(0),
		mustUnitRecord(t, 1, "cmd"),
		capabilityPackageRecord(
			t, 2,
			"example.com/app/internal/app",
			"internal/app",
			mustCapabilityMember(t, "Run", domainanalysis.CapabilityObjectFunction),
		),
		capabilityUseRecord(
			t, 3,
			"cmd",
			"example.com/app/internal/app",
			"cmd/main.go",
			5,
			"Run",
			domainanalysis.CapabilityObjectFunction,
		),
		edgeRecord(t, 4, "cmd", "example.com/app/internal/app",
			domainanalysis.DependencyProject, "internal/app"),
	}
}
