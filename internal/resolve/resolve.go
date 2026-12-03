// Package resolve turns a bare command name into the group path that runs it.
//
// With a project registry that groups commands, "git" can mean "tool git".
// Only exact names resolve: a prefix never does, because a prefix that is
// unambiguous today stops being so when a command is added, and a shortcut
// that silently changes meaning is worse than none.
package resolve

import (
	"sort"

	"github.com/igorlino/justz/internal/orderedjson"
	"github.com/igorlino/justz/internal/registry"
	"github.com/igorlino/justz/internal/textsafe"
)

// Kind is the outcome of an exact lookup.
type Kind int

const (
	// Found: exactly one group has a command with this name.
	Found Kind = iota
	// Ambiguous: several groups have a command with this name.
	Ambiguous
	// None: nothing to resolve. Reason says why.
	None
)

// Why a name did not resolve.
const (
	ReasonUnknown = "unknown"          // no group has such a command
	ReasonRoot    = "root-recipe"      // a real recipe of the justfile: it wins
	ReasonGroup   = "group"            // the name is a group, which is a namespace
	ReasonCore    = "core"             // a core command runs without its group
	ReasonExtra   = "documented-extra" // documented but not runnable by bare name
	// ReasonNoRegistry: the project has no registry, so no name has a group.
	ReasonNoRegistry = "no-registry"
)

// Match is one group and command.
type Match struct {
	Group   string `json:"group"`
	Command string `json:"command"`
}

// Result is the outcome of Exact.
type Result struct {
	Kind    Kind
	Matches []Match
	Reason  string // set when Kind is None
}

// Exact resolves name against the registry doc. rootRecipes are the recipes
// that exist at the top level of the justfile.
func Exact(doc *orderedjson.Value, rootRecipes map[string]bool, name string) Result {
	if rootRecipes[name] {
		return Result{Kind: None, Reason: ReasonRoot}
	}
	// A match is printed for a shell to consume, so a name that is not plain is
	// never one, whatever the registry holds.
	if !textsafe.IsName(name) {
		return Result{Kind: None, Reason: ReasonUnknown}
	}
	groups := doc.Get("groups")
	if groups == nil || groups.Kind != orderedjson.Object {
		return Result{Kind: None, Reason: ReasonUnknown}
	}
	if groups.Get(name) != nil {
		return Result{Kind: None, Reason: ReasonGroup}
	}

	var matches []Match
	for _, g := range groups.Obj {
		if g.Val == nil || g.Val.Kind != orderedjson.Object {
			continue
		}
		// The group key is printed for a shell to consume, so only a key that
		// is a plain name can be reported.
		// A module named core has the key mod:core; just runs it as core.
		module := registry.GroupName(g.Key)
		if g.Key != "core" && !textsafe.IsName(module) {
			continue
		}
		// The commands of core and of a root group are root recipes: they run
		// by their own name, with no group word.
		if g.Key == "core" || registry.IsRootGroup(g.Key, g.Val) {
			if has(g.Val.Get("commands"), name) {
				return Result{Kind: None, Reason: ReasonCore}
			}
			continue
		}
		if c := g.Val.Get("commands").Get(name); c != nil && registry.RunsHere(registry.CommandOS(c)) {
			matches = append(matches, Match{Group: module, Command: name})
		} else if has(g.Val.Get("extra"), name) {
			// Documented, but not something a bare name should run.
			continue
		}
	}

	switch len(matches) {
	case 0:
		if isExtra(groups, name) {
			return Result{Kind: None, Reason: ReasonExtra}
		}
		return Result{Kind: None, Reason: ReasonUnknown}
	case 1:
		return Result{Kind: Found, Matches: matches}
	}
	sort.Slice(matches, func(i, j int) bool { return matches[i].Group < matches[j].Group })
	return Result{Kind: Ambiguous, Matches: matches}
}

func has(obj *orderedjson.Value, name string) bool {
	return obj != nil && obj.Kind == orderedjson.Object && obj.Get(name) != nil
}

func isExtra(groups *orderedjson.Value, name string) bool {
	for _, g := range groups.Obj {
		if g.Val != nil && g.Val.Kind == orderedjson.Object && has(g.Val.Get("extra"), name) {
			return true
		}
	}
	return false
}
