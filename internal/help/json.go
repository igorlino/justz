package help

import (
	"bytes"
	"encoding/json"
	"sort"
	"strconv"
	"strings"
)

// The JSON nodes of the help views, for tools and agents. The shapes are part
// of the contract of justz: add fields, do not rename or remove them.

// OverviewNode is the list of groups.
type OverviewNode struct {
	CLI    string         `json:"cli"`
	Groups []OverviewItem `json:"groups"`
	Core   []string       `json:"core"`
	// Commands is every command of the project, with --expanded only: enough
	// to choose one, and to see what it claims to touch, in a single call.
	Commands *[]InventoryItem `json:"commands,omitempty"`
}

// InventoryItem is one command of the expanded overview. Path is what a zoom
// takes: a core command is its name alone.
type InventoryItem struct {
	Path string `json:"path"`
	// Heading is the display heading of a core command, from the [group]
	// attribute of its recipe; empty for a command under Core.
	Heading   string   `json:"heading,omitempty"`
	Desc      string   `json:"desc"`
	HasDetail bool     `json:"hasDetail"`
	Tags      []string `json:"tags,omitempty"`
	// Extra is true for an entry that is documented but does not run as
	// just <path>.
	Extra bool `json:"extra,omitempty"`
}

// OverviewItem is one group of the overview.
type OverviewItem struct {
	Name     string `json:"name"`
	Label    string `json:"label"`
	Commands int    `json:"commands"`
}

// CommandSummary is a command listed inside a group.
type CommandSummary struct {
	Name string `json:"name"`
	Desc string `json:"desc"`
	// HasDetail is true when the command has a detail text, so a reader knows
	// its zoom is worth a call. It is always present.
	HasDetail bool `json:"hasDetail"`
}

// ExampleNode is an example with its command ready to type.
type ExampleNode struct {
	Cmd  string `json:"cmd"`
	Desc string `json:"desc"`
}

// GroupNode describes one group.
type GroupNode struct {
	Path     string           `json:"path"`
	Invoke   string           `json:"invoke"`
	Label    string           `json:"label"`
	Desc     string           `json:"desc"`
	Commands []CommandSummary `json:"commands"`
	Examples []ExampleNode    `json:"examples"`
	SeeAlso  []string         `json:"seeAlso"`
}

// ArgNode is an argument of a command. Desc is the plain description; the
// allowed values of an enum are in Values.
type ArgNode struct {
	Name   string   `json:"name"`
	Desc   string   `json:"desc"`
	Values []string `json:"values,omitempty"`
}

// CommandNode describes one command.
type CommandNode struct {
	Path   string `json:"path"`
	Invoke string `json:"invoke"`
	// Heading is the display heading of a core command, from the [group]
	// attribute of its recipe; empty for a command under Core.
	Heading  string        `json:"heading,omitempty"`
	Desc     string        `json:"desc"`
	Detail   string        `json:"detail,omitempty"`
	SeeAlso  []string      `json:"seeAlso,omitempty"`
	Tags     []string      `json:"tags,omitempty"`
	Exits    ExitCodes     `json:"exits,omitempty"`
	Env      []EnvVar      `json:"env,omitempty"`
	Args     []ArgNode     `json:"args"`
	Examples []ExampleNode `json:"examples"`
}

// OverviewJSON is the node for a project with nothing selected.
func OverviewJSON(proj *Project) OverviewNode {
	n := OverviewNode{CLI: proj.CLI, Groups: []OverviewItem{}, Core: []string{}}
	for _, g := range proj.Groups {
		n.Groups = append(n.Groups, OverviewItem{Name: g.Key, Label: g.Label, Commands: len(g.Commands) + len(g.Extra)})
	}
	if proj.Core != nil {
		for _, c := range proj.Core.Commands {
			n.Core = append(n.Core, c.Name)
		}
	}
	return n
}

