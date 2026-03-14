package ingestion

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/go-git/go-git/v5"
)

type CloneResult struct {
	LocalPath  string
	Cleanup    func()
	CommitHash string
	RepoName   string
}

func CloneOrResolve(ctx context.Context, pathOrURL string) (*CloneResult, error) {
	if isGitURL(pathOrURL) {
		return cloneRemote(ctx, pathOrURL)
	}
	return resolveLocal(pathOrURL)
}

func isGitURL(s string) bool {
	if strings.HasPrefix(s, "git@") {
		return true
	}
	if strings.HasPrefix(s, "https://") || strings.HasPrefix(s, "http://") {
		u, err := url.Parse(s)
		if err != nil {
			return false
		}
		return u.Host != ""
	}
	return false
}

func cloneRemote(ctx context.Context, gitURL string) (*CloneResult, error) {
	tmpDir, err := os.MkdirTemp("", "gnom-clone-*")
	if err != nil {
		return nil, fmt.Errorf("create temp directory: %w", err)
	}

	repoName := extractRepoName(gitURL)
	clonePath := filepath.Join(tmpDir, repoName)

	_, err = git.PlainCloneContext(ctx, clonePath, false, &git.CloneOptions{
		URL:          gitURL,
		SingleBranch: true,
		Depth:        1,
	})
	if err != nil {
		os.RemoveAll(tmpDir)
		return nil, fmt.Errorf("clone repository: %w", err)
	}

	commitHash, err := getHeadCommit(clonePath)
	if err != nil {
		commitHash = ""
	}

	return &CloneResult{
		LocalPath:  clonePath,
		CommitHash: commitHash,
		RepoName:   repoName,
		Cleanup: func() {
			os.RemoveAll(tmpDir)
		},
	}, nil
}

func resolveLocal(path string) (*CloneResult, error) {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("resolve absolute path: %w", err)
	}

	info, err := os.Stat(absPath)
	if err != nil {
		return nil, fmt.Errorf("stat path: %w", err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("path is not a directory: %s", absPath)
	}

	commitHash, err := getHeadCommit(absPath)
	if err != nil {
		commitHash = ""
	}

	repoName := filepath.Base(absPath)

	return &CloneResult{
		LocalPath:  absPath,
		CommitHash: commitHash,
		RepoName:   repoName,
		Cleanup:    func() {},
	}, nil
}

func extractRepoName(gitURL string) string {
	if strings.HasPrefix(gitURL, "git@") {
		parts := strings.Split(gitURL, ":")
		if len(parts) == 2 {
			name := parts[1]
			name = strings.TrimSuffix(name, ".git")
			name = filepath.Base(name)
			return name
		}
	}

	u, err := url.Parse(gitURL)
	if err != nil {
		return "repo"
	}

	name := filepath.Base(u.Path)
	name = strings.TrimSuffix(name, ".git")
	return name
}

func getHeadCommit(repoPath string) (string, error) {
	repo, err := git.PlainOpen(repoPath)
	if err != nil {
		return "", err
	}

	ref, err := repo.Head()
	if err != nil {
		return "", err
	}

	return ref.Hash().String(), nil
}

func GetCommitHash(repoPath string) string {
	hash, err := getHeadCommit(repoPath)
	if err != nil {
		return ""
	}
	return hash
}

func ResolveOutputDir(outputDir string, repoName string) string {
	if outputDir != "" {
		abs, err := filepath.Abs(outputDir)
		if err == nil {
			return abs
		}
		return outputDir
	}
	cwd, err := os.Getwd()
	if err != nil {
		return filepath.Join(".", ".gnom", repoName)
	}
	return filepath.Join(cwd, ".gnom", repoName)
}
