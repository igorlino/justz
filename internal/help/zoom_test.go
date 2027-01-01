package help

import (
	"strings"
	"testing"

	"github.com/igorlino/termtext"
)

// lookupRegistry mirrors the shape the existing lookup tests used: a command
// found in two groups, a core command, and groups that share a prefix.
const lookupRegistry = `{
  "cli": "dm",
  "groups": {
    "core": { "commands": { "features": {"desc": "List features"}, "ci": {"desc": "Pipeline"} } },
    "tool": { "label": "Tools", "commands": { "git": {"desc": "Git helper"}, "doctor": {"desc": "Check tools"} },
              "extra": { "hidden": {"desc": "Documented only"} } },
    "sbx":  { "label": "Sandboxes", "commands": { "doctor": {"desc": "Check sandboxes"} } },
    "ai":   { "label": "AI agents", "commands": { "claude": {"desc": "Claude"}, "codex": {"desc": "Codex"} } }
  }
}`

func TestLookup(t *testing.T) {
	p := load(t, lookupRegistry)
	tests := []struct {
		name  string
		terms []string
		want  Outcome
		paths []string
	}{
		{"exact command", []string{"git"}, Found, []string{"tool git"}},
		{"unique prefix", []string{"gi"}, Found, []string{"tool git"}},
		{"two words", []string{"tool", "git"}, Found, []string{"tool git"}},
		{"group exact, command prefix", []string{"ai", "cla"}, Found, []string{"ai claude"}},
		{"group prefix, command prefix", []string{"to", "gi"}, Found, []string{"tool git"}},
		{"core command", []string{"features"}, Found, []string{"features"}},
		{"core as a group word", []string{"core", "ci"}, Found, []string{"ci"}},
		{"exact group wins", []string{"tool"}, Found, []string{"tool"}},
		{"ambiguous command", []string{"doctor"}, Ambiguous, []string{"sbx doctor", "tool doctor"}},
		{"documented extra is findable", []string{"hidden"}, Found, []string{"tool hidden"}},
		{"no match", []string{"zzz-nothing"}, NotFound, nil},
		{"unknown group", []string{"nogroup", "git"}, NotFound, nil},
		{"ambiguous group prefix", []string{"s", "doctor"}, Found, []string{"sbx doctor"}},
		{"command missing in group", []string{"tool", "nope"}, NotFound, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, rows := p.Lookup(tt.terms...)
			if got != tt.want {
				t.Fatalf("outcome = %v, want %v (rows %v)", got, tt.want, rows)
			}
			var paths []string
			for _, r := range rows {
				paths = append(paths, r.Path())
			}
			if strings.Join(paths, "|") != strings.Join(tt.paths, "|") {
				t.Errorf("paths = %v, want %v", paths, tt.paths)
			}
		})
	}
}

func TestLookupAmbiguousGroupPrefixIsNotFound(t *testing.T) {
	p := load(t, `{"groups":{"alpha":{"label":"A","commands":{"x":{}}},"alps":{"label":"B","commands":{"x":{}}}}}`)
	if got, _ := p.Lookup("al", "x"); got != NotFound {
		t.Errorf("a prefix shared by two groups must not resolve, got %v", got)
	}
}

func TestZoomViewsGolden(t *testing.T) {
	p := loadDemo(t)
	o := Options{Width: 100}
	build := p.Group("build")
	tool := p.Group("tool")
	golden(t, "zoom-group-build", GroupView(p, build, o))
	golden(t, "zoom-group-tool", GroupView(p, tool, o))
	golden(t, "zoom-command-build-docker", CommandView(p, build, build.FindCommand("docker"), o))
	golden(t, "zoom-command-core-test", CommandView(p, p.Core, p.Core.FindCommand("test"), o))
	golden(t, "overview", Overview(p, o))
}

func TestWrap(t *testing.T) {
	tests := []struct {
		width int
		in    string
		want  []string
	}{
		{10, "short", []string{"short"}},
		{10, "one two three four", []string{"one two", "three four"}},
		{5, "abcdefghij", []string{"abcde", "fghij"}},
		{10, "line one\nline two", []string{"line one", "line two"}},
		{10, "", []string{""}},
		{10, "  spaced   out  ", []string{"spaced out"}},
	}
	for _, tt := range tests {
		got := wrap(tt.width, tt.in)
		if strings.Join(got, "|") != strings.Join(tt.want, "|") {
			t.Errorf("wrap(%d, %q) = %q, want %q", tt.width, tt.in, got, tt.want)
		}
	}
}

