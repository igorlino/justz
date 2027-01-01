package generate

import (
	"flag"
	"os"
	"strings"
	"testing"

	"github.com/igorlino/justz/internal/orderedjson"
)

var update = flag.Bool("update", false, "rewrite the golden file")

func marshal(t *testing.T, res Result) string {
	t.Helper()
	out, err := orderedjson.Marshal(res.Doc)
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

// The dump is the real output of just --dump --dump-format json for the native
// fixture. The golden file was reviewed against the output of the old shell
// generator (testdata/variants/native/local-rich.reference.json). The
// differences are intended: a flag with a fixed value shows no placeholder
// (-w, --watch) and a positional argument is shown as <env>.
func TestBuildNativeFixture(t *testing.T) {
	dumpJSON, err := os.ReadFile("testdata/native.dump.json")
	if err != nil {
		t.Fatal(err)
	}
	res, err := Build(dumpJSON, nil)
	if err != nil {
		t.Fatal(err)
	}
	got := marshal(t, res)
	if *update {
		if err := os.WriteFile("testdata/native.expected.json", []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile("testdata/native.expected.json")
	if err != nil {
		t.Fatal(err)
	}
	if got != string(want) {
		t.Errorf("output differs from the golden file:\n--- got\n%s\n--- want\n%s", got, want)
	}
	if len(res.Warnings) != 0 {
		t.Errorf("unexpected warnings: %v", res.Warnings)
	}
}

func TestPreservesHandAddedValues(t *testing.T) {
	dumpJSON := []byte(`{"recipes":{"scan":{"private":false,"doc":"Scan","parameters":[
		{"name":"level","kind":"singular","short":"l","long":"level","help":"How strict","flag":false,"value":null}]}},"modules":{}}`)
	old, err := orderedjson.Parse([]byte(`{"groups":{"core":{"commands":{"scan":{"args":[
		{"name":"-l, --level <level>","desc":"old text","values":["low","medium","high"]}]}}}}}`))
	if err != nil {
		t.Fatal(err)
	}
	res, err := Build(dumpJSON, old)
	if err != nil {
		t.Fatal(err)
	}
	got := marshal(t, res)
	if !strings.Contains(got, `"values": [`) || !strings.Contains(got, `"medium"`) {
		t.Errorf("hand-added values were lost:\n%s", got)
	}
	if !strings.Contains(got, `"desc": "How strict"`) || strings.Contains(got, "old text") {
		t.Errorf("the description must come from the justfile, not the old file:\n%s", got)
	}

	// An argument that no longer exists does not bring its values back.
	res, _ = Build([]byte(`{"recipes":{"scan":{"private":false,"doc":"Scan","parameters":[]}},"modules":{}}`), old)
	if strings.Contains(marshal(t, res), `"values": [`) {
		t.Error("values of a removed argument must not reappear")
	}
}

func TestSkipsPrivateRecipesAndWarnsAboutNestedModules(t *testing.T) {
	dumpJSON := []byte(`{"recipes":{"_helper":{"private":true,"doc":"x","parameters":[]},"pub":{"private":false,"doc":"Public","parameters":[]}},
		"modules":{"outer":{"recipes":{"a":{"private":false,"doc":"A","parameters":[]}},"modules":{"inner":{"recipes":{},"modules":{}}}}}}`)
	res, err := Build(dumpJSON, nil)
	if err != nil {
		t.Fatal(err)
	}
	got := marshal(t, res)
	if strings.Contains(got, "_helper") || !strings.Contains(got, `"pub"`) || !strings.Contains(got, `"outer"`) {
		t.Errorf("unexpected output:\n%s", got)
	}
	if len(res.Warnings) != 1 || !strings.Contains(res.Warnings[0], "nested modules") {
		t.Errorf("warnings = %v", res.Warnings)
	}
}

func TestArgumentKinds(t *testing.T) {
	s := func(v string) *string { return &v }
	args := argSpecs([]parameter{
		{Name: "files", Kind: "star", Help: s("Many")},
		{Name: "more", Kind: "plus", Help: s("At least one")},
		{Name: "env", Kind: "singular", Help: s("Target")},
		{Name: "v", Kind: "singular", Short: s("v"), Flag: true, Help: s("Verbose")},
		{Name: "n", Kind: "singular", Long: s("count"), Help: s("How many")},
		{Name: "undocumented", Kind: "singular"},
	}, false)
	var names []string
	for _, a := range args {
		names = append(names, a.Name)
	}
	want := []string{"*files", "+more", "<env>", "-v", "--count <n>"}
	if strings.Join(names, "|") != strings.Join(want, "|") {
		t.Errorf("names = %v, want %v (undocumented parameters are left out)", names, want)
	}
}

// A recipe with an OS attribute gets "os", so that check does not report
// registry-os on the generated file. Found on ajeetdsouza/zoxide, whose
// recipes each have a [unix] and a [windows] version.
func TestBuildWritesOSOfRecipesWithAnOSAttribute(t *testing.T) {
	res, err := Build([]byte(`{"recipes":{
		"fmt":{"private":false,"doc":"Format","parameters":[],"attributes":[{"doc":"Format"},{"group":"core"},"unix"]},
		"open":{"private":false,"doc":"Open","parameters":[],"attributes":["macos","linux","no-cd"]},
		"build":{"private":false,"doc":"Build","parameters":[],"attributes":[{"group":"core"},"no-cd"]}},"modules":{}}`), nil)
	if err != nil {
		t.Fatal(err)
	}
	cmds := res.Doc.Get("groups").Get("core").Get("commands")
	osOf := func(name string) string {
		v := cmds.Get(name).Get("os")
		if v == nil {
			return "<none>"
		}
		var names []string
		for _, o := range v.Arr {
			names = append(names, o.Str)
		}
		return strings.Join(names, ",")
	}
	for name, want := range map[string]string{"fmt": "unix", "open": "linux,macos", "build": "<none>"} {
		if got := osOf(name); got != want {
			t.Errorf("os of %s = %s, want %s", name, got, want)
		}
	}
}

func TestParseKeepsHeadings(t *testing.T) {
	p, err := Parse([]byte(`{"recipes":{
		"build":{"private":false,"doc":"Build","parameters":[],"attributes":[{"doc":"Build"},{"group":"core"}]},
		"deploy":{"private":false,"doc":"Deploy","parameters":[],"attributes":[{"group":"release"}]},
		"loose":{"private":false,"doc":"Loose","parameters":[],"attributes":[]}},"modules":{}}`))
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, c := range p.Core {
		got[c.Name] = c.Heading
	}
	if got["build"] != "core" || got["deploy"] != "release" || got["loose"] != "" {
		t.Errorf("headings = %v", got)
	}
}

func TestParseDoc(t *testing.T) {
	s := func(v string) *string { return &v }
	tests := []struct {
		doc           *string
		desc, example string
	}{
		{nil, "", ""},
		{s("Just a line"), "Just a line", ""},
		{s("Run it\nexample: just run -w | Watch mode"), "Run it", "just run -w"},
		{s("Run it\nmore text\nexample: just run"), "Run it", "just run"},
	}
	for _, tt := range tests {
		desc, ex := parseDoc(tt.doc)
		if desc != tt.desc || ex != tt.example {
			t.Errorf("parseDoc(%v) = %q, %q; want %q, %q", tt.doc, desc, ex, tt.desc, tt.example)
		}
	}
}

func TestInvalidDump(t *testing.T) {
	if _, err := Build([]byte("not json"), nil); err == nil {
		t.Error("an invalid dump should be an error")
	}
}

func TestParseAcceptsPlainStringAttributes(t *testing.T) {
	p, err := Parse([]byte(`{"recipes":{"a":{"private":false,"doc":"A","parameters":[],"attributes":["no-cd",{"group":"build"},"unix"]}},"modules":{}}`))
	if err != nil {
		t.Fatalf("a string attribute must not be an error: %v", err)
	}
	if len(p.Core) != 1 || p.Core[0].Heading != "build" {
		t.Errorf("heading = %+v", p.Core)
	}
}

// With all set, a parameter that has no help text is listed too, with an
// empty description: the native help shows it, the overlay does not.
func TestArgSpecsCanListEveryParameter(t *testing.T) {
	s := func(v string) *string { return &v }
	params := []parameter{{Name: "env", Kind: "singular"}, {Name: "tag", Kind: "singular", Help: s("Release tag")}}
	if got := argSpecs(params, false); len(got) != 1 || got[0].Name != "<tag>" {
		t.Errorf("documented only = %+v", got)
	}
	got := argSpecs(params, true)
	if len(got) != 2 || got[0] != (Arg{Name: "<env>"}) || got[1] != (Arg{Name: "<tag>", Desc: "Release tag"}) {
		t.Errorf("every parameter = %+v", got)
	}
}

// The dumps are the real output of just --dump --dump-format json, from the
// oldest supported just and from a current one, for one justfile whose modules
// carry each kind of doc. just 1.37.0 has no [private] on a module, so that
// case is only in the newer dump. A bare [doc] is null in one and "" in the
// other; both mean no doc.
func TestModuleDocBecomesLabel(t *testing.T) {
	want := map[string]string{
		"db":     "Database migrations and seeds", // a comment
		"deploy": "Deploy: build, push, roll out", // a [doc('…')] attribute
		"bare":   "bare",                          // a bare [doc] suppresses the comment
		"nodoc":  "nodoc",                         // no doc
		"multi":  "multi",                         // a doc of two lines
		"block":  "Last line of a block",          // just keeps the last comment line
		"priv":   "Private things",                // a private module's doc is in the dump
	}
	for _, version := range []string{"1.37.0", "1.59.0"} {
		t.Run(version, func(t *testing.T) {
			dumpJSON, err := os.ReadFile("testdata/module-docs-just-" + version + ".json")
			if err != nil {
				t.Fatal(err)
			}
			res, err := Build(dumpJSON, nil)
			if err != nil {
				t.Fatal(err)
			}
			groups := res.Doc.Get("groups")
			seen := 0
			for _, g := range groups.Obj {
				if g.Key == "core" {
					continue
				}
				seen++
				if got := g.Val.Get("label").Str; got != want[g.Key] {
					t.Errorf("label of %s = %q, want %q", g.Key, got, want[g.Key])
				}
			}
			if min := len(want) - 1; seen < min {
				t.Errorf("saw %d modules, want at least %d", seen, min)
			}
		})
	}
}

func TestLabelLengthBoundary(t *testing.T) {
	at := strings.Repeat("é", MaxLabelLength) // counted in characters, not bytes
	for _, tc := range []struct{ doc, want string }{
		{at, at},
		{at + "é", "m"},
		{"  padded  ", "padded"},
		{"", "m"},
		{"   ", "m"},
		{"one\ntwo", "m"},
		{"one\r\ntwo", "m"},
	} {
		if got := (Module{Name: "m", Doc: tc.doc}).Label(); got != tc.want {
			t.Errorf("Label(%q) = %q, want %q", tc.doc, got, tc.want)
		}
	}
}

// A module named core gets the key mod:core, since "core" is the group of the
// root recipes: the two must not share a key.
func TestModuleNamedCoreGetsItsOwnKey(t *testing.T) {
	dumpJSON := []byte(`{"recipes":{"build":{"private":false,"doc":"Build everything","parameters":[]}},
		"modules":{"core":{"doc":"Engine build and tests","recipes":{"build":{"private":false,"doc":"Build the engine","parameters":[]}},"modules":{}}}}`)
	res, err := Build(dumpJSON, nil)
	if err != nil {
		t.Fatal(err)
	}
	groups := res.Doc.Get("groups")
	if len(groups.Obj) != 2 {
		t.Fatalf("groups:\n%s", marshal(t, res))
	}
	if got := groups.Get("core").Get("commands").Get("build").Get("desc").Str; got != "Build everything" {
		t.Errorf("core.build = %q", got)
	}
	mod := groups.Get("mod:core")
	if mod == nil || mod.Get("label").Str != "Engine build and tests" || mod.Get("commands").Get("build").Get("desc").Str != "Build the engine" {
		t.Errorf("mod:core:\n%s", marshal(t, res))
	}
}
