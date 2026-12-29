package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/igorlino/justz/internal/orderedjson"
	"github.com/igorlino/justz/internal/registry"
	"github.com/igorlino/justz/internal/resolve"
	"github.com/igorlino/justz/internal/shim"
	"github.com/igorlino/justz/internal/textsafe"
)

// runAs is what a shim stub starts: justz --as <name> [arguments...]. The shim
// name picks the registered justfile, so the command works from any directory.
//
// A shim runs just on its justfile. When the first argument is a bare command
// name, it is run without its group ("git" for "tool git") if the project's
// registry says exactly one group has it. Anything else goes to just
// unchanged, so the shim never gets in the way.
func runAs(args []string, e env) int {
	if len(args) == 0 {
		fmt.Fprintln(e.stderr, "justz: --as needs a shim name")
		return 2
	}
	name, rest := args[0], args[1:]

	d, err := shim.DefaultDirs()
	if err != nil {
		fmt.Fprintf(e.stderr, "justz: %v\n", err)
		return 1
	}
	reg, err := d.Load()
	if err != nil {
		fmt.Fprintf(e.stderr, "justz: %v\n", err)
		return 1
	}
	entry, isHelp, ok := findShim(reg, name)
	if !ok {
		fmt.Fprintf(e.stderr, "justz: there is no shim named %q (see: justz shim list)\n", name)
		return 2
	}
	if isHelp {
		if info, err := os.Stat(entry.Justfile); err != nil || info.IsDir() {
			fmt.Fprintf(e.stderr, "%s: the justfile %s is gone. Check with: justz shim doctor\n", name, entry.Justfile)
			return 2
		}
		return runHelpAt(filepath.Dir(entry.Justfile), name, rest, e)
	}

	return execShim(entry.Name, entry.Justfile, entry.Soft, rest, e)
}

// execShim runs just for a shim named label on justfile. rest are the
// arguments the user typed.
func execShim(label, justfile string, soft bool, rest []string, e env) int {
	if info, err := os.Stat(justfile); err != nil || info.IsDir() {
		if soft {
			return e.execJust(append([]string{"--justfile", justfile}, rest...))
		}
		fmt.Fprintf(e.stderr, "%s: the justfile %s is gone. Check with: justz shim doctor\n", label, justfile)
		return 2
	}

	// --which <name> says what a bare name would run, without running it.
	if len(rest) > 0 && rest[0] == "--which" {
		if len(rest) != 2 {
			fmt.Fprintf(e.stderr, "%s: --which needs exactly one name\n", label)
			return 2
		}
		return resolveIn(e, justfile, rest[1], false, label)
	}

	justArgs := append([]string{"--justfile", justfile}, rest...)

	// A project answers --help and --version for its command itself when its
	// justfile has a recipe named help or version: the shim is the command of
	// the project then, and the answer of just is about just. A private recipe
	// counts, so that the answer need not be a command of the project.
	if len(rest) == 1 {
		recipe := map[string]string{"--help": "help", "-h": "help", "--version": "version", "-V": "version"}[rest[0]]
		if recipe != "" {
			if proj, err := loadProject(e, justfile); err == nil && proj.Known[recipe] {
				return e.execJust([]string{"--justfile", justfile, recipe})
			}
		}
	}

	// The help of just says nothing about the shim, so say what it adds first.
	// A bare name finds its group only where a registry has groups.
	if len(rest) == 1 && (rest[0] == "--help" || rest[0] == "-h") && os.Getenv("JUSTZ_QUIET") != "1" {
		adds := "Every argument goes to just."
		if proj, err := loadProject(e, justfile); err == nil && proj.Registry != nil {
			adds = fmt.Sprintf("A bare command name finds its group (%s --which NAME shows what it runs), and every other argument goes to just.", label)
		}
		fmt.Fprintf(e.stderr, "%s runs just for %s. %s The help of just follows.\n\n", label, justfile, adds)
	}

	// Only a plain word in first place can be a bare command name.
	if len(rest) > 0 && rest[0] != "" && rest[0][0] != '-' {
		if proj, err := loadProject(e, justfile); err == nil && proj.Registry != nil {
			res := resolve.Exact(proj.Registry, proj.RootRecipes, rest[0])
			switch res.Kind {
			case resolve.Found:
				m := res.Matches[0]
				if os.Getenv("JUSTZ_QUIET") != "1" {
					fmt.Fprintf(e.stderr, "%s: %s %s\n", label, m.Group, m.Command)
				}
				justArgs = append([]string{"--justfile", justfile, m.Group, m.Command}, rest[1:]...)
			case resolve.None:
				// A root group is not something just runs: its commands run by
				// their own name. A bare call shows the group, as a module's
				// default recipe lists the module.
				if res.Reason == resolve.ReasonGroup && len(rest) == 1 && registry.IsRootGroup(rest[0], proj.Registry.Get("groups").Get(rest[0])) {
					return runHelpAt(filepath.Dir(justfile), label, rest, e)
				}
				// A word that is no command of the registry and nothing that
				// just knows is a mistake of the person. just would say so
				// with exit code 1, the code of a recipe that failed; a wrong
				// command is a usage error, as an ambiguous name is.
				if res.Reason == resolve.ReasonUnknown && len(proj.Known) > 0 && !proj.Known[rest[0]] && !strings.ContainsAny(rest[0], "=/:") {
					fmt.Fprintf(e.stderr, "%s: there is no command %q.", label, rest[0])
					if near := nearest(rest[0], commandWords(proj)); near != "" {
						fmt.Fprintf(e.stderr, " Did you mean %s %s?", label, near)
					}
					fmt.Fprintf(e.stderr, "\nSee the commands with: %s\n", label)
					return 2
				}
			case resolve.Ambiguous:
				fmt.Fprintf(e.stderr, "%s: %q is ambiguous. It could be:\n", label, rest[0])
				for _, m := range res.Matches {
					fmt.Fprintf(e.stderr, "  %s %s %s\n", label, m.Group, m.Command)
				}
				fmt.Fprintf(e.stderr, "Use the full path, or check with: %s --which %s\n", label, rest[0])
				return 2
			}
		}
	}
	return e.execJust(justArgs)
}

