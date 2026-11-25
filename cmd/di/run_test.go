package di_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/soulcodex/valado/cmd/di"
)

const validManifest = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  application:
    paths: ["internal/**"]
rules:
  - id: application-deps
    from: application
    allow:
      kinds: [project, external, standard-library]
limits: {max_findings: 10}
`

const absoluteSelectorManifest = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  application:
    paths: ["/absolute/private/root"]
rules: []
limits: {max_findings: 10}
`

const capabilityManifest = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  application:
    paths: ["internal/**"]
capabilities:
  run-entrypoint:
    target: application
    go:
      package: example.com/app/internal/app
      functions: [Run]
    reason: Invoke the contained entrypoint.
    owner: platform-team
    reference: ARCH-123
rules:
  - id: application-deps
    from: application
    allow:
      kinds: [standard-library]
limits: {max_findings: 10}
`

type checkResult struct {
	APIVersion string `json:"apiVersion"`
	Kind       string `json:"kind"`
	Result     string `json:"result"`
	PolicyHash string `json:"policyHash"`
	Config     *struct {
		Path string `json:"path"`
	} `json:"config"`
	Summary struct {
		Units         int  `json:"units"`
		Edges         int  `json:"edges"`
		Violations    int  `json:"violations"`
		Incomplete    int  `json:"incomplete"`
		InvalidPolicy int  `json:"invalidPolicy"`
		Truncated     bool `json:"truncated"`
	} `json:"summary"`
	Findings []struct {
		ID      string `json:"id"`
		State   string `json:"state"`
		Code    string `json:"code"`
		Message string `json:"message"`
		Source  *struct {
			Unit      string `json:"unit"`
			Component string `json:"component"`
		} `json:"source"`
		Dependency *struct {
			ID   string `json:"id"`
			Kind string `json:"kind"`
		} `json:"dependency"`
		Rule       string `json:"rule"`
		Capability string `json:"capability"`
		Context    string `json:"context"`
		Location   *struct {
			Path   string `json:"path"`
			Line   int    `json:"line"`
			Column int    `json:"column"`
		} `json:"location"`
	} `json:"findings"`
}

type decodedReport struct {
	Components []struct {
		Name          string `json:"name"`
		Kind          string `json:"kind"`
		SourceUnits   int    `json:"sourceUnits"`
		TargetUnits   int    `json:"targetUnits"`
		ImportMatches int    `json:"importMatches"`
		SelectedRule  string `json:"selectedRule"`
	} `json:"components"`
	Overlaps struct {
		Count int `json:"count"`
		Units []struct {
			Unit       string   `json:"unit"`
			Components []string `json:"components"`
		} `json:"units"`
	} `json:"overlaps"`
	Contexts struct {
		Mode            string   `json:"mode"`
		InferredCount   int      `json:"inferredCount"`
		Inferred        []string `json:"inferred"`
		DeclaredCount   int      `json:"declaredCount"`
		Declared        []string `json:"declared"`
		ObservedCount   int      `json:"observedCount"`
		Observed        []string `json:"observed"`
		DormantCount    int      `json:"dormantCount"`
		Dormant         []string `json:"dormant"`
		UndeclaredCount int      `json:"undeclaredCount"`
		Undeclared      []string `json:"undeclared"`
	} `json:"contexts"`
	Coverage struct {
		UnclassifiedSourceUnits struct {
			Count int      `json:"count"`
			Units []string `json:"units"`
		} `json:"unclassifiedSourceUnits"`
		UnclassifiedTargetUnits struct {
			Count int      `json:"count"`
			Units []string `json:"units"`
		} `json:"unclassifiedTargetUnits"`
		TiedSourceUnits struct {
			Count int      `json:"count"`
			Units []string `json:"units"`
		} `json:"tiedSourceUnits"`
	} `json:"coverage"`
}

func run(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	status := di.Run(t.Context(), args, &stdout, &stderr)
	return status, stdout.String(), stderr.String()
}

func decodeResult(t *testing.T, output string) checkResult {
	t.Helper()
	var result checkResult
	if err := json.Unmarshal([]byte(output), &result); err != nil {
		t.Fatalf("decode JSON result: %v\n%s", err, output)
	}
	return result
}

func decodeReport(t *testing.T, output string) decodedReport {
	t.Helper()
	var envelope struct {
		Report decodedReport `json:"report"`
	}
	if err := json.Unmarshal([]byte(output), &envelope); err != nil {
		t.Fatalf("decode JSON report: %v\n%s", err, output)
	}
	return envelope.Report
}

func containedRepository(t *testing.T, manifest string) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "go.mod"), "module example.com/app\n\ngo 1.27.4\n")
	writeFile(t, filepath.Join(root, "internal", "app", "app.go"), `package app

import "fmt"

