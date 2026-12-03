package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"golang.org/x/term"

	"github.com/igorlino/justz/internal/help"
	"github.com/igorlino/justz/internal/orderedjson"
	"github.com/igorlino/justz/internal/registry"
	"github.com/igorlino/justz/internal/shim"
	"github.com/igorlino/justz/internal/textsafe"
)

const helpUsage = `Usage: justz help [flags] [group] [command]

Show the commands of the current project. They are read from its command
registry (commands.json), else from the personal overlay
(.just-local-rich.json), else from the justfile itself.

  (no words)         A compact summary: core commands, then each group. Core
                     commands are listed under the [group] of their recipe,
                     read through just --dump
  --expanded         The full reference: every group with its commands
  <group>            One group: its usage, commands, and the examples of the
                     group
  [group] <command>  One command: how to invoke it, examples, options, details.
                     The examples are the command's example, its own examples
                     and the examples of the group that mention it, as one
                     list sorted by command line; each is listed once
  --wide, -w         Add example columns (on by default from 100 columns)
  --json, -j         Print the same information as JSON for tools and agents.
                     With --expanded and no words: every command of the
                     project, with its description and tags, in one document
  --browse, -b       Pick a group or command (fzf if installed, else a
                     numbered menu)

--browse never prompts without a terminal: it prints the list of groups instead.
A group or command can be given by an exact name, or by a unique start of it
("to gi" finds "tool git"). A name that exists in several groups is ambiguous
and is listed, unless one of them is a top-level command: one exact word
selects that one, as just runs it. With a module named core, "core build" is
the module's build, as for just, and a top-level command when the module has
none of that name.

Colors are used only on a terminal, and never when NO_COLOR is set. The width
comes from COLUMNS, then the terminal, then 80.

Exit codes: 0 done, 1 error, 2 usage error, or no group or command matches
the words (several matches are listed).
`

func runHelp(args []string, e env) int {
	cwd, err := os.Getwd()
	if err != nil {
		fmt.Fprintf(e.stderr, "justz help: %v\n", err)
		return 1
	}
	return runHelpAt(cwd, "justz help", args, e)
}

// runHelpAt is justz help for the project around dir. helpCmd is how the user
// typed it ("justz help", or the name of a shim such as "jzh"), for messages.
func runHelpAt(dir, helpCmd string, args []string, e env) int {
	expanded, wide, asJSON, browseMode := false, false, false, false
	var terms []string
	for _, a := range args {
		switch {
		case a == "--help" || a == "-h":
			fmt.Fprint(e.stdout, helpUsage)
			return 0
		case a == "--expanded":
			expanded = true
		case a == "--wide" || a == "-w":
			wide = true
		case a == "--json" || a == "-j":
			asJSON = true
		case a == "--browse" || a == "-b":
			browseMode = true
		case strings.HasPrefix(a, "-"):
			fmt.Fprintf(e.stderr, "%s: unknown flag %q\n\n%s", helpCmd, a, helpUsage)
			return 2
		default:
			terms = append(terms, a)
		}
	}
	// A quoted "tool git" arrives as one word; treat it as two.
	terms = strings.Fields(strings.Join(terms, " "))
	if len(terms) > 2 {
		fmt.Fprintf(e.stderr, "%s: expected [group] <term>, got %d words\n%s", helpCmd, len(terms), helpUsage)
		return 2
	}

	proj, err := loadHelpProject(e, dir)
	if err != nil {
		fmt.Fprintf(e.stderr, "%s: %v\n", helpCmd, err)
		return 1
	}
	opts := help.Options{Color: e.color, Width: e.width, Wide: wide, Wrap: e.wrap, HelpCmd: helpCmd}
	if browseMode {
		return browse(proj, opts, asJSON, e)
	}
	if asJSON {
		if expanded && len(terms) == 0 {
			return printJSON(e, help.InventoryJSON(proj))
		}
		return zoomJSON(proj, terms, e)
	}
	if len(terms) > 0 {
		return zoom(proj, terms, opts, e)
	}
	if expanded {
		fmt.Fprint(e.stdout, help.Expanded(proj, opts))
	} else {
		fmt.Fprint(e.stdout, help.Summary(proj, opts))
	}
	return 0
}

