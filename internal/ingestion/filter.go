package ingestion

import (
	"os"
	"path/filepath"
	"strings"

	gitignore "github.com/sabhiram/go-gitignore"
)

const DefaultMaxFileSize = 512 * 1024

var BuiltinSkipDirs = []string{
	"vendor",
	"node_modules",
	".git",
	"dist",
	"build",
	"__pycache__",
	".cache",
	"target",
	"bin",
	"out",
}

var BuiltinSkipPatterns = []string{
	"*.pb.go",
	"*.pb.gw.go",
	"*_generated.go",
	"*.min.js",
	"*.min.css",
	"*.lock",
	"*.sum",
	"package-lock.json",
	"yarn.lock",
	"pnpm-lock.yaml",
	"Cargo.lock",
	"poetry.lock",
}

var ExtensionLanguageMap = map[string]string{
	".go":  "go",
	".py":  "python",
	".ts":  "typescript",
	".tsx": "typescript",
	".js":  "javascript",
	".jsx": "javascript",
	".rs":  "rust",
	".mjs": "javascript",
	".cjs": "javascript",
}

type Filter struct {
	gitignoreMatchers []gitignore.IgnoreParser
	skipPatterns      []string
	maxFileSize       int64
	languages         map[string]bool
}

type FilterOption func(*Filter)

func WithSkipPatterns(patterns []string) FilterOption {
	return func(f *Filter) {
		f.skipPatterns = patterns
	}
}

func WithMaxFileSize(size int64) FilterOption {
	return func(f *Filter) {
		f.maxFileSize = size
	}
}

func WithLanguages(languages []string) FilterOption {
	return func(f *Filter) {
		if len(languages) > 0 {
			f.languages = make(map[string]bool)
			for _, lang := range languages {
				f.languages[lang] = true
			}
		}
	}
}

func NewFilter(gitignoreMatchers []gitignore.IgnoreParser, opts ...FilterOption) *Filter {
	f := &Filter{
		gitignoreMatchers: gitignoreMatchers,
		maxFileSize:       DefaultMaxFileSize,
		languages:         nil,
	}
	for _, opt := range opts {
		opt(f)
	}
	return f
}

func (f *Filter) ShouldInclude(path string, info os.FileInfo) bool {
	if info.IsDir() {
		return false
	}

	if !f.checkGitignore(path) {
		return false
	}

	if !f.checkSkipPatterns(path) {
		return false
	}

	if !f.checkBuiltinSkipDirs(path) {
		return false
	}

	if !f.checkBuiltinPatterns(path) {
		return false
	}

	if !f.checkFileSize(info) {
		return false
	}

	if !f.checkLanguage(path) {
		return false
	}

	return true
}

func (f *Filter) checkGitignore(path string) bool {
	for _, matcher := range f.gitignoreMatchers {
		if matcher.MatchesPath(path) {
			return false
		}
	}
	return true
}

func (f *Filter) checkSkipPatterns(path string) bool {
	for _, pattern := range f.skipPatterns {
		matched, err := filepath.Match(pattern, filepath.Base(path))
		if err == nil && matched {
			return false
		}
	}
	return true
}

func (f *Filter) checkBuiltinSkipDirs(path string) bool {
	parts := strings.Split(filepath.ToSlash(path), "/")
	for _, part := range parts {
		for _, skipDir := range BuiltinSkipDirs {
			if part == skipDir {
				return false
			}
		}
	}
	return true
}

func (f *Filter) checkBuiltinPatterns(path string) bool {
	base := filepath.Base(path)
	for _, pattern := range BuiltinSkipPatterns {
		matched, err := filepath.Match(pattern, base)
		if err == nil && matched {
			return false
		}
	}
	return true
}

func (f *Filter) checkFileSize(info os.FileInfo) bool {
	return info.Size() <= f.maxFileSize
}

func (f *Filter) checkLanguage(path string) bool {
	lang := DetectLanguage(path)
	if lang == "" {
		return false
	}
	if f.languages != nil {
		return f.languages[lang]
	}
	return true
}

func DetectLanguage(path string) string {
	ext := strings.ToLower(filepath.Ext(path))
	if lang, ok := ExtensionLanguageMap[ext]; ok {
		return lang
	}
	return ""
}