func Run() string { return fmt.Sprint("run") }
`)
	writeFile(t, filepath.Join(root, "valado.yaml"), manifest)
	return root
}

func writeFile(t *testing.T, name, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
		t.Fatalf("MkdirAll(%q): %v", filepath.Dir(name), err)
	}
	if err := os.WriteFile(name, []byte(content), 0o600); err != nil {
		t.Fatalf("WriteFile(%q): %v", name, err)
	}
}

func TestConfigCheckPassJSONUsesCanonicalSafeResult(t *testing.T) {
	root := containedRepository(t, validManifest)
	status, stdout, stderr := run(t, "config", "check", root, "--format", "json")
	if status != 0 {
		t.Fatalf("status = %d, want 0; stderr=%s stdout=%s", status, stderr, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	result := decodeResult(t, stdout)
	if result.APIVersion != "valado.soulcodex.link/v1alpha1" ||
		result.Kind != "ConfigCheckResult" || result.Result != "pass" {
		t.Fatalf("result envelope = %+v", result)
	}
	if len(result.PolicyHash) != 64 {
		t.Fatalf("policyHash = %q, want a sha256", result.PolicyHash)
	}
	if result.Config == nil || result.Config.Path != "valado.yaml" {
		t.Fatalf("config = %+v, want valado.yaml", result.Config)
	}
	if result.Summary.Units != 1 || result.Summary.Edges != 1 ||
		result.Summary.Incomplete != 0 || result.Summary.InvalidPolicy != 0 ||
		result.Summary.Truncated {
		t.Fatalf("summary = %+v, want one unit and one edge", result.Summary)
	}
	if result.Findings == nil || len(result.Findings) != 0 {
		t.Fatalf("findings = %+v, want an empty array", result.Findings)
	}
	if !strings.Contains(stdout, `"findings":[]`) {
		t.Fatalf("pass JSON does not contain an empty findings array: %s", stdout)
	}
	report := decodeReport(t, stdout)
	if report.Contexts.Mode != "inferred" || len(report.Contexts.Inferred) != 0 ||
		len(report.Contexts.Observed) != 0 {
		t.Fatalf("report contexts = %+v, want empty inference", report.Contexts)
	}
	if len(report.Components) != 1 || report.Components[0].Name != "application" ||
		report.Components[0].Kind != "paths" || report.Components[0].SourceUnits != 1 ||
		report.Components[0].SelectedRule != "application-deps" {
		t.Fatalf("report components = %+v", report.Components)
	}
	if strings.Contains(stdout, root) {
		t.Fatalf("JSON exposed the absolute repository root: %s", stdout)
	}

	secondStatus, secondOutput, secondStderr := run(t, "config", "check", root, "--format", "json")
	if secondStatus != 0 || secondStderr != "" {
		t.Fatalf("second run status = %d, stderr = %q", secondStatus, secondStderr)
	}
	if secondOutput != stdout {
		t.Fatalf("JSON output is not deterministic:\n%s\n%s", stdout, secondOutput)
	}
}

func TestConfigCheckAcceptsZeroPositionalRoots(t *testing.T) {
	root := containedRepository(t, validManifest)
	t.Chdir(root)
	status, stdout, stderr := run(t, "config", "check", "--format", "json")
	if status != 0 {
		t.Fatalf("status = %d, want 0; stderr=%s stdout=%s", status, stderr, stdout)
	}
	result := decodeResult(t, stdout)
	if result.Result != "pass" || result.Config == nil || result.Config.Path != "valado.yaml" {
		t.Fatalf("result = %+v, want pass with valado.yaml", result)
	}
}

func TestConfigCheckInvalidManifestNeverEchoesSelectorText(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "policy", "bad.yaml"), absoluteSelectorManifest)
	for _, format := range []string{"json", "text"} {
		t.Run(format, func(t *testing.T) {
			status, stdout, stderr := run(t, "config", "check", root, "--config", "policy/bad.yaml", "--format", format)
			if status != 1 {
				t.Fatalf("status = %d, want 1; stderr=%s stdout=%s", status, stderr, stdout)
			}
			if stderr != "" {
				t.Fatalf("stderr = %q, want empty", stderr)
			}
			if strings.Contains(stdout, "/absolute/private/root") {
				t.Fatalf("%s output echoed the invalid selector: %s", format, stdout)
			}
			if strings.Contains(stdout, root) {
				t.Fatalf("%s output exposed the absolute repository root: %s", format, stdout)
			}
			if format == "json" {
				result := decodeResult(t, stdout)
				if result.Result != "invalid-policy" || result.Config == nil ||
					result.Config.Path != "policy/bad.yaml" || result.PolicyHash != "" {
					t.Fatalf("result = %+v, want invalid-policy without a policy hash", result)
				}
				if len(result.Findings) != 1 || result.Findings[0].Code != "invalid-selector" {
					t.Fatalf("findings = %+v, want one invalid-selector finding", result.Findings)
				}
				location := result.Findings[0].Location
				if location == nil || location.Path != "policy/bad.yaml" || location.Line < 1 {
					t.Fatalf("location = %+v, want safe logical provenance", location)
				}
			}
		})
	}
}

func TestConfigCheckMissingModuleIsIncompleteWithoutRawToolText(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "valado.yaml"), validManifest)
	status, stdout, stderr := run(t, "config", "check", root, "--format", "json")
	if status != 1 {
		t.Fatalf("status = %d, want 1; stderr=%s stdout=%s", status, stderr, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	result := decodeResult(t, stdout)
	if result.Result != "incomplete" || result.Summary.Incomplete != 1 ||
		result.Summary.Units != 0 || result.Summary.Edges != 0 {
		t.Fatalf("result = %+v, want one incomplete diagnostic", result)
	}
	if len(result.Findings) != 1 || result.Findings[0].Code != "root-module-missing" {
		t.Fatalf("findings = %+v, want root-module-missing", result.Findings)
	}
	if strings.Contains(stdout, root) {
		t.Fatalf("JSON exposed the absolute repository root: %s", stdout)
	}
}

func TestConfigCheckValidatesDeclaredCapabilityPackageAndFunctions(t *testing.T) {
	root := containedRepository(t, capabilityManifest)
	status, stdout, stderr := run(t, "config", "check", root, "--format", "json")
	if status != 0 {
		t.Fatalf("status = %d, want 0; stderr=%s stdout=%s", status, stderr, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	result := decodeResult(t, stdout)
	if result.Result != "pass" || result.Summary.Units != 1 || result.Summary.Edges != 1 ||
		result.Summary.InvalidPolicy != 0 || result.Summary.Incomplete != 0 ||
		result.PolicyHash == "" {
		t.Fatalf("result = %+v, want a validated capability pass", result)
	}
	if result.Findings == nil || len(result.Findings) != 0 {
		t.Fatalf("findings = %+v, want an empty array", result.Findings)
	}
	if strings.Contains(stdout, root) {
		t.Fatalf("JSON exposed the absolute repository root: %s", stdout)
	}
}

func TestConfigCheckMissingConfigUsesSafeTargetFailure(t *testing.T) {
	root := t.TempDir()
	status, stdout, stderr := run(t, "config", "check", root, "--format", "json")
	if status != 1 {
		t.Fatalf("status = %d, want 1; stderr=%s stdout=%s", status, stderr, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	result := decodeResult(t, stdout)
	if result.Result != "invalid-policy" || result.Summary.InvalidPolicy != 1 ||
		result.Config != nil || result.PolicyHash != "" {
		t.Fatalf("result = %+v, want invalid-policy without config provenance", result)
	}
	if len(result.Findings) != 1 || result.Findings[0].Code != "config-missing" {
		t.Fatalf("findings = %+v, want config-missing", result.Findings)
	}
	if strings.Contains(stdout, root) {
		t.Fatalf("JSON exposed the absolute repository root: %s", stdout)
	}
}

func TestConfigCheckTextIsRenderedFromTheSameResult(t *testing.T) {
	root := containedRepository(t, validManifest)
	status, stdout, stderr := run(t, "config", "check", root, "--format", "text")
	if status != 0 {
		t.Fatalf("status = %d, want 0; stderr=%s stdout=%s", status, stderr, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	if !strings.HasPrefix(stdout, "config check: pass\n") ||
		!strings.Contains(stdout, "config: valado.yaml\n") ||
		!strings.Contains(stdout, "summary: units=1 edges=1") ||
		!strings.Contains(stdout, "report:\n") ||
		!strings.Contains(stdout, "unclassified-source-units: count=0 units=[]") ||
		!strings.Contains(stdout, "findings: none\n") {
		t.Fatalf("text output = %s", stdout)
	}
	if strings.Contains(stdout, root) {
		t.Fatalf("text exposed the absolute repository root: %s", stdout)
	}
}

func TestConfigCheckInvalidInvocationIsSafeStatusTwo(t *testing.T) {
	for _, args := range [][]string{
		{"config", "check", "--format", "/Users/example/secret"},
		{"config", "check", "/Users/example/one", "/Users/example/two"},
		{"config", "check", "--unknown=/Users/example/secret"},
	} {
		status, stdout, stderr := run(t, args...)
		if status != 2 {
			t.Fatalf("%v status = %d, want 2; stdout=%s stderr=%s", args, status, stdout, stderr)
		}
		if stdout != "" {
			t.Fatalf("%v stdout = %q, want empty", args, stdout)
		}
		if stderr != "valado: invalid invocation\n" {
			t.Fatalf("%v stderr = %q, want safe invocation error", args, stderr)
		}
		if strings.Contains(stderr, "/Users/example") {
			t.Fatalf("%v stderr echoed user input: %q", args, stderr)
		}
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) {
	return 0, errors.New("writer unavailable")
}

func TestConfigCheckOutputWriteFailureIsSafeStatusTwo(t *testing.T) {
	root := containedRepository(t, validManifest)
	var stderr bytes.Buffer
	status := di.Run(
		t.Context(),
		[]string{"config", "check", root, "--format", "json"},
		failingWriter{},
		&stderr,
	)
	if status != 2 {
		t.Fatalf("status = %d, want 2", status)
	}
	if stderr.String() != "valado: output could not be written\n" {
		t.Fatalf("stderr = %q, want safe output error", stderr.String())
	}
	if strings.Contains(stderr.String(), root) {
		t.Fatalf("stderr exposed the absolute repository root: %s", stderr.String())
	}
}

const checkPassManifest = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  app:
    paths: ["internal/app/**"]
  domain:
    paths: ["internal/domain/**"]
rules:
  - id: app-deps
    from: app
    allow:
      components: [domain]
      kinds: [project, standard-library]
  - id: domain-pure
    from: domain
    allow:
      kinds: [standard-library]
limits: {max_findings: 10}
`

