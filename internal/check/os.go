package check

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/igorlino/justz/internal/registry"
	"github.com/igorlino/justz/internal/textsafe"
)

// osRules checks the "os" field of each command: the systems it runs on.
// just --dump lists only the recipes whose OS attributes ([linux], [macos],
// [windows], [unix]...) hold on the system it runs on, so a registry for a
// justfile with such recipes says which system each belongs to; check then
// skips an entry for another system instead of calling it stale.
//
// Where the recipe is in the dump, the field must say what its attributes
// say, as a desc must equal its [doc]. A recipe with an OS attribute and no
// field is a warning: check on another system would report it stale.
func osRules(entries []registryEntry, items []item) []Finding {
	byPath := map[string]item{}
	for _, it := range items {
		if !it.nested() {
			byPath[pathOf(it.Group, it.Name)] = it
		}
	}
	var out []Finding
	for _, e := range entries {
		subject := fmt.Sprintf("%s.%s", e.Group, e.Key)
		for _, o := range e.OS {
			if !registry.IsOSName(o) {
				out = append(out, Finding{Rule: RuleOS, Severity: Error, Subject: subject,
					Message: fmt.Sprintf("os names %q, which is not an OS attribute of just", textsafe.Line(o)),
					Fix:     "use " + strings.Join(registry.OSNames, ", ")})
			}
		}
		it, ok := byPath[e.path()]
		if !ok || e.Extra {
			continue
		}
		attrs := osAttributes(it.R)
		switch {
		case len(attrs) == 0 && len(e.OS) == 0:
		case len(e.OS) == 0:
			out = append(out, Finding{Rule: RuleOS, Severity: Warning, Subject: subject,
				Message: fmt.Sprintf("the recipe here runs only on %s, but the entry has no os, so check on a system with no version of it reports it stale", strings.Join(attrs, ", ")),
				Fix:     fmt.Sprintf(`add "os" with every system that has a version of the recipe, such as ["%s"]`, strings.Join(attrs, `", "`))})
		case len(attrs) == 0:
			out = append(out, Finding{Rule: RuleOS, Severity: Error, Subject: subject,
				Message: fmt.Sprintf("os is %s, but the recipe has no OS attribute, so it runs on every system", strings.Join(e.OS, ", ")),
				Fix:     "remove os, or give the recipe its OS attributes"})
		case !overlaps(attrs, e.OS):
			// A recipe can have one version per system, each with its own
			// attribute; this dump shows only this system's, so os must
			// include it and may name the others.
			out = append(out, Finding{Rule: RuleOS, Severity: Error, Subject: subject,
				Message: fmt.Sprintf("os is %s, but the recipe here runs on %s", strings.Join(e.OS, ", "), strings.Join(attrs, ", ")),
				Fix:     fmt.Sprintf("add %s to os", strings.Join(attrs, ", "))})
		}
	}
	return out
}

// osAttributes lists the OS attributes of a recipe, sorted. In the dump they
// are plain strings, such as "linux".
func osAttributes(r recipe) []string {
	var out []string
	for _, raw := range r.Attributes {
		var s string
		if json.Unmarshal(raw, &s) == nil && registry.IsOSName(s) {
			out = append(out, s)
		}
	}
	sort.Strings(out)
	return out
}

func overlaps(a, b []string) bool {
	for _, x := range a {
		for _, y := range b {
			if x == y {
				return true
			}
		}
	}
	return false
}
