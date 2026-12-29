package registry

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/igorlino/justz/internal/orderedjson"
)

func writeRegistry(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func keys(v *orderedjson.Value) string {
	var out []string
	if v != nil {
		for _, m := range v.Obj {
			out = append(out, m.Key)
		}
	}
	return strings.Join(out, ",")
}

const importedRegistry = `{
  "name": "theirs",
  "imports": [{"path": "never-read.json"}],
  "groups": {
    "core": {"label": "Theirs", "commands": {"check": {"desc": "their check"}, "doctor": {"desc": "their doctor"}}},
    "ai": {"commands": {"claude": {"desc": "an agent"}}, "extra": {"note": {"desc": "an extra"}}}
  },
  "tiers": [{"label": "Theirs", "groups": ["core", "ai"]}]
}`

// The file wins: it keeps its fields and its commands, and gets the commands,
// the groups and the tiers that it lacks. The parsed file is left as it was.
func TestLoadMergesImports(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config", "commands.json")
	writeRegistry(t, filepath.Join(dir, "other", "commands.json"), importedRegistry)
	writeRegistry(t, path, `{
  "name": "mine",
  "imports": [{"path": "other/commands.json"}],
  "groups": {"core": {"label": "Mine", "commands": {"check": {"desc": "my check"}}}},
  "tiers": [{"label": "Mine", "groups": ["core"]}]
}`)
	l, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	groups := l.Doc.Get("groups")
	core := groups.Get("core")
	if got := keys(groups); got != "core,ai" {
		t.Errorf("groups = %s", got)
	}
	if core.Get("label").Str != "Mine" || keys(core.Get("commands")) != "check,doctor" || core.Get("commands").Get("check").Get("desc").Str != "my check" {
		t.Errorf("core = %s / %s", core.Get("label").Str, keys(core.Get("commands")))
	}
	if l.Doc.Get("name").Str != "mine" {
		t.Errorf("name = %s", l.Doc.Get("name").Str)
	}
	tiers := l.Doc.Get("tiers").Arr
	if len(tiers) != 2 || tiers[1].Get("label").Str != "Theirs" || len(tiers[1].Get("groups").Arr) != 1 || tiers[1].Get("groups").Arr[0].Str != "ai" {
		t.Errorf("tiers: %d", len(tiers))
	}
	if !l.IsImported("core", "doctor") || l.IsImported("core", "check") || !l.IsImported("ai", "claude") || !l.IsImported("ai", "note") {
		t.Errorf("imported = %v", l.Imported)
	}
	if !l.ImportedGroups["ai"] || l.ImportedGroups["core"] {
		t.Errorf("imported groups = %v", l.ImportedGroups)
	}
	if keys(l.Local.Get("groups")) != "core" || keys(l.Local.Get("groups").Get("core").Get("commands")) != "check" || len(l.Local.Get("tiers").Arr) != 1 {
		t.Error("the file as written was changed by the merge")
	}
}

// Without "imports" the document is the file.
func TestLoadWithoutImports(t *testing.T) {
	path := filepath.Join(t.TempDir(), "commands.json")
	writeRegistry(t, path, `{"groups": {"core": {"commands": {"a": {}}}}}`)
	l, err := Load(path)
	if err != nil || l.Doc != l.Local || len(l.Imported) != 0 {
		t.Fatalf("err %v, imported %v", err, l.Imported)
	}
}

// A missing import is an error, unless the entry says optional. A file that is
// there and is not JSON is an error in both cases.
func TestLoadMissingAndBrokenImports(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config", "commands.json")
	writeRegistry(t, path, `{"imports": [{"path": "gone.json"}], "groups": {}}`)
	if _, err := Load(path); err == nil || !strings.Contains(err.Error(), "gone.json") {
		t.Errorf("a missing import: %v", err)
	}
	writeRegistry(t, path, `{"imports": [{"path": "gone.json", "optional": true}], "groups": {"core": {}}}`)
	if l, err := Load(path); err != nil || keys(l.Doc.Get("groups")) != "core" {
		t.Errorf("an optional import: %v", err)
	}
	writeRegistry(t, filepath.Join(dir, "gone.json"), `{not json`)
	if _, err := Load(path); err == nil || !strings.Contains(err.Error(), "not valid JSON") {
		t.Errorf("a broken import: %v", err)
	}
}

// The path of an import reads the environment and ~ as an x'...' string of
// just does, and a relative path starts at the project.
func TestResolveImport(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("JUSTZ_TEST_SET", filepath.Join(home, "set"))
	t.Setenv("JUSTZ_TEST_UNSET", "")
	project := filepath.Join(home, "project")
	for _, tc := range []struct{ in, want string }{
		{"other/commands.json", filepath.Join(project, "other", "commands.json")},
		{"~/x.json", filepath.Join(home, "x.json")},
		{"${JUSTZ_TEST_SET}/x.json", filepath.Join(home, "set", "x.json")},
		{"$JUSTZ_TEST_SET/x.json", filepath.Join(home, "set", "x.json")},
		{"${JUSTZ_TEST_UNSET:-~/.local/state}/x.json", filepath.Join(home, ".local", "state", "x.json")},
		{"${JUSTZ_TEST_SET:-~/.local/state}/x.json", filepath.Join(home, "set", "x.json")},
	} {
		if got := resolveImport(tc.in, project); got != tc.want {
			t.Errorf("%s = %s, want %s", tc.in, got, tc.want)
		}
	}
}
