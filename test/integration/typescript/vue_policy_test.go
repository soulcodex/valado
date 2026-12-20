//go:build integration

package typescript_test

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestVueActiveCapabilityRuleRefusesWithoutEdges(t *testing.T) {
	family := prepareDevFamily(t)
	environment := productEnvironment(t, family.xdg)
	root := vuePolicyRoot(t, vueActiveCapabilityManifest, map[string]string{
		"src/App.vue": vuePolicyTemplateOnly,
	})
	for _, command := range [][]string{{"config", "check"}, {"check"}} {
		status, stdout := runVuePolicy(t, environment, root, command...)
		result := decodeProductResult(t, stdout)
		if status != 1 || result.Result != "invalid-policy" || len(result.Findings) != 1 ||
			result.Findings[0].Code != "adapter-capability-unavailable" ||
			result.Summary.Units != 1 || result.Summary.Edges != 0 ||
			result.Summary.InvalidPolicy != 1 || result.Summary.Violations != 0 ||
			result.Summary.Incomplete != 0 {
			t.Fatalf("%v result = %+v", command, result)
		}
	}
}

func TestVueDormantCapabilityDoesNotExemptForbiddenImport(t *testing.T) {
	family := prepareDevFamily(t)
	environment := productEnvironment(t, family.xdg)
	root := vuePolicyRoot(t, vueDormantCapabilityManifest, map[string]string{
		"src/App.vue":      vuePolicyForbiddenImport,
		"src/forbidden.ts": "export const forbidden = 1;\n",
	})

	configStatus, configStdout := runVuePolicy(t, environment, root, "config", "check")
	configResult := decodeProductResult(t, configStdout)
	if configStatus != 0 || configResult.Result != "pass" || configResult.Summary.Units != 2 ||
		configResult.Summary.Edges != 1 || configResult.Summary.Violations != 0 ||
		configResult.Summary.InvalidPolicy != 0 || len(configResult.Findings) != 0 {
		t.Fatalf("config result = %+v", configResult)
	}

	status, stdout := runVuePolicy(t, environment, root, "check")
	denied := decodeProductResult(t, stdout)
	if status != 1 || denied.Result != "violation" || denied.Summary.Units != 2 ||
		denied.Summary.Edges != 1 || denied.Summary.Violations != 1 ||
		denied.Summary.InvalidPolicy != 0 || denied.Summary.Incomplete != 0 ||
		len(denied.Findings) != 1 {
		t.Fatalf("denied result = %+v", denied)
	}
	finding := denied.Findings[0]
	if finding.Code != "dependency-not-allowed" || finding.Rule != "app-deps" ||
		finding.Source == nil || finding.Source.Unit != "src/App.vue" ||
		finding.Dependency == nil || finding.Dependency.ID != "src/forbidden.ts" ||
		finding.Dependency.Kind != "project" ||
		finding.Location == nil || finding.Location.Path != "src/App.vue" ||
		finding.Location.Line != 3 {
		t.Fatalf("denied finding = %+v source=%+v dependency=%+v location=%+v",
			finding, finding.Source, finding.Dependency, finding.Location)
	}
	if len(denied.PolicyHash) != 64 || denied.PolicyHash != configResult.PolicyHash {
		t.Fatalf("policy hashes config=%q denied=%q", configResult.PolicyHash, denied.PolicyHash)
	}

	write(t, filepath.Join(root, "src", "App.vue"), vuePolicyRepairedImport)
	repairedStatus, repairedStdout := runVuePolicy(t, environment, root, "check")
	repaired := decodeProductResult(t, repairedStdout)
	if repairedStatus != 0 || repaired.Result != "pass" || repaired.Summary.Units != 2 ||
		repaired.Summary.Edges != 0 || repaired.Summary.Violations != 0 ||
		repaired.Summary.Incomplete != 0 || len(repaired.Findings) != 0 ||
		repaired.PolicyHash != configResult.PolicyHash {
		t.Fatalf("repaired result = %+v", repaired)
	}
}