func TestColorizeCmd(t *testing.T) {
	on := style{on: true}
	const g, c, y, m, r = "\x1b[32m", "\x1b[36m", "\x1b[33m", "\x1b[35m", "\x1b[39m"
	tests := []struct{ name, in, want string }{
		{"plain flags", "dm run -v --level", g + "dm run" + r + " " + c + "-v" + r + " " + c + "--level" + r},
		{"flag with value colors only the name", "--level=high", c + "--level" + r + g + "=high" + r},
		{"placeholder", "dm run <file>", g + "dm run" + r + " " + y + "<file>" + r},
		{"placeholder as the value of a flag", "dm --out=<dir>", g + "dm" + r + " " + c + "--out" + r + g + "=" + r + y + "<dir>" + r},
		{"quoted text stays plain", `dm say "hello -x"`, g + `dm say "hello -x"` + r},
		{"negative number is not a flag", "dm add -5", g + "dm add -5" + r},
		{"redirect is not a placeholder", "dm run > out.txt", g + "dm run > out.txt" + r},
		{"nothing is a flag after two dashes", "dm rm -- -rf", g + "dm rm -- -rf" + r},
		{"an operator separates two commands", "dm a && dm b", g + "dm a" + r + " && " + g + "dm b" + r},
		{"a variable before the command", "LEVEL=2 dm run", m + "LEVEL=2" + r + " " + g + "dm run" + r},
	}
	for _, tt := range tests {
		got := on.colorizeCmd(tt.in)
		if got != tt.want {
			t.Errorf("%s: colorizeCmd(%q)\n got %q\nwant %q", tt.name, tt.in, got, tt.want)
		}
		// Whatever the colors are, the text is the line.
		if plain := termtext.Plain(got); plain != tt.in {
			t.Errorf("%s: without its colors the line is %q", tt.name, plain)
		}
	}
	if got := (style{}).colorizeCmd("dm -v <x>"); got != "dm -v <x>" {
		t.Errorf("no color without a palette: %q", got)
	}
}

func TestWithCLI(t *testing.T) {
	for in, want := range map[string]string{
		"just build docker":        "dm build docker",
		"echo x; just y":           "echo x; dm y",
		"justify this":             "justify this",
		"just":                     "just",
		"rm -rf; just a && just b": "rm -rf; dm a && dm b",
	} {
		if got := withCLI("dm", in); got != in && got != want {
			t.Errorf("withCLI(%q) = %q, want %q", in, got, want)
		}
		if got := withCLI("dm", in); got != want {
			t.Errorf("withCLI(%q) = %q, want %q", in, got, want)
		}
	}
}

// The zoom of a command lists its one-line example, its own examples and the
// examples of the group that mention it as one list, sorted by command line,
// each command line once.
func TestCommandExamplesOrderAndDuplicates(t *testing.T) {
	p := load(t, `{"cli":"dm","groups":{
		"build":{"label":"B","commands":{
		    "docker":{"desc":"d","example":"…  --push","examples":[
		      {"cmd":"just build docker --tag v2 --push","desc":"a tagged push"},
		      {"cmd":"just build docker --dry-run","desc":"see what would be built"}]},
		    "release":{"desc":"r"}},
		  "examples":[{"cmd":"just build release --level high","desc":"strict"},{"cmd":"just build docker","desc":"plain"},
		    {"cmd":"just build docker --push","desc":"build and push"},{"cmd":"just build docker --dry-run","desc":"ignored: the command says it first"}]}}}`)
	g := p.Group("build")
	got := commandExamples(p, g, g.FindCommand("docker"), "build docker")
	want := []Example{
		{Cmd: "dm build docker", Desc: "plain"},                             // from the group: the shortest call comes first
		{Cmd: "dm build docker --dry-run", Desc: "see what would be built"}, // its own; the group example that repeats it is dropped
		{Cmd: "dm build docker --push", Desc: "build and push"},             // the example field, with the description of the group example that repeats it
		{Cmd: "dm build docker --tag v2 --push", Desc: "a tagged push"},     // its own
	}
	if len(got) != len(want) {
		t.Fatalf("examples = %+v, want %+v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("example %d = %+v, want %+v", i, got[i], want[i])
		}
	}
	// A command with only its example field shows that one.
	fb := commandExamples(p, g, &Command{Name: "x", Example: "… -w"}, "build x")
	if len(fb) != 1 || fb[0].Cmd != "dm build x -w" {
		t.Errorf("a lone example = %+v", fb)
	}
	// A command with nothing of its own shows the group examples that mention it.
	rel := commandExamples(p, g, g.FindCommand("release"), "build release")
	if len(rel) != 1 || rel[0].Cmd != "dm build release --level high" {
		t.Errorf("group examples of release = %+v", rel)
	}
}

