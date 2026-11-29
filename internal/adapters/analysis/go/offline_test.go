package goadapter_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"sync/atomic"
	"testing"
)

type fileSnapshot map[string][]byte

func snapshotGoFiles(t *testing.T, root string) fileSnapshot {
	t.Helper()
	snapshot := make(fileSnapshot)
	for _, name := range []string{"go.mod", "go.sum"} {
		data, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			t.Fatalf("read %s: %v", name, err)
		}
		snapshot[name] = data
	}
	return snapshot
}

func (s fileSnapshot) requireUnchanged(t *testing.T, root string) {
	t.Helper()
	current := snapshotGoFiles(t, root)
	if len(current) != len(s) {
		t.Fatalf("module files changed: before %v after %v", sortedKeys(s), sortedKeys(current))
	}
	for name, before := range s {
		if string(current[name]) != string(before) {
			t.Fatalf("%s changed during analysis", name)
		}
	}
}

func sortedKeys(snapshot fileSnapshot) []string {
	var keys []string
	for key := range snapshot {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func countingProxy(t *testing.T) (*httptest.Server, *atomic.Int32) {
	t.Helper()
	var hits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		hits.Add(1)
		http.NotFound(writer, request)
	}))
	t.Cleanup(server.Close)
	return server, &hits
}

func TestAnalyzeMissingModuleIsIncompleteOffline(t *testing.T) {
	root := copyFixture(t, "missing-module")
	before := snapshotGoFiles(t, root)
	proxy, hits := countingProxy(t)
	t.Setenv("GOPROXY", proxy.URL)
	t.Setenv("GOFLAGS", "-mod=mod")
	t.Setenv("GOWORK", filepath.Join(t.TempDir(), "hostile.work"))
	t.Setenv("GOTOOLCHAIN", "auto")

	result := analyze(t, root)
	requireDiagnosticCode(t, result, "import-unresolved")
	requireNoEdge(t, result, "example.com/unavailable")
	if got := hits.Load(); got != 0 {
		t.Fatalf("adapter contacted the configured proxy %d times", got)
	}
	before.requireUnchanged(t, root)
}

func TestAnalyzeMissingToolchainIsIncompleteOffline(t *testing.T) {
	root := copyFixture(t, "toolchain")
	before := snapshotGoFiles(t, root)
	proxy, hits := countingProxy(t)
	t.Setenv("GOPROXY", proxy.URL)
	t.Setenv("GOTOOLCHAIN", "auto")

	result := analyze(t, root)
	requireDiagnosticCode(t, result, "package-load-failed")
	if got := hits.Load(); got != 0 {
		t.Fatalf("adapter contacted the configured proxy %d times", got)
	}
	before.requireUnchanged(t, root)
}

func TestAnalyzeIgnoresInheritedGoConfiguration(t *testing.T) {
	root := copyFixture(t, "module")
	proxy, hits := countingProxy(t)
	hostileEnv := filepath.Join(t.TempDir(), "goenv")
	if err := os.WriteFile(hostileEnv, []byte(
		"GOFLAGS=-mod=mod\n"+
			"GOWORK="+filepath.Join(t.TempDir(), "hostile.work")+"\n"+
			"GOPROXY="+proxy.URL+"\n"+
			"GOTOOLCHAIN=auto\n",
	), 0o644); err != nil {
		t.Fatalf("write hostile Go environment: %v", err)
	}
	t.Setenv("GOENV", hostileEnv)
	t.Setenv("GOPACKAGESDRIVER", "/bin/false")
	t.Setenv("GOWORK", filepath.Join(t.TempDir(), "hostile.work"))
	t.Setenv("GOFLAGS", "-mod=mod")
	t.Setenv("GOPROXY", proxy.URL)
	t.Setenv("GOTOOLCHAIN", "auto")
	t.Setenv("GOOS", "plan9")
	t.Setenv("GOARCH", "386")
	t.Setenv("CGO_ENABLED", "1")
	t.Setenv("GO111MODULE", "off")

	assertModuleEvidence(t, analyze(t, root))
	if got := hits.Load(); got != 0 {
		t.Fatalf("adapter contacted the configured proxy %d times", got)
	}
}
