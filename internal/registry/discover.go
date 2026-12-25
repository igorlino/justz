package registry

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Discover finds the command registry for the project that contains dir. In
// each directory it looks, in this order, for any .<name>/config/commands.json
// (sorted by name), then config/commands.json, then just/commands.json. It
// starts in dir and walks up through the parents, and stops after the first
// directory that contains a .git entry (the project root) or at the
// filesystem root, so it never wanders into an unrelated project.
func Discover(dir string) (string, error) {
	start := dir
	for {
		if found, ok := discoverIn(dir); ok {
			return found, nil
		}
		if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
			break
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return "", fmt.Errorf("no commands.json found in %s or its parents (looked in .*/config, config and just)", start)
}

func discoverIn(dir string) (string, bool) {
	var candidates []string
	// ReadDir sorts by name and treats dir literally. Using Glob here would
	// interpret metacharacters in the project's own path as a pattern.
	entries, _ := os.ReadDir(dir)
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".") {
			candidates = append(candidates, filepath.Join(dir, entry.Name(), "config", "commands.json"))
		}
	}
	candidates = append(candidates,
		filepath.Join(dir, "config", "commands.json"),
		filepath.Join(dir, "just", "commands.json"),
	)
	for _, c := range candidates {
		if info, err := os.Stat(c); err == nil && info.Mode().IsRegular() {
			return c, true
		}
	}
	return "", false
}

// Home is the directory whose justfile a registry documents: the directory
// Discover found it in. config/commands.json and just/commands.json are one
// level below it, .<name>/config/commands.json two.
func Home(path string) string {
	dir := filepath.Dir(filepath.Dir(path)) // the parent of config/ or just/
	if filepath.Base(filepath.Dir(path)) == "config" && strings.HasPrefix(filepath.Base(dir), ".") {
		return filepath.Dir(dir)
	}
	return dir
}
