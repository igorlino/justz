// Package help builds and renders the help views of a project from its
// command registry.
package help

import (
	"fmt"
	"sort"
	"strings"

	"github.com/igorlino/justz/internal/orderedjson"
	"github.com/igorlino/justz/internal/registry"
)

// Arg is one option or positional argument of a command.
type Arg struct {
	Name   string
	Desc   string
	Values []string // the allowed values of an enum, if any
}

// Command is one runnable command.
type Command struct {
	Name    string
	Desc    string
	Example string
	// Examples is the command's own list of worked examples. Only the zoom of
	// the command shows it; the view of its group shows the group's examples.
	Examples []Example
	// Detail is longer prose about the command, shown only in its zoom.
	Detail string
	// Exits is what each exit code means, in numeric order.
	Exits []ExitCode
	// Env is the environment variables the command reads, in name order.
	Env []EnvVar
	// Tags is what the command touches, in the order of the registry. It is a
	// claim: absence means not declared, never safe.
	Tags []string
	// SeeAlso lists keys (group.command) of related commands.
	SeeAlso []string
	// OS lists the systems the command runs on, as the names of just's OS
	// attributes (linux, macos, windows, unix...). Empty means every system.
	OS      []string
	Heading string // a display heading from a [group] attribute (native projects)
	Args    []Arg
}

// EnvVar is one row of a command's env.
type EnvVar struct {
	Name     string `json:"name"`
	Desc     string `json:"desc"`
	Required bool   `json:"required,omitempty"`
	Default  string `json:"default,omitempty"`
}

// ExitCode is one row of a command's exits.
type ExitCode struct {
	Code    int
	Meaning string
}

// Example is a worked example, of a group or of one command.
type Example struct {
	Cmd  string
	Desc string
}

// Group is a namespace of commands. The group "core" holds the commands that
// run without a group name, and so does a root group: its commands are root
// recipes grouped with [group] in the justfile. Any other group is a module.
type Group struct {
	Key string
	// Root is true for a root group: its commands run as just <command>.
	Root     bool
	Label    string
	Title    string
	Desc     string
	Footer   string
	Commands []Command
	Extra    []Command // documented entries that are not runnable by bare name
	Examples []Example
	SeeAlso  []string
}

// Tier is a headed section of groups in the summary.
type Tier struct {
	Label  string
	Hint   string
	Groups []string
}

// Project is everything the help views need.
type Project struct {
	// Doc is the registry the project was read from, in canonical order.
	Doc     *orderedjson.Value
	Name    string
	Tagline string
	CLI     string // the command prefix shown in usage lines
	Core    *Group // nil when the registry has no core group
	Groups  []*Group
	Tiers   []Tier
}

// Bare reports whether the commands of the group run with no group word: the
// core group and the root groups.
func (g *Group) Bare() bool { return g.Key == "core" || g.Root }

// RunsHere reports whether the command runs on the system justz runs on.
func (c Command) RunsHere() bool { return registry.RunsHere(c.OS) }

// here keeps the commands that run on this system: the listings show only
// those, as just --list does. A zoom still finds the others.
func here(cmds []Command) []Command {
	var out []Command
	for _, c := range cmds {
		if c.RunsHere() {
			out = append(out, c)
		}
	}
	return out
}

// listed reports whether the group belongs in a listing on this system: it
// has a command or entry that runs here, or none at all.
func (g *Group) listed() bool {
	if len(g.Commands)+len(g.Extra) == 0 {
		return true
	}
	return len(here(g.Commands))+len(here(g.Extra)) > 0
}

// CommandPath is how a command of the group is typed after the command prefix:
// its name alone in the core group and a root group, else the group key and
// the name.
func (g *Group) CommandPath(name string) string {
	if g.Bare() {
		return name
	}
	return g.Name() + " " + name
}

// Name is the word that selects the group on a command line, and what just
// runs: the key, except for the group of a module named core, whose key is
// mod:core.
func (g *Group) Name() string { return registry.GroupName(g.Key) }

