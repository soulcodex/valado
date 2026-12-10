package typescript

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
)

type collectingSink struct {
	records []domainanalysis.AnalysisRecord
}

func (s *collectingSink) Write(_ context.Context, record domainanalysis.AnalysisRecord) error {
	s.records = append(s.records, record)
	return nil
}

func (s *collectingSink) ended() bool {
	for _, record := range s.records {
		if record.Kind() == domainanalysis.RecordAnalysisEnd {
			return true
		}
	}
	return false
}

func writeRawFrames(t *testing.T, executable, raw string) {
	t.Helper()
	path := filepath.Join(filepath.Dir(executable), "frames.ndjson")
	if err := os.WriteFile(path, []byte(raw), 0o600); err != nil {
		t.Fatalf("write raw frames: %v", err)
	}
}

func analyzeRaw(
	t *testing.T,
	executable, lock, buildID, root string,
) (*collectingSink, error) {
	t.Helper()
	sink := &collectingSink{}
	adapter := newSyntheticAdapter(t, executable, lock, buildID)
	_, err := adapter.Analyze(context.Background(), analysisRequest(t, root), sink)
	return sink, err
}

func TestAnalyzeRejectsCorruptOrIncompleteTransport(t *testing.T) {
	repo := newRepository(t)
	executable := helperExecutable(t)
	lock := strings.Repeat("a", 64)
	buildID := "valado-typescript-collector/0.1.0"
	valid := encodeFrames(t, sampleFrames(t, repo, lock, buildID))
	lastLine := strings.LastIndex(strings.TrimSuffix(valid, "\n"), "\n") + 1
	cases := map[string]string{
		"truncated":          valid[:len(valid)-2],
		"missing-end":        valid[:lastLine],
		"duplicate-key":      strings.Replace(valid, `"kind":"start"`, `"kind":"start","kind":"start"`, 1),
		"wrong-case":         strings.Replace(valid, `"sequence":0`, `"Sequence":0`, 1),
		"unknown-field":      strings.Replace(valid, `"requiredSources":2`, `"requiredSources":2,"extra":0`, 1),
		"invalid-utf8":       strings.Replace(valid, `"specifier":"./dep.js"`, "\"specifier\":\"\xff\"", 1),
		"bad-count":          strings.Replace(valid, `"inputs":3`, `"inputs":4`, 1),
		"bad-profile":        strings.Replace(valid, profileName, "oxc-static-v2", 1),
		"wrong-case-target":  strings.Replace(valid, `"kind":"project"`, `"Kind":"project"`, 1),
		"unknown-span-field": strings.Replace(valid, `"span":{"end":`, `"span":{"End":`, 1),
		"trailing":           valid + `{"sequence":12,"kind":"start","payload":{}}` + "\n",
	}
	for name, raw := range cases {
		t.Run(name, func(t *testing.T) {
			writeRawFrames(t, executable, raw)
			sink, err := analyzeRaw(t, executable, lock, buildID, repo.root)
			if err == nil {
				t.Fatal("Analyze accepted corrupt transport")
			}
			if sink.ended() {
				t.Fatal("Analyze emitted a canonical end after transport failure")
			}
		})
	}
}

func TestAnalyzeRejectsOutOfOrderFrames(t *testing.T) {
	repo := newRepository(t)
	executable := helperExecutable(t)
	lock := strings.Repeat("a", 64)
	buildID := "valado-typescript-collector/0.1.0"
	frames := sampleFrames(t, repo, lock, buildID)
	reordered := []wireFrame{frames[0], frames[5], frames[1]}
	reordered[1].Sequence, reordered[2].Sequence = 1, 2
	writeRawFrames(t, executable, encodeFrames(t, reordered))
	if _, err := analyzeRaw(t, executable, lock, buildID, repo.root); err == nil {
		t.Fatal("Analyze accepted out-of-order frames")
	}
}

func TestAnalyzeRequiresZeroExitAfterCompleteTransport(t *testing.T) {
	repo := newRepository(t)
	executable := helperExecutable(t)
	lock := strings.Repeat("a", 64)
	buildID := "valado-typescript-collector/0.1.0"
	writeFrames(t, executable, sampleFrames(t, repo, lock, buildID))
	if err := os.WriteFile(filepath.Join(filepath.Dir(executable), "exit.code"), []byte("3"), 0o600); err != nil {
		t.Fatalf("write exit code: %v", err)
	}
	sink, err := analyzeRaw(t, executable, lock, buildID, repo.root)
	if err == nil || !strings.Contains(err.Error(), "exited unsuccessfully") {
		t.Fatalf("Analyze error = %v, want unsuccessful exit", err)
	}
	if sink.ended() {
		t.Fatal("Analyze emitted a canonical end after a failed exit")
	}
}

func TestAnalyzeRejectsOversizedFrame(t *testing.T) {
	repo := newRepository(t)
	executable := helperExecutable(t)
	lock := strings.Repeat("a", 64)
	buildID := "valado-typescript-collector/0.1.0"
	writeRawFrames(t, executable, strings.Repeat("x", maxFrameBytes+1)+"\n")
	sink, err := analyzeRaw(t, executable, lock, buildID, repo.root)
	if err == nil || !strings.Contains(err.Error(), "exceeds") {
		t.Fatalf("Analyze error = %v, want bounded frame failure", err)
	}
	if sink.ended() {
		t.Fatal("Analyze emitted a canonical end after an oversized frame")
	}
}
