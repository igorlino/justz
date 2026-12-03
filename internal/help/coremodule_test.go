package help

import (
	"strings"
	"testing"
)

// coreModuleRegistry is a project with a module named core: the top-level
// build and ci, and the module's build and test under the key mod:core.
const coreModuleRegistry = `{
  "cli": "just",
  "groups": {
    "core": { "label": "Core", "commands": {
        "build": {"desc": "Build everything", "seeAlso": ["mod:core.build"]},
        "ci": {"desc": "Pipeline"} } },
    "mod:core": { "label": "Engine build and tests", "seeAlso": ["tool"], "commands": {
        "build": {"desc": "Build the engine"}, "test": {"desc": "Run the engine tests"} } },
    "tool": { "label": "Tools", "seeAlso": ["mod:core"], "commands": { "git": {"desc": "Git helper"} } }
  }
}`

func TestLookupWithAModuleNamedCore(t *testing.T) {
	p := load(t, coreModuleRegistry)
	for _, tt := range []struct {
		name  string
		terms []string
		paths string
	}{
		{"the word core is the module", []string{"core"}, "core"},
		{"core and a command is the module's, as for just", []string{"core", "build"}, "core build"},
		{"the module's only", []string{"core", "test"}, "core test"},
		{"core falls back to the top-level command", []string{"core", "ci"}, "ci"},
		{"one word is the top-level command, as for just", []string{"build"}, "build"},
		{"one word finds the module's", []string{"test"}, "core test"},
		{"the key is not a word to type", []string{"mod:core"}, ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, rows := p.Lookup(tt.terms...)
			var paths []string
			for _, r := range rows {
				paths = append(paths, r.Path())
			}
			if tt.paths == "" {
				if got != NotFound {
					t.Errorf("outcome = %v (%v), want not found", got, paths)
				}
				return
			}
			if got != Found || strings.Join(paths, "|") != tt.paths {
				t.Errorf("outcome = %v, paths = %v, want %s", got, paths, tt.paths)
			}
		})
	}
}

// One exact word prefers the command that runs by that name alone, in any
// project: just build runs the top-level recipe.
func TestLookupPrefersTheBareCommand(t *testing.T) {
	p := load(t, `{"cli":"just","groups":{
	  "core":{"commands":{"build":{"desc":"Build"}}},
	  "quality":{"label":"Quality","root":true,"commands":{"cover":{"desc":"Coverage"}}},
	  "tool":{"label":"Tools","commands":{"build":{"desc":"Build tools"},"cover":{"desc":"Tool coverage"}}}}}`)
	for word, want := range map[string]string{"build": "build", "cover": "cover"} {
		got, rows := p.Lookup(word)
		if got != Found || rows[0].Path() != want || rows[0].Group == "tool" {
			t.Errorf("%s: outcome %v, rows %+v", word, got, rows)
		}
	}
}

// Everything shown uses the name of the module; the key stays in the file.
func TestViewsOfAModuleNamedCore(t *testing.T) {
	p := load(t, coreModuleRegistry)
	g := p.Group("mod:core")
	if g == nil || g.Name() != "core" || p.GroupNamed("core") != g {
		t.Fatalf("group = %+v", g)
	}
	o := Options{}
	texts := map[string]string{
		"summary":  Summary(p, o),
		"expanded": Expanded(p, o),
		"overview": Overview(p, o),
		"group":    GroupView(p, g, o),
		"command":  CommandView(p, g, g.FindCommand("test"), o),
		"core":     CommandView(p, p.Core, p.Core.FindCommand("build"), o),
		"tool":     GroupView(p, p.Group("tool"), o),
	}
	for name, text := range texts {
		if strings.Contains(text, "mod:core") {
			t.Errorf("%s shows the key:\n%s", name, text)
		}
	}
	for name, want := range map[string]string{
		"group":    "Usage: just core <command>",
		"command":  "just core test",
		"core":     "See also: just core build",
		"tool":     "See also: just core",
		"expanded": "core test",
	} {
		if !strings.Contains(texts[name], want) {
			t.Errorf("%s lacks %q:\n%s", name, want, texts[name])
		}
	}

	if n := GroupJSON(p, g); n.Path != "core" || n.Invoke != "just core" {
		t.Errorf("group node = %+v", n)
	}
	if n := CommandJSON(p, g, g.FindCommand("test")); n.Path != "core test" || n.Invoke != "just core test" {
		t.Errorf("command node = %+v", n)
	}
	inv := InventoryJSON(p)
	var paths []string
	for _, c := range *inv.Commands {
		paths = append(paths, c.Path)
	}
	if got := strings.Join(paths, "|"); got != "build|ci|core build|core test|tool git" {
		t.Errorf("inventory = %s", got)
	}
	if inv.Groups[0].Name != "core" {
		t.Errorf("overview groups = %+v", inv.Groups)
	}
}

// An ambiguous name is listed by path, so the module named core sorts as core
// and not as its key, mod:core.
func TestAmbiguousRowsSortByPath(t *testing.T) {
	p := load(t, `{"cli":"just","groups":{
	  "core":{"commands":{"ci":{"desc":"Pipeline"}}},
	  "gateway":{"label":"Gateway","commands":{"test":{"desc":"Gateway tests"}}},
	  "mod:core":{"label":"Engine","commands":{"test":{"desc":"Engine tests"}}},
	  "alpha":{"label":"Alpha","commands":{"test":{"desc":"Alpha tests"}}}}}`)
	got, rows := p.Lookup("test")
	var paths []string
	for _, r := range rows {
		paths = append(paths, r.Path())
	}
	if got != Ambiguous || strings.Join(paths, "|") != "alpha test|core test|gateway test" {
		t.Errorf("outcome %v, paths %v", got, paths)
	}
}

// A group example is shown with the command it runs, also when it sets a
// variable of just before the recipe, and never with a command whose name is
// only the start of another word.
func TestRunsCommand(t *testing.T) {
	for _, tc := range []struct {
		cmd, path string
		want      bool
	}{
		{"just install", "install", true},
		{"just rootdir=debian/pkg install", "install", true},
		{"just rootdir=debian/pkg prefix=/usr install --force", "install", true},
		{"FOO=1 just tool clean -a", "tool clean", true},
		{"just core  test", "core test", true},
		{"just installer", "install", false},
		{"just uninstall", "install", false},
		{"just rootdir=x uninstall", "install", false},
		{"just tool other", "tool clean", false},
		{"sh -c 'just install'", "install", true},
	} {
		if got := runsCommand(tc.cmd, tc.path); got != tc.want {
			t.Errorf("runsCommand(%q, %q) = %v, want %v", tc.cmd, tc.path, got, tc.want)
		}
	}
}