// GroupNamed returns the non-core group that a word on a command line names.
func (p *Project) GroupNamed(name string) *Group {
	return p.Group(registry.GroupKey(name))
}

// Group returns the non-core group with this key, or nil.
func (p *Project) Group(key string) *Group {
	for _, g := range p.Groups {
		if g.Key == key {
			return g
		}
	}
	return nil
}

// FromRegistry reads a project from a parsed registry. It puts the registry in
// canonical order first, so the views never depend on how the file was
// written. fallbackName is used when the registry has no name.
func FromRegistry(doc *orderedjson.Value, fallbackName string) (*Project, error) {
	if doc == nil || doc.Kind != orderedjson.Object {
		return nil, fmt.Errorf("the registry is not a JSON object")
	}
	registry.Canonicalize(doc)

	p := &Project{
		Doc:     doc,
		Name:    firstString(doc, fallbackName, "name", "title"),
		Tagline: firstString(doc, "", "tagline", "subtitle"),
		CLI:     firstString(doc, "just", "cli"),
	}

	groups := doc.Get("groups")
	if groups == nil || groups.Kind != orderedjson.Object {
		return nil, fmt.Errorf(`the registry has no "groups" object`)
	}
	for _, m := range groups.Obj {
		if m.Val == nil || m.Val.Kind != orderedjson.Object {
			continue
		}
		g := readGroup(m.Key, m.Val)
		g.Root = registry.IsRootGroup(m.Key, m.Val)
		if m.Key == "core" {
			p.Core = g
		} else {
			p.Groups = append(p.Groups, g)
		}
	}
	p.Tiers = readTiers(doc, p)
	p.sanitize()
	return p, nil
}

func readGroup(key string, v *orderedjson.Value) *Group {
	g := &Group{
		Key:    key,
		Label:  firstString(v, key, "label"),
		Title:  firstString(v, "", "title"),
		Desc:   firstString(v, "", "desc"),
		Footer: firstString(v, "", "footer"),
	}
	g.Commands = readCommands(v.Get("commands"))
	g.Extra = readCommands(v.Get("extra"))
	if ex := v.Get("examples"); ex != nil && ex.Kind == orderedjson.Array {
		for _, e := range ex.Arr {
			g.Examples = append(g.Examples, Example{Cmd: firstString(e, "", "cmd"), Desc: firstString(e, "", "desc")})
		}
	}
	if sa := v.Get("seeAlso"); sa != nil && sa.Kind == orderedjson.Array {
		for _, s := range sa.Arr {
			if s.Kind == orderedjson.String {
				g.SeeAlso = append(g.SeeAlso, s.Str)
			}
		}
	}
	return g
}

