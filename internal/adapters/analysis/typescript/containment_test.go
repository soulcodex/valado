package typescript

import (
	"os"
	"path/filepath"
	"testing"
)

const testLock = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"

func replaceSourceWithEscapingLink(t *testing.T, repo repository) {
	t.Helper()
	outside := t.TempDir()
	writeFile(t, filepath.Join(outside, "dep.ts"), repo.dep)
	link := filepath.Join(repo.root, "src", "dep.ts")
	if err := os.Remove(link); err != nil {
		t.Fatalf("remove dep source: %v", err)
	}
	if err := os.Symlink(filepath.Join(outside, "dep.ts"), link); err != nil {
		t.Fatalf("link dep source: %v", err)
	}
}

func setDirectoryEntryType(t *testing.T, frames []wireFrame, dir, name, entryType string) {
	t.Helper()
	for index := range frames {
		if frames[index].Kind != "input" || frames[index].Payload["path"] != dir {
			continue
		}
		entries, ok := frames[index].Payload["entries"].([]map[string]any)
		if !ok {
			t.Fatalf("directory %q has no entries", dir)
		}
		for entryIndex := range entries {
			if entries[entryIndex]["name"] == name {
				entries[entryIndex]["type"] = entryType
				return
			}
		}
	}
	t.Fatalf("directory %q has no entry %q", dir, name)
}

func TestAnalyzeRefusesEscapingSourceLink(t *testing.T) {
	repo := newRepository(t)
	replaceSourceWithEscapingLink(t, repo)
	frames := sampleFrames(t, repo, testLock, testBuildID)
	setDirectoryEntryType(t, frames, "src", "dep.ts", "symlink")
	executable := helperExecutable(t)
	writeFrames(t, executable, frames)
	if _, err := analyzeRaw(t, executable, testLock, testBuildID, repo.root); err == nil {
		t.Fatal("Analyze followed an escaping source symlink")
	}
}

func TestAnalyzeRefusesEscapingDirectoryLink(t *testing.T) {
	repo := newRepository(t)
	outside := t.TempDir()
	writeFile(t, filepath.Join(outside, "dep.ts"), repo.dep)
	writeFile(t, filepath.Join(outside, "main.ts"), repo.main)
	source := filepath.Join(repo.root, "src")
	if err := os.RemoveAll(source); err != nil {
		t.Fatalf("remove source directory: %v", err)
	}
	if err := os.Symlink(outside, source); err != nil {
		t.Fatalf("link source directory: %v", err)
	}
	frames := sampleFrames(t, repo, testLock, testBuildID)
	setDirectoryEntryType(t, frames, ".", "src", "symlink")
	executable := helperExecutable(t)
	writeFrames(t, executable, frames)
	if _, err := analyzeRaw(t, executable, testLock, testBuildID, repo.root); err == nil {
		t.Fatal("Analyze followed an escaping directory symlink")
	}
}

func TestAnalyzeRefusesEscapingMissingProbe(t *testing.T) {
	repo := newRepository(t)
	outside := t.TempDir()
	link := filepath.Join(repo.root, "outside")
	if err := os.Symlink(outside, link); err != nil {
		t.Fatalf("link outside directory: %v", err)
	}
	frames := sampleFrames(t, repo, testLock, testBuildID)
	root := inputFrame(t, frames, ".")
	root.Payload["entries"] = []map[string]any{
		{"name": "outside", "type": "symlink"},
		{"name": "src", "type": "directory"},
		{"name": "tsconfig.json", "type": "file"},
	}
	probe := wireFrame{Kind: "input", Payload: map[string]any{
		"path": "outside/package.json", "role": "resolution-probe", "state": "missing",
	}}
	frames = append(frames[:3], append([]wireFrame{probe}, frames[3:]...)...)
	frames = renumber(frames)
	frames[len(frames)-1].Payload["inputs"] = 4
	executable := helperExecutable(t)
	writeFrames(t, executable, frames)
	if _, err := analyzeRaw(t, executable, testLock, testBuildID, repo.root); err == nil {
		t.Fatal("Analyze accepted a missing probe through an escaping link")
	}
}

func TestAnalyzeAcceptsContainedWorkspaceLinks(t *testing.T) {
	repo := newRepository(t)
	writeFile(t, filepath.Join(repo.root, "packages", "lib", "index.ts"), []byte("export const lib = 1;\n"))
	relative := filepath.Join(repo.root, "node_modules", "@fixture", "lib")
	if err := os.MkdirAll(filepath.Dir(relative), 0o755); err != nil {
		t.Fatalf("create node_modules: %v", err)
	}
	if err := os.Symlink("../../packages/lib", relative); err != nil {
		t.Fatalf("create relative workspace link: %v", err)
	}
	canonical, err := filepath.EvalSymlinks(repo.root)
	if err != nil {
		t.Fatalf("canonicalize fixture root: %v", err)
	}
	absolute := filepath.Join(repo.root, "absolute-link")
	if err := os.Symlink(filepath.Join(canonical, "packages", "lib"), absolute); err != nil {
		t.Fatalf("create absolute workspace link: %v", err)
	}
	frames := sampleFrames(t, repo, testLock, testBuildID)
	root := inputFrame(t, frames, ".")
	root.Payload["entries"] = []map[string]any{
		{"name": "absolute-link", "type": "symlink"},
		{"name": "node_modules", "type": "directory"},
		{"name": "packages", "type": "directory"},
		{"name": "src", "type": "directory"},
		{"name": "tsconfig.json", "type": "file"},
	}
	nodeModules := wireFrame{Kind: "input", Payload: map[string]any{
		"path": "node_modules/@fixture/lib", "role": "workspace-link", "state": "symlink",
		"linkTarget": "packages/lib",
	}}
	absoluteLink := wireFrame{Kind: "input", Payload: map[string]any{
		"path": "absolute-link", "role": "workspace-link", "state": "symlink",
		"linkTarget": "packages/lib",
	}}
	frames = append(frames[:5], append([]wireFrame{absoluteLink, nodeModules}, frames[5:]...)...)
	frames = renumber(frames)
	frames[len(frames)-1].Payload["inputs"] = 5
	executable := helperExecutable(t)
	writeFrames(t, executable, frames)
	if _, err := analyzeRaw(t, executable, testLock, testBuildID, repo.root); err != nil {
		t.Fatalf("Analyze rejected contained workspace links: %v", err)
	}
}

