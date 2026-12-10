package typescript

import (
	"path/filepath"
	"strings"
	"testing"
)

func renumber(frames []wireFrame) []wireFrame {
	for index := range frames {
		frames[index].Sequence = index
	}
	return frames
}

func withMissingProbe(t *testing.T, frames []wireFrame) []wireFrame {
	t.Helper()
	probe := wireFrame{Kind: "input", Payload: map[string]any{
		"path": "src/package.json", "role": "resolution-probe", "state": "missing",
	}}
	withProbe := append([]wireFrame(nil), frames[:3]...)
	withProbe = append(withProbe, probe)
	withProbe = append(withProbe, frames[3:]...)
	withProbe = renumber(withProbe)
	withProbe[len(withProbe)-1].Payload["inputs"] = 4
	return withProbe
}

func TestAnalyzeRechecksObservedSourcesAndInputs(t *testing.T) {
	lock := strings.Repeat("a", 64)
	buildID := "valado-typescript-collector/0.1.0"
	cases := []struct {
		name   string
		frames func(t *testing.T, repo repository, lock, buildID string) []wireFrame
		drift  func(t *testing.T, repo repository)
	}{
		{
			name: "changed-source",
			frames: func(t *testing.T, repo repository, lock, buildID string) []wireFrame {
				return sampleFrames(t, repo, lock, buildID)
			},
			drift: func(t *testing.T, repo repository) {
				writeFile(t, filepath.Join(repo.root, "src", "main.ts"), []byte("export const changed = true;\n"))
			},
		},
		{
			name: "source-addition",
			frames: func(t *testing.T, repo repository, lock, buildID string) []wireFrame {
				return sampleFrames(t, repo, lock, buildID)
			},
			drift: func(t *testing.T, repo repository) {
				writeFile(t, filepath.Join(repo.root, "src", "extra.ts"), []byte("export const extra = 1;\n"))
			},
		},
		{
			name: "changed-config",
			frames: func(t *testing.T, repo repository, lock, buildID string) []wireFrame {
				return sampleFrames(t, repo, lock, buildID)
			},
			drift: func(t *testing.T, repo repository) {
				writeFile(t, filepath.Join(repo.root, "tsconfig.json"), []byte("{\"compilerOptions\":{}}\n"))
			},
		},
		{
			name: "manifest-addition",
			frames: func(t *testing.T, repo repository, lock, buildID string) []wireFrame {
				return withMissingProbe(t, sampleFrames(t, repo, lock, buildID))
			},
			drift: func(t *testing.T, repo repository) {
				writeFile(t, filepath.Join(repo.root, "src", "package.json"), []byte("{\"type\":\"module\"}\n"))
			},
		},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			repo := newRepository(t)
			executable := helperExecutable(t)
			writeFrames(t, executable, test.frames(t, repo, lock, buildID))
			test.drift(t, repo)
			sink, err := analyzeRaw(t, executable, lock, buildID, repo.root)
			if err == nil {
				t.Fatal("Analyze accepted drifted observation evidence")
			}
			if sink.ended() {
				t.Fatal("Analyze emitted a canonical end after drift")
			}
		})
	}
}

func TestAnalyzeRejectsProjectTargetOutsideDeclaredSources(t *testing.T) {
	repo := newRepository(t)
	executable := helperExecutable(t)
	lock := strings.Repeat("a", 64)
	buildID := "valado-typescript-collector/0.1.0"
	frames := sampleFrames(t, repo, lock, buildID)
	occurrence := 0
	for occurrence < len(frames) && frames[occurrence].Kind != "occurrence" {
		occurrence++
	}
	target, ok := frames[occurrence].Payload["target"].(map[string]any)
	if !ok {
		t.Fatal("sample occurrence has no target object")
	}
	target["unit"] = "src/undeclared.ts"
	target["lexicalPath"] = "src/undeclared.ts"
	target["realPath"] = "src/undeclared.ts"
	writeFrames(t, executable, frames)
	if _, err := analyzeRaw(t, executable, lock, buildID, repo.root); err == nil {
		t.Fatal("Analyze accepted an undeclared project target")
	}
}