// loadHelpProject builds the help model of the current project, from its
// registry, else its local overlay, else (a native project) from the justfile
// itself through just --dump.
func loadHelpProject(e env, cwd string) (*help.Project, error) {
	path, err := registry.Discover(cwd)
	fromOverlay := false
	if err != nil {
		overlay := filepath.Join(projectRoot(cwd), ".just-local-rich.json")
		if fileExists(overlay) {
			path, fromOverlay = overlay, true
		} else {
			return nativeProject(e, cwd)
		}
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	doc, err := orderedjson.Parse(data)
	if err != nil {
		return nil, fmt.Errorf("%s is not valid JSON: %v", path, err)
	}
	proj, err := help.FromRegistry(doc, filepath.Base(projectRootOf(path)))
	if err != nil {
		return proj, err
	}
	// The justfile gives the core commands their [group] headings. Without
	// just, or with a justfile just cannot read, the help is shown without
	// them.
	var dump string
	if justfile, ferr := shim.FindJustfile(cwd); ferr == nil {
		dump, _ = e.runCmd("just", "--justfile", documentedJustfile(justfile), "--dump", "--dump-format", "json")
	}
	proj.ApplyHeadings([]byte(dump))
	if fromOverlay {
		// The overlay is a copy of what the justfile says, so the justfile
		// decides whether a group lists itself when run with no command.
		proj.CheckDispatchers([]byte(dump))
	}
	return proj, nil
}

// nativeProject reads a project that has no registry from its justfile.
func nativeProject(e env, cwd string) (*help.Project, error) {
	justfile, err := shim.FindJustfile(cwd)
	if err != nil {
		return nil, fmt.Errorf("this project has no commands.json, no .just-local-rich.json and no justfile")
	}
	dumpJSON, err := e.runCmd("just", "--justfile", justfile, "--dump", "--dump-format", "json")
	if err != nil {
		return nil, justReadError(e, err)
	}
	return help.FromDump([]byte(dumpJSON), filepath.Base(projectRoot(filepath.Dir(justfile))))
}

// projectRootOf is the project root for a registry path.
func projectRootOf(path string) string { return projectRoot(filepath.Dir(path)) }

// terminalWidth works out the width for help output: COLUMNS, then the
// terminal, then 80.
func terminalWidth(f *os.File) int {
	if c := os.Getenv("COLUMNS"); c != "" {
		if n, err := strconv.Atoi(strings.TrimSpace(c)); err == nil && n > 0 {
			return n
		}
	}
	if w, _, err := term.GetSize(int(f.Fd())); err == nil && w > 0 {
		return w
	}
	return 80
}

// useColor is true only for a terminal, and never when NO_COLOR is set to a
// non-empty value (https://no-color.org).
func useColor(f *os.File) bool {
	if os.Getenv("NO_COLOR") != "" {
		return false
	}
	return term.IsTerminal(int(f.Fd()))
}

// zoom shows one group or command, with the exit codes of the lookup: 0 found,
// 2 ambiguous or no match.
func zoom(proj *help.Project, terms []string, opts help.Options, e env) int {
	outcome, rows := proj.Lookup(terms...)
	switch outcome {
	case help.Found:
		r := rows[0]
		g := proj.GroupByKey(r.Group)
		if r.IsGroup {
			fmt.Fprint(e.stdout, help.GroupView(proj, g, opts))
		} else {
			fmt.Fprint(e.stdout, help.CommandView(proj, g, g.FindCommand(r.Command), opts))
		}
		return 0
	case help.Ambiguous:
		fmt.Fprintf(e.stderr, "ambiguous: '%s' matches several entries:\n", textsafe.Line(strings.Join(terms, " ")))
		for _, r := range rows {
			fmt.Fprintf(e.stderr, "%s %s — %s\n", proj.CLI, r.Path(), r.Desc)
		}
		return 2
	}
	fmt.Fprintf(e.stderr, "no group or command matches '%s'. Try: %s --expanded\n", textsafe.Line(strings.Join(terms, " ")), opts.HelpCmd)
	return 2
}

// zoomJSON prints the node of what the words select, or the overview of groups
// when there are none. An ambiguous lookup prints an array with every match
// and exits 2.
func zoomJSON(proj *help.Project, terms []string, e env) int {
	if len(terms) == 0 {
		return printJSON(e, help.OverviewJSON(proj))
	}
	node := func(r help.Row) any {
		g := proj.GroupByKey(r.Group)
		if r.IsGroup {
			return help.GroupJSON(proj, g)
		}
		return help.CommandJSON(proj, g, g.FindCommand(r.Command))
	}
	outcome, rows := proj.Lookup(terms...)
	switch outcome {
	case help.Found:
		return printJSON(e, node(rows[0]))
	case help.Ambiguous:
		nodes := make([]any, 0, len(rows))
		for _, r := range rows {
			n := node(r)
			// A lookup that is ambiguous is a choice, not a read: leave the
			// long text out so the array stays small.
			if cn, ok := n.(help.CommandNode); ok {
				cn.Detail = ""
				n = cn
			}
			nodes = append(nodes, n)
		}
		if code := printJSON(e, nodes); code != 0 {
			return code
		}
		return 2
	}
	fmt.Fprintf(e.stderr, "no group or command matches '%s'. Try: justz help --json\n", textsafe.Line(strings.Join(terms, " ")))
	return 2
}