const checkViolationManifest = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  app:
    paths: ["internal/app/**"]
  domain:
    paths: ["internal/domain/**"]
rules:
  - id: app-deps
    from: app
    allow:
      kinds: [standard-library]
  - id: domain-pure
    from: domain
    allow:
      kinds: [standard-library]
limits: {max_findings: 10}
`

const checkCapabilityManifest = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  app:
    paths: ["internal/app/**"]
  cmd:
    paths: ["cmd/**"]
capabilities:
  run-entrypoint:
    target: app
    go:
      package: example.com/app/internal/app
      functions: [Run]
    reason: Invoke the contained entrypoint.
    owner: platform-team
    reference: ARCH-123
rules:
  - id: cmd-run
    from: cmd
    allow:
      capabilities: [run-entrypoint]
      kinds: [project]
  - id: app-internal
    from: app
    allow:
      kinds: [standard-library]
limits: {max_findings: 10}
`

const checkExternalManifest = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  app:
    paths: ["internal/app/**"]
  criteria:
    imports:
      exact: example.com/criteria
rules:
  - id: app-external
    from: app
    allow:
      components: [criteria]
      kinds: [external]
limits: {max_findings: 10}
`

const undeclaredContextManifest = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  app:
    paths: ["internal/{context}/app/**"]
rules:
  - id: app-deps
    from: app
    allow:
      kinds: [standard-library]
contexts: [accounts]
limits: {max_findings: 10}
`

const inferredContextManifest = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  app:
    paths: ["internal/{context}/app/**"]
rules:
  - id: app-deps
    from: app
    allow:
      kinds: [standard-library]
limits: {max_findings: 10}
`

const dormantContextManifest = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  app:
    paths: ["internal/{context}/app/**"]
rules:
  - id: app-deps
    from: app
    allow:
      kinds: [standard-library]
contexts: [accounts, identity]
limits: {max_findings: 10}
`

const unclassifiedCoverageManifest = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  command:
    paths: ["cmd/**"]
rules:
  - id: command-deps
    from: command
    allow:
      kinds: [standard-library]
limits: {max_findings: 10}
`

const boundedInferenceContextManifest = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  app:
    paths: ["internal/{context}/app/**"]
rules:
  - id: app-deps
    from: app
    allow:
      kinds: [standard-library]
limits: {max_findings: 1}
`

const boundedDeclaredContextManifest = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  app:
    paths: ["internal/{context}/app/**"]
rules:
  - id: app-deps
    from: app
    allow:
      kinds: [standard-library]
contexts: [accounts]
limits: {max_findings: 1}
`

const checkExceptionManifest = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  app:
    paths: ["internal/app/**"]
  domain:
    paths: ["internal/domain/**"]
rules:
  - id: app-deps
    from: app
    allow:
      kinds: [standard-library]
  - id: domain-pure
    from: domain
    allow:
      kinds: [standard-library]
exceptions:
  - id: legacy-domain
    source: app
    dependency: example.com/app/internal/domain
    reason: Remove the temporary dependency.
    owner: platform-team
    reference: ARCH-123
    expires_on: "2099-12-31"
limits: {max_findings: 10}
`

