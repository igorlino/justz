package help

import (
	"strings"
	"testing"
)

const headingsRegistry = `{"name":"demo","groups":{
  "core":{"label":"Core","commands":{"build":{"desc":"Build it"},"check":{"desc":"Check the docs"},"help":{"desc":"Show help"},"lint":{"desc":"Lint it"},"test":{"desc":"Test it"}},
    "extra":{"wrapped":{"desc":"Not a recipe"}}},
  "tool":{"label":"Tooling: clean","commands":{"clean":{"desc":"Clean"}}}}}`

// headingsDump is a dump in the shape of just --dump --dump-format json: build
// and lint in quality, test in tests, help and check in core, nothing on the
// module's recipe.
const headingsDump = `{"recipes":{
  "build":{"private":false,"doc":"Build it","parameters":[],"attributes":[{"group":"quality"}]},
  "lint":{"private":false,"doc":"Lint it","parameters":[],"attributes":[{"group":"quality"},"no-cd"]},
  "test":{"private":false,"doc":"Test it","parameters":[],"attributes":[{"group":"tests"}]},
  "help":{"private":false,"doc":"Show help","parameters":[],"attributes":[{"group":"core"}]},
  "check":{"private":false,"doc":"Check the docs","parameters":[],"attributes":[{"group":"Core"}]}},
  "modules":{"tool":{"recipes":{"clean":{"private":false,"doc":"Clean","parameters":[],"attributes":[{"group":"maintenance"}]}},"modules":{}}}}`

func TestApplyHeadingsGroupsTheCoreCommands(t *testing.T) {
	p := load(t, headingsRegistry)
	p.ApplyHeadings([]byte(headingsDump))
	want := map[string]string{"build": "quality", "lint": "quality", "test": "tests", "help": "", "check": ""}
	for _, c := range p.Core.Commands {
		if c.Heading != want[c.Name] {
			t.Errorf("heading of %s = %q, want %q", c.Name, c.Heading, want[c.Name])
		}
	}
	if h := p.Core.Extra[0].Heading; h != "" {
		t.Errorf("an extra entry has no recipe, so no heading: %q", h)
	}
	if h := p.Group("tool").Commands[0].Heading; h != "" {
		t.Errorf("a module's recipe is in its group, not under a heading: %q", h)
	}

	s := Summary(p, Options{Width: 100})
	core, quality, tests := strings.Index(s, "  Core\n"), strings.Index(s, "  quality\n"), strings.Index(s, "  tests\n")
	if core < 0 || quality < core || tests < quality {
		t.Fatalf("summary sections are not Core, quality, tests:\n%s", s)
	}
	if !strings.Contains(s[core:quality], "help") || !strings.Contains(s[quality:tests], "build") || !strings.Contains(s[quality:tests], "lint") || !strings.Contains(s[tests:], "test") {
		t.Errorf("commands are in the wrong section:\n%s", s)
	}
	if e := Expanded(p, Options{Width: 100}); !strings.Contains(e, "  quality\n") {
		t.Errorf("the expanded view has no heading:\n%s", e)
	}

	inv := InventoryJSON(p)
	for _, it := range *inv.Commands {
		if it.Path == "build" && it.Heading != "quality" || it.Path == "help" && it.Heading != "" {
			t.Errorf("inventory item %+v", it)
		}
	}
	if n := CommandJSON(p, p.Core, p.Core.FindCommand("test")); n.Heading != "tests" {
		t.Errorf("command JSON heading = %q", n.Heading)
	}
}

// Without a usable dump the help is as it was: one Core section.
func TestApplyHeadingsWithoutADumpChangesNothing(t *testing.T) {
	for _, dump := range []string{"", "not json", `{"recipes":{},"modules":{}}`} {
		p := load(t, headingsRegistry)
		p.ApplyHeadings([]byte(dump))
		for _, c := range p.Core.Commands {
			if c.Heading != "" {
				t.Errorf("dump %q: %s got heading %q", dump, c.Name, c.Heading)
			}
		}
		if s := Summary(p, Options{Width: 100}); strings.Count(s, "\n  ") == 0 || strings.Contains(s, "quality") {
			t.Errorf("dump %q: summary:\n%s", dump, s)
		}
	}
}

// A heading is text from the repository: it is cleaned like any other.
func TestApplyHeadingsCleansTheHeading(t *testing.T) {
	p := load(t, headingsRegistry)
	p.ApplyHeadings([]byte(`{"recipes":{"build":{"private":false,"doc":"B","parameters":[],"attributes":[{"group":"bad\u001b[31m"}]}},"modules":{}}`))
	if h := p.Core.FindCommand("build").Heading; strings.ContainsRune(h, 0x1b) {
		t.Errorf("heading not cleaned: %q", h)
	}
}
