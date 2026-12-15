package collector

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestSubjectRootsRejectsOverlapAndResolvesSymlinks(t *testing.T) {
	subject := t.TempDir()
	nested := filepath.Join(subject, "nested")
	if err := os.Mkdir(nested, 0o755); err != nil {
		t.Fatalf("create nested directory: %v", err)
	}
	outside := t.TempDir()
	candidateLink := filepath.Join(outside, "candidate-link")
	if err := os.Symlink(nested, candidateLink); err != nil {
		t.Fatalf("create candidate link: %v", err)
	}
	ctx := context.Background()
	roots, err := NewSubjectRoots(ctx, []string{subject})
	if err != nil {
		t.Fatalf("new subject roots: %v", err)
	}
	rejected := []string{
		filepath.Join(subject, "nested"),
		filepath.Join(subject, "absent", "collector"),
		candidateLink,
	}
	for _, candidate := range rejected {
		if err := roots.RejectOverlap(ctx, candidate); err == nil {
			t.Fatalf("RejectOverlap accepted %q", candidate)
		}
	}
	allowed := []string{"", filepath.Join(outside, "absent"), outside}
	for _, candidate := range allowed {
		if err := roots.RejectOverlap(ctx, candidate); err != nil {
			t.Fatalf("RejectOverlap rejected %q: %v", candidate, err)
		}
	}
	if _, err := NewSubjectRoots(ctx, []string{filepath.Join(outside, "missing")}); err == nil {
		t.Fatal("NewSubjectRoots accepted a missing root")
	}
}

func TestSubjectRootsResolveFreshRootAndCandidateLinks(t *testing.T) {
	ctx := context.Background()
	rootA := t.TempDir()
	rootB := t.TempDir()
	snapshot := filepath.Join(t.TempDir(), "snapshot")
	if err := os.Symlink(rootA, snapshot); err != nil {
		t.Fatalf("create snapshot link: %v", err)
	}
	roots, err := NewSubjectRoots(ctx, []string{snapshot})
	if err != nil {
		t.Fatalf("new subject roots: %v", err)
	}
	if err := roots.RejectOverlap(ctx, rootB); err != nil {
		t.Fatalf("fresh snapshot rejected unrelated target: %v", err)
	}
	if err := os.Remove(snapshot); err != nil {
		t.Fatalf("remove snapshot link: %v", err)
	}
	if err := os.Symlink(rootB, snapshot); err != nil {
		t.Fatalf("replace snapshot link: %v", err)
	}
	refreshed, err := NewSubjectRoots(ctx, []string{snapshot})
	if err != nil {
		t.Fatalf("refresh subject roots: %v", err)
	}
	if err := refreshed.RejectOverlap(ctx, rootB); err == nil {
		t.Fatal("reconstructed subject roots accepted a target inside the snapshot")
	}
	candidate := filepath.Join(rootB, "candidate")
	if err := os.Symlink(rootB, candidate); err != nil {
		t.Fatalf("create candidate link: %v", err)
	}
	if err := roots.RejectOverlap(ctx, candidate); err != nil {
		t.Fatalf("old subject roots rejected candidate outside root: %v", err)
	}
	if err := os.Remove(candidate); err != nil {
		t.Fatalf("remove candidate link: %v", err)
	}
	if err := os.Symlink(rootA, candidate); err != nil {
		t.Fatalf("replace candidate link: %v", err)
	}
	if err := roots.RejectOverlap(ctx, candidate); err == nil {
		t.Fatal("RejectOverlap did not re-resolve the candidate link")
	}
}
