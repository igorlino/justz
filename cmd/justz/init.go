package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/igorlino/justz/internal/atomicfile"
	"github.com/igorlino/justz/internal/registry"
	"github.com/igorlino/justz/internal/scaffold"
	"github.com/igorlino/termtext"
)

// hooksDoc is the page with the pre-commit hook and the CI step.
const hooksDoc = "https://github.com/igorlino/justz/blob/main/docs/hooks-and-ci.md"

const initUsage = `Usage: justz init [--variant rich|native] [--name NAME] [--module NAME]... [--registry PATH] [--dry-run] [dir]

Scaffold a justfile that documents itself, in dir (default: the current
directory):

  justfile              _default, help and check recipes (no check with
                        --variant native), and a mod line per module
  just/preamble.just    the settings every file shares (strict bash, positional
                        arguments); the justfile and each module import it
  just/<module>.just    one per --module, each with a _default that lists it
  config/commands.json  the registry (rich only); --registry puts it elsewhere

  --variant   rich (default) adds the registry, which holds details, safety
              tags and exit codes, and needs justz wherever the help is
              rendered. native keeps the documentation in the justfile and
              needs only just.
  --module    A command group, run as: just <module> <recipe>. Repeat the flag.
  --name      The heading of the help (default: the directory name)
  --registry  Where the registry goes, for a project whose config/ belongs to
              something else: just/commands.json or .<name>/config/commands.json.
              justz finds a registry only in those places and in the default,
              so any other path is a usage error.
  --dry-run   List the files and write nothing

A rich scaffold has no errors under justz check. The label of each module's
group is the module's name with a capital letter, a placeholder: check warns
about it (registry-label) until you write what the group holds.

justz init never overwrites: if any file it would write exists, or the
directory already has a justfile, it writes nothing and exits 1. It also
refuses when another registry is there that justz would read before the new one.

When config/ exists and holds other files, a note on stderr names --registry.

Exit codes: 0 done, 1 refused or error, 2 usage error.
`

