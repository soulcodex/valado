package goadapter

import (
	"testing"

	domainanalysis "github.com/soulcodex/valado/internal/domain/analysis"
)

func TestClassifyPackageIdentity(t *testing.T) {
	const (
		root      = "/work/repository"
		gorootSrc = "/toolchain/src"
	)
	tests := []struct {
		name     string
		identity packageIdentity
		kind     domainanalysis.DependencyKind
		id       string
		wantErr  bool
	}{
		{
			name:     "standard library",
			identity: packageIdentity{path: "fmt", directory: gorootSrc + "/fmt"},
			kind:     domainanalysis.DependencyStandardLibrary,
			id:       "fmt",
		},
		{
			name: "external module",
			identity: packageIdentity{
				path:       "example.com/external/pkg",
				directory:  "/module-cache/example.com/external@v1.0.0/pkg",
				modulePath: "example.com/external",
			},
			kind: domainanalysis.DependencyExternal,
			id:   "example.com/external/pkg",
		},
		{
			name: "main module",
			identity: packageIdentity{
				path:       "example.com/repository/internal/app",
				directory:  root + "/internal/app",
				modulePath: "example.com/repository",
				moduleMain: true,
				moduleDir:  root,
			},
			kind: domainanalysis.DependencyProject,
			id:   "example.com/repository/internal/app",
		},
		{
			name: "local replacement",
			identity: packageIdentity{
				path:         "example.com/dependency",
				directory:    root + "/dependency",
				modulePath:   "example.com/dependency",
				replaceLocal: true,
				replaceDir:   root + "/dependency",
			},
			kind: domainanalysis.DependencyProject,
			id:   "example.com/dependency",
		},
		{
			name: "vendored third party",
			identity: packageIdentity{
				path:       "example.com/external/pkg",
				directory:  root + "/vendor/example.com/external/pkg",
				modulePath: "example.com/external",
				moduleMain: true,
				moduleDir:  root,
			},
			kind: domainanalysis.DependencyExternal,
			id:   "example.com/external/pkg",
		},
		{
			name: "contained vendor symlink remains external",
			identity: packageIdentity{
				path:             "example.com/external/pkg",
				lexicalDirectory: root + "/vendor/example.com/external/pkg",
				directory:        root + "/real/external/pkg",
				modulePath:       "example.com/external",
			},
			kind: domainanalysis.DependencyExternal,
			id:   "example.com/external/pkg",
		},
		{
			name: "vendor symlink to main module remains external",
			identity: packageIdentity{
				path:             "example.com/repository/internal/app",
				lexicalDirectory: root + "/vendor/app",
				directory:        root + "/internal/app",
				modulePath:       "example.com/repository",
				moduleMain:       true,
				moduleDir:        root,
			},
			kind: domainanalysis.DependencyExternal,
			id:   "example.com/repository/internal/app",
		},
		{
			name: "canonical vendor path from non-vendor lexical path remains external",
			identity: packageIdentity{
				path:             "example.com/external/pkg",
				lexicalDirectory: root + "/linked/external/pkg",
				directory:        root + "/vendor/example.com/external/pkg",
				modulePath:       "example.com/external",
			},
			kind: domainanalysis.DependencyExternal,
			id:   "example.com/external/pkg",
		},
		{
			name: "vendor symlink escaping to module cache",
			identity: packageIdentity{
				path:             "example.com/external/pkg",
				lexicalDirectory: root + "/vendor/example.com/external/pkg",
				directory:        "/module-cache/example.com/external@v1.0.0/pkg",
				modulePath:       "example.com/external",
			},
			wantErr: true,
		},
		{
			name: "vendor symlink escaping to toolchain",
			identity: packageIdentity{
				path:             "fmt",
				lexicalDirectory: root + "/vendor/fmt",
				directory:        gorootSrc + "/fmt",
			},
			wantErr: true,
		},
		{
			name: "vendor symlink escaping with local replacement",
			identity: packageIdentity{
				path:             "example.com/dependency/pkg",
				lexicalDirectory: root + "/vendor/dependency/pkg",
				directory:        "/outside/dependency/pkg",
				modulePath:       "example.com/dependency",
				replaceLocal:     true,
				replaceDir:       root + "/vendor/dependency",
			},
			wantErr: true,
		},
		{
			name:     "module metadata missing outside toolchain",
			identity: packageIdentity{path: "example.com/external/pkg", directory: "/module-cache/example.com/external@v1.0.0/pkg"},
			wantErr:  true,
		},
		{
			name: "local replacement outside root",
			identity: packageIdentity{
				path:         "example.com/dependency",
				directory:    "/outside/dependency",
				modulePath:   "example.com/dependency",
				replaceLocal: true,
				replaceDir:   "/outside/dependency",
			},
			wantErr: true,
		},
		{
			name: "main module outside root",
			identity: packageIdentity{
				path:       "example.com/repository/internal/app",
				directory:  "/outside/internal/app",
				modulePath: "example.com/repository",
				moduleMain: true,
				moduleDir:  "/outside",
			},
			wantErr: true,
		},
		{
			name:     "missing package directory",
			identity: packageIdentity{path: "example.com/external/pkg"},
			wantErr:  true,
		},
		{
			name: "invalid dependency identity",
			identity: packageIdentity{
				path:      "example.com/external:bad",
				directory: "/module-cache/example.com/external@v1.0.0",
			},
			wantErr: true,
		},
		{
			name: "module error",
			identity: packageIdentity{
				path:       "example.com/external/pkg",
				directory:  "/module-cache/example.com/external@v1.0.0/pkg",
				modulePath: "example.com/external",
				moduleErr:  true,
			},
			wantErr: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			dependency, err := classifyIdentity(test.identity, root, gorootSrc)
			if test.wantErr {
				if err == nil {
					t.Fatalf("classifyIdentity succeeded with %+v", dependency)
				}
				return
			}
			if err != nil {
				t.Fatalf("classifyIdentity: %v", err)
			}
			if dependency.ID().String() != test.id {
				t.Fatalf("dependency id = %q, want %q", dependency.ID(), test.id)
			}
			if dependency.Kind() != test.kind {
				t.Fatalf("dependency kind = %q, want %q", dependency.Kind(), test.kind)
			}
		})
	}
}
