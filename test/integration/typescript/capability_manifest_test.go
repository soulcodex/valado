//go:build integration

package typescript_test

import (
	"strings"
	"testing"
)

func TestProductMixedManifestChecksBothAdaptersWithSharedHash(t *testing.T) {
	family := prepareDevFamily(t)
	environment := productEnvironment(t, family.xdg)
	root := mixedRepository(t, mixedGoCapabilityManifest)

	tsConfig := verifyConfigCheck(t, environment, root, "typescript")
	if tsConfig.Result != "pass" || tsConfig.Summary.Units != 3 ||
		tsConfig.Summary.Edges != 1 || tsConfig.Summary.InvalidPolicy != 0 ||
		tsConfig.Summary.Incomplete != 0 || len(tsConfig.Findings) != 0 {
		t.Fatalf("TypeScript config result = %+v", tsConfig)
	}
	if tsConfig.Report == nil || len(tsConfig.Report.Components) != 3 {
		t.Fatalf("TypeScript config report = %+v", tsConfig.Report)
	}
	selected := ""
	for _, component := range tsConfig.Report.Components {
		if component.Name == "frontend" {
			selected = component.SelectedRule
		}
	}
	if selected != "frontend-deps" {
		t.Fatalf("TypeScript frontend selected rule = %q, want frontend-deps", selected)
	}
	tsCheck := verifyCheckPass(t, environment, root, "typescript")
	if tsCheck.Result != "pass" || tsCheck.Summary.Units != 3 ||
		tsCheck.Summary.Edges != 1 || tsCheck.Summary.Violations != 0 {
		t.Fatalf("TypeScript check result = %+v", tsCheck)
	}

	goConfig := verifyConfigCheck(t, environment, root, "go")
	if goConfig.Result != "pass" || goConfig.Summary.Units != 1 ||
		goConfig.Summary.InvalidPolicy != 0 || goConfig.Summary.Incomplete != 0 {
		t.Fatalf("Go config result = %+v", goConfig)
	}
	goCheck := verifyCheckPass(t, environment, root, "go")
	if goCheck.Result != "pass" || goCheck.Summary.Units != 1 || goCheck.Summary.Edges != 0 {
		t.Fatalf("Go check result = %+v", goCheck)
	}
	if len(tsConfig.PolicyHash) != 64 ||
		tsConfig.PolicyHash != goConfig.PolicyHash ||
		tsCheck.PolicyHash != goConfig.PolicyHash ||
		goCheck.PolicyHash != goConfig.PolicyHash {
		t.Fatalf("policy hashes differ: ts=%s go_config=%s ts_check=%s go_check=%s",
			tsConfig.PolicyHash, goConfig.PolicyHash, tsCheck.PolicyHash, goCheck.PolicyHash)
	}

	missing := strings.Replace(mixedGoCapabilityManifest, "functions: [Run]", "functions: [Missing]", 1)
	writeProductFile(t, root, "valado.yaml", missing)
	tsMissing := verifyConfigCheck(t, environment, root, "typescript")
	if tsMissing.Result != "pass" || tsMissing.Report == nil {
		t.Fatalf("dormant missing Go member TS config = %+v", tsMissing)
	}
	if tsMissing.PolicyHash == tsConfig.PolicyHash || len(tsMissing.PolicyHash) != 64 {
		t.Fatalf("missing-member policy hash = %q", tsMissing.PolicyHash)
	}
	tsMissingCheck := verifyCheckPass(t, environment, root, "typescript")
	if tsMissingCheck.Result != "pass" || tsMissingCheck.PolicyHash != tsMissing.PolicyHash {
		t.Fatalf("dormant missing Go member TS check = %+v", tsMissingCheck)
	}

	status, stdout, stderr := runProduct(t, environment,
		"config", "check", root, "--adapter", "go", "--format", "json")
	if status != 1 || stderr != "" {
		t.Fatalf("missing Go member status=%d stderr=%q stdout=%s", status, stderr, stdout)
	}
	goMissing := verifyConfigCheckWithStatus(t, stdout)
	if goMissing.Result != "invalid-policy" || len(goMissing.Findings) != 1 ||
		goMissing.Findings[0].Code != "capability-function-missing" {
		t.Fatalf("Go missing member result = %+v", goMissing)
	}
	if goMissing.PolicyHash != tsMissing.PolicyHash {
		t.Fatalf("missing-member hashes differ: go=%s ts=%s",
			goMissing.PolicyHash, tsMissing.PolicyHash)
	}
}