// findShim matches a name against shim names and help names.
func findShim(reg shim.Registry, name string) (entry shim.Entry, isHelp, ok bool) {
	for _, s := range reg.Shims {
		if s.Name == name {
			return s, false, true
		}
		if s.HelpName() == name {
			return s, true, true
		}
	}
	return shim.Entry{}, false, false
}

// invokedAs returns "jz" or "jzh" when the justz binary was started under one
// of those names (a link to it), and "" otherwise.
func invokedAs(argv0 string) string {
	base := strings.ToLower(filepath.Base(argv0))
	base = strings.TrimSuffix(base, ".exe")
	if base == "jz" || base == "jzh" {
		return base
	}
	return ""
}

// runLocal is the built-in jz shortcut: it behaves like a shim for the justfile
// of the current project, found by walking up from the working directory.
func runLocal(name string, rest []string, e env) int {
	cwd, err := os.Getwd()
	if err != nil {
		fmt.Fprintf(e.stderr, "%s: %v\n", name, err)
		return 1
	}
	if name == "jzh" {
		return runHelpAt(cwd, name, rest, e)
	}
	justfile, err := shim.FindJustfile(cwd)
	if err != nil {
		fmt.Fprintf(e.stderr, "%s: %v\n", name, err)
		return 2
	}
	return execShim(name, justfile, false, rest, e)
}

// commandWords lists what a person can type after the shim: the public recipes
// of the justfile, and each command of the registry with its group.
func commandWords(proj *projectInfo) []string {
	var out []string
	for name := range proj.RootRecipes {
		out = append(out, name)
	}
	groups := proj.Registry.Get("groups")
	if groups == nil || groups.Kind != orderedjson.Object {
		return out
	}
	for _, g := range groups.Obj {
		cmds := g.Val.Get("commands")
		if cmds == nil || cmds.Kind != orderedjson.Object {
			continue
		}
		bare := g.Key == "core" || registry.IsRootGroup(g.Key, g.Val)
		if !bare {
			out = append(out, registry.GroupName(g.Key))
		}
		for _, c := range cmds.Obj {
			if bare {
				out = append(out, c.Key)
			} else {
				out = append(out, registry.GroupName(g.Key)+" "+c.Key)
			}
		}
	}
	return out
}

// nearest picks the candidate whose last word is closest to word, when it is
// close enough to be a typing mistake: at most a third of the letters differ.
// Among equals the first in A to Z order wins, so the answer does not change
// from run to run.
func nearest(word string, candidates []string) string {
	best, bestDist := "", len(word)/3+1
	sort.Strings(candidates)
	for _, c := range candidates {
		last := c
		if i := strings.LastIndex(c, " "); i >= 0 {
			last = c[i+1:]
		}
		if d := editDistance(word, last); d < bestDist {
			best, bestDist = c, d
		}
	}
	return textsafe.Line(best)
}

// editDistance is the number of single-letter changes between a and b: a
// letter added, removed or replaced, or two neighbours swapped.
func editDistance(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	rows := make([][]int, len(ra)+1)
	for i := range rows {
		rows[i] = make([]int, len(rb)+1)
		rows[i][0] = i
	}
	for j := range rows[0] {
		rows[0][j] = j
	}
	for i := 1; i <= len(ra); i++ {
		for j := 1; j <= len(rb); j++ {
			cost := 1
			if ra[i-1] == rb[j-1] {
				cost = 0
			}
			rows[i][j] = min(rows[i-1][j]+1, rows[i][j-1]+1, rows[i-1][j-1]+cost)
			if i > 1 && j > 1 && ra[i-1] == rb[j-2] && ra[i-2] == rb[j-1] {
				rows[i][j] = min(rows[i][j], rows[i-2][j-2]+1)
			}
		}
	}
	return rows[len(ra)][len(rb)]
}