// The view of a group shows the group's examples and never a command's own:
// that is what keeps it short.
func TestGroupViewLeavesOutACommandsOwnExamples(t *testing.T) {
	p := load(t, `{"groups":{"build":{"label":"B","commands":{"docker":{"desc":"d","examples":[
		{"cmd":"just build docker --tag v2 --push","desc":"a tagged push"}]}},
		"examples":[{"cmd":"just build docker --push","desc":"build and push"}]}}}`)
	g := p.Group("build")
	view := GroupView(p, g, Options{Width: 100})
	if strings.Contains(view, "--tag v2") || !strings.Contains(view, "just build docker --push") {
		t.Errorf("group view:\n%s", view)
	}
	if j := GroupJSON(p, g); len(j.Examples) != 1 || j.Examples[0].Cmd != "just build docker --push" {
		t.Errorf("group JSON examples = %+v", j.Examples)
	}
	c := g.FindCommand("docker")
	zoom := CommandView(p, g, c, Options{Width: 100})
	if !strings.Contains(zoom, "just build docker --tag v2 --push") || !strings.Contains(zoom, "a tagged push") || !strings.Contains(zoom, "just build docker --push") {
		t.Errorf("command view:\n%s", zoom)
	}
	if j := CommandJSON(p, g, c); len(j.Examples) != 2 || j.Examples[0].Cmd != "just build docker --push" || j.Examples[1].Cmd != "just build docker --tag v2 --push" {
		t.Errorf("command JSON examples = %+v", j.Examples)
	}
}

// An extra entry takes the field too, and a malformed entry is skipped.
func TestCommandsOwnExamplesOnExtrasAndMalformedEntries(t *testing.T) {
	p := load(t, `{"groups":{"tool":{"label":"T","commands":{"run":{"desc":"r","examples":["text",{"desc":"no cmd"},{"cmd":"  "},{"cmd":"just tool run -x 1"}]}},
		"extra":{"wrap":{"desc":"w","examples":[{"cmd":"npx wrap --all","desc":"through the wrapper"}]}}}}}`)
	g := p.Group("tool")
	if got := g.FindCommand("run").Examples; len(got) != 1 || got[0].Cmd != "just tool run -x 1" {
		t.Errorf("examples of run = %+v", got)
	}
	if got := g.FindCommand("wrap").Examples; len(got) != 1 || got[0].Desc != "through the wrapper" {
		t.Errorf("examples of the extra = %+v", got)
	}
}

// How a group example is attributed to a command is a match on the text, with
// known limits. This pins it, so a change is a decision.
func TestGroupExamplesAreMatchedOnText(t *testing.T) {
	p := load(t, `{"groups":{"tool":{"label":"T","commands":{"run":{"desc":"r"},"run-fast":{"desc":"f"}},"examples":[
		{"cmd":"just tool run-fast -y 1","desc":"fast"},
		{"cmd":"just tool run-fast -y 1 && just tool run -x chained","desc":"a workflow"},
		{"cmd":"just  tool run -x doublespace","desc":"two spaces"},
		{"cmd":"echo 'just tool run -x quoted'","desc":"quoted"}]}}}`)
	g := p.Group("tool")
	descs := func(name string) string {
		var out []string
		for _, e := range commandExamples(p, g, g.FindCommand(name), "tool "+name) {
			out = append(out, e.Desc)
		}
		return strings.Join(out, ",")
	}
	if got := descs("run"); got != "quoted,two spaces,a workflow" {
		t.Errorf("run = %q: a longer name must not match, a workflow belongs to both, two spaces still match, a quoted command matches", got)
	}
	if got := descs("run-fast"); got != "fast,a workflow" {
		t.Errorf("run-fast = %q", got)
	}
}

func TestFindCommandIncludesExtras(t *testing.T) {
	p := load(t, lookupRegistry)
	g := p.Group("tool")
	if g.FindCommand("hidden") == nil || g.FindCommand("git") == nil || g.FindCommand("nope") != nil {
		t.Error("FindCommand should find commands and extras only")
	}
	if p.GroupByKey("core") == nil || p.GroupByKey("tool") == nil || p.GroupByKey("zzz") != nil {
		t.Error("GroupByKey should find core and other groups")
	}
}

func TestColorsDoNotChangeTheText(t *testing.T) {
	p := loadDemo(t)
	for name, f := range map[string]func(Options) string{
		"group": func(o Options) string { return GroupView(p, p.Group("build"), o) },
		"command": func(o Options) string {
			return CommandView(p, p.Group("build"), p.Group("build").FindCommand("docker"), o)
		},
		"overview": func(o Options) string { return Overview(p, o) },
	} {
		if got := ansi.ReplaceAllString(f(Options{Color: true, Width: 100}), ""); got != f(Options{Width: 100}) {
			t.Errorf("%s: colors must only add escape codes", name)
		}
	}
}

func TestCommandViewWrapsLongText(t *testing.T) {
	p := load(t, `{"cli":"dm","groups":{"g":{"label":"G","commands":{"c":{"desc":"`+strings.Repeat("word ", 40)+`","args":[{"name":"--flag","desc":"`+strings.Repeat("text ", 30)+`"}]}}}}}`)
	out := CommandView(p, p.Group("g"), p.Group("g").FindCommand("c"), Options{Width: 60})
	for _, line := range strings.Split(out, "\n") {
		if n := len([]rune(line)); n > 60 {
			t.Errorf("a line is %d columns wide, over the 60 allowed: %q", n, line)
		}
	}
}
