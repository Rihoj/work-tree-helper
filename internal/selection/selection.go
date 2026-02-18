package selection

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"work-tree-helper/internal/model"
)

func Select(repos []model.Repo) ([]model.Repo, error) {
	if len(repos) == 0 {
		return nil, errors.New("no repositories found")
	}
	if _, err := exec.LookPath("fzf"); err != nil {
		return nil, errors.New("fzf not found in PATH")
	}

	input := buildInput(repos)
	cmd := exec.Command("fzf", "--multi", "--prompt=Select repos> ")
	cmd.Stdin = strings.NewReader(input)
	cmd.Stderr = os.Stderr

	var output bytes.Buffer
	cmd.Stdout = &output

	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("fzf selection failed: %w", err)
	}

	selectedNames := parseSelection(output.String())
	if len(selectedNames) == 0 {
		return nil, errors.New("no repositories selected")
	}

	selectedRepos, err := mapSelection(repos, selectedNames)
	if err != nil {
		return nil, err
	}

	return selectedRepos, nil
}

func buildInput(repos []model.Repo) string {
	lines := make([]string, 0, len(repos))
	for _, repo := range repos {
		lines = append(lines, repo.Name)
	}
	return strings.Join(lines, "\n")
}

func parseSelection(output string) []string {
	output = strings.TrimSpace(output)
	if output == "" {
		return nil
	}

	return strings.Split(output, "\n")
}

func mapSelection(repos []model.Repo, selectedNames []string) ([]model.Repo, error) {
	repoByName := make(map[string]model.Repo, len(repos))
	for _, repo := range repos {
		if _, exists := repoByName[repo.Name]; exists {
			return nil, fmt.Errorf("duplicate repository name: %s", repo.Name)
		}
		repoByName[repo.Name] = repo
	}

	selected := make([]model.Repo, 0, len(selectedNames))
	for _, name := range selectedNames {
		repo, ok := repoByName[name]
		if !ok {
			return nil, fmt.Errorf("selected repository not found: %s", name)
		}
		selected = append(selected, repo)
	}

	return selected, nil
}