func externalCheckRepository(t *testing.T, manifest string) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "go.mod"), `module example.com/app

go 1.27.4

require example.com/criteria v0.0.0

replace example.com/criteria => ./vendor/criteria
`)
	writeFile(t, filepath.Join(root, "internal", "app", "app.go"), `package app

import (
	"example.com/criteria"
	"example.com/criteria/sql"
)

func Run() string { return criteria.Value() + sql.Value() }
`)
	writeFile(t, filepath.Join(root, "vendor", "criteria", "go.mod"),
		"module example.com/criteria\n\ngo 1.27.4\n")
	writeFile(t, filepath.Join(root, "vendor", "criteria", "criteria.go"),
		"package criteria\n\nfunc Value() string { return \"criteria\" }\n")
	writeFile(t, filepath.Join(root, "vendor", "criteria", "sql", "sql.go"),
		"package sql\n\nfunc Value() string { return \"sql\" }\n")
	writeFile(t, filepath.Join(root, "valado.yaml"), manifest)
	return root
}

func checkRepository(t *testing.T, manifest string) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "go.mod"), "module example.com/app\n\ngo 1.27.4\n")
	writeFile(t, filepath.Join(root, "internal", "app", "app.go"), `package app

import (
	"fmt"

	"example.com/app/internal/domain"
)

func Run() string { return fmt.Sprint(domain.Value()) }
`)
	writeFile(t, filepath.Join(root, "internal", "domain", "domain.go"), `package domain

func Value() string { return "domain" }
`)
	writeFile(t, filepath.Join(root, "valado.yaml"), manifest)
	return root
}

func contextRepository(t *testing.T, manifest, context string) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "go.mod"), "module example.com/app\n\ngo 1.27.4\n")
	writeFile(t, filepath.Join(root, "internal", context, "app", "app.go"), `package app

func Value() string { return "context" }
`)
	writeFile(t, filepath.Join(root, "valado.yaml"), manifest)
	return root
}

func multiContextRepository(t *testing.T, manifest string, contexts ...string) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "go.mod"), "module example.com/app\n\ngo 1.27.4\n")
	for _, context := range contexts {
		writeFile(t, filepath.Join(root, "internal", context, "app", "app.go"), `package app

func Value() string { return "context" }
`)
	}
	writeFile(t, filepath.Join(root, "valado.yaml"), manifest)
	return root
}

func capabilityCheckRepository(t *testing.T, manifest string) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "go.mod"), "module example.com/app\n\ngo 1.27.4\n")
	writeFile(t, filepath.Join(root, "internal", "app", "app.go"), `package app

func Run() string { return "run" }

func Other() string { return "other" }
`)
	writeFile(t, filepath.Join(root, "cmd", "main.go"), `package main

import "example.com/app/internal/app"

func main() { _ = app.Run() }
`)
	writeFile(t, filepath.Join(root, "valado.yaml"), manifest)
	return root
}

