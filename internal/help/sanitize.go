package help

import (
	"strings"

	"github.com/igorlino/termtext"
)

// sanitize makes every string of the model safe to print: the registry or the
// justfile is project text, and a terminal acts on escape sequences in it. The
// two prose fields, a command's detail and a group's footer, keep their
// newlines; everything else is one row of text. It is idempotent, and it runs
// at the end of both loaders, so every view, completion and the JSON read the
// same cleaned text. Project.Doc, the raw registry, is not touched: lookups
// that read it only use names that termtext.IsName accepts.
func (p *Project) sanitize() {
	p.Name = termtext.Line(p.Name)
	p.Tagline = termtext.Line(p.Tagline)
	p.CLI = termtext.Line(p.CLI)
	if p.Core != nil {
		p.Core.sanitize()
	}
	for _, g := range p.Groups {
		g.sanitize()
	}
	for i := range p.Tiers {
		t := &p.Tiers[i]
		t.Label = termtext.Line(t.Label)
		t.Hint = termtext.Line(t.Hint)
		for j := range t.Groups {
			t.Groups[j] = termtext.Line(t.Groups[j])
		}
	}
}

func (g *Group) sanitize() {
	g.Key = termtext.Line(g.Key)
	g.Label = termtext.Line(g.Label)
	g.Title = termtext.Line(g.Title)
	g.Desc = termtext.Line(g.Desc)
	g.Footer = termtext.Text(g.Footer)
	for i := range g.Commands {
		g.Commands[i].sanitize()
	}
	for i := range g.Extra {
		g.Extra[i].sanitize()
	}
	for i := range g.Examples {
		g.Examples[i].Cmd = termtext.Line(g.Examples[i].Cmd)
		g.Examples[i].Desc = termtext.Line(g.Examples[i].Desc)
	}
	for i := range g.SeeAlso {
		g.SeeAlso[i] = termtext.Line(g.SeeAlso[i])
	}
}

func (c *Command) sanitize() {
	c.Name = termtext.Line(c.Name)
	c.Desc = termtext.Line(c.Desc)
	c.Example = termtext.Line(c.Example)
	for i := range c.Examples {
		c.Examples[i].Cmd = termtext.Line(c.Examples[i].Cmd)
		c.Examples[i].Desc = termtext.Line(c.Examples[i].Desc)
	}
	c.Heading = termtext.Line(c.Heading)
	for i := range c.Exits {
		c.Exits[i].Meaning = termtext.Line(c.Exits[i].Meaning)
	}
	for i := range c.Env {
		c.Env[i].Name = termtext.Line(c.Env[i].Name)
		c.Env[i].Desc = termtext.Line(c.Env[i].Desc)
		c.Env[i].Default = termtext.Line(c.Env[i].Default)
	}
	for i := range c.Tags {
		c.Tags[i] = termtext.Line(c.Tags[i])
	}
	for i := range c.SeeAlso {
		c.SeeAlso[i] = termtext.Line(c.SeeAlso[i])
	}
	c.Detail = termtext.Text(c.Detail)
	// A detail of only blanks is no detail: the zoom prints no section for it,
	// so the JSON must not carry it either.
	if strings.TrimSpace(c.Detail) == "" {
		c.Detail = ""
	}
	for i := range c.Args {
		a := &c.Args[i]
		a.Name = termtext.Line(a.Name)
		a.Desc = termtext.Line(a.Desc)
		for j := range a.Values {
			a.Values[j] = termtext.Line(a.Values[j])
		}
	}
}
