package worktree

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
)

const (
	statusMergedish = "merged-ish"
	statusDiff      = "DIFF"
	statusDetached  = "detached"
	statusMissing   = "MISSING"
	statusCurrent   = "current"
	statusPrimary   = "primary"

	dirtyClean = "clean"
	dirtyDirty = "DIRTY"
	dirtyNA    = "n/a"
)

type cleanupEntry struct {
	Path       string
	Branch     string
	Detached   bool
	Status     string
	Dirty      string
	Removable  bool
	Missing    bool
	IsCurrent  bool
	IsPrimary  bool
	Index      int
	BlockError error
}

func Cleanup(base string, assumeYes bool, in io.Reader, out io.Writer, errOut io.Writer) error {
	if strings.TrimSpace(base) == "" {
		return fmt.Errorf("base ref cannot be empty")
	}

	if err := fetchPrune(); err != nil {
		fmt.Fprintf(errOut, "warning: fetch --prune skipped: %v\n", err)
	}

	entries, err := listWorktrees()
	if err != nil {
		return fmt.Errorf("list worktrees: %w", err)
	}
	if len(entries) == 0 {
		fmt.Fprintln(out, "no worktrees found")
		return nil
	}

	currentPath, _ := currentWorktreePath()

	fmt.Fprintf(out, "\nBase for merge check: %s\n\n", base)
	fmt.Fprintf(out, "%-4s %-55s %-25s %-12s %-8s\n", "IDX", "WORKTREE", "BRANCH", "STATUS", "DIRTY")
	fmt.Fprintf(out, "%-4s %-55s %-25s %-12s %-8s\n", "---", "--------", "------", "------", "-----")

	safeIndexes := make([]int, 0)
	for index := range entries {
		entry := &entries[index]
		entry.Index = index
		evaluateEntry(entry, base, currentPath)

		fmt.Fprintf(out, "%-4d %-55s %-25s %-12s %-8s\n", entry.Index, entry.Path, entry.Branch, entry.Status, entry.Dirty)
		if entry.Removable {
			safeIndexes = append(safeIndexes, entry.Index)
		}
	}

	fmt.Fprintln(out)
	fmt.Fprintf(out, "Safe candidates (merged-ish + clean): %d\n", len(safeIndexes))
	if len(safeIndexes) > 0 {
		fmt.Fprintf(out, "Indexes: %s\n", joinIndexes(safeIndexes))
	}

	fmt.Fprintln(out)
	fmt.Fprintln(out, "What this command will remove if you choose:")
	fmt.Fprintln(out, "  - ONLY worktrees that are merged-ish + clean")
	fmt.Fprintln(out, "What it will NOT remove automatically:")
	fmt.Fprintf(out, "  - %s (still has changes vs %s)\n", statusDiff, base)
	fmt.Fprintln(out, "  - DIRTY (uncommitted changes)")
	fmt.Fprintln(out, "  - detached (needs manual inspection)")
	fmt.Fprintln(out, "  - primary (main checkout worktree)")
	fmt.Fprintln(out, "  - current (the worktree you are running from)")
	fmt.Fprintln(out, "  - MISSING (handled via prune only)")

	if len(safeIndexes) == 0 {
		fmt.Fprintln(out)
		fmt.Fprintln(out, "No safe candidates to remove.")
		fmt.Fprintln(out, "Pruning stale worktree metadata...")
		if err := pruneWorktrees(); err != nil {
			return fmt.Errorf("worktree prune failed: %w", err)
		}
		fmt.Fprintln(out, "Done.")
		return nil
	}

	if !assumeYes {
		fmt.Fprintln(out)
		fmt.Fprint(out, "Remove safe candidates? Type 'yes' to proceed: ")

		reader := bufio.NewReader(in)
		answer, readErr := reader.ReadString('\n')
		if readErr != nil && readErr != io.EOF {
			return fmt.Errorf("read confirmation: %w", readErr)
		}

		if strings.TrimSpace(answer) != "yes" {
			fmt.Fprintln(out)
			fmt.Fprintln(out, "No changes made.")
			return nil
		}
	}

	for _, index := range safeIndexes {
		entry := entries[index]
		fmt.Fprintln(out)
		fmt.Fprintf(out, "Removing worktree: %s\n", entry.Path)
		if err := removeWorktree(entry.Path); err != nil {
			fmt.Fprintf(errOut, "failed to remove %s: %v\n", entry.Path, err)
		}
	}

	fmt.Fprintln(out)
	fmt.Fprintln(out, "Pruning stale worktree metadata...")
	if err := pruneWorktrees(); err != nil {
		return fmt.Errorf("worktree prune failed: %w", err)
	}

	fmt.Fprintln(out)
	fmt.Fprintln(out, "Done.")

	return nil
}

