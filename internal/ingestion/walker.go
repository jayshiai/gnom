package ingestion

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"

	"github.com/jayshiai/gnom/internal/types"
	gitignore "github.com/sabhiram/go-gitignore"
)

type Walker struct {
	root   string
	filter *Filter
}

func NewWalker(root string, filter *Filter) *Walker {
	return &Walker{
		root:   root,
		filter: filter,
	}
}

func (w *Walker) Walk(ctx context.Context) ([]types.FileRecord, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	var records []types.FileRecord

	err := filepath.Walk(w.root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if err := ctx.Err(); err != nil {
			return err
		}

		relPath, err := filepath.Rel(w.root, path)
		if err != nil {
			return err
		}

		if relPath == "." {
			return nil
		}

		if info.IsDir() {
			if !w.filter.checkBuiltinSkipDirs(relPath) {
				return filepath.SkipDir
			}
			return nil
		}

		if !w.filter.ShouldInclude(relPath, info) {
			return nil
		}

		content, err := os.ReadFile(path)
		if err != nil {
			return nil
		}

		hash := computeHash(content)
		lang := DetectLanguage(relPath)

		records = append(records, types.FileRecord{
			Path:         path,
			RelativePath: relPath,
			Hash:         hash,
			Language:     lang,
			Bytes:        content,
		})

		return nil
	})

	if err != nil {
		return nil, err
	}

	return records, nil
}

func computeHash(content []byte) string {
	h := sha256.Sum256(content)
	return hex.EncodeToString(h[:])
}

func LoadGitignores(root string) ([]gitignore.IgnoreParser, error) {
	var matchers []gitignore.IgnoreParser

	gitignorePath := filepath.Join(root, ".gitignore")
	if _, err := os.Stat(gitignorePath); err == nil {
		matcher, err := gitignore.CompileIgnoreFile(gitignorePath)
		if err != nil {
			return nil, err
		}
		matchers = append(matchers, matcher)
	}

	return matchers, nil
}
