package worktree

import (
	"os/exec"

	"work-tree-helper/internal/model"
)

type Failure struct {
	Repo   model.Repo
	Err    error
	Output string
}

func Create(repos []model.Repo, branch string, base string) ([]model.Repo, []Failure) {
	successes := make([]model.Repo, 0, len(repos))
	failures := make([]Failure, 0)

	for _, repo := range repos {
		args := []string{"-C", repo.Path, "wtn", branch}
		if base != "" {
			args = append(args, base)
		}

		cmd := exec.Command("git", args...)
		output, err := cmd.CombinedOutput()
		if err != nil {
			failures = append(failures, Failure{Repo: repo, Err: err, Output: string(output)})
			continue
		}

		successes = append(successes, repo)
	}

	return successes, failures
}
