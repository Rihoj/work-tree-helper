package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"work-tree-helper/internal/reposcan"
	"work-tree-helper/internal/selection"
	"work-tree-helper/internal/ssh"
	"work-tree-helper/internal/workspace"
	"work-tree-helper/internal/worktree"
)

const defaultRoot = "."

func main() {
	var branch string
	var base string
	var root string
	var output string
	var sshTTL string

	flag.StringVar(&branch, "branch", "", "branch name for worktrees and workspace")
	flag.StringVar(&base, "base", "main", "base branch for git wtn")
	flag.StringVar(&root, "root", defaultRoot, "repo root to scan for repositories")
	flag.StringVar(&output, "output", "", "path for the .code-workspace file")
	flag.StringVar(&sshTTL, "ssh-ttl", "1h", "ssh-add key lifetime (empty to skip -t)")
	flag.Parse()

	root = expandUserHome(root)

	if branch == "" {
		fmt.Fprintln(os.Stderr, "missing required --branch")
		os.Exit(2)
	}

	if err := ssh.AddDefaultKey(sshTTL); err != nil {
		fmt.Fprintf(os.Stderr, "ssh key prompt skipped: %v\n", err)
	}

	repos, err := reposcan.Scan(root)
	if err != nil {
		fatalf("scan failed: %v", err)
	}
	if len(repos) == 0 {
		fatalf("no repositories found under %s", root)
	}

	selected, err := selection.Select(repos)
	if err != nil {
		fatalf("selection failed: %v", err)
	}

	successes, failures := worktree.Create(selected, branch, base)
	for _, failure := range failures {
		fmt.Fprintf(os.Stderr, "wtn failed for %s: %v\n%s\n", failure.Repo.Name, failure.Err, failure.Output)
	}
	if len(successes) == 0 {
		fatalf("no worktrees created")
	}

	if output == "" {
		output = filepath.Join(root, branch+".code-workspace")
	}

	if err := workspace.Write(output, successes, branch); err != nil {
		fatalf("workspace write failed: %v", err)
	}

	fmt.Printf("workspace written: %s\n", output)
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}

func expandUserHome(path string) string {
	if path == "~" {
		home, err := os.UserHomeDir()
		if err != nil {
			return path
		}
		return home
	}

	if strings.HasPrefix(path, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return path
		}
		return filepath.Join(home, path[2:])
	}

	return path
}