// InventoryJSON is the overview with every command of the project: the core
// commands first, then each group in order, each sorted by path. The
// documented extras of a group are listed too, and marked. The list is always
// there, also when it is empty, so a reader can tell it from an older justz.
func InventoryJSON(proj *Project) OverviewNode {
	n := OverviewJSON(proj)
	all := []InventoryItem{}
	add := func(prefix string, g *Group) {
		var items []InventoryItem
		item := func(c Command, extra bool) {
			items = append(items, InventoryItem{Path: prefix + c.Name, Heading: c.Heading, Desc: c.Desc, HasDetail: strings.TrimSpace(c.Detail) != "", Tags: c.Tags, Extra: extra})
		}
		for _, c := range g.Commands {
			item(c, false)
		}
		for _, c := range g.Extra {
			item(c, true)
		}
		sort.Slice(items, func(i, j int) bool { return items[i].Path < items[j].Path })
		all = append(all, items...)
	}
	if proj.Core != nil {
		add("", proj.Core)
	}
	for _, g := range proj.Groups {
		add(g.Key+" ", g)
	}
	n.Commands = &all
	return n
}

// GroupJSON is the node of one group. Its commands are the runnable ones and
// the documented extras, sorted by name.
func GroupJSON(proj *Project, g *Group) GroupNode {
	n := GroupNode{
		Path: g.Key, Invoke: proj.CLI + " " + g.Key, Label: g.Label, Desc: g.Desc,
		Commands: []CommandSummary{}, Examples: []ExampleNode{}, SeeAlso: []string{},
	}
	for _, c := range append(append([]Command{}, g.Commands...), g.Extra...) {
		n.Commands = append(n.Commands, CommandSummary{Name: c.Name, Desc: c.Desc, HasDetail: strings.TrimSpace(c.Detail) != ""})
	}
	sortSummaries(n.Commands)
	for _, e := range g.Examples {
		n.Examples = append(n.Examples, ExampleNode{Cmd: withCLI(proj.CLI, e.Cmd), Desc: e.Desc})
	}
	n.SeeAlso = append(n.SeeAlso, g.SeeAlso...)
	return n
}

// CommandJSON is the node of one command.
func CommandJSON(proj *Project, g *Group, c *Command) CommandNode {
	path := c.Name
	if g.Key != "core" {
		path = g.Key + " " + c.Name
	}
	n := CommandNode{
		Path: path, Invoke: proj.CLI + " " + path, Heading: c.Heading, Desc: c.Desc, Detail: c.Detail,
		Args: []ArgNode{}, Examples: []ExampleNode{},
	}
	n.SeeAlso = seeAlsoKeys(g, c)
	n.Tags = c.Tags
	n.Exits = c.Exits
	n.Env = c.Env
	for _, a := range c.Args {
		n.Args = append(n.Args, ArgNode{Name: a.Name, Desc: a.Desc, Values: a.Values})
	}
	for _, e := range commandExamples(proj, g, c, path) {
		n.Examples = append(n.Examples, ExampleNode{Cmd: e.Cmd, Desc: e.Desc})
	}
	return n
}

func sortSummaries(s []CommandSummary) {
	for i := 1; i < len(s); i++ {
		for j := i; j > 0 && s[j].Name < s[j-1].Name; j-- {
			s[j], s[j-1] = s[j-1], s[j]
		}
	}
}

// ExitCodes marshals as a JSON object from the code, as a string, to its
// meaning, in numeric order. A Go map would sort the keys as text ("10" before
// "2"). Nothing reads the order, but a reader sees the codes as they are
// documented.
type ExitCodes []ExitCode

// MarshalJSON writes the object.
func (e ExitCodes) MarshalJSON() ([]byte, error) {
	var b bytes.Buffer
	b.WriteByte('{')
	for i, x := range e {
		if i > 0 {
			b.WriteByte(',')
		}
		k, _ := json.Marshal(strconv.Itoa(x.Code))
		v, _ := json.Marshal(x.Meaning)
		b.Write(k)
		b.WriteByte(':')
		b.Write(v)
	}
	b.WriteByte('}')
	return b.Bytes(), nil
}
