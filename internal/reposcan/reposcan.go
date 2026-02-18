package reposcan

import (
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"work-tree-helper/internal/model"
)

func Scan(root string) ([]model.Repo, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}

	repos := make([]model.Repo, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		name := entry.Name()
		repoPath := filepath.Join(root, name)

		commonDir, err := gitCommonDir(repoPath)
		if err != nil {
			continue
		}
		if isWorktree(commonDir) {
			continue
		}

		repos = append(repos, model.Repo{Name: name, Path: repoPath})
	}

	sort.Slice(repos, func(i, j int) bool {
		return strings.ToLower(repos[i].Name) < strings.ToLower(repos[j].Name)
	})

	return repos, nil
}

func gitCommonDir(repoPath string) (string, error) {
	cmd := exec.Command("git", "-C", repoPath, "rev-parse", "--git-common-dir")
	output, err := cmd.Output()
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(string(output)), nil
}

func isWorktree(commonDir string) bool {
	commonDir = strings.TrimSuffix(commonDir, string(os.PathSeparator))
	return commonDir != ".git" && commonDir != "./.git"
}
