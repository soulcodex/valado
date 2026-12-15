package collector

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestSharedHelpersCheckCancellationBeforeFilesystemWork(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	root := t.TempDir()
	tree, err := OpenContainedRoot(context.Background(), root)
	if err != nil {
		t.Fatalf("open contained root: %v", err)
	}
	t.Cleanup(func() {
		if err := tree.Close(); err != nil {
			t.Errorf("close contained root: %v", err)
		}
	})
	subjects, err := NewSubjectRoots(context.Background(), []string{root})
	if err != nil {
		t.Fatalf("new subject roots: %v", err)
	}
	artifact := filepath.Join(root, "artifact")
	if err := os.WriteFile(artifact, []byte("x"), 0o600); err != nil {
		t.Fatalf("write artifact: %v", err)
	}
	cases := []struct {
		name string
		call func() error
	}{
		{"trusted-directory", func() error {
			_, err := TrustedDirectory(ctx, root)
			return err
		}},
		{"regular-file-digest", func() error {
			_, err := RegularFileSHA256(ctx, artifact)
			return err
		}},
		{"open-root", func() error {
			_, err := OpenContainedRoot(ctx, root)
			return err
		}},
		{"read-file", func() error {
			_, err := tree.ReadFile(ctx, "artifact", 8)
			return err
		}},
		{"read-directory", func() error {
			_, err := tree.ReadDirectory(ctx, ".")
			return err
		}},
		{"verify-missing", func() error {
			return tree.VerifyMissing(ctx, "missing")
		}},
		{"link-target", func() error {
			_, err := tree.LinkTarget(ctx, "artifact")
			return err
		}},
		{"subject-roots", func() error {
			_, err := NewSubjectRoots(ctx, []string{root})
			return err
		}},
		{"reject-overlap", func() error {
			return subjects.RejectOverlap(ctx, root)
		}},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			if err := test.call(); !errors.Is(err, context.Canceled) {
				t.Fatalf("error = %v, want context cancellation", err)
			}
		})
	}
}