func runInit(args []string, e env) int {
	opts := scaffold.Options{Variant: scaffold.Rich}
	dryRun := false
	dir := ""
	for i := 0; i < len(args); i++ {
		a := args[i]
		// value returns the flag's value, from --flag=value or the next argument.
		value := func(flag string) (string, bool) {
			if v, ok := strings.CutPrefix(a, flag+"="); ok {
				return v, true
			}
			if a == flag && i+1 < len(args) {
				i++
				return args[i], true
			}
			return "", false
		}
		switch {
		case a == "--help" || a == "-h":
			fmt.Fprint(e.stdout, initUsage)
			return 0
		case a == "--dry-run":
			dryRun = true
		case a == "--variant" || strings.HasPrefix(a, "--variant="):
			v, ok := value("--variant")
			if !ok {
				fmt.Fprintln(e.stderr, "justz init: --variant needs a value")
				return 2
			}
			opts.Variant = v
		case a == "--name" || strings.HasPrefix(a, "--name="):
			v, ok := value("--name")
			if !ok {
				fmt.Fprintln(e.stderr, "justz init: --name needs a value")
				return 2
			}
			if v == "" {
				fmt.Fprintln(e.stderr, "justz init: --name must not be empty")
				return 2
			}
			opts.Name = v
		case a == "--module" || strings.HasPrefix(a, "--module="):
			v, ok := value("--module")
			if !ok {
				fmt.Fprintln(e.stderr, "justz init: --module needs a value")
				return 2
			}
			opts.Modules = append(opts.Modules, v)
		case a == "--registry" || strings.HasPrefix(a, "--registry="):
			v, ok := value("--registry")
			if !ok {
				fmt.Fprintln(e.stderr, "justz init: --registry needs a value")
				return 2
			}
			if v == "" {
				fmt.Fprintln(e.stderr, "justz init: --registry must not be empty")
				return 2
			}
			// A path typed on Windows, or with a leading ./, names the same place.
			opts.Registry = strings.TrimPrefix(filepath.ToSlash(v), "./")
		case strings.HasPrefix(a, "-"):
			fmt.Fprintf(e.stderr, "justz init: unknown flag %q\n", a)
			return 2
		case dir == "":
			dir = a
		default:
			fmt.Fprintf(e.stderr, "justz init: only one directory is allowed, got %q and %q\n", dir, a)
			return 2
		}
	}

	if dir == "" {
		dir = "."
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		fmt.Fprintf(e.stderr, "justz init: %v\n", err)
		return 1
	}
	nameGiven := opts.Name != ""
	if !nameGiven {
		opts.Name = filepath.Base(abs)
	}
	files, err := scaffold.Build(opts)
	if err != nil {
		fmt.Fprintf(e.stderr, "justz init: %v\n", err)
		if !nameGiven && errors.Is(err, scaffold.ErrName) {
			fmt.Fprintln(e.stderr, "justz init: the name defaults to the directory name; pass --name to choose another")
		}
		return 2
	}

	// Check everything before writing anything, so a refusal leaves no half project.
	problems, err := conflicts(abs, files)
	if err != nil {
		fmt.Fprintf(e.stderr, "justz init: %v\n", err)
		return 1
	}
	if opts.Variant == scaffold.Rich {
		for _, s := range registry.Shadows(abs, opts.RegistryPath()) {
			problems = append(problems, s+" exists, and justz would read it in place of "+opts.RegistryPath())
		}
	}
	if len(problems) > 0 {
		fmt.Fprintf(e.stderr, "justz init: refusing to write in %s: %s. Nothing was written.\n", abs, strings.Join(problems, "; "))
		return 1
	}

	if opts.Variant == scaffold.Rich && opts.Registry == "" && configIsTaken(abs) {
		fmt.Fprintln(e.stderr, "justz init: note: config/ exists and holds other files. If it belongs to something else, such as a package that is published, put the registry elsewhere: --registry just/commands.json")
	}
	for _, f := range files {
		if dryRun {
			fmt.Fprintf(e.stdout, "would write %s\n", termtext.Line(f.Path))
			continue
		}
		target := filepath.Join(abs, filepath.FromSlash(f.Path))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			fmt.Fprintf(e.stderr, "justz init: %v\n", err)
			return 1
		}
		if err := atomicfile.Write(target, []byte(f.Content), 0o644); err != nil {
			fmt.Fprintf(e.stderr, "justz init: %v\n", err)
			return 1
		}
		fmt.Fprintf(e.stdout, "wrote %s\n", termtext.Line(f.Path))
	}
	if dryRun {
		return 0
	}
	if opts.Variant == scaffold.Rich {
		fmt.Fprintln(e.stdout, "next: add recipes with [doc] and [group], list them in "+termtext.Line(opts.RegistryPath())+", then run: justz fmt && justz check")
	} else {
		fmt.Fprintln(e.stdout, "next: add recipes with [doc] and [group], then run: just")
	}
	fmt.Fprintf(e.stdout, "then: run justz check before commits and in CI (a pre-commit hook and a GitHub Actions step to copy: %s)\n", hooksDoc)
	return 0
}

// configIsTaken reports whether root has a config directory with anything in
// it. It reads the directory and judges nothing: what the files are for is the
// user's to say.
func configIsTaken(root string) bool {
	entries, err := os.ReadDir(filepath.Join(root, "config"))
	return err == nil && len(entries) > 0
}

// conflicts lists what would stop init from writing files under root without
// touching anything outside it: a justfile that already exists under any case,
// a target that exists, a directory on the way that is a file or a symbolic link
// (a link could send the write elsewhere), or a path that cannot be inspected.
func conflicts(root string, files []scaffold.File) ([]string, error) {
	var out []string
	entries, err := os.ReadDir(root)
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	// just matches the name without regard to case, so JUSTFILE counts.
	for _, en := range entries {
		if strings.EqualFold(en.Name(), "justfile") || strings.EqualFold(en.Name(), ".justfile") {
			out = append(out, en.Name()+" exists")
		}
	}
	for _, f := range files {
		parts := strings.Split(f.Path, "/")
		cur := root
		for i, part := range parts {
			cur = filepath.Join(cur, part)
			info, err := os.Lstat(cur)
			if os.IsNotExist(err) {
				break
			}
			if err != nil {
				return nil, err
			}
			last := i == len(parts)-1
			switch {
			case last:
				// The justfile itself is reported by the case-insensitive scan.
				if f.Path != "justfile" {
					out = append(out, f.Path+" exists")
				}
			case info.Mode()&os.ModeSymlink != 0:
				out = append(out, part+" is a symbolic link")
			case !info.IsDir():
				out = append(out, part+" is not a directory")
			}
		}
	}
	return out, nil
}
