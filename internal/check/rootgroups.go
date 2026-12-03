package check

import (
	"fmt"
	"sort"
	"strings"

	"github.com/igorlino/justz/internal/orderedjson"
	"github.com/igorlino/justz/internal/registry"
	"github.com/igorlino/justz/internal/textsafe"
)

// rootGroupRules checks the root groups of a registry: groups marked
// "root": true, whose commands are root recipes grouped with [group] and run
// as just <command>. The registry lists each command in its group, and the
// justfile says the same with [group], so the two must agree, as a desc and
// its [doc] must: otherwise the help and just --list show different groups.
//
// A registry with no root group gets no finding here: a recipe's [group] is
// then only a heading in the help.
func rootGroupRules(reg *orderedjson.Value, d dump, items []item) []Finding {
	groups := reg.Get("groups")
	if groups == nil || groups.Kind != orderedjson.Object {
		return nil
	}
	roots := map[string]bool{}
	for _, g := range groups.Obj {
		if registry.IsRootGroup(g.Key, g.Val) {
			roots[g.Key] = true
		}
	}
	if len(roots) == 0 {
		return nil
	}

	recipes := map[string]item{}
	for _, it := range items {
		if it.TopLevel {
			recipes[it.Name] = it
		}
	}
	var out []Finding
	add := func(sev Severity, subject, msg, fix string) {
		out = append(out, Finding{Rule: RuleRootGroup, Severity: sev, Subject: subject, Message: msg, Fix: fix})
	}

	// Where each root recipe is listed, among core and the root groups.
	listed := map[string][]string{}
	for _, g := range groups.Obj {
		if g.Key != "core" && !roots[g.Key] {
			continue
		}
		cmds := g.Val.Get("commands")
		if cmds == nil || cmds.Kind != orderedjson.Object {
			continue
		}
		for _, c := range cmds.Obj {
			listed[c.Key] = append(listed[c.Key], g.Key)
		}
	}

	for _, g := range groups.Obj {
		if !roots[g.Key] {
			continue
		}
		key := textsafe.Line(g.Key)
		if _, ok := d.Modules[g.Key]; ok {
			add(Error, key, fmt.Sprintf("root group %q has the name of a module, and just %s runs the module", key, key),
				"rename the [group] and the root group, or drop \"root\" if the group is the module")
		} else if _, ok := recipes[g.Key]; ok {
			add(Warning, key, fmt.Sprintf("root group %q has the name of a recipe: help %s shows the group, help %s %s the recipe", key, key, key, key),
				"rename the [group] and the root group")
		} else if _, ok := d.Aliases[g.Key]; ok {
			add(Warning, key, fmt.Sprintf("root group %q has the name of an alias: help %s shows the group", key, key),
				"rename the [group] and the root group")
		}
		cmds := g.Val.Get("commands")
		extra := g.Val.Get("extra")
		if (cmds == nil || len(cmds.Obj) == 0) && (extra == nil || len(extra.Obj) == 0) {
			add(Warning, key, fmt.Sprintf("root group %q has no command", key), "list its recipes in it, or remove the group")
			continue
		}
		if cmds == nil || cmds.Kind != orderedjson.Object {
			continue
		}
		for _, c := range cmds.Obj {
			it, ok := recipes[c.Key]
			if !ok {
				continue // registry-stale reports it
			}
			subject := key + "." + textsafe.Line(c.Key)
			in := groupsOf(it.R)
			switch {
			case len(in) == 0:
				add(Warning, subject, fmt.Sprintf("listed in root group %q, but the recipe has no [group], so just --list shows it ungrouped", key),
					fmt.Sprintf("add [group('%s')] to the recipe", key))
			case !contains(in, g.Key):
				add(Error, subject, fmt.Sprintf("listed in root group %q, but the recipe's [group] is %s", key, quoteList(in)),
					"move the entry to the group of its [group], or change the [group]")
			}
		}
	}

	// A recipe of core whose [group] is a root group belongs in that group.
	if core := groups.Get("core"); core != nil {
		if cmds := core.Get("commands"); cmds != nil && cmds.Kind == orderedjson.Object {
			for _, c := range cmds.Obj {
				it, ok := recipes[c.Key]
				if !ok {
					continue
				}
				for _, gr := range groupsOf(it.R) {
					if roots[gr] {
						add(Error, "core."+textsafe.Line(c.Key), fmt.Sprintf("the recipe's [group] is %q, a root group, but its entry is in core", textsafe.Line(gr)),
							fmt.Sprintf("move the entry into the group %q", textsafe.Line(gr)))
						break
					}
				}
			}
		}
	}

	// A root recipe is listed once.
	names := make([]string, 0, len(listed))
	for name, in := range listed {
		if len(in) > 1 {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	for _, name := range names {
		add(Error, textsafe.Line(name), fmt.Sprintf("listed in %s; a root recipe is listed in one group", quoteList(listed[name])),
			"keep the entry in the group of its [group] and remove the others")
	}
	return out
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

func quoteList(list []string) string {
	q := make([]string, len(list))
	for i, v := range list {
		q[i] = fmt.Sprintf("%q", textsafe.Line(v))
	}
	return strings.Join(q, " and ")
}
