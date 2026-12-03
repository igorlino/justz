package check

import (
	"strings"
	"testing"
)

// rootRun checks a justfile with the root recipes build (no group), coverage
// and deps (quality) and release (ship), and a module tool, against reg.
func rootRun(t *testing.T, reg string) Result {
	t.Helper()
	dump := dumpOf(t, map[string]any{
		"build":    rc("Build it", nil),
		"coverage": rc("Coverage report", grp("quality")),
		"deps":     rc("List deps", grp("quality")),
		"release":  rc("Release it", grp("ship")),
	}, map[string]any{"tool": module(map[string]any{"clean": rc("Clean", nil)})})
	return run(t, Input{Dump: dump, Variant: "rich", Registry: parse(t, reg), RegistrySource: []byte(reg)})
}

const rootOK = `{"groups":{
  "core":{"label":"Core","commands":{"build":{"desc":"Build it"},"release":{"desc":"Release it"}}},
  "quality":{"label":"Coverage and dependencies","root":true,"commands":{"coverage":{"desc":"Coverage report"},"deps":{"desc":"List deps"}}},
  "tool":{"label":"Tooling: clean","commands":{"clean":{"desc":"Clean"}}}}}`

func TestRootGroupMapsItsCommandsToRootRecipes(t *testing.T) {
	res := rootRun(t, rootOK)
	for _, f := range res.Findings {
		if f.Severity == Error || f.Rule == RuleRootGroup {
			t.Errorf("unexpected finding %+v", f)
		}
	}
}

func TestRootGroupFindings(t *testing.T) {
	for _, tc := range []struct {
		name, reg, subject, message string
		sev                         Severity
	}{
		{"an entry whose recipe is in another group",
			strings.Replace(rootOK, `"deps":{"desc":"List deps"}}}`, `"deps":{"desc":"List deps"},"release":{"desc":"Release it"}}}`, 1),
			"quality.release", `the recipe's [group] is "ship"`, Error},
		{"an entry whose recipe has no group",
			strings.Replace(strings.Replace(rootOK, `"build":{"desc":"Build it"},`, ``, 1), `"deps":{"desc":"List deps"}}}`, `"deps":{"desc":"List deps"},"build":{"desc":"Build it"}}}`, 1),
			"quality.build", "has no [group]", Warning},
		{"a recipe of a root group left in core",
			strings.Replace(strings.Replace(rootOK, `,"deps":{"desc":"List deps"}}}`, `}}`, 1), `"build":{"desc":"Build it"},`, `"build":{"desc":"Build it"},"deps":{"desc":"List deps"},`, 1),
			"core.deps", `its entry is in core`, Error},
		{"a recipe listed twice",
			strings.Replace(rootOK, `"build":{"desc":"Build it"},`, `"build":{"desc":"Build it"},"deps":{"desc":"List deps"},`, 1),
			"deps", `listed in "core" and "quality"`, Error},
		{"a root group named like a module",
			strings.Replace(rootOK, `"tool":{"label":"Tooling: clean","commands":{"clean":{"desc":"Clean"}}}`, `"tool":{"label":"Tooling: clean","root":true,"commands":{"clean":{"desc":"Clean"}}}`, 1),
			"tool", "has the name of a module", Error},
		{"a root group named like a recipe",
			strings.Replace(rootOK, `"tool":{`, `"build":{"label":"Build things","root":true,"commands":{}},"tool":{`, 1),
			"build", "has the name of a recipe", Warning},
		{"an empty root group",
			strings.Replace(rootOK, `"tool":{`, `"empty":{"label":"Nothing in here","root":true,"commands":{}},"tool":{`, 1),
			"empty", "has no command", Warning},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res := rootRun(t, tc.reg)
			for _, f := range res.Findings {
				if f.Rule == RuleRootGroup && f.Subject == tc.subject && strings.Contains(f.Message, tc.message) {
					if f.Severity != tc.sev || f.Fix == "" {
						t.Errorf("finding %+v, want severity %v and a fix", f, tc.sev)
					}
					return
				}
			}
			t.Errorf("no %s finding on %s with %q: %+v", RuleRootGroup, tc.subject, tc.message, res.Findings)
		})
	}
}

// Without a root group, a [group] is only a heading: no finding, as before.
func TestNoRootGroupNoFinding(t *testing.T) {
	reg := `{"groups":{"core":{"label":"Core","commands":{"build":{"desc":"Build it"},"coverage":{"desc":"Coverage report"},"deps":{"desc":"List deps"},"release":{"desc":"Release it"}}},
	  "tool":{"label":"Tooling: clean","commands":{"clean":{"desc":"Clean"}}}}}`
	res := rootRun(t, reg)
	for _, f := range res.Findings {
		if f.Rule == RuleRootGroup || f.Severity == Error {
			t.Errorf("unexpected finding %+v", f)
		}
	}
}

// The example rules read a root group's examples as bare commands.
func TestExamplesOfARootGroupAreBare(t *testing.T) {
	reg := strings.Replace(rootOK, `"root":true,`, `"root":true,"examples":[{"cmd":"just coverage"}],`, 1)
	if res := rootRun(t, reg); !has(res, RuleExampleBare, "quality.examples") {
		t.Errorf("a bare root-group command is not reported: %v", rules(res))
	}
	reg = strings.Replace(rootOK, `"root":true,`, `"root":true,"examples":[{"cmd":"just coverage --html"}],`, 1)
	for _, f := range rootRun(t, reg).Findings {
		if f.Rule == RuleExampleBare {
			t.Errorf("unexpected %+v", f)
		}
	}
}

// A root group's label is checked like any group's.
func TestRootGroupLabelIsChecked(t *testing.T) {
	reg := strings.Replace(rootOK, `"Coverage and dependencies"`, `"Quality"`, 1)
	if res := rootRun(t, reg); !has(res, RuleRegistryLabel, "quality") {
		t.Errorf("registry-label missing: %v", rules(res))
	}
}
