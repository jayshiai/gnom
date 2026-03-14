package ingestion

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestFilter_ShouldInclude(t *testing.T) {
	tests := []struct {
		name     string
		path     string
		content  []byte
		expected bool
	}{
		{"go file accepted", "main.go", []byte("package main"), true},
		{"python file accepted", "main.py", []byte("print('hello')"), true},
		{"typescript file accepted", "app.ts", []byte("const x = 1;"), true},
		{"javascript file accepted", "index.js", []byte("const x = 1;"), true},
		{"rust file accepted", "lib.rs", []byte("fn main() {}"), true},
		{"unknown extension rejected", "readme.txt", []byte("hello"), false},
		{"pb.go file rejected", "api.pb.go", []byte("package api"), false},
		{"min.js file rejected", "bundle.min.js", []byte("minified"), false},
		{"lock file rejected", "go.lock", []byte(""), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			filter := NewFilter(nil)
			info := mockFileInfo{size: int64(len(tt.content))}
			result := filter.ShouldInclude(tt.path, info)
			if result != tt.expected {
				t.Errorf("ShouldInclude(%q) = %v, want %v", tt.path, result, tt.expected)
			}
		})
	}
}

func TestFilter_SkipDirs(t *testing.T) {
	tests := []struct {
		path     string
		expected bool
	}{
		{"vendor/pkg/main.go", false},
		{"node_modules/lib/index.js", false},
		{".git/config", false},
		{"dist/output.js", false},
		{"build/output.o", false},
		{"__pycache__/module.pyc", false},
		{"src/main.go", true},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			filter := NewFilter(nil)
			info := mockFileInfo{size: 100}
			result := filter.ShouldInclude(tt.path, info)
			if result != tt.expected {
				t.Errorf("ShouldInclude(%q) = %v, want %v", tt.path, result, tt.expected)
			}
		})
	}
}

func TestFilter_SkipPatterns(t *testing.T) {
	filter := NewFilter(nil, WithSkipPatterns([]string{"*.proto"}))

	tests := []struct {
		path     string
		expected bool
	}{
		{"api/types.proto", false},
		{"api/types.go", true},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			info := mockFileInfo{size: 100}
			result := filter.ShouldInclude(tt.path, info)
			if result != tt.expected {
				t.Errorf("ShouldInclude(%q) = %v, want %v", tt.path, result, tt.expected)
			}
		})
	}
}

func TestFilter_FileSize(t *testing.T) {
	tests := []struct {
		name     string
		size     int64
		expected bool
	}{
		{"under limit", 100 * 1024, true},
		{"at limit", 512 * 1024, true},
		{"over limit", 600 * 1024, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			filter := NewFilter(nil)
			info := mockFileInfo{size: tt.size}
			result := filter.ShouldInclude("main.go", info)
			if result != tt.expected {
				t.Errorf("size %d: got %v, want %v", tt.size, result, tt.expected)
			}
		})
	}
}

func TestFilter_Languages(t *testing.T) {
	filter := NewFilter(nil, WithLanguages([]string{"go"}))

	tests := []struct {
		path     string
		expected bool
	}{
		{"main.go", true},
		{"main.py", false},
		{"app.ts", false},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			info := mockFileInfo{size: 100}
			result := filter.ShouldInclude(tt.path, info)
			if result != tt.expected {
				t.Errorf("ShouldInclude(%q) = %v, want %v", tt.path, result, tt.expected)
			}
		})
	}
}

func TestDetectLanguage(t *testing.T) {
	tests := []struct {
		path     string
		expected string
	}{
		{"main.go", "go"},
		{"app.py", "python"},
		{"app.ts", "typescript"},
		{"app.tsx", "typescript"},
		{"index.js", "javascript"},
		{"index.jsx", "javascript"},
		{"lib.rs", "rust"},
		{"readme.txt", ""},
		{"Makefile", ""},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			result := DetectLanguage(tt.path)
			if result != tt.expected {
				t.Errorf("DetectLanguage(%q) = %q, want %q", tt.path, result, tt.expected)
			}
		})
	}
}

type mockFileInfo struct {
	size int64
}

func (m mockFileInfo) Name() string       { return "test" }
func (m mockFileInfo) Size() int64        { return m.size }
func (m mockFileInfo) Mode() os.FileMode  { return 0644 }
func (m mockFileInfo) ModTime() time.Time { return time.Time{} }
func (m mockFileInfo) IsDir() bool        { return false }
func (m mockFileInfo) Sys() any           { return nil }

type mockGitignore struct {
	patterns []string
}

func (m *mockGitignore) MatchesPath(path string) bool {
	for _, p := range m.patterns {
		if matched, _ := filepath.Match(p, path); matched {
			return true
		}
	}
	return false
}

func (m *mockGitignore) MatchesPathHow(path string) (bool, bool) {
	return m.MatchesPath(path), false
}
