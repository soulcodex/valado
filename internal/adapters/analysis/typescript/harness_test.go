package typescript

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	adaptercollector "github.com/soulcodex/valado/internal/adapters/analysis/collector"
	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

type wireFrame struct {
	Sequence int
	Kind     string
	Payload  map[string]any
}

type repository struct {
	root   string
	main   []byte
	dep    []byte
	config []byte
	spans  map[string]uint64
}

func helperExecutable(t *testing.T) string {
	t.Helper()
	binary := filepath.Join(t.TempDir(), "valado-typescript-collector")
	cmd := exec.CommandContext(context.Background(), "go", "build", "-o", binary, "./testdata/collector")
	cmd.Env = append(os.Environ(), "GOTOOLCHAIN=local", "GOPROXY=off", "GOSUMDB=off")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build helper collector: %v\n%s", err, output)
	}
	return binary
}

func writeFrames(t *testing.T, executable string, frames []wireFrame) {
	t.Helper()
	path := filepath.Join(filepath.Dir(executable), "frames.ndjson")
	if err := os.WriteFile(path, []byte(encodeFrames(t, frames)), 0o600); err != nil {
		t.Fatalf("write frames: %v", err)
	}
}

func encodeFrames(t *testing.T, frames []wireFrame) string {
	t.Helper()
	var encoded strings.Builder
	for _, frame := range frames {
		payload, err := json.Marshal(frame.Payload)
		if err != nil {
			t.Fatalf("encode payload: %v", err)
		}
		fmt.Fprintf(&encoded, "{\"sequence\":%d,\"kind\":%q,\"payload\":%s}\n", frame.Sequence, frame.Kind, payload)
	}
	return encoded.String()
}

func newSyntheticAdapter(t *testing.T, executable, lock, buildID string) *Adapter {
	t.Helper()
	digest, err := adaptercollector.RegularFileSHA256(context.Background(), executable)
	if err != nil {
		t.Fatalf("hash helper executable: %v", err)
	}
	target, err := hostTargetForCurrentHost()
	if err != nil {
		t.Fatalf("host target: %v", err)
	}
	return &Adapter{
		admission: profileAdmission{
			executable:       executable,
			executableSHA256: digest,
			lockSHA256:       lock,
			buildID:          buildID,
			target:           target,
		},
		projects: []string{"tsconfig.json"},
	}
}

func newRepository(t *testing.T) repository {
	t.Helper()
	root := t.TempDir()
	main := []byte("import a from \"./dep.js\"; import d from \"./dep.js\";\n" +
		"import b from \"@scope/pkg\";\n" +
		"import c from \"node:fs\";\n")
	dep := []byte("export const dep = 1;\n")
	config := []byte("{\"compilerOptions\":{\"module\":\"node16\",\"moduleResolution\":\"node16\"},\"include\":[\"src/**/*.ts\"]}\n")
	writeFile(t, filepath.Join(root, "src", "main.ts"), main)
	writeFile(t, filepath.Join(root, "src", "dep.ts"), dep)
	writeFile(t, filepath.Join(root, "tsconfig.json"), config)
	first := uint64(strings.Index(string(main), "\"./dep.js\""))
	second := uint64(strings.Index(string(main)[first+1:], "\"./dep.js\"")) + first + 1
	return repository{
		root: root, main: main, dep: dep, config: config,
		spans: map[string]uint64{"first": first, "second": second},
	}
}

func writeFile(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("create directory: %v", err)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatalf("write file: %v", err)
	}
}

