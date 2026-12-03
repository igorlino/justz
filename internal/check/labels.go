package check

import (
	"fmt"
	"strings"

	"github.com/igorlino/justz/internal/orderedjson"
	"github.com/igorlino/justz/internal/textsafe"

	"github.com/igorlino/justz/internal/registry"
)

// labelRules reports a group whose label says no more than its key: one that
// is missing, empty, or equal to the key whatever the case. The summary prints
// the label next to the key as the description of the group, so such a label
// tells a reader nothing. justz init and justz generate write the key when
// they have nothing better, and this rule is what points at it.
//
// The rule looks at nothing else. It does not count words and does not read
// the language: whether a label is useful is a judgement, and a group has no
// recipe that could carry a justz-ignore. So a finding can always be cleared
// by writing another label. The core group is listed on its own, without its
// label, and is left alone.
//
// It is advice, so a warning: a project upgrading justz keeps a passing check,
// and check --strict fails on it.
func labelRules(reg *orderedjson.Value) []Finding {
	groups := reg.Get("groups")
	if groups == nil || groups.Kind != orderedjson.Object {
		return nil
	}
	var out []Finding
	for _, g := range groups.Obj {
		if g.Key == "core" || g.Val == nil || g.Val.Kind != orderedjson.Object {
			continue
		}
		label := ""
		if l := g.Val.Get("label"); l != nil {
			if l.Kind != orderedjson.String {
				continue // registry-shape reports a label of the wrong type
			}
			label = strings.TrimSpace(l.Str)
		}
		key := textsafe.Line(g.Key)
		var msg string
		switch {
		case label == "":
			msg = fmt.Sprintf("group %q has no label, so the summary shows only its key", key)
		case strings.EqualFold(label, g.Key):
			msg = fmt.Sprintf("the label of group %q only repeats its key", key)
		case g.Key == registry.CoreModuleKey && strings.EqualFold(label, registry.CoreModule):
			msg = fmt.Sprintf("the label of group %q only repeats the name of the module", key)
		default:
			continue
		}
		out = append(out, Finding{Rule: RuleRegistryLabel, Severity: Warning, Subject: g.Key, Message: msg,
			Fix: "write what the group holds, in 60 characters or fewer"})
	}
	return out
}
