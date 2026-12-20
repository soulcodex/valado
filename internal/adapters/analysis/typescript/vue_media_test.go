package typescript

import (
	"path/filepath"
	"strings"
	"testing"
)

const vueAppText = "<template><div /></template>\n<script setup lang=\"ts\">\nimport \"./dep.ts\";\n</script>\n"

func vueFrames(t *testing.T, lock, buildID string) []wireFrame {
	t.Helper()
	dep := []byte("export const dep = 1;\n")
	start := strings.Index(vueAppText, "\"./dep.ts\"")
	project := map[string]any{
		"kind": "project", "unit": "src/dep.ts", "lexicalPath": "src/dep.ts", "realPath": "src/dep.ts",
	}
	frames := make([]wireFrame, 0, 8)
	appendFrame := func(kind string, payload map[string]any) {
		frames = append(frames, wireFrame{Sequence: len(frames), Kind: kind, Payload: payload})
	}
	appendFrame("start", map[string]any{
		"schema": protocolName, "profile": profileName, "buildID": buildID, "lockSHA256": lock,
		"target": currentTarget(t), "projects": []string{"tsconfig.json"},
		"requiredSources": 2, "contextCount": 1,
	})
	appendFrame("context", map[string]any{
		"id": "tsconfig.json", "references": []string{}, "module": "esnext", "preset": "bundler",
		"importConditions": []string{"types", "import"}, "requireConditions": []string{"types", "require"},
	})
	appendFrame("source", map[string]any{
		"path": "src/App.vue", "sha256": digest([]byte(vueAppText)), "media": "vue",
		"contexts": []string{"tsconfig.json"},
	})
	appendFrame("source", map[string]any{
		"path": "src/dep.ts", "sha256": digest(dep), "media": "script",
		"contexts": []string{"tsconfig.json"}, "parseGoal": "unambiguous", "format": "module",
	})
	appendFrame("occurrence", map[string]any{
		"source": "src/App.vue", "span": map[string]any{"start": start, "end": start + 10},
		"raw": "\"./dep.ts\"", "specifier": "./dep.ts", "form": "side-effect-import",
		"typeOnly": false, "line": 3, "column": 8, "target": project,
	})
	appendFrame("end", map[string]any{
		"requiredSources": 2, "completedSources": 2, "contexts": 1, "inputs": 0,
		"sources": 2, "occurrences": 1, "diagnostics": 0,
	})
	return frames
}

func vueRepository(t *testing.T) repository {
	t.Helper()
	repo := newRepository(t)
	writeFile(t, filepath.Join(repo.root, "src", "App.vue"), []byte(vueAppText))
	writeFile(t, filepath.Join(repo.root, "src", "dep.ts"), []byte("export const dep = 1;\n"))
	return repo
}

func TestAnalyzeAdmitsVueMediaWithWholeFileEvidence(t *testing.T) {
	repo := vueRepository(t)
	executable := helperExecutable(t)
	lock := strings.Repeat("a", 64)
	buildID := "valado-typescript-collector/0.1.0"
	writeFrames(t, executable, vueFrames(t, lock, buildID))
	adapter := newSyntheticAdapter(t, executable, lock, buildID)
	summary, err := adapter.Analyze(t.Context(), analysisRequest(t, repo.root), &collectingSink{})
	if err != nil {
		t.Fatalf("Analyze rejected whole-file Vue evidence: %v", err)
	}
	counts := summary.Counts()
	if counts.Units() != 2 || counts.DependencyEdges() != 1 || counts.Diagnostics() != 0 {
		t.Fatalf("counts = %+v, want two units, one edge and no diagnostics", counts)
	}
}

func TestAnalyzeRejectsForgedSectionEvidenceForVueSource(t *testing.T) {
	cases := map[string]func(frames []wireFrame){
		"section-relative-span": func(frames []wireFrame) {
			occurrence := sampleOccurrence(frames)
			occurrence.Payload["span"] = map[string]any{"start": uint64(1), "end": uint64(11)}
		},
		"forged-raw": func(frames []wireFrame) {
			sampleOccurrence(frames).Payload["raw"] = "\"./dep.jz\""
		},
		"forged-line": func(frames []wireFrame) {
			sampleOccurrence(frames).Payload["line"] = 2
		},
		"forged-column": func(frames []wireFrame) {
			sampleOccurrence(frames).Payload["column"] = 9
		},
		"forged-hash": func(frames []wireFrame) {
			for _, frame := range frames {
				if frame.Kind == "source" && frame.Payload["path"] == "src/App.vue" {
					frame.Payload["sha256"] = strings.Repeat("f", 64)
				}
			}
		},
		"vue-goal-metadata": func(frames []wireFrame) {
			for _, frame := range frames {
				if frame.Kind == "source" && frame.Payload["path"] == "src/App.vue" {
					frame.Payload["parseGoal"] = "unambiguous"
				}
			}
		},
		"vue-format-metadata": func(frames []wireFrame) {
			for _, frame := range frames {
				if frame.Kind == "source" && frame.Payload["path"] == "src/App.vue" {
					frame.Payload["format"] = "module"
				}
			}
		},
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			repo := vueRepository(t)
			executable := helperExecutable(t)
			lock := strings.Repeat("a", 64)
			buildID := "valado-typescript-collector/0.1.0"
			frames := vueFrames(t, lock, buildID)
			mutate(frames)
			writeFrames(t, executable, frames)
			sink, err := analyzeRaw(t, executable, lock, buildID, repo.root)
			if err == nil {
				t.Fatal("Analyze accepted forged Vue evidence")
			}
			if sink.ended() {
				t.Fatal("Analyze emitted a canonical end after forged Vue evidence")
			}
		})
	}
}

func TestAnalyzeRejectsChangedVueSourceAfterObservation(t *testing.T) {
	repo := vueRepository(t)
	executable := helperExecutable(t)
	lock := strings.Repeat("a", 64)
	buildID := "valado-typescript-collector/0.1.0"
	writeFrames(t, executable, vueFrames(t, lock, buildID))
	writeFile(t, filepath.Join(repo.root, "src", "App.vue"), []byte(vueAppText+"<!-- changed -->\n"))
	if _, err := analyzeRaw(t, executable, lock, buildID, repo.root); err == nil {
		t.Fatal("Analyze accepted stale Vue source evidence")
	}
}