func digest(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func currentTarget(t *testing.T) map[string]any {
	t.Helper()
	target, err := hostTargetForCurrentHost()
	if err != nil {
		t.Fatalf("host target: %v", err)
	}
	return map[string]any{"os": target.OS, "arch": target.Arch}
}

func sampleFrames(t *testing.T, repo repository, lock, buildID string) []wireFrame {
	t.Helper()
	const (
		mainPath  = "src/main.ts"
		depPath   = "src/dep.ts"
		contextID = "tsconfig.json"
	)
	offset := func(value string) uint64 { return uint64(strings.Index(string(repo.main), value)) }
	project := map[string]any{"kind": "project", "unit": depPath, "lexicalPath": depPath, "realPath": depPath}
	occurrences := []map[string]any{
		{
			"source": mainPath, "span": map[string]any{"start": repo.spans["first"], "end": repo.spans["first"] + 10},
			"raw": "\"./dep.js\"", "specifier": "./dep.js", "form": "static-import",
			"typeOnly": false, "line": 1, "column": repo.spans["first"] + 1, "target": project,
		},
		{
			"source": mainPath, "span": map[string]any{"start": repo.spans["second"], "end": repo.spans["second"] + 10},
			"raw": "\"./dep.js\"", "specifier": "./dep.js", "form": "static-import",
			"typeOnly": false, "line": 1, "column": repo.spans["second"] + 1, "target": project,
		},
		{
			"source": mainPath, "span": map[string]any{"start": offset("\"@scope/pkg\""), "end": offset("\"@scope/pkg\"") + 12},
			"raw": "\"@scope/pkg\"", "specifier": "@scope/pkg", "form": "static-import",
			"typeOnly": false, "line": 2, "column": 15,
			"target": map[string]any{
				"kind": "external", "identity": "@scope/pkg", "lexicalPath": "node_modules/@scope/pkg/index.js",
				"realPath": "node_modules/@scope/pkg/index.js",
			},
		},
		{
			"source": mainPath, "span": map[string]any{"start": offset("\"node:fs\""), "end": offset("\"node:fs\"") + 9},
			"raw": "\"node:fs\"", "specifier": "node:fs", "form": "static-import",
			"typeOnly": false, "line": 3, "column": 15,
			"target": map[string]any{"kind": "standard-library", "identity": "node/fs"},
		},
	}
	frames := make([]wireFrame, 0, 12)
	appendFrame := func(kind string, payload map[string]any) {
		frames = append(frames, wireFrame{Sequence: len(frames), Kind: kind, Payload: payload})
	}
	appendFrame("start", map[string]any{
		"schema": protocolName, "profile": profileName, "buildID": buildID, "lockSHA256": lock,
		"target": currentTarget(t), "projects": []string{"tsconfig.json"},
		"requiredSources": 2, "contextCount": 1,
	})
	appendFrame("context", map[string]any{
		"id": contextID, "references": []string{}, "module": "node16", "preset": "node16",
		"importConditions": []string{"types", "node", "import"}, "requireConditions": []string{"types", "node", "require"},
	})
	appendFrame("input", map[string]any{
		"path": contextID, "role": "config", "state": "file", "sha256": digest(repo.config),
	})
	appendFrame("input", map[string]any{
		"path": ".", "role": "source-directory", "state": "directory",
		"entries": []map[string]any{
			{"name": "src", "type": "directory"}, {"name": "tsconfig.json", "type": "file"},
		},
	})
	appendFrame("input", map[string]any{
		"path": "src", "role": "source-directory", "state": "directory",
		"entries": []map[string]any{{"name": "dep.ts", "type": "file"}, {"name": "main.ts", "type": "file"}},
	})
	appendFrame("source", map[string]any{
		"path": depPath, "sha256": digest(repo.dep), "media": "script", "contexts": []string{contextID},
		"parseGoal": "unambiguous", "format": "module",
	})
	appendFrame("source", map[string]any{
		"path": mainPath, "sha256": digest(repo.main), "media": "script", "contexts": []string{contextID},
		"parseGoal": "unambiguous", "format": "module",
	})
	for _, payload := range occurrences {
		appendFrame("occurrence", payload)
	}
	appendFrame("end", map[string]any{
		"requiredSources": 2, "completedSources": 2, "contexts": 1, "inputs": 3,
		"sources": 2, "occurrences": len(occurrences), "diagnostics": 0,
	})
	return frames
}

func inputFrame(t *testing.T, frames []wireFrame, path string) *wireFrame {
	t.Helper()
	for index := range frames {
		if frames[index].Kind == "input" && frames[index].Payload["path"] == path {
			return &frames[index]
		}
	}
	t.Fatalf("no input frame for %q", path)
	return nil
}

func analysisRequest(t *testing.T, root string) domainanalysis.AnalysisRequest {
	t.Helper()
	target, err := domainpolicy.NewRepositoryTarget(root, filepath.Join(root, "valado.yaml"), "valado.yaml")
	if err != nil {
		t.Fatalf("new repository target: %v", err)
	}
	request, err := domainanalysis.NewAnalysisRequest(target, policyHash(t), nil)
	if err != nil {
		t.Fatalf("new analysis request: %v", err)
	}
	return request
}

func policyHash(t *testing.T) domainpolicy.PolicyHash {
	t.Helper()
	selector, err := domainpolicy.ParseSelector("src/**")
	if err != nil {
		t.Fatalf("parse selector: %v", err)
	}
	name, err := domainpolicy.NewComponentName("source")
	if err != nil {
		t.Fatalf("component name: %v", err)
	}
	component, err := domainpolicy.NewPathComponent(name, []domainpolicy.Selector{selector})
	if err != nil {
		t.Fatalf("path component: %v", err)
	}
	limits, err := domainpolicy.NewLimits(100)
	if err != nil {
		t.Fatalf("limits: %v", err)
	}
	plan, err := domainpolicy.NewPolicyPlan(domainpolicy.PolicyPlanInput{Components: []domainpolicy.Component{component}, Limits: limits})
	if err != nil {
		t.Fatalf("policy plan: %v", err)
	}
	return plan.Hash()
}
