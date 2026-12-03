package help

import (
	"sort"
	"strings"

	"github.com/igorlino/justz/internal/registry"
)

// Row is one thing a lookup can find: a group, or a command of a group
// (including the core group and documented extras).
type Row struct {
	IsGroup bool
	Root    bool // the row is in a root group, so a command runs bare
	Group   string
	Command string // empty for a group
	Desc    string
}

// Path is how the row is typed after the command prefix: a core command has no
// group word.
func (r Row) Path() string {
	switch {
	case r.IsGroup:
		return registry.GroupName(r.Group)
	case r.Group == "core" || r.Root:
		return r.Command
	}
	return registry.GroupName(r.Group) + " " + r.Command
}

// Outcome of a lookup.
type Outcome int

const (
	Found     Outcome = iota // exactly one row
	Ambiguous                // several rows
	NotFound                 // nothing
)

// Rows lists every group and command of the project, groups first.
func (p *Project) Rows() []Row {
	var out []Row
	for _, g := range p.Groups {
		out = append(out, Row{IsGroup: true, Root: g.Root, Group: g.Key, Desc: g.Label})
	}
	add := func(g *Group) {
		for _, c := range append(append([]Command{}, g.Extra...), g.Commands...) {
			out = append(out, Row{Root: g.Root, Group: g.Key, Command: c.Name, Desc: c.Desc})
		}
	}
	if p.Core != nil {
		add(p.Core)
	}
	for _, g := range p.Groups {
		add(g)
	}
	return out
}

// Lookup finds what one or two words stand for, with the rules of the
// existing help tests.
//
// One word: an exact group wins. Otherwise an exact command name: the one
// that runs by that name alone (a core command, or one of a root group) when
// there is one, as just runs it, else every command of that name. Otherwise
// anything that starts with the word.
//
// Two words: the first is a group, exactly or as a unique prefix ("core" is
// always a group); the second is a command of that group, exactly or as a
// prefix. With a module named core, "core" is the module first, as for just,
// and the core group when the module has no such command.
func (p *Project) Lookup(terms ...string) (Outcome, []Row) {
	all := p.Rows()
	var found []Row

	switch len(terms) {
	case 1:
		t := terms[0]
		for _, r := range all {
			if r.IsGroup && registry.GroupName(r.Group) == t {
				return Found, []Row{r}
			}
		}
		var bare []Row
		for _, r := range all {
			if !r.IsGroup && r.Command == t {
				found = append(found, r)
				if r.Group == "core" || r.Root {
					bare = append(bare, r)
				}
			}
		}
		if len(found) > 1 && len(bare) == 1 {
			return Found, bare
		}
		if len(found) == 0 {
			for _, r := range all {
				name := r.Command
				if r.IsGroup {
					name = registry.GroupName(r.Group)
				}
				if strings.HasPrefix(name, t) {
					found = append(found, r)
				}
			}
		}
	case 2:
		for _, group := range p.selectGroups(terms[0]) {
			for _, r := range all {
				if !r.IsGroup && r.Group == group && r.Command == terms[1] {
					found = append(found, r)
				}
			}
			if len(found) == 0 {
				for _, r := range all {
					if !r.IsGroup && r.Group == group && strings.HasPrefix(r.Command, terms[1]) {
						found = append(found, r)
					}
				}
			}
			if len(found) > 0 {
				break
			}
		}
	}

	switch len(found) {
	case 0:
		return NotFound, nil
	case 1:
		return Found, found
	}
	// Listed by what is typed, so the group of a module named core, whose key
	// is mod:core, sorts as core.
	sort.SliceStable(found, func(i, j int) bool { return found[i].Path() < found[j].Path() })
	return Ambiguous, found
}

// selectGroups resolves the first of two words to the keys of the groups to
// search, in order. It is one group, except for "core" in a project with a
// module of that name: the module, then the core group.
func (p *Project) selectGroups(t string) []string {
	if t == "core" {
		var out []string
		if p.Group(registry.CoreModuleKey) != nil {
			out = append(out, registry.CoreModuleKey)
		}
		if p.Core != nil {
			out = append(out, "core")
		}
		if len(out) > 0 {
			return out
		}
	}
	for _, g := range p.Groups {
		if g.Name() == t {
			return []string{g.Key}
		}
	}
	match := ""
	n := 0
	for _, g := range p.Groups {
		if strings.HasPrefix(g.Name(), t) {
			match, n = g.Key, n+1
		}
	}
	if n == 1 {
		return []string{match}
	}
	return nil
}

// FindCommand returns a group's command or extra by name.
func (g *Group) FindCommand(name string) *Command {
	for i := range g.Commands {
		if g.Commands[i].Name == name {
			return &g.Commands[i]
		}
	}
	for i := range g.Extra {
		if g.Extra[i].Name == name {
			return &g.Extra[i]
		}
	}
	return nil
}

// GroupByKey returns the group with this key, including the core group.
func (p *Project) GroupByKey(key string) *Group {
	if key == "core" {
		return p.Core
	}
	return p.Group(key)
}
