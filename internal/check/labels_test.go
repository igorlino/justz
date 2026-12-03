package check

import (
	"fmt"
	"strings"
	"testing"
)

// labelRun checks a registry with one module group, tool, under the given
// variant. group is the JSON of that group without its commands.
func labelRun(t *testing.T, variant, key, group string) Result {
	t.Helper()
	dump := dumpOf(t, map[string]any{"build": rc("B", nil)}, map[string]any{key: module(map[string]any{"run": rc("R", nil)})})
	sep := ""
	if group != "" {
		sep = ","
	}
	reg := fmt.Sprintf(`{"groups":{"core":{"label":"core","commands":{"build":{"desc":"B"}}},%q:{%s%s"commands":{"run":{"desc":"R"}}}}}`, key, group, sep)
	return run(t, Input{Dump: dump, Variant: variant, Registry: parse(t, reg), RegistrySource: []byte(reg)})
}

func labelFindings(r Result) []Finding {
	var out []Finding
	for _, f := range r.Findings {
		if f.Rule == RuleRegistryLabel {
			out = append(out, f)
		}
	}
	return out
}

func TestLabelThatSaysNoMoreThanTheKeyIsAWarning(t *testing.T) {
	for _, tc := range []struct{ name, group, message string }{
		{"missing", ``, "has no label"},
		{"empty", `"label":""`, "has no label"},
		{"blank", `"label":"   "`, "has no label"},
		{"the key", `"label":"tool"`, "only repeats its key"},
		{"the key capitalized, as init writes it", `"label":"Tool"`, "only repeats its key"},
		{"the key in upper case", `"label":" TOOL "`, "only repeats its key"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res := labelRun(t, "rich", "tool", tc.group)
			got := labelFindings(res)
			if len(got) != 1 {
				t.Fatalf("findings = %+v, want one", got)
			}
			f := got[0]
			if f.Severity != Warning || f.Subject != "tool" || !strings.Contains(f.Message, tc.message) || !strings.Contains(f.Fix, "60 characters") {
				t.Errorf("finding = %+v", f)
			}
			if res.Count(Error) != 0 {
				t.Errorf("a weak label must not be an error: %+v", res.Findings)
			}
		})
	}
}

// The rule does not count words and does not read the language: any label
// that is not the key passes, and so does the core group, whose label the
// summary does not show.
func TestLabelThatIsNotTheKeyPasses(t *testing.T) {
	for _, label := range []string{"Tools", "Tool commands", "Dev tooling: sentry, telegram, code index", "CI/CD", "工具与诊断", "🧰"} {
		res := labelRun(t, "rich", "tool", fmt.Sprintf(`"label":%q`, label))
		if got := labelFindings(res); len(got) != 0 {
			t.Errorf("label %q: findings = %+v", label, got)
		}
	}
}

func TestLabelRuleLeavesCoreAlone(t *testing.T) {
	// labelRun writes "core" as the label of the core group.
	res := labelRun(t, "rich", "tool", `"label":"Tools"`)
	if got := labelFindings(res); len(got) != 0 {
		t.Errorf("findings = %+v", got)
	}
}

// An overlay is derived from the justfile: its label is fixed in the justfile,
// so the rule is only for a registry that a team writes.
func TestLabelRuleIsOnlyForATeamRegistry(t *testing.T) {
	res := labelRun(t, "local-rich", "tool", `"label":"tool"`)
	if got := labelFindings(res); len(got) != 0 {
		t.Errorf("an overlay must not be reported: %+v", got)
	}
	dump := dumpOf(t, map[string]any{"build": rc("B", grp("core"))}, map[string]any{"tool": module(map[string]any{"run": rc("R", nil)})})
	if got := labelFindings(run(t, Input{Dump: dump, Variant: "native"})); len(got) != 0 {
		t.Errorf("a native project must not be reported: %+v", got)
	}
}

// A group that has only extra entries still shows its label.
func TestLabelRuleChecksAGroupWithOnlyExtras(t *testing.T) {
	dump := dumpOf(t, map[string]any{"build": rc("B", nil)}, nil)
	reg := `{"groups":{"core":{"label":"Core","commands":{"build":{"desc":"B"}}},"docs":{"label":"Docs","extra":{"site":{"desc":"S"}}}}}`
	res := run(t, Input{Dump: dump, Variant: "rich", Registry: parse(t, reg), RegistrySource: []byte(reg)})
	if got := labelFindings(res); len(got) != 1 || got[0].Subject != "docs" {
		t.Errorf("findings = %+v, want one on docs", got)
	}
}

// A label of the wrong type is an error of registry-shape; this rule adds
// nothing to it.
func TestLabelOfTheWrongTypeIsLeftToTheShapeRule(t *testing.T) {
	res := labelRun(t, "rich", "tool", `"label":3`)
	if got := labelFindings(res); len(got) != 0 {
		t.Errorf("findings = %+v", got)
	}
	if !has(res, RuleRegistryShape, "tool") {
		t.Errorf("registry-shape should report it: %+v", res.Findings)
	}
}
