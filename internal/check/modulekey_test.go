package check

import (
	"strings"
	"testing"
)

// coreModuleRun checks a justfile with the top-level build and a module named
// core, holding build and test, against reg.
func coreModuleRun(t *testing.T, reg string) Result {
	t.Helper()
	dump := dumpOf(t, map[string]any{"build": rc("Build everything", grp("core"))},
		map[string]any{"core": module(map[string]any{
			"build": rc("Build the engine", grp("core")),
			"test":  rc("Run the engine tests", grp("core")),
		})})
	return run(t, Input{Dump: dump, Variant: "rich", Registry: parse(t, reg), RegistrySource: []byte(reg)})
}

const coreModuleOK = `{"groups":{
  "core":{"label":"Core","commands":{"build":{"desc":"Build everything"}}},
  "mod:core":{"label":"Engine build and tests","commands":{"build":{"desc":"Build the engine"},"test":{"desc":"Run the engine tests"}},
    "examples":[{"cmd":"just core test -v","desc":"Verbose"}]}}}`

// The recipes of a module named core are documented under mod:core, and the
// top-level ones under core: the two never mix.
func TestModuleNamedCoreIsDocumentedUnderItsKey(t *testing.T) {
	res := coreModuleRun(t, coreModuleOK)
	for _, f := range res.Findings {
		if f.Severity == Error || f.Rule == RuleRegistryLabel {
			t.Errorf("unexpected finding %+v", f)
		}
	}
	if res.Checked != 3 {
		t.Errorf("checked = %d, want 3", res.Checked)
	}
}

func TestModuleNamedCoreFindings(t *testing.T) {
	// Left out: each recipe of the module is missing, and the fix names the key.
	res := coreModuleRun(t, `{"groups":{"core":{"label":"Core","commands":{"build":{"desc":"Build everything"}}}}}`)
	n := 0
	for _, f := range res.Findings {
		if f.Rule == RuleRegistryMissing {
			n++
			if !strings.HasPrefix(f.Subject, "just core ") || !strings.Contains(f.Fix, `"mod:core"`) {
				t.Errorf("finding = %+v", f)
			}
		}
		if f.Rule == RuleRegistryDesc {
			t.Errorf("the module's build was compared with the top-level one: %+v", f)
		}
	}
	if n != 2 {
		t.Errorf("%d missing, want 2: %+v", n, res.Findings)
	}

	// A stale entry of the module.
	res = coreModuleRun(t, strings.Replace(coreModuleOK, `"test":{`, `"gone":{"desc":"Gone"},"test":{`, 1))
	if f := finding(res, RuleRegistryStale); f == nil || f.Subject != "mod:core.gone" {
		t.Errorf("stale = %+v", res.Findings)
	}

	// A label that repeats the name of the module says nothing.
	res = coreModuleRun(t, strings.Replace(coreModuleOK, `"Engine build and tests"`, `"Core"`, 1))
	if f := finding(res, RuleRegistryLabel); f == nil || f.Subject != "mod:core" {
		t.Errorf("label = %+v", res.Findings)
	}

	// An example is checked against the words that run it: just core test.
	res = coreModuleRun(t, strings.Replace(coreModuleOK, `just core test -v`, `just core test`, 1))
	if f := finding(res, RuleExampleBare); f == nil || f.Subject != "mod:core.examples" {
		t.Errorf("bare example = %+v", res.Findings)
	}
}

// mod: is not a way to rename a group: only a module named core needs it.
func TestOnlyCoreMayHaveAModuleKey(t *testing.T) {
	dump := dumpOf(t, map[string]any{"build": rc("Build", grp("core"))},
		map[string]any{"db": module(map[string]any{"up": rc("Migrate", grp("db"))})})
	reg := `{"groups":{"core":{"label":"Core","commands":{"build":{"desc":"Build"}}},
	  "mod:db":{"label":"Database migrations","commands":{"up":{"desc":"Migrate"}}}}}`
	res := run(t, Input{Dump: dump, Variant: "rich", Registry: parse(t, reg), RegistrySource: []byte(reg)})
	found := false
	for _, f := range res.Findings {
		if f.Rule == RuleRegistryShape && f.Subject == "mod:db" && f.Severity == Error {
			found = true
		}
	}
	if !found {
		t.Errorf("no finding for mod:db: %+v", res.Findings)
	}

	res = coreModuleRun(t, strings.Replace(coreModuleOK, `"mod:core":{`, `"mod:core":{"root":true,`, 1))
	found = false
	for _, f := range res.Findings {
		if f.Rule == RuleRegistryShape && f.Subject == "mod:core" && strings.Contains(f.Message, "root group") {
			found = true
		}
	}
	if !found {
		t.Errorf("no finding for a root mod:core: %+v", res.Findings)
	}
}
