package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func main() {
	args := parseArgs(os.Args[1:])
	if len(args.patterns) == 0 {
		fmt.Fprintf(os.Stderr, "Usage: treefind [--expand] <pattern>... [directory]\n")
		fmt.Fprintf(os.Stderr, "\nSearch for files/dirs and show the tree structure above matches.\n")
		fmt.Fprintf(os.Stderr, "Multiple patterns are ANDed: every pattern must match somewhere in the path.\n")
		fmt.Fprintf(os.Stderr, "Matching is case-insensitive against the full relative path.\n")
		fmt.Fprintf(os.Stderr, "\nOptions:\n")
		fmt.Fprintf(os.Stderr, "  --expand  Also show the full subtree below matching directories\n")
		fmt.Fprintf(os.Stderr, "\nExamples:\n")
		fmt.Fprintf(os.Stderr, "  treefind migration              # paths containing \"migration\"\n")
		fmt.Fprintf(os.Stderr, "  treefind coworker orchestrator   # paths containing both words\n")
		fmt.Fprintf(os.Stderr, "  treefind Button packages/ui      # search in a subdirectory\n")
		os.Exit(1)
	}

	root, err := filepath.Abs(args.root)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error resolving path: %v\n", err)
		os.Exit(1)
	}

	matches := findMatches(root, args.patterns)
	if len(matches) == 0 {
		os.Exit(0)
	}

	visible := buildVisibleSet(matches)
	if args.expand {
		expandDirs(root, matches, visible)
	}

	fmt.Println(filepath.Base(root))
	printTree(root, root, visible, "")
}

type config struct {
	patterns []string
	root     string
	expand   bool
}

func parseArgs(args []string) config {
	c := config{root: "."}
	var positional []string
	for _, a := range args {
		switch {
		case a == "--expand":
			c.expand = true
		case strings.HasPrefix(a, "-"):
			fmt.Fprintf(os.Stderr, "Unknown flag: %s\n", a)
			os.Exit(1)
		default:
			positional = append(positional, a)
		}
	}

	// The last positional arg is the directory if it exists on disk.
	// Everything else is a pattern.
	if len(positional) > 1 {
		last := positional[len(positional)-1]
		if info, err := os.Stat(last); err == nil && info.IsDir() {
			c.root = last
			positional = positional[:len(positional)-1]
		}
	}

	for _, p := range positional {
		c.patterns = append(c.patterns, strings.ToLower(p))
	}
	return c
}

var skipDirs = map[string]bool{
	".git":         true,
	"node_modules": true,
	".next":        true,
	"__pycache__":  true,
	".yarn":        true,
	".turbo":       true,
	"dist":         true,
	".build":       true,
}

func shouldSkip(name string) bool {
	return skipDirs[name]
}

func matchesAll(path string, patterns []string) bool {
	lower := strings.ToLower(path)
	for _, p := range patterns {
		if !strings.Contains(lower, p) {
			return false
		}
	}
	return true
}

func findMatches(root string, patterns []string) []string {
	var matches []string
	filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if info.IsDir() && shouldSkip(info.Name()) {
			return filepath.SkipDir
		}
		rel, _ := filepath.Rel(root, path)
		if rel == "." {
			return nil
		}
		if matchesAll(rel, patterns) {
			matches = append(matches, rel)
		}
		return nil
	})
	return matches
}

func buildVisibleSet(matches []string) map[string]bool {
	visible := make(map[string]bool)
	for _, m := range matches {
		visible[m] = true
		dir := filepath.Dir(m)
		for dir != "." {
			visible[dir] = true
			dir = filepath.Dir(dir)
		}
	}
	return visible
}

func expandDirs(root string, matches []string, visible map[string]bool) {
	for _, m := range matches {
		full := filepath.Join(root, m)
		info, err := os.Stat(full)
		if err != nil || !info.IsDir() {
			continue
		}
		filepath.Walk(full, func(path string, fi os.FileInfo, err error) error {
			if err != nil {
				return nil
			}
			if fi.IsDir() && shouldSkip(fi.Name()) {
				return filepath.SkipDir
			}
			rel, _ := filepath.Rel(root, path)
			visible[rel] = true
			return nil
		})
	}
}

func printTree(walkRoot, dir string, visible map[string]bool, prefix string) {
	children := visibleChildren(walkRoot, dir, visible)
	for i, name := range children {
		last := i == len(children)-1
		connector := "├── "
		childPrefix := "│   "
		if last {
			connector = "└── "
			childPrefix = "    "
		}

		fmt.Printf("%s%s%s\n", prefix, connector, name)

		childPath := filepath.Join(dir, name)
		info, err := os.Stat(childPath)
		if err == nil && info.IsDir() {
			printTree(walkRoot, childPath, visible, prefix+childPrefix)
		}
	}
}

func visibleChildren(walkRoot, dir string, visible map[string]bool) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}

	var dirs, files []string
	for _, e := range entries {
		if shouldSkip(e.Name()) {
			continue
		}
		childAbs := filepath.Join(dir, e.Name())
		rel, _ := filepath.Rel(walkRoot, childAbs)
		if !visible[rel] {
			continue
		}
		if e.IsDir() {
			dirs = append(dirs, e.Name())
		} else {
			files = append(files, e.Name())
		}
	}

	sort.Strings(dirs)
	sort.Strings(files)
	return append(dirs, files...)
}
