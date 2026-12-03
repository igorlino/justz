package help

import (
	"strings"
	"testing"
)

const rootRegistry = `{"name":"demo","groups":{
  "core":{"label":"Core","commands":{"build":{"desc":"Build it"}}},
  "quality":{"label":"Coverage and dependencies","root":true,
    "commands":{"coverage":{"desc":"Coverage report","example":"… --html"},"deps":{"desc":"List deps","seeAlso":["quality.coverage"]}},
    "examples":[{"cmd":"just deps -g","desc":"one group"}]},
  "tool":{"label":"Tooling: clean","commands":{"clean":{"desc":"Clean"}}}}}`

func TestRootGroupInTheSummary(t *testing.T) {
	p := load(t, rootRegistry)
	g := p.Group("quality")
	if g == nil || !g.Root || !g.Bare() || g.CommandPath("coverage") != "coverage" {
		t.Fatalf("quality = %+v", g)
	}
	if p.Group("tool").Root || p.Group("tool").CommandPath("clean") != "tool clean" {
		t.Errorf("a module is not a root group")
	}
	s := Summary(p, Options{Width: 100})
	groups, commands := strings.Index(s, "  Groups  (commands run without the group name)"), strings.Index(s, "  Commands  (run without args")
	if groups < 0 || commands < groups {
		t.Fatalf("tiers:\n%s", s)
	}
	if !strings.Contains(s[groups:commands], "quality") || !strings.Contains(s[groups:commands], "Coverage and dependencies") || strings.Contains(s, "coverage    ") {
		t.Errorf("the root group is not one line under Groups:\n%s", s)
	}
}

func TestRootGroupViewsRunBare(t *testing.T) {
	p := load(t, rootRegistry)
	g := p.Group("quality")
	view := GroupView(p, g, Options{Width: 100})
	if !strings.Contains(view, "Usage: just <command>") || strings.Contains(view, "just quality") {
		t.Errorf("group view:\n%s", view)
	}
	zoom := CommandView(p, g, g.FindCommand("coverage"), Options{Width: 100})
	if !strings.Contains(zoom, "just coverage") || strings.Contains(zoom, "just quality coverage") || !strings.Contains(zoom, "just coverage --html") {
		t.Errorf("command view:\n%s", zoom)
	}
	deps := CommandView(p, g, g.FindCommand("deps"), Options{Width: 100})
	if !strings.Contains(deps, "See also: just coverage") || !strings.Contains(deps, "just deps -g") {
		t.Errorf("command view of deps:\n%s", deps)
	}

	if j := GroupJSON(p, g); !j.Root || j.Invoke != "just" || j.Path != "quality" {
		t.Errorf("group JSON = %+v", j)
	}
	if j := CommandJSON(p, g, g.FindCommand("coverage")); j.Path != "coverage" || j.Invoke != "just coverage" {
		t.Errorf("command JSON = %+v", j)
	}
	for _, it := range *InventoryJSON(p).Commands {
		if strings.HasPrefix(it.Path, "quality") {
			t.Errorf("inventory path %q", it.Path)
		}
	}
	for _, o := range OverviewJSON(p).Groups {
		if (o.Name == "quality") != o.Root {
			t.Errorf("overview item %+v", o)
		}
	}
}

func TestLookupOfARootGroup(t *testing.T) {
	p := load(t, rootRegistry)
	if out, rows := p.Lookup("quality"); out != Found || !rows[0].IsGroup {
		t.Errorf("quality = %v %+v", out, rows)
	}
	out, rows := p.Lookup("coverage")
	if out != Found || rows[0].Group != "quality" || rows[0].Path() != "coverage" {
		t.Errorf("coverage = %v %+v", out, rows)
	}
	if out, rows := p.Lookup("quality", "deps"); out != Found || rows[0].Path() != "deps" {
		t.Errorf("quality deps = %v %+v", out, rows)
	}
}

func TestRootGroupInTheFullReference(t *testing.T) {
	p := load(t, rootRegistry)
	e := Expanded(p, Options{Width: 100})
	if !strings.Contains(e, "    coverage ") || strings.Contains(e, "quality coverage") || !strings.Contains(e, "    tool clean ") {
		t.Errorf("expanded:\n%s", e)
	}
}
