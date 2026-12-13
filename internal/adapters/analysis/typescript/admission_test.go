package typescript

import (
	"context"
	"strings"
	"testing"
)

func TestAnalyzeRejectsIncompleteOrInconsistentSourceAdmission(t *testing.T) {
	lock := strings.Repeat("a", 64)
	buildID := "valado-typescript-collector/0.1.0"
	cases := map[string]func(t *testing.T, frames []wireFrame) []wireFrame{
		"diagnostic-free-incomplete": func(t *testing.T, frames []wireFrame) []wireFrame {
			frames[0].Payload["requiredSources"] = 3
			frames[len(frames)-1].Payload["requiredSources"] = 3
			return frames
		},
		"completed-exceeds-required": func(t *testing.T, frames []wireFrame) []wireFrame {
			frames[0].Payload["requiredSources"] = 1
			frames[len(frames)-1].Payload["requiredSources"] = 1
			return frames
		},
		"unrelated-diagnostic-incomplete": func(t *testing.T, frames []wireFrame) []wireFrame {
			frames[0].Payload["requiredSources"] = 3
			end := &frames[len(frames)-1]
			end.Payload["requiredSources"] = 3
			end.Payload["diagnostics"] = 1
			diagnostic := wireFrame{Kind: "diagnostic", Payload: map[string]any{
				"code": "conflicting-context", "path": "src/main.ts", "line": 1, "column": 1,
			}}
			frames = append(frames[:len(frames)-1], diagnostic, *end)
			return renumber(frames)
		},
		"duplicate-start": func(t *testing.T, frames []wireFrame) []wireFrame {
			duplicated := append([]wireFrame{frames[0]}, frames...)
			return renumber(duplicated)
		},
		"project-unit-real-mismatch": func(t *testing.T, frames []wireFrame) []wireFrame {
			occurrence := sampleOccurrence(frames)
			target, ok := occurrence.Payload["target"].(map[string]any)
			if !ok {
				t.Fatal("sample occurrence has no target")
			}
			target["realPath"] = "src/other.ts"
			return frames
		},
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			repo := newRepository(t)
			executable := helperExecutable(t)
			writeFrames(t, executable, mutate(t, sampleFrames(t, repo, lock, buildID)))
			sink, err := analyzeRaw(t, executable, lock, buildID, repo.root)
			if err == nil {
				t.Fatal("Analyze accepted inconsistent source admission")
			}
			if sink.ended() {
				t.Fatal("Analyze emitted a canonical end after inconsistent admission")
			}
		})
	}
}

func TestAnalyzeAcceptsDiagnosedMissingRequiredSource(t *testing.T) {
	repo := newRepository(t)
	executable := helperExecutable(t)
	lock := strings.Repeat("a", 64)
	buildID := "valado-typescript-collector/0.1.0"
	frames := sampleFrames(t, repo, lock, buildID)
	frames[0].Payload["requiredSources"] = 3
	end := &frames[len(frames)-1]
	end.Payload["requiredSources"] = 3
	end.Payload["diagnostics"] = 1
	diagnostic := wireFrame{Kind: "diagnostic", Payload: map[string]any{
		"code": "missing-required-source", "path": "src/missing.ts",
	}}
	frames = append(frames[:len(frames)-1], diagnostic, *end)
	frames = renumber(frames)
	writeFrames(t, executable, frames)
	adapter := newSyntheticAdapter(t, executable, lock, buildID)
	summary, err := adapter.Analyze(context.Background(), analysisRequest(t, repo.root), &collectingSink{})
	if err != nil {
		t.Fatalf("Analyze rejected a diagnosed missing source: %v", err)
	}
	if summary.Counts().Diagnostics() != 1 {
		t.Fatalf("diagnostics = %d, want the collector missing-source diagnostic", summary.Counts().Diagnostics())
	}
}

func TestAnalyzeRejectsDuplicateStreamIdentities(t *testing.T) {
	lock := strings.Repeat("a", 64)
	buildID := "valado-typescript-collector/0.1.0"
	cases := map[string]func([]wireFrame) []wireFrame{
		"duplicate-context": func(frames []wireFrame) []wireFrame {
			frames[0].Payload["contextCount"] = 2
			frames[len(frames)-1].Payload["contexts"] = 2
			frames = append(frames[:2], frames[1:]...)
			return renumber(frames)
		},
		"duplicate-input": func(frames []wireFrame) []wireFrame {
			frames[len(frames)-1].Payload["inputs"] = 4
			frames = append(frames[:4], frames[3:]...)
			return renumber(frames)
		},
		"duplicate-source": func(frames []wireFrame) []wireFrame {
			frames[0].Payload["requiredSources"] = 3
			end := &frames[len(frames)-1]
			end.Payload["requiredSources"] = 3
			end.Payload["completedSources"] = 3
			end.Payload["sources"] = 3
			frames = append(frames[:6], frames[5:]...)
			return renumber(frames)
		},
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			repo := newRepository(t)
			executable := helperExecutable(t)
			writeFrames(t, executable, mutate(sampleFrames(t, repo, lock, buildID)))
			if _, err := analyzeRaw(t, executable, lock, buildID, repo.root); err == nil {
				t.Fatal("Analyze accepted a duplicated stream identity")
			}
		})
	}
}

func sampleOccurrence(frames []wireFrame) *wireFrame {
	for index := range frames {
		if frames[index].Kind == "occurrence" {
			return &frames[index]
		}
	}
	return nil
}

func TestAnalyzeRejectsUnsortedWireIdentities(t *testing.T) {
	cases := map[string]func([]wireFrame) []wireFrame{
		"contexts": func(frames []wireFrame) []wireFrame {
			context := wireFrame{Kind: "context", Payload: map[string]any{
				"id": "z.json", "references": []string{}, "module": "node16", "preset": "node16",
				"importConditions":  []string{"types", "node", "import"},
				"requireConditions": []string{"types", "node", "require"},
			}}
			frames = append(frames[:1], append([]wireFrame{context}, frames[1:]...)...)
			frames[0].Payload["contextCount"] = 2
			frames[len(frames)-1].Payload["contexts"] = 2
			return renumber(frames)
		},
		"inputs": func(frames []wireFrame) []wireFrame {
			first, second := -1, -1
			for index := range frames {
				if frames[index].Kind != "input" {
					continue
				}
				switch frames[index].Payload["path"] {
				case ".":
					first = index
				case "src":
					second = index
				}
			}
			frames[first], frames[second] = frames[second], frames[first]
			return renumber(frames)
		},
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			repo := newRepository(t)
			executable := helperExecutable(t)
			frames := mutate(sampleFrames(t, repo, testLock, testBuildID))
			writeFrames(t, executable, frames)
			if _, err := analyzeRaw(t, executable, testLock, testBuildID, repo.root); err == nil {
				t.Fatal("Analyze accepted an unsorted wire identity order")
			}
		})
	}
}