func TestContainedReadEnforcesLimitOnActualBytes(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "data.txt"), []byte("12345"))
	tree, err := openContainedTree(root)
	if err != nil {
		t.Fatalf("open contained tree: %v", err)
	}
	if _, err := tree.readFile("data.txt", 4); err == nil {
		t.Fatal("readFile accepted bytes beyond the admitted limit")
	}
	if _, err := tree.readFile(".", 4); err == nil {
		t.Fatal("readFile accepted a non-regular input")
	}
	data, err := tree.readFile("data.txt", 5)
	if err != nil || string(data) != "12345" {
		t.Fatalf("readFile within the limit = %q, %v", data, err)
	}
	if err := tree.close(); err != nil {
		t.Fatalf("close contained tree: %v", err)
	}
}

func TestContainedContentThroughAbsoluteLink(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "packages", "lib", "index.ts"), []byte("export const lib = 1;\n"))
	canonical, err := filepath.EvalSymlinks(root)
	if err != nil {
		t.Fatalf("canonicalize root: %v", err)
	}
	if err := os.Symlink(filepath.Join(canonical, "packages", "lib"), filepath.Join(root, "absolute-link")); err != nil {
		t.Fatalf("create absolute link: %v", err)
	}
	tree, err := openContainedTree(root)
	if err != nil {
		t.Fatalf("open contained tree: %v", err)
	}
	data, err := tree.readFile("absolute-link/index.ts", maxSourceBytes)
	if err != nil || string(data) != "export const lib = 1;\n" {
		t.Fatalf("read through absolute link = %q, %v", data, err)
	}
	entries, err := tree.readDirectory("absolute-link")
	if err != nil || len(entries) != 1 || entries[0].Name != "index.ts" || entries[0].Type != "file" {
		t.Fatalf("directory through absolute link = %v, %v", entries, err)
	}
	if err := tree.close(); err != nil {
		t.Fatalf("close contained tree: %v", err)
	}
}

func addMissingProbe(t *testing.T, frames []wireFrame, probePath string) []wireFrame {
	t.Helper()
	probe := wireFrame{Kind: "input", Payload: map[string]any{
		"path": probePath, "role": "resolution-probe", "state": "missing",
	}}
	frames = append(frames[:3], append([]wireFrame{probe}, frames[3:]...)...)
	frames = renumber(frames)
	frames[len(frames)-1].Payload["inputs"] = 4
	return frames
}

func assertManifestProbeAccepted(t *testing.T, linkTarget string) {
	t.Helper()
	repo := newRepository(t)
	canonical, err := filepath.EvalSymlinks(repo.root)
	if err != nil {
		t.Fatalf("canonicalize fixture root: %v", err)
	}
	link := filepath.Join(repo.root, "src", "package.json")
	target := linkTarget
	if target == "absolute" {
		target = filepath.Join(canonical, "missing-package.json")
	}
	if err := os.Symlink(target, link); err != nil {
		t.Fatalf("create dangling manifest link: %v", err)
	}
	frames := sampleFrames(t, repo, testLock, testBuildID)
	inputFrame(t, frames, "src").Payload["entries"] = []map[string]any{
		{"name": "dep.ts", "type": "file"},
		{"name": "main.ts", "type": "file"},
		{"name": "package.json", "type": "symlink"},
	}
	frames = addMissingProbe(t, frames, "src/package.json")
	executable := helperExecutable(t)
	writeFrames(t, executable, frames)
	if _, err := analyzeRaw(t, executable, testLock, testBuildID, repo.root); err != nil {
		t.Fatalf("Analyze rejected a dangling manifest probe (%q): %v", linkTarget, err)
	}
}

func TestAnalyzeAcceptsDanglingManifestProbes(t *testing.T) {
	t.Run("relative", func(t *testing.T) {
		assertManifestProbeAccepted(t, "missing.json")
	})
	t.Run("absolute", func(t *testing.T) {
		assertManifestProbeAccepted(t, "absolute")
	})
}

func TestAnalyzeAcceptsNestedMissingProbe(t *testing.T) {
	repo := newRepository(t)
	frames := addMissingProbe(t, sampleFrames(t, repo, testLock, testBuildID), "src/nested/deeper/package.json")
	executable := helperExecutable(t)
	writeFrames(t, executable, frames)
	if _, err := analyzeRaw(t, executable, testLock, testBuildID, repo.root); err != nil {
		t.Fatalf("Analyze rejected a nested ordinary absence: %v", err)
	}
}