func TestProductMixedManifestForbiddenImportRepairAndExplain(t *testing.T) {
	family := prepareDevFamily(t)
	environment := productEnvironment(t, family.xdg)
	root := mixedRepository(t, mixedGoCapabilityManifest)
	if result := verifyCheckPass(t, environment, root, "typescript"); result.Result != "pass" {
		t.Fatalf("baseline result = %+v", result)
	}

	writeProductFile(t, root, "frontend/src/main.ts", mixedMainDenied)
	status, stdout, stderr := runProduct(t, environment,
		"check", root, "--adapter", "typescript", "--format", "json")
	if status != 1 || stderr != "" {
		t.Fatalf("denied status=%d stderr=%q stdout=%s", status, stderr, stdout)
	}
	denied := decodeProductResult(t, stdout)
	if denied.Result != "violation" || denied.Summary.Units != 3 ||
		denied.Summary.Edges != 2 || denied.Summary.Violations != 1 ||
		denied.Summary.InvalidPolicy != 0 || len(denied.Findings) != 1 {
		t.Fatalf("denied result = %+v", denied)
	}
	finding := denied.Findings[0]
	if finding.Code != "dependency-not-allowed" || finding.Rule != "frontend-deps" ||
		finding.Source == nil || finding.Source.Unit != "frontend/src/main.ts" ||
		finding.Dependency == nil || finding.Dependency.ID != "frontend/src/forbidden.ts" ||
		finding.Location == nil || finding.Location.Line != 2 {
		t.Fatalf("denied finding = %+v", finding)
	}
	status, stdout, stderr = runProduct(t, environment,
		"explain", finding.ID, root, "--adapter", "typescript", "--format", "json")
	if status != 1 || stderr != "" {
		t.Fatalf("explain status=%d stderr=%q stdout=%s", status, stderr, stdout)
	}
	explained := decodeProductResult(t, stdout)
	if explained.Result != "violation" || len(explained.Findings) != 1 ||
		explained.Findings[0].ID != finding.ID || explained.Explanation == nil ||
		explained.Explanation.Decision == nil ||
		explained.Explanation.Decision.Verdict != "denied" {
		t.Fatalf("explained result = %+v", explained)
	}

	writeProductFile(t, root, "frontend/src/main.ts", mixedMainAllowed)
	if repaired := verifyCheckPass(t, environment, root, "typescript"); repaired.Result != "pass" {
		t.Fatalf("repaired result = %+v", repaired)
	}
}

func TestProductActiveTypeScriptCapabilityRuleRefuses(t *testing.T) {
	family := prepareDevFamily(t)
	environment := productEnvironment(t, family.xdg)
	root := mixedRepository(t, mixedActiveCapabilityManifest)

	status, stdout, stderr := runProduct(t, environment,
		"config", "check", root, "--adapter", "typescript", "--format", "json")
	if status != 1 || stderr != "" {
		t.Fatalf("config status=%d stderr=%q stdout=%s", status, stderr, stdout)
	}
	configResult := verifyConfigCheckWithStatus(t, stdout)
	if configResult.Result != "invalid-policy" || len(configResult.Findings) != 1 ||
		configResult.Findings[0].Code != "adapter-capability-unavailable" ||
		configResult.Summary.InvalidPolicy != 1 {
		t.Fatalf("active config result = %+v", configResult)
	}

	status, stdout, stderr = runProduct(t, environment,
		"check", root, "--adapter", "typescript", "--format", "json")
	if status != 1 || stderr != "" {
		t.Fatalf("check status=%d stderr=%q stdout=%s", status, stderr, stdout)
	}
	checkResult := decodeProductResult(t, stdout)
	if checkResult.Result != "invalid-policy" || len(checkResult.Findings) != 1 ||
		checkResult.Findings[0].Code != "adapter-capability-unavailable" ||
		checkResult.Summary.InvalidPolicy != 1 || checkResult.Summary.Violations != 0 {
		t.Fatalf("active check result = %+v", checkResult)
	}

	status, stdout, stderr = runProduct(t, environment,
		"explain", "f1_"+strings.Repeat("0", 64), root,
		"--adapter", "typescript", "--format", "json")
	if status != 1 || stderr != "" {
		t.Fatalf("explain status=%d stderr=%q stdout=%s", status, stderr, stdout)
	}
	explained := decodeProductResult(t, stdout)
	if explained.Result != "invalid-policy" || len(explained.Findings) != 1 ||
		explained.Findings[0].Code != "adapter-capability-unavailable" ||
		explained.Explanation != nil {
		t.Fatalf("active explain result = %+v", explained)
	}
}
