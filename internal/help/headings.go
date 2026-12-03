package help

import (
	"strings"

	"github.com/igorlino/justz/internal/generate"
	"github.com/igorlino/justz/internal/textsafe"
)

// ApplyHeadings gives each core command of a project read from a registry the
// display heading of its root recipe: the value of its [group] attribute, as
// the help of a native project already does. A registry has groups only for
// modules, so without this a flat justfile that groups its recipes with
// [group] shows them all in one list. dumpJSON is the output of
// just --dump --dump-format json; when it is empty or cannot be read, the
// help is left as it is.
//
// A heading named core, whatever the case, is no heading: justz init puts
// [group('core')] on help and check, and those belong in the Core section.
// An extra entry has no recipe, so it has no heading.
func (p *Project) ApplyHeadings(dumpJSON []byte) {
	if p.Core == nil || len(dumpJSON) == 0 {
		return
	}
	parsed, err := generate.Parse(dumpJSON)
	if err != nil {
		return
	}
	headings := map[string]string{}
	for _, c := range parsed.Core {
		if h := strings.TrimSpace(c.Heading); h != "" && !strings.EqualFold(h, "core") {
			headings[c.Name] = textsafe.Line(h)
		}
	}
	for i := range p.Core.Commands {
		c := &p.Core.Commands[i]
		if h, ok := headings[c.Name]; ok {
			c.Heading = h
		}
	}
}
