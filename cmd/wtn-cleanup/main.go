package main

import (
	"flag"
	"fmt"
	"os"

	"work-tree-helper/internal/worktree"
)

func main() {
	var base string
	var yes bool

	flag.StringVar(&base, "base", "origin/main", "base ref for merged-ish check")
	flag.BoolVar(&yes, "yes", false, "remove safe candidates without interactive prompt")
	flag.Parse()

	if err := worktree.Cleanup(base, yes, os.Stdin, os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