func evaluateEntry(entry *cleanupEntry, base string, currentPath string) {
	entry.Dirty = dirtyNA
	entry.Status = statusDiff
	entry.IsCurrent = currentPath != "" && samePath(entry.Path, currentPath)
	entry.IsPrimary = false

	if isPrimary, ok := isPrimaryWorktree(entry.Path); ok {
		entry.IsPrimary = isPrimary
	}

	if entry.IsCurrent {
		entry.Status = statusCurrent
		if isDirty, ok := worktreeDirty(entry.Path); ok {
			if isDirty {
				entry.Dirty = dirtyDirty
			} else {
				entry.Dirty = dirtyClean
			}
		}
		return
	}

	if entry.IsPrimary {
		entry.Status = statusPrimary
		if isDirty, ok := worktreeDirty(entry.Path); ok {
			if isDirty {
				entry.Dirty = dirtyDirty
			} else {
				entry.Dirty = dirtyClean
			}
		}
		return
	}

	if _, err := os.Stat(entry.Path); err != nil {
		entry.Missing = true
		entry.Status = statusMissing
		entry.Dirty = dirtyNA
		return
	}

	if isDirty, ok := worktreeDirty(entry.Path); ok {
		if isDirty {
			entry.Dirty = dirtyDirty
		} else {
			entry.Dirty = dirtyClean
		}
	}

	if entry.Detached {
		entry.Status = statusDetached
		return
	}

	if entry.Branch == "" {
		entry.Status = statusDiff
		return
	}

	if isMergedish(base, entry.Branch) {
		entry.Status = statusMergedish
	} else {
		entry.Status = statusDiff
	}

	entry.Removable = entry.Status == statusMergedish && entry.Dirty == dirtyClean
}

func fetchPrune() error {
	cmd := exec.Command("git", "fetch", "--prune")
	return cmd.Run()
}

func listWorktrees() ([]cleanupEntry, error) {
	cmd := exec.Command("git", "worktree", "list", "--porcelain")
	output, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	entries := make([]cleanupEntry, 0)
	blocks := bytes.Split(output, []byte("\n\n"))
	for _, block := range blocks {
		block = bytes.TrimSpace(block)
		if len(block) == 0 {
			continue
		}

		entry := cleanupEntry{}
		lines := bytes.Split(block, []byte("\n"))
		for _, raw := range lines {
			line := string(bytes.TrimSpace(raw))
			switch {
			case strings.HasPrefix(line, "worktree "):
				entry.Path = strings.TrimPrefix(line, "worktree ")
			case strings.HasPrefix(line, "branch "):
				branch := strings.TrimPrefix(line, "branch ")
				entry.Branch = strings.TrimPrefix(branch, "refs/heads/")
			case line == "detached":
				entry.Detached = true
				entry.Branch = "(detached)"
			}
		}

		if entry.Path == "" {
			continue
		}

		entries = append(entries, entry)
	}

	return entries, nil
}

func currentWorktreePath() (string, error) {
	cmd := exec.Command("git", "rev-parse", "--show-toplevel")
	output, err := cmd.Output()
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(string(output)), nil
}

func worktreeDirty(path string) (bool, bool) {
	cmd := exec.Command("git", "-C", path, "status", "--porcelain")
	output, err := cmd.Output()
	if err != nil {
		return false, false
	}

	return len(bytes.TrimSpace(output)) > 0, true
}

func isPrimaryWorktree(path string) (bool, bool) {
	cmd := exec.Command("git", "-C", path, "rev-parse", "--git-dir", "--git-common-dir")
	output, err := cmd.Output()
	if err != nil {
		return false, false
	}

	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	if len(lines) < 2 {
		return false, false
	}

	gitDir := strings.TrimSpace(lines[0])
	commonDir := strings.TrimSpace(lines[1])

	return samePath(gitDir, commonDir), true
}

func isMergedish(base string, branch string) bool {
	cmd := exec.Command("git", "diff", "--quiet", base+"..."+branch)
	if err := cmd.Run(); err != nil {
		return false
	}

	return true
}

func removeWorktree(path string) error {
	cmd := exec.Command("git", "worktree", "remove", path)
	return cmd.Run()
}

func pruneWorktrees() error {
	cmd := exec.Command("git", "worktree", "prune")
	return cmd.Run()
}

func joinIndexes(indexes []int) string {
	parts := make([]string, 0, len(indexes))
	for _, index := range indexes {
		parts = append(parts, fmt.Sprintf("%d", index))
	}

	return strings.Join(parts, " ")
}

func samePath(a string, b string) bool {
	left := strings.TrimSuffix(a, string(os.PathSeparator))
	right := strings.TrimSuffix(b, string(os.PathSeparator))
	return left == right
}
