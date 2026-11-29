package cli_test

import (
	"path/filepath"
	"testing"
)

const rootCoverageManifest = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  app:
    paths: ["app/**"]
  leaf:
    paths: ["leaf/**"]
  root:
    paths: ["."]
rules:
  - id: app-deps
    from: app
    allow:
      components: [root]
      kinds: [project]
  - id: leaf-deps
    from: leaf
    allow:
      kinds: [project]
  - id: root-deps
    from: root
    allow:
      components: [leaf]
      kinds: [project]
limits: {max_findings: 10}
`

const rootUncoveredManifest = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  app:
    paths: ["app/**"]
  leaf:
    paths: ["leaf/**"]
rules:
  - id: app-deps
    from: app
    allow:
      kinds: [project]
  - id: leaf-deps
    from: leaf
    allow:
      kinds: [project]
limits: {max_findings: 10}
`

const rootDeniedManifest = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  app:
    paths: ["app/**"]
  leaf:
    paths: ["leaf/**"]
  root:
    paths: ["."]
rules:
  - id: app-deps
    from: app
    allow:
      kinds: [standard-library]
  - id: leaf-deps
    from: leaf
    allow:
      kinds: [project]
  - id: root-deps
    from: root
    allow:
      kinds: [standard-library]
limits: {max_findings: 10}
`

const rootOverlapManifest = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  all:
    paths: ["**"]
  app:
    paths: ["app/**"]
  leaf:
    paths: ["leaf/**"]
  root:
    paths: ["."]
rules:
  - id: all-deps
    from: all
    priority: 0
    allow:
      kinds: [project]
  - id: app-deps
    from: app
    priority: 10
    allow:
      components: [root]
      kinds: [project]
  - id: leaf-deps
    from: leaf
    priority: 10
    allow:
      kinds: [project]
  - id: root-deps
    from: root
    priority: 10
    allow:
      components: [leaf]
      kinds: [project]
limits: {max_findings: 10}
`

const rootOverlapTieManifest = `apiVersion: valado.soulcodex.link/v1alpha1
components:
  all:
    paths: ["**"]
  root:
    paths: ["."]
rules:
  - id: all-deps
    from: all
    priority: 0
    allow:
      kinds: [project]
  - id: root-deps
    from: root
    priority: 0
    allow:
      kinds: [project]
limits: {max_findings: 10}
`

func rootCheckRepository(t *testing.T, manifest string) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "go.mod"), "module example.com/app\n\ngo 1.27.4\n")
	writeFile(t, filepath.Join(root, "root.go"), `package rootpkg

import "example.com/app/leaf"

func Value() string { return leaf.Value() }
`)
	writeFile(t, filepath.Join(root, "leaf", "leaf.go"), `package leaf

func Value() string { return "leaf" }
`)
	writeFile(t, filepath.Join(root, "app", "app.go"), `package app

import "example.com/app"

func Value() string { return rootpkg.Value() }
`)
	writeFile(t, filepath.Join(root, "valado.yaml"), manifest)
	return root
}
