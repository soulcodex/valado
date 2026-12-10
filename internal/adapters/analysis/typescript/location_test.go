package typescript

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"math"
	"strings"
	"testing"
)

type unicodeRepository struct {
	root   string
	main   []byte
	dep    []byte
	first  uint64
	second uint64
}

func newUnicodeRepository(t *testing.T) unicodeRepository {
	t.Helper()
	root := t.TempDir()
	main := []byte("const e = \"\U0001F600\"; import a from \"./dep.js\";\r\nimport b from \"./dep.js\";\r\n")
	dep := []byte("export const dep = 1;\n")
	writeFile(t, root+"/src/main.ts", main)
	writeFile(t, root+"/src/dep.ts", dep)
	first := uint64(strings.Index(string(main), "\"./dep.js\""))
	second := uint64(strings.Index(string(main)[first+1:], "\"./dep.js\"")) + first + 1
	return unicodeRepository{root: root, main: main, dep: dep, first: first, second: second}
}

func unicodeDigest(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func unicodeFrames(t *testing.T, repo unicodeRepository, lock, buildID string) []wireFrame {
	t.Helper()
	frames := make([]wireFrame, 0, 10)
	appendFrame := func(kind string, payload map[string]any) {
		frames = append(frames, wireFrame{Sequence: len(frames), Kind: kind, Payload: payload})
	}
	appendFrame("start", map[string]any{
		"schema": protocolName, "profile": profileName, "buildID": buildID, "lockSHA256": lock,
		"target": currentTarget(t), "projects": []string{"tsconfig.json"},
		"requiredSources": 2, "contextCount": 1,
	})
	appendFrame("context", map[string]any{
		"id": "tsconfig.json", "references": []string{}, "module": "node16", "preset": "node16",
		"importConditions": []string{"types", "node", "import"}, "requireConditions": []string{"types", "node", "require"},
	})
	appendFrame("input", map[string]any{
		"path": ".", "role": "source-directory", "state": "directory",
		"entries": []map[string]any{{"name": "src", "type": "directory"}},
	})
	appendFrame("input", map[string]any{
		"path": "src", "role": "source-directory", "state": "directory",
		"entries": []map[string]any{{"name": "dep.ts", "type": "file"}, {"name": "main.ts", "type": "file"}},
	})
	appendFrame("source", map[string]any{
		"path": "src/dep.ts", "sha256": unicodeDigest(repo.dep), "media": "script", "contexts": []string{"tsconfig.json"},
		"parseGoal": "unambiguous", "format": "module",
	})
	appendFrame("source", map[string]any{
		"path": "src/main.ts", "sha256": unicodeDigest(repo.main), "media": "script", "contexts": []string{"tsconfig.json"},
		"parseGoal": "unambiguous", "format": "module",
	})
	project := map[string]any{"kind": "project", "unit": "src/dep.ts", "lexicalPath": "src/dep.ts", "realPath": "src/dep.ts"}
	appendFrame("occurrence", map[string]any{
		"source": "src/main.ts", "span": map[string]any{"start": repo.first, "end": repo.first + 10},
		"raw": "\"./dep.js\"", "specifier": "./dep.js", "form": "static-import",
		"typeOnly": false, "line": 1, "column": 31, "target": project,
	})
	appendFrame("occurrence", map[string]any{
		"source": "src/main.ts", "span": map[string]any{"start": repo.second, "end": repo.second + 10},
		"raw": "\"./dep.js\"", "specifier": "./dep.js", "form": "static-import",
		"typeOnly": false, "line": 2, "column": 15, "target": project,
	})
	appendFrame("end", map[string]any{
		"requiredSources": 2, "completedSources": 2, "contexts": 1, "inputs": 2,
		"sources": 2, "occurrences": 2, "diagnostics": 0,
	})
	return frames
}

func TestAnalyzeBindsOccurrenceRawAndProducerLocation(t *testing.T) {
	repo := newUnicodeRepository(t)
	executable := helperExecutable(t)
	lock := strings.Repeat("a", 64)
	buildID := "valado-typescript-collector/0.1.0"
	writeFrames(t, executable, unicodeFrames(t, repo, lock, buildID))
	adapter := newSyntheticAdapter(t, executable, lock, buildID)
	if _, err := adapter.Analyze(context.Background(), analysisRequest(t, repo.root), &collectingSink{}); err != nil {
		t.Fatalf("Analyze rejected a valid astral/CRLF stream: %v", err)
	}
}

func lastOccurrenceSpan(t *testing.T, frames []wireFrame) map[string]any {
	t.Helper()
	for index := len(frames) - 1; index >= 0; index-- {
		if frames[index].Kind != "occurrence" {
			continue
		}
		span, ok := frames[index].Payload["span"].(map[string]any)
		if !ok {
			t.Fatal("sample occurrence has no span")
		}
		return span
	}
	t.Fatal("sample has no occurrence")
	return nil
}

func occurrenceSpan(t *testing.T, frames []wireFrame) map[string]any {
	t.Helper()
	span, ok := sampleOccurrence(frames).Payload["span"].(map[string]any)
	if !ok {
		t.Fatal("sample occurrence has no span")
	}
	return span
}

func TestAnalyzeRejectsCorruptRawSpanOrProducerLocation(t *testing.T) {
	lock := strings.Repeat("a", 64)
	buildID := "valado-typescript-collector/0.1.0"
	cases := map[string]func([]wireFrame){
		"raw": func(frames []wireFrame) {
			sampleOccurrence(frames).Payload["raw"] = "\"./dep.jz\""
		},
		"span": func(frames []wireFrame) {
			span := occurrenceSpan(t, frames)
			end, ok := span["end"].(uint64)
			if !ok {
				t.Fatal("sample span has no end")
			}
			span["end"] = end + 1
		},
		"large-span": func(frames []wireFrame) {
			span := lastOccurrenceSpan(t, frames)
			span["start"] = uint64(math.MaxUint64 - 1)
			span["end"] = uint64(math.MaxUint64)
		},
		"line": func(frames []wireFrame) {
			sampleOccurrence(frames).Payload["line"] = 3
		},
		"column": func(frames []wireFrame) {
			sampleOccurrence(frames).Payload["column"] = 30
		},
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			repo := newUnicodeRepository(t)
			executable := helperExecutable(t)
			frames := unicodeFrames(t, repo, lock, buildID)
			mutate(frames)
			writeFrames(t, executable, frames)
			if _, err := analyzeRaw(t, executable, lock, buildID, repo.root); err == nil {
				t.Fatal("Analyze accepted a corrupt raw, span or location")
			}
		})
	}
}
