package resolve

import (
	"testing"

	"github.com/igorlino/justz/internal/orderedjson"
	"github.com/igorlino/justz/internal/registry"
)

const testRegistry = `{
  "groups": {
    "core": { "commands": { "ci": {}, "build": {} } },
    "demo": { "commands": { "greet": {}, "scan": {}, "only-demo": {} }, "extra": { "hidden": {} } },
    "other": { "commands": { "greet": {} } },
    "tool": { "commands": { "git": {}, "doctor": {} } },
    "sbx": { "commands": { "doctor": {} } }
  }
}`

func doc(t *testing.T) *orderedjson.Value {
	t.Helper()
	v, err := orderedjson.Parse([]byte(testRegistry))
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func TestExact(t *testing.T) {
	roots := map[string]bool{"rootrecipe": true, "scan": true}
	tests := []struct {
		name       string
		want       Kind
		wantReason string
		wantGroups []string
	}{
		{"git", Found, "", []string{"tool"}},
		{"only-demo", Found, "", []string{"demo"}},
		{"greet", Ambiguous, "", []string{"demo", "other"}},
		{"doctor", Ambiguous, "", []string{"sbx", "tool"}},
		{"demo", None, ReasonGroup, nil}, // a group word is a namespace
		{"ci", None, ReasonCore, nil},    // core commands run without a group
		{"build", None, ReasonCore, nil},
		{"hidden", None, ReasonExtra, nil},    // documented extras are not run by bare name
		{"rootrecipe", None, ReasonRoot, nil}, // a real root recipe wins
		{"scan", None, ReasonRoot, nil},       // even when a group also has it
		{"gi", None, ReasonUnknown, nil},      // a prefix never resolves
		{"nope", None, ReasonUnknown, nil},
		{"", None, ReasonUnknown, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Exact(doc(t), roots, tt.name)
			if got.Kind != tt.want || got.Reason != tt.wantReason {
				t.Fatalf("Exact(%q) = kind %v reason %q, want kind %v reason %q", tt.name, got.Kind, got.Reason, tt.want, tt.wantReason)
			}
			var groups []string
			for _, m := range got.Matches {
				groups = append(groups, m.Group)
				if m.Command != tt.name {
					t.Errorf("match command = %q, want %q", m.Command, tt.name)
				}
			}
			if len(groups) != len(tt.wantGroups) {
				t.Fatalf("groups = %v, want %v", groups, tt.wantGroups)
			}
			for i := range groups {
				if groups[i] != tt.wantGroups[i] {
					t.Errorf("groups = %v, want %v (sorted)", groups, tt.wantGroups)
				}
			}
		})
	}
}

func TestExactWithoutGroups(t *testing.T) {
	for _, in := range []string{`{}`, `{"groups":[]}`, `[]`, `{"groups":{"a":"not an object"}}`} {
		v, err := orderedjson.Parse([]byte(in))
		if err != nil {
			t.Fatal(err)
		}
		if got := Exact(v, nil, "x"); got.Kind != None || got.Reason != ReasonUnknown {
			t.Errorf("Exact on %s = %+v, want an unknown None", in, got)
		}
	}
}

// A command of a root group is a root recipe: it runs by its own name, like a
// core command, and its group is never put in front of it.
func TestRootGroupCommandsRunBare(t *testing.T) {
	d, err := orderedjson.Parse([]byte(`{"groups":{
	  "core":{"commands":{"build":{}}},
	  "quality":{"root":true,"commands":{"coverage":{}}},
	  "tool":{"commands":{"coverage":{},"git":{}}}}}`))
	if err != nil {
		t.Fatal(err)
	}
	if r := Exact(d, nil, "coverage"); r.Kind != None || r.Reason != ReasonCore {
		t.Errorf("coverage = %+v, want none, core", r)
	}
	if r := Exact(d, nil, "quality"); r.Kind != None || r.Reason != ReasonGroup {
		t.Errorf("quality = %+v, want none, group", r)
	}
	if r := Exact(d, nil, "git"); r.Kind != Found || r.Matches[0].Group != "tool" {
		t.Errorf("git = %+v", r)
	}
}

// A bare name never resolves to a command for another system.
func TestResolveSkipsAnotherSystem(t *testing.T) {
	old := registry.CurrentOS
	registry.CurrentOS = "linux"
	t.Cleanup(func() { registry.CurrentOS = old })
	d, err := orderedjson.Parse([]byte(`{"groups":{"core":{"commands":{}},"mac":{"commands":{"brew":{"os":["macos"]}}},"nix":{"commands":{"rebuild":{"os":["linux"]}}}}}`))
	if err != nil {
		t.Fatal(err)
	}
	if r := Exact(d, nil, "brew"); r.Kind != None {
		t.Errorf("brew = %+v", r)
	}
	if r := Exact(d, nil, "rebuild"); r.Kind != Found || r.Matches[0].Group != "nix" {
		t.Errorf("rebuild = %+v", r)
	}
}

// A command of a module named core resolves to the words just runs: core and
// the command, not the registry key of the group.
func TestModuleNamedCoreResolvesToItsName(t *testing.T) {
	d, err := orderedjson.Parse([]byte(`{"groups":{
	  "core":{"commands":{"build":{}}},
	  "mod:core":{"commands":{"build":{},"test":{}}}}}`))
	if err != nil {
		t.Fatal(err)
	}
	if r := Exact(d, nil, "test"); r.Kind != Found || r.Matches[0].Group != "core" || r.Matches[0].Command != "test" {
		t.Errorf("test = %+v", r)
	}
	if r := Exact(d, nil, "build"); r.Kind != None || r.Reason != ReasonCore {
		t.Errorf("build = %+v, want the top-level command", r)
	}
}
