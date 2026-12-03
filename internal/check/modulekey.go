package check

import (
	"fmt"
	"strings"

	"github.com/igorlino/justz/internal/orderedjson"
	"github.com/igorlino/justz/internal/registry"
	"github.com/igorlino/justz/internal/textsafe"
)

// moduleKeyRules checks the group keys that start with "mod:". There is one:
// mod:core, the group of a module named core, whose name is taken by the group
// of the top-level commands. Any other module is documented under its name.
func moduleKeyRules(reg *orderedjson.Value) []Finding {
	groups := reg.Get("groups")
	if groups == nil || groups.Kind != orderedjson.Object {
		return nil
	}
	var out []Finding
	for _, g := range groups.Obj {
		if !strings.HasPrefix(g.Key, "mod:") {
			continue
		}
		key := textsafe.Line(g.Key)
		if g.Key != registry.CoreModuleKey {
			out = append(out, Finding{Rule: RuleRegistryShape, Severity: Error, Subject: key,
				Message: fmt.Sprintf("group %q: only %q may start with \"mod:\", for a module named core", key, registry.CoreModuleKey),
				Fix:     "use the name of the module as the key"})
			continue
		}
		if registry.IsRootGroup(g.Key, g.Val) {
			out = append(out, Finding{Rule: RuleRegistryShape, Severity: Error, Subject: key,
				Message: fmt.Sprintf("group %q is the module named core, so it cannot be a root group", key),
				Fix:     "remove \"root\""})
		}
	}
	return out
}