func TestVuePolicyContextSelection(t *testing.T) {
	family := prepareDevFamily(t)
	environment := productEnvironment(t, family.xdg)
	root := vuePolicyRoot(t, vuePolicyContextManifest, map[string]string{
		"src/web/App.vue": vuePolicyTemplateOnly,
	})
	status, stdout := runVuePolicy(t, environment, root, "config", "check")
	config := decodeVueConfig(t, stdout)
	if status != 0 || config.Result != "pass" || config.Summary.Units != 1 ||
		config.Summary.Edges != 0 || config.Summary.InvalidPolicy != 0 ||
		len(config.Findings) != 0 || config.Report == nil {
		t.Fatalf("config result = %+v", config)
	}
	contexts := config.Report.Contexts
	if contexts.Mode != "declared" || len(contexts.Declared) != 1 || contexts.Declared[0] != "web" ||
		len(contexts.Observed) != 1 || contexts.Observed[0] != "web" ||
		len(contexts.Dormant) != 0 || len(contexts.Undeclared) != 0 {
		t.Fatalf("context report = %+v", contexts)
	}
	status, stdout = runVuePolicy(t, environment, root, "check")
	checked := decodeProductResult(t, stdout)
	if status != 0 || checked.Result != "pass" || checked.Summary.Units != 1 ||
		checked.Summary.Edges != 0 || checked.Summary.Violations != 0 ||
		len(checked.Findings) != 0 || checked.PolicyHash != config.PolicyHash {
		t.Fatalf("check result = %+v", checked)
	}
}

func TestVueExactOrdinaryException(t *testing.T) {
	family := prepareDevFamily(t)
	environment := productEnvironment(t, family.xdg)
	root := vuePolicyRoot(t, vueExceptionManifest, map[string]string{
		"src/App.vue":      vuePolicyForbiddenImport,
		"src/forbidden.ts": "export const forbidden = 1;\n",
	})
	status, stdout := runVuePolicy(t, environment, root, "config", "check")
	config := decodeProductResult(t, stdout)
	if status != 0 || config.Result != "pass" || config.Summary.Units != 2 ||
		config.Summary.Edges != 1 || config.Summary.Violations != 0 || len(config.Findings) != 0 {
		t.Fatalf("exact config result = %+v", config)
	}
	status, stdout = runVuePolicy(t, environment, root, "check")
	allowed := decodeProductResult(t, stdout)
	if status != 0 || allowed.Result != "pass" || allowed.Summary.Units != 2 ||
		allowed.Summary.Edges != 1 || allowed.Summary.Violations != 0 ||
		len(allowed.Findings) != 0 || allowed.PolicyHash != config.PolicyHash {
		t.Fatalf("exact check result = %+v", allowed)
	}

	t.Run("nonmatching dependency", func(t *testing.T) {
		nonmatching := strings.Replace(vueExceptionManifest,
			"dependency: src/forbidden.ts", "dependency: src/other.ts", 1)
		write(t, filepath.Join(root, "valado.yaml"), nonmatching)
		status, stdout := runVuePolicy(t, environment, root, "check")
		denied := decodeProductResult(t, stdout)
		if status != 1 || denied.Result != "violation" || len(denied.Findings) != 1 ||
			denied.Findings[0].Code != "dependency-not-allowed" ||
			denied.Findings[0].Dependency == nil ||
			denied.Findings[0].Dependency.ID != "src/forbidden.ts" ||
			denied.PolicyHash == allowed.PolicyHash {
			t.Fatalf("nonmatching result = %+v", denied)
		}
	})

	t.Run("expired exception", func(t *testing.T) {
		expired := strings.Replace(vueExceptionManifest,
			"expires_on: \"2099-12-31\"", "expires_on: \"2025-01-01\"", 1)
		write(t, filepath.Join(root, "valado.yaml"), expired)
		status, stdout := runVuePolicy(t, environment, root, "config", "check")
		result := decodeVueConfig(t, stdout)
		if status != 1 || result.Result != "invalid-policy" || len(result.Findings) != 1 ||
			result.Findings[0].Code != "exception-expired" ||
			result.Summary.InvalidPolicy != 1 {
			t.Fatalf("expired result = %+v", result)
		}
	})
}