func TestCheckPassJSONUsesCanonicalCheckResult(t *testing.T) {
	root := checkRepository(t, checkPassManifest)
	status, stdout, stderr := run(t, "check", root, "--format", "json")
	if status != 0 {
		t.Fatalf("status = %d, want 0; stderr=%s stdout=%s", status, stderr, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	result := decodeResult(t, stdout)
	if result.APIVersion != "valado.soulcodex.link/v1alpha1" ||
		result.Kind != "CheckResult" || result.Result != "pass" {
		t.Fatalf("result envelope = %+v", result)
	}
	if len(result.PolicyHash) != 64 {
		t.Fatalf("policyHash = %q", result.PolicyHash)
	}
	if result.Config == nil || result.Config.Path != "valado.yaml" {
		t.Fatalf("config = %+v", result.Config)
	}
	if result.Summary.Units != 2 || result.Summary.Edges != 2 ||
		result.Summary.Violations != 0 || result.Summary.Incomplete != 0 ||
		result.Summary.InvalidPolicy != 0 || result.Summary.Truncated {
		t.Fatalf("summary = %+v", result.Summary)
	}
	if result.Findings == nil || len(result.Findings) != 0 {
		t.Fatalf("findings = %+v, want empty array", result.Findings)
	}
	if !strings.Contains(stdout, `"findings":[]`) {
		t.Fatalf("pass JSON lacks an empty findings array: %s", stdout)
	}
	if strings.Contains(stdout, root) {
		t.Fatalf("JSON exposed the absolute root: %s", stdout)
	}

	secondStatus, secondOutput, secondStderr := run(t, "check", root, "--format", "json")
	if secondStatus != 0 || secondStderr != "" {
		t.Fatalf("second run status = %d, stderr = %q", secondStatus, secondStderr)
	}
	if secondOutput != stdout {
		t.Fatalf("check JSON is not deterministic:\n%s\n%s", stdout, secondOutput)
	}
}

func TestCheckViolationJSONCarriesStructuredID(t *testing.T) {
	root := checkRepository(t, checkViolationManifest)
	status, stdout, stderr := run(t, "check", root, "--format", "json")
	if status != 1 {
		t.Fatalf("status = %d, want 1; stderr=%s stdout=%s", status, stderr, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	result := decodeResult(t, stdout)
	if result.Result != "violation" || result.Summary.Violations != 1 ||
		result.Summary.Units != 2 || result.Summary.Edges != 2 {
		t.Fatalf("result = %+v", result)
	}
	if result.PolicyHash == "" || result.Config == nil {
		t.Fatalf("compiled result missing hash or config: %+v", result)
	}
	if len(result.Findings) != 1 {
		t.Fatalf("findings = %+v", result.Findings)
	}
	finding := result.Findings[0]
	if !strings.HasPrefix(finding.ID, "f1_") || finding.State != "violation" ||
		finding.Code != "dependency-not-allowed" {
		t.Fatalf("finding = %+v", finding)
	}
	if finding.Source == nil || finding.Source.Unit != "internal/app" ||
		finding.Source.Component != "app" ||
		finding.Dependency == nil ||
		finding.Dependency.ID != "example.com/app/internal/domain" ||
		finding.Dependency.Kind != "project" ||
		finding.Rule != "app-deps" {
		t.Fatalf("finding subject = %+v", finding)
	}
	if finding.Location == nil || finding.Location.Path != "internal/app/app.go" ||
		finding.Location.Line < 1 {
		t.Fatalf("finding location = %+v", finding.Location)
	}
	if strings.Contains(stdout, root) || strings.Contains(stdout, "accepted") {
		t.Fatalf("JSON exposed unsafe evidence: %s", stdout)
	}
}

func TestCheckTextRendersTheSameResult(t *testing.T) {
	root := checkRepository(t, checkViolationManifest)
	status, stdout, stderr := run(t, "check", root, "--format", "text")
	if status != 1 {
		t.Fatalf("status = %d, want 1; stderr=%s stdout=%s", status, stderr, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	if !strings.HasPrefix(stdout, "check: violation\n") ||
		!strings.Contains(stdout, "summary: units=2 edges=2 violations=1") ||
		!strings.Contains(stdout, "- violation dependency-not-allowed: the dependency is not allowed\n") ||
		!strings.Contains(stdout, "  source: internal/app (app)\n") ||
		!strings.Contains(stdout, "  dependency: example.com/app/internal/domain (project)\n") ||
		!strings.Contains(stdout, "  rule: app-deps\n") {
		t.Fatalf("text output = %s", stdout)
	}
	if strings.Contains(stdout, root) || strings.Contains(stdout, "accepted") {
		t.Fatalf("text exposed unsafe evidence: %s", stdout)
	}
}

func TestCheckExactExternalImportDoesNotApproveSibling(t *testing.T) {
	root := externalCheckRepository(t, checkExternalManifest)
	status, stdout, stderr := run(t, "check", root, "--format", "json")
	if status != 1 {
		t.Fatalf("status = %d, want 1; stderr=%s stdout=%s", status, stderr, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	result := decodeResult(t, stdout)
	if result.Result != "violation" || result.Summary.Units != 1 ||
		result.Summary.Edges != 2 || result.Summary.Violations != 1 {
		t.Fatalf("result = %+v", result)
	}
	if len(result.Findings) != 1 {
		t.Fatalf("findings = %+v", result.Findings)
	}
	finding := result.Findings[0]
	if finding.Code != "dependency-not-allowed" || finding.Dependency == nil ||
		finding.Dependency.ID != "example.com/criteria/sql" ||
		finding.Dependency.Kind != "external" {
		t.Fatalf("finding = %+v", finding)
	}
}

func TestCheckActiveExceptionOverridesExactDenial(t *testing.T) {
	root := checkRepository(t, checkExceptionManifest)
	status, stdout, stderr := run(t, "check", root, "--format", "json")
	if status != 0 {
		t.Fatalf("status = %d, want 0; stderr=%s stdout=%s", status, stderr, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	result := decodeResult(t, stdout)
	if result.Result != "pass" || result.Summary.Violations != 0 ||
		result.Summary.Units != 2 || result.Summary.Edges != 2 {
		t.Fatalf("result = %+v", result)
	}
	if len(result.Findings) != 0 {
		t.Fatalf("findings = %+v", result.Findings)
	}
}

func TestCheckCapabilityAllowsExactFunctionUse(t *testing.T) {
	root := capabilityCheckRepository(t, checkCapabilityManifest)
	status, stdout, stderr := run(t, "check", root, "--format", "json")
	if status != 0 {
		t.Fatalf("status = %d, want 0; stderr=%s stdout=%s", status, stderr, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	result := decodeResult(t, stdout)
	if result.Result != "pass" || result.Summary.Units != 2 || result.Summary.Edges != 1 ||
		result.Summary.Violations != 0 || result.Summary.InvalidPolicy != 0 {
		t.Fatalf("result = %+v", result)
	}
	if len(result.Findings) != 0 {
		t.Fatalf("findings = %+v", result.Findings)
	}
}

func TestCheckCapabilityRejectsUndeclaredFunction(t *testing.T) {
	root := capabilityCheckRepository(t, checkCapabilityManifest)
	writeFile(t, filepath.Join(root, "cmd", "main.go"), `package main

import "example.com/app/internal/app"

func main() { _ = app.Other() }
`)
	status, stdout, stderr := run(t, "check", root, "--format", "json")
	if status != 1 {
		t.Fatalf("status = %d, want 1; stderr=%s stdout=%s", status, stderr, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	result := decodeResult(t, stdout)
	if result.Result != "violation" || result.Summary.Violations != 1 ||
		result.Summary.Units != 2 || result.Summary.Edges != 1 {
		t.Fatalf("result = %+v", result)
	}
	if len(result.Findings) != 1 || result.Findings[0].Code != "dependency-not-allowed" {
		t.Fatalf("findings = %+v, want dependency-not-allowed", result.Findings)
	}
	if !strings.HasPrefix(result.Findings[0].ID, "f1_") {
		t.Fatalf("capability finding has no ID: %+v", result.Findings[0])
	}
}

func TestCheckUndeclaredContextViolationJSON(t *testing.T) {
	root := contextRepository(t, undeclaredContextManifest, "other")
	status, stdout, stderr := run(t, "check", root, "--format", "json")
	if status != 1 {
		t.Fatalf("status = %d, want 1; stderr=%s stdout=%s", status, stderr, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	result := decodeResult(t, stdout)
	if result.Result != "violation" || result.Summary.Violations != 1 ||
		result.Summary.Units != 1 || result.Summary.Edges != 0 {
		t.Fatalf("result = %+v", result)
	}
	if len(result.Findings) != 1 {
		t.Fatalf("findings = %+v", result.Findings)
	}
	finding := result.Findings[0]
	if finding.Code != "undeclared-context" || finding.Context != "other" ||
		finding.Source != nil || finding.Dependency != nil || finding.ID == "" {
		t.Fatalf("finding = %+v", finding)
	}
	if strings.Contains(stdout, root) || strings.Contains(stdout, "accepted") {
		t.Fatalf("JSON exposed unsafe evidence: %s", stdout)
	}
}

func TestConfigCheckInferenceContextPasses(t *testing.T) {
	root := contextRepository(t, inferredContextManifest, "accounts")
	status, stdout, stderr := run(t, "config", "check", root, "--format", "json")
	if status != 0 {
		t.Fatalf("status = %d, want 0; stderr=%s stdout=%s", status, stderr, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	result := decodeResult(t, stdout)
	if result.Result != "pass" || result.Summary.InvalidPolicy != 0 || result.Summary.Incomplete != 0 {
		t.Fatalf("result = %+v, want pass", result)
	}
	report := decodeReport(t, stdout)
	if report.Contexts.Mode != "inferred" ||
		len(report.Contexts.Inferred) != 1 || report.Contexts.Inferred[0] != "accounts" ||
		len(report.Contexts.Observed) != 1 || report.Contexts.Observed[0] != "accounts" ||
		len(report.Contexts.Declared) != 0 || len(report.Contexts.Dormant) != 0 ||
		len(report.Contexts.Undeclared) != 0 {
		t.Fatalf("report contexts = %+v", report.Contexts)
	}
}

func TestConfigCheckDormantContextPasses(t *testing.T) {
	root := contextRepository(t, dormantContextManifest, "accounts")
	status, stdout, stderr := run(t, "config", "check", root, "--format", "json")
	if status != 0 {
		t.Fatalf("status = %d, want 0; stderr=%s stdout=%s", status, stderr, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	report := decodeReport(t, stdout)
	if report.Contexts.Mode != "declared" ||
		len(report.Contexts.Dormant) != 1 || report.Contexts.Dormant[0] != "identity" ||
		len(report.Contexts.Undeclared) != 0 {
		t.Fatalf("report contexts = %+v", report.Contexts)
	}
}

func TestConfigCheckCoverageGapExitsOne(t *testing.T) {
	root := containedRepository(t, unclassifiedCoverageManifest)
	status, stdout, stderr := run(t, "config", "check", root, "--format", "json")
	if status != 1 {
		t.Fatalf("status = %d, want 1; stderr=%s stdout=%s", status, stderr, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	result := decodeResult(t, stdout)
	if result.Result != "invalid-policy" || result.Summary.InvalidPolicy != 1 {
		t.Fatalf("result = %+v, want invalid-policy coverage gap", result)
	}
	if len(result.Findings) != 1 || result.Findings[0].Code != "unclassified-first-party-unit" {
		t.Fatalf("findings = %+v", result.Findings)
	}
	report := decodeReport(t, stdout)
	if report.Coverage.UnclassifiedSourceUnits.Count != 1 ||
		len(report.Coverage.UnclassifiedSourceUnits.Units) != 1 ||
		report.Coverage.UnclassifiedSourceUnits.Units[0] != "internal/app" {
		t.Fatalf("coverage = %+v", report.Coverage.UnclassifiedSourceUnits)
	}
}

func TestConfigCheckBoundsInferenceContextReport(t *testing.T) {
	root := multiContextRepository(t, boundedInferenceContextManifest, "alpha", "beta", "gamma")
	status, stdout, stderr := run(t, "config", "check", root, "--format", "json")
	if status != 0 {
		t.Fatalf("status = %d, want 0; stderr=%s stdout=%s", status, stderr, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	result := decodeResult(t, stdout)
	if result.Result != "pass" || !result.Summary.Truncated {
		t.Fatalf("result = %+v, want pass with truncation", result)
	}
	report := decodeReport(t, stdout)
	contexts := report.Contexts
	if contexts.Mode != "inferred" || contexts.InferredCount != 3 ||
		len(contexts.Inferred) != 1 || contexts.Inferred[0] != "alpha" ||
		contexts.ObservedCount != 3 || len(contexts.Observed) != 1 ||
		contexts.Observed[0] != "alpha" {
		t.Fatalf("context report = %+v", contexts)
	}
	for _, value := range []string{"beta", "gamma"} {
		if strings.Contains(stdout, value) {
			t.Fatalf("bounded context report exposed %q: %s", value, stdout)
		}
	}
}

func TestConfigCheckBoundsDeclaredContextOutput(t *testing.T) {
	root := multiContextRepository(t, boundedDeclaredContextManifest, "alpha", "beta", "gamma")
	status, stdout, stderr := run(t, "config", "check", root, "--format", "json")
	if status != 1 {
		t.Fatalf("status = %d, want 1; stderr=%s stdout=%s", status, stderr, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	result := decodeResult(t, stdout)
	if result.Result != "invalid-policy" || result.Summary.InvalidPolicy != 3 ||
		!result.Summary.Truncated {
		t.Fatalf("result = %+v, want exact three invalid-policy contexts with truncation", result)
	}
	if len(result.Findings) != 1 || result.Findings[0].Code != "undeclared-context" {
		t.Fatalf("findings = %+v, want one retained undeclared-context", result.Findings)
	}
	report := decodeReport(t, stdout)
	contexts := report.Contexts
	if contexts.Mode != "declared" || contexts.DeclaredCount != 1 ||
		contexts.ObservedCount != 3 || contexts.DormantCount != 1 ||
		contexts.UndeclaredCount != 3 ||
		len(contexts.Undeclared) != 1 || contexts.Undeclared[0] != "alpha" {
		t.Fatalf("context report = %+v", contexts)
	}
}

func TestCheckInvalidInvocationIsSafeStatusTwo(t *testing.T) {
	root := checkRepository(t, checkPassManifest)
	for _, args := range [][]string{
		{"check", root, "--format", "/Users/example/secret"},
		{"check", root, "/Users/example/other", "--format", "json"},
		{"check", root, "--unknown=/Users/example/secret"},
	} {
		status, stdout, stderr := run(t, args...)
		if status != 2 {
			t.Fatalf("%v status = %d, want 2; stdout=%s stderr=%s", args, status, stdout, stderr)
		}
		if stdout != "" {
			t.Fatalf("%v stdout = %q, want empty", args, stdout)
		}
		if stderr != "valado: invalid invocation\n" {
			t.Fatalf("%v stderr = %q", args, stderr)
		}
		if strings.Contains(stderr, "/Users/example") {
			t.Fatalf("%v stderr echoed user input: %q", args, stderr)
		}
	}
}

const equivalentManifest = `# Comments and map order do not change semantics.
limits:
  max_findings: 10
components:
  application:
    paths: ["internal/**"]
rules:
  - allow:
      kinds: [standard-library, project, external]
    from: application
    id: application-deps
    kind: standard
apiVersion: "valado.soulcodex.link/v1alpha1"
`

type policyDiffResult struct {
	APIVersion string `json:"apiVersion"`
	Kind       string `json:"kind"`
	Result     string `json:"result"`
	Equivalent *bool  `json:"equivalent"`
	Base       *struct {
		PolicyHash string `json:"policyHash"`
	} `json:"base"`
	Candidate *struct {
		PolicyHash string `json:"policyHash"`
	} `json:"candidate"`
	Summary struct {
		Changes   int  `json:"changes"`
		Truncated bool `json:"truncated"`
	} `json:"summary"`
	Changes []struct {
		Action   string `json:"action"`
		Entity   string `json:"entity"`
		Identity string `json:"identity"`
	} `json:"changes"`
	Findings []struct {
		Side    string `json:"side"`
		State   string `json:"state"`
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"findings"`
}

func decodePolicyDiff(t *testing.T, output string) policyDiffResult {
	t.Helper()
	var result policyDiffResult
	if err := json.Unmarshal([]byte(output), &result); err != nil {
		t.Fatalf("decode policy diff JSON: %v\n%s", err, output)
	}
	return result
}

func TestPolicyDiffEquivalentJSONIsACompletedPass(t *testing.T) {
	base := containedRepository(t, validManifest)
	candidate := containedRepository(t, equivalentManifest)
	status, stdout, stderr := run(t, "policy", "diff", base, candidate, "--format", "json")
	if status != 0 {
		t.Fatalf("status = %d, want 0; stderr=%s stdout=%s", status, stderr, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	result := decodePolicyDiff(t, stdout)
	if result.APIVersion != "valado.soulcodex.link/v1alpha1" ||
		result.Kind != "PolicyDiffResult" || result.Result != "pass" {
		t.Fatalf("result envelope = %+v", result)
	}
	if result.Equivalent == nil || !*result.Equivalent {
		t.Fatalf("equivalent = %v, want true", result.Equivalent)
	}
	if result.Base == nil || len(result.Base.PolicyHash) != 64 ||
		result.Candidate == nil || len(result.Candidate.PolicyHash) != 64 {
		t.Fatalf("policy hashes = %+v / %+v", result.Base, result.Candidate)
	}
	if result.Base.PolicyHash != result.Candidate.PolicyHash {
		t.Fatalf("equivalent policies have different hashes: %s != %s",
			result.Base.PolicyHash, result.Candidate.PolicyHash)
	}
	if result.Summary.Changes != 0 || result.Summary.Truncated {
		t.Fatalf("summary = %+v, want no changes", result.Summary)
	}
	if result.Changes == nil || len(result.Changes) != 0 {
		t.Fatalf("changes = %+v, want an empty array", result.Changes)
	}
	if result.Findings == nil || len(result.Findings) != 0 {
		t.Fatalf("findings = %+v, want an empty array", result.Findings)
	}
	if !strings.Contains(stdout, `"changes":[]`) || !strings.Contains(stdout, `"findings":[]`) {
		t.Fatalf("JSON lacks empty arrays: %s", stdout)
	}
	if strings.Contains(stdout, base) || strings.Contains(stdout, candidate) {
		t.Fatalf("JSON exposed an absolute repository root: %s", stdout)
	}
}

func TestPolicyDiffNonEquivalentExitsZeroAndReportsChanges(t *testing.T) {
	base := containedRepository(t, validManifest)
	candidate := containedRepository(t, strings.Replace(validManifest, "max_findings: 10", "max_findings: 11", 1))
	status, stdout, stderr := run(t, "policy", "diff", base, candidate, "--format", "json")
	if status != 0 {
		t.Fatalf("status = %d, want 0; stderr=%s stdout=%s", status, stderr, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	result := decodePolicyDiff(t, stdout)
	if result.Result != "pass" || result.Equivalent == nil || *result.Equivalent {
		t.Fatalf("result = %+v, want completed non-equivalence", result)
	}
	if result.Base.PolicyHash == result.Candidate.PolicyHash {
		t.Fatal("different policies produced the same hash")
	}
	if result.Summary.Changes != 1 || result.Summary.Truncated {
		t.Fatalf("summary = %+v, want one exact change", result.Summary)
	}
	if len(result.Changes) != 1 || result.Changes[0].Action != "changed" ||
		result.Changes[0].Entity != "limits" || result.Changes[0].Identity != "limits" {
		t.Fatalf("changes = %+v, want one changed limits entity", result.Changes)
	}
	for _, forbidden := range []string{"sourceUnit", "targetUnit", "accepted", "tightening", "broadening"} {
		if strings.Contains(stdout, forbidden) {
			t.Fatalf("JSON contains forbidden field %q: %s", forbidden, stdout)
		}
	}
	if strings.Contains(stdout, base) || strings.Contains(stdout, candidate) {
		t.Fatalf("JSON exposed an absolute repository root: %s", stdout)
	}
}

func TestPolicyDiffInvalidAndIncompleteSidesExitOne(t *testing.T) {
	valid := containedRepository(t, validManifest)
	invalid := containedRepository(t, absoluteSelectorManifest)
	incomplete := t.TempDir()
	writeFile(t, filepath.Join(incomplete, "valado.yaml"), validManifest)

	tests := []struct {
		name      string
		base      string
		candidate string
		result    string
		side      string
	}{
		{name: "invalid candidate", base: valid, candidate: invalid, result: "invalid-policy", side: "candidate"},
		{name: "incomplete candidate", base: valid, candidate: incomplete, result: "incomplete", side: "candidate"},
		{name: "invalid precedence", base: invalid, candidate: incomplete, result: "invalid-policy", side: "base"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			status, stdout, stderr := run(t, "policy", "diff", test.base, test.candidate, "--format", "json")
			if status != 1 {
				t.Fatalf("status = %d, want 1; stderr=%s stdout=%s", status, stderr, stdout)
			}
			if stderr != "" {
				t.Fatalf("stderr = %q, want empty", stderr)
			}
			result := decodePolicyDiff(t, stdout)
			if result.Result != test.result || result.Kind != "PolicyDiffResult" {
				t.Fatalf("result = %+v, want %s", result, test.result)
			}
			if result.Equivalent != nil {
				t.Fatalf("non-pass result claimed equivalence: %v", *result.Equivalent)
			}
			if result.Summary.Changes != 0 || result.Summary.Truncated || len(result.Changes) != 0 {
				t.Fatalf("non-pass result fabricated comparison data: %+v %+v", result.Summary, result.Changes)
			}
			if len(result.Findings) == 0 || result.Findings[0].Side != test.side {
				t.Fatalf("findings = %+v, want side %s", result.Findings, test.side)
			}
			if strings.Contains(stdout, test.base) || strings.Contains(stdout, test.candidate) {
				t.Fatalf("JSON exposed an absolute repository root: %s", stdout)
			}
			if strings.Contains(stdout, "/absolute/private/root") {
				t.Fatalf("JSON echoed raw policy text: %s", stdout)
			}
		})
	}
}

func TestPolicyDiffInvalidInvocationIsSafeStatusTwo(t *testing.T) {
	root := t.TempDir()
	for _, args := range [][]string{
		{"policy", "diff"},
		{"policy", "diff", root},
		{"policy", "diff", root, root, root},
		{"policy", "diff", "", root},
		{"policy", "diff", root, root, "--format", "yaml"},
		{"policy", "diff", root, root, "--unknown=/Users/example/secret"},
	} {
		status, stdout, stderr := run(t, args...)
		if status != 2 {
			t.Fatalf("%v status = %d, want 2; stdout=%s stderr=%s", args, status, stdout, stderr)
		}
		if stdout != "" {
			t.Fatalf("%v stdout = %q, want empty", args, stdout)
		}
		if stderr != "valado: invalid invocation\n" {
			t.Fatalf("%v stderr = %q, want safe invocation error", args, stderr)
		}
		if strings.Contains(stderr, "/Users/example") {
			t.Fatalf("%v stderr echoed user input: %q", args, stderr)
		}
	}
}

func TestPolicyDiffUsesDistinctContainedConfigOverrides(t *testing.T) {
	base := containedRepository(t, absoluteSelectorManifest)
	candidate := containedRepository(t, absoluteSelectorManifest)
	writeFile(t, filepath.Join(base, "policies", "base.yaml"), validManifest)
	writeFile(t, filepath.Join(candidate, "policies", "candidate.yaml"),
		strings.Replace(validManifest, "max_findings: 10", "max_findings: 11", 1))
	status, stdout, stderr := run(
		t,
		"policy", "diff", base, candidate,
		"--base-config", "policies/base.yaml",
		"--candidate-config", "policies/candidate.yaml",
		"--format", "json",
	)
	if status != 0 {
		t.Fatalf("status = %d, want 0; stderr=%s stdout=%s", status, stderr, stdout)
	}
	result := decodePolicyDiff(t, stdout)
	if result.Result != "pass" || result.Equivalent == nil || *result.Equivalent {
		t.Fatalf("result = %+v, want completed non-equivalence", result)
	}
	if len(result.Changes) != 1 || result.Changes[0].Entity != "limits" {
		t.Fatalf("changes = %+v, want the override-derived limits change", result.Changes)
	}
}

func TestPolicyDiffRejectsEscapingAndSymlinkConfigs(t *testing.T) {
	base := containedRepository(t, validManifest)
	candidate := containedRepository(t, validManifest)
	outside := t.TempDir()
	outsideConfig := filepath.Join(outside, "outside.yaml")
	writeFile(t, outsideConfig, validManifest)
	relative, err := filepath.Rel(base, outsideConfig)
	if err != nil {
		t.Fatalf("Rel: %v", err)
	}
	symlink := filepath.Join(base, "linked.yaml")
	if err := os.Symlink(outsideConfig, symlink); err != nil {
		t.Fatalf("Symlink: %v", err)
	}

	for _, config := range []string{relative, "linked.yaml"} {
		status, stdout, stderr := run(
			t,
			"policy", "diff", base, candidate,
			"--base-config", config,
			"--format", "json",
		)
		if status != 1 {
			t.Fatalf("%s status = %d, want 1; stderr=%s stdout=%s", config, status, stderr, stdout)
		}
		if stderr != "" {
			t.Fatalf("%s stderr = %q, want empty", config, stderr)
		}
		result := decodePolicyDiff(t, stdout)
		if result.Result != "incomplete" {
			t.Fatalf("%s result = %+v, want incomplete", config, result)
		}
		if len(result.Findings) == 0 || result.Findings[0].Code != "config-outside-root" {
			t.Fatalf("%s findings = %+v, want config-outside-root", config, result.Findings)
		}
		if strings.Contains(stdout, outside) || strings.Contains(stdout, base) {
			t.Fatalf("%s JSON exposed an absolute path: %s", config, stdout)
		}
	}
}

func TestPolicyDiffDoesNotInvokeGitForExplicitRoots(t *testing.T) {
	base := containedRepository(t, validManifest)
	candidate := containedRepository(t, validManifest)
	bin := t.TempDir()
	marker := filepath.Join(t.TempDir(), "git-invoked")
	script := filepath.Join(bin, "git")
	if err := os.WriteFile(script, []byte("#!/bin/sh\nprintf invoked > \"$VALADO_GIT_MARKER\"\nexit 1\n"), 0o700); err != nil {
		t.Fatalf("write fake git: %v", err)
	}
	t.Setenv("VALADO_GIT_MARKER", marker)
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	status, stdout, stderr := run(t, "policy", "diff", base, candidate, "--format", "json")
	if status != 0 {
		t.Fatalf("status = %d, want 0; stderr=%s stdout=%s", status, stderr, stdout)
	}
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatalf("explicit-root policy diff invoked Git: marker err=%v", err)
	}
}

func TestPolicyDiffTextRendersTypedSemantics(t *testing.T) {
	base := containedRepository(t, validManifest)
	candidate := containedRepository(t, strings.Replace(validManifest, "max_findings: 10", "max_findings: 11", 1))
	status, stdout, stderr := run(t, "policy", "diff", base, candidate)
	if status != 0 {
		t.Fatalf("status = %d, want 0; stderr=%s stdout=%s", status, stderr, stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	if !strings.HasPrefix(stdout, "policy diff: pass\n") ||
		!strings.Contains(stdout, "equivalent: false\n") ||
		!strings.Contains(stdout, "summary: changes=1 truncated=false\n") ||
		!strings.Contains(stdout, "- changed limits limits\n") ||
		!strings.Contains(stdout, "findings: none\n") {
		t.Fatalf("text output = %s", stdout)
	}
	if strings.Contains(stdout, base) || strings.Contains(stdout, candidate) {
		t.Fatalf("text exposed an absolute repository root: %s", stdout)
	}
}