func readCommands(v *orderedjson.Value) []Command {
	if v == nil || v.Kind != orderedjson.Object {
		return nil
	}
	var out []Command
	for _, m := range v.Obj {
		c := Command{Name: m.Key, Desc: firstString(m.Val, "", "desc"), Example: firstString(m.Val, "", "example"), Detail: firstString(m.Val, "", "detail")}
		if args := m.Val.Get("args"); args != nil && args.Kind == orderedjson.Array {
			for _, a := range args.Arr {
				arg := Arg{Name: firstString(a, "", "name"), Desc: firstString(a, "", "desc")}
				if vals := a.Get("values"); vals != nil && vals.Kind == orderedjson.Array {
					for _, s := range vals.Arr {
						if s.Kind == orderedjson.String {
							arg.Values = append(arg.Values, s.Str)
						}
					}
				}
				c.Args = append(c.Args, arg)
			}
		}
		if ex := m.Val.Get("exits"); ex != nil && ex.Kind == orderedjson.Object {
			for _, e := range ex.Obj {
				if code, ok := registry.ExitCode(e.Key); ok && e.Val != nil && e.Val.Kind == orderedjson.String {
					c.Exits = append(c.Exits, ExitCode{Code: code, Meaning: e.Val.Str})
				}
			}
			sort.SliceStable(c.Exits, func(i, j int) bool { return c.Exits[i].Code < c.Exits[j].Code })
		}
		if ev := m.Val.Get("env"); ev != nil && ev.Kind == orderedjson.Array {
			for _, r := range ev.Arr {
				if r == nil || r.Kind != orderedjson.Object {
					continue
				}
				v := EnvVar{Name: firstString(r, "", "name"), Desc: firstString(r, "", "desc"), Default: firstString(r, "", "default")}
				if v.Name == "" {
					continue
				}
				if q := r.Get("required"); q != nil && q.Kind == orderedjson.Bool {
					v.Required = q.Bool
				}
				c.Env = append(c.Env, v)
			}
			sort.SliceStable(c.Env, func(i, j int) bool { return c.Env[i].Name < c.Env[j].Name })
		}
		if tg := m.Val.Get("tags"); tg != nil && tg.Kind == orderedjson.Array {
			for _, s := range tg.Arr {
				if s != nil && s.Kind == orderedjson.String && strings.TrimSpace(s.Str) != "" {
					c.Tags = append(c.Tags, s.Str)
				}
			}
		}
		if sa := m.Val.Get("seeAlso"); sa != nil && sa.Kind == orderedjson.Array {
			for _, s := range sa.Arr {
				if s.Kind == orderedjson.String {
					c.SeeAlso = append(c.SeeAlso, s.Str)
				}
			}
		}
		c.OS = registry.CommandOS(m.Val)
		if ex := m.Val.Get("examples"); ex != nil && ex.Kind == orderedjson.Array {
			for _, e := range ex.Arr {
				if e == nil || e.Kind != orderedjson.Object {
					continue
				}
				if cmd := firstString(e, "", "cmd"); strings.TrimSpace(cmd) != "" {
					c.Examples = append(c.Examples, Example{Cmd: cmd, Desc: firstString(e, "", "desc")})
				}
			}
		}
		out = append(out, c)
	}
	return out
}

// readTiers reads the tiers. Without any, every non-core group goes in one
// default tier, so a registry that does not group its groups still renders.
func readTiers(doc *orderedjson.Value, p *Project) []Tier {
	var tiers []Tier
	if ts := doc.Get("tiers"); ts != nil && ts.Kind == orderedjson.Array {
		for _, t := range ts.Arr {
			tier := Tier{Label: firstString(t, "", "label"), Hint: firstString(t, "", "hint")}
			if gs := t.Get("groups"); gs != nil && gs.Kind == orderedjson.Array {
				for _, g := range gs.Arr {
					if g.Kind == orderedjson.String && p.Group(g.Str) != nil {
						tier.Groups = append(tier.Groups, g.Str)
					}
				}
			}
			tiers = append(tiers, tier)
		}
	}
	if len(tiers) > 0 {
		return tiers
	}
	// Without tiers: the root groups, whose commands run bare, then the
	// modules, which a bare call lists.
	var roots, modules []string
	for _, g := range p.Groups {
		if g.Root {
			roots = append(roots, g.Key)
		} else {
			modules = append(modules, g.Key)
		}
	}
	sort.Strings(roots)
	// By the name that is shown: a module named core has the key mod:core.
	sort.Slice(modules, func(i, j int) bool { return registry.GroupName(modules[i]) < registry.GroupName(modules[j]) })
	if len(roots) > 0 {
		tiers = append(tiers, Tier{Label: "Groups", Hint: "commands run without the group name", Groups: roots})
	}
	if len(modules) > 0 {
		tiers = append(tiers, Tier{Label: "Commands", Hint: "run without args to see sub-commands", Groups: modules})
	}
	return tiers
}

// firstString returns the first of the named string fields that is set.
func firstString(v *orderedjson.Value, fallback string, names ...string) string {
	for _, n := range names {
		if s := v.Get(n); s != nil && s.Kind == orderedjson.String && s.Str != "" {
			return s.Str
		}
	}
	return fallback
}
