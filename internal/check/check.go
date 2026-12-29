// Package check finds problems in how a project documents its commands. It
// reads the justfile through the JSON of just --dump and, when there is one,
// the command registry, and reports findings that a person or a CI job can act
// on.
package check

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/igorlino/justz/internal/orderedjson"
	"github.com/igorlino/justz/internal/registry"
	"github.com/igorlino/justz/internal/textsafe"
)

// Severity of a finding.
type Severity string

const (
	Error   Severity = "error"
	Warning Severity = "warning"
)

// Rule ids. They are part of the output and stay stable.
const (
	RuleDocMissing         = "doc-missing"
	RuleGroupMissing       = "group-missing"
	RuleVariadic           = "variadic-interpolation"
	RuleDefaultPublic      = "default-public"
	RuleRegistryMissing    = "registry-missing"
	RuleRegistryStale      = "registry-stale"
	RuleRegistryDesc       = "registry-desc-diverges"
	RuleKeySignature       = "registry-key-signature"
	RuleRegistryShape      = "registry-shape"
	RuleDescLong           = "registry-desc-long"
	RuleUnsorted           = "registry-unsorted"
	RuleExampleBare        = "example-bare-command"
	RuleExampleSingle      = "example-single-flag"
	RuleExampleLongFlag    = "example-long-flag"
	RuleExampleEnumUnset   = "example-enum-missing"
	RuleExampleFlagUnknown = "example-flag-unknown"
	RuleExampleBoolValue   = "example-boolean-value"
	RuleTiers              = "registry-tiers"
	RuleRegistryLabel      = "registry-label"
	RuleRootGroup          = "registry-root-group"
	RuleOS                 = "registry-os"
	RuleVolatileText       = "volatile-text"
	RuleSeeAlso            = "registry-see-also"
	RuleExits              = "registry-exits"
	RuleEnv                = "registry-env"
	RuleTags               = "registry-tags"
	RuleTagsConfirm        = "tags-confirm"
	RuleDetailLong         = "detail-long"
	RuleDetailNoParagraphs = "detail-no-paragraphs"
	RuleDetailRestatesDesc = "detail-restates-desc"
	RuleDetailFlagNoRow    = "detail-flag-no-row"
	RuleDetailEnvNoRow     = "detail-env-no-row"
)

// Rules lists every rule id, for --rule and its completion. A test keeps it in
// step with the constants above.
var Rules = []string{
	RuleDocMissing, RuleGroupMissing, RuleVariadic, RuleDefaultPublic, RuleRegistryMissing,
	RuleRegistryStale, RuleRegistryDesc, RuleKeySignature, RuleRegistryShape, RuleDescLong,
	RuleUnsorted, RuleExampleBare, RuleExampleSingle, RuleExampleLongFlag, RuleExampleEnumUnset,
	RuleExampleFlagUnknown, RuleVolatileText, RuleDetailFlagNoRow, RuleDocMultiline, RuleSeeAlso, RuleExits, RuleEnv, RuleTags, RuleTagsConfirm,
	RuleDetailLong, RuleDetailNoParagraphs, RuleDetailRestatesDesc, RuleDetailEnvNoRow,
	RuleExampleBoolValue, RuleTiers, RuleRegistryLabel, RuleRootGroup, RuleOS,
}

// MaxDescLength is the length above which a registry description is a warning.
const MaxDescLength = 120

// Finding is one problem.
type Finding struct {
	Rule     string   `json:"rule"`
	Severity Severity `json:"severity"`
	Subject  string   `json:"subject"`
	Message  string   `json:"message"`
	Fix      string   `json:"fix,omitempty"`
	// Paste is the exact attribute line to put above the recipe, when the
	// finding can say it (registry-desc-diverges). justz never edits the justfile.
	Paste string `json:"paste,omitempty"`
}

// Input is everything the checks need.
type Input struct {
	Dump           []byte
	Variant        string             // native, rich or local-rich
	Registry       *orderedjson.Value // nil for a native project
	RegistrySource []byte             // the registry file as written, for the order check
	// Sources maps a module path ("" for the root justfile, a module name for a
	// top-level module) to the text that just --dump prints for its file. It is
	// optional: without it the comment-block rule is not applied.
	Sources map[string]string
	// Imported says which entries of the registry came from a registry that it
	// imports. Their recipes are those of another project: a finding about one
	// is not for the author of this project, so it is left out. nil is fine.
	Imported *registry.Loaded
}

// Result is the outcome of Run.
type Result struct {
	Checked  int       `json:"checked"` // public recipes looked at
	Findings []Finding `json:"findings"`
}

// Errors counts the findings of a severity.
func (r Result) Count(s Severity) int {
	n := 0
	for _, f := range r.Findings {
		if f.Severity == s {
			n++
		}
	}
	return n
}

type dump struct {
	Recipes map[string]recipe          `json:"recipes"`
	Modules map[string]dump            `json:"modules"`
	Aliases map[string]json.RawMessage `json:"aliases"`
}

type recipe struct {
	Private    bool              `json:"private"`
	Doc        *string           `json:"doc"`
	Parameters []param           `json:"parameters"`
	Attributes []json.RawMessage `json:"attributes"`
	Body       []any             `json:"body"`
}

type param struct {
	Name string `json:"name"`
	Kind string `json:"kind"`
}

// item is a public recipe with where it lives.
type item struct {
	Path     string // "build" or "tool clean"
	Group    string // the registry group: "core" or the top-level module
	Name     string
	TopLevel bool // a root recipe
	R        recipe
}

// nested reports a recipe in a module below the top-level ones. The registry
// has no group for it, and its group and name can equal a parent recipe's, so
// a map keyed by pathOf must skip it.
func (it item) nested() bool {
	return !it.TopLevel && strings.Count(it.Path, " ") > 1
}

// Run checks a project.
func Run(in Input) (Result, error) {
	var d dump
	if err := json.Unmarshal(in.Dump, &d); err != nil {
		return Result{}, fmt.Errorf("could not understand the output of just --dump: %v", err)
	}
	items := collect(d, "", "")
	var res Result
	res.Checked = len(items)

	for _, it := range items {
		res.Findings = append(res.Findings, recipeRules(it, in.Variant)...)
	}
	res.Findings = append(res.Findings, publicDefaults(d, "")...)
	if len(in.Sources) > 0 {
		res.Findings = append(res.Findings, docMultilineFindings(items, in.Sources)...)
	}
	if in.Registry != nil {
		res.Findings = append(res.Findings, registryRules(in, items)...)
		res.Findings = append(res.Findings, shapeRules(in.Registry)...)
		res.Findings = append(res.Findings, moduleKeyRules(in.Registry)...)
		res.Findings = append(res.Findings, exampleRules(in.Registry)...)
		res.Findings = append(res.Findings, tiersRules(in.Registry)...)
		res.Findings = append(res.Findings, rootGroupRules(in.Registry, d, items)...)
		// A local overlay is derived from the justfile, so its labels are fixed
		// there and not in the file; the rule is for a registry a team writes.
		if in.Variant == "rich" {
			res.Findings = append(res.Findings, labelRules(in.Registry)...)
		}
	}
	res.Findings = withoutImported(res.Findings, in.Imported)
	cleanFindings(res.Findings)
	sortFindings(res.Findings)
	if res.Findings == nil {
		res.Findings = []Finding{}
	}
	return res, nil
}

// collect lists the public recipes. A module's default recipe is its
// dispatcher, so it is left out.
func collect(d dump, prefix, group string) []item {
	var out []item
	for name, r := range d.Recipes {
		if r.Private || name == "default" {
			continue
		}
		path := name
		g := "core"
		if prefix != "" {
			path = prefix + " " + name
			g = group
		}
		out = append(out, item{Path: path, Group: g, Name: name, TopLevel: prefix == "", R: r})
	}
	for mod, sub := range d.Modules {
		p := mod
		if prefix != "" {
			p = prefix + " " + mod
		}
		g := group
		if prefix == "" {
			g = registry.GroupKey(mod)
		}
		out = append(out, collect(sub, p, g)...)
	}
	return out
}

// publicDefaults reports each public recipe named default. It is a dispatcher,
// so it is not counted or checked for a [doc], but a public one is a row in
// every listing: the dispatcher belongs in a private _default, first in the
// file.
func publicDefaults(d dump, prefix string) []Finding {
	var out []Finding
	if r, ok := d.Recipes["default"]; ok && !r.Private {
		path := "default"
		if prefix != "" {
			path = prefix + " default"
		}
		out = append(out, Finding{Rule: RuleDefaultPublic, Severity: Warning, Subject: "just " + path, Message: "a public default recipe is a row in every listing", Fix: "rename it _default and keep it first in the file, so it is private"})
	}
	for mod, sub := range d.Modules {
		p := mod
		if prefix != "" {
			p = prefix + " " + mod
		}
		out = append(out, publicDefaults(sub, p)...)
	}
	return out
}

func recipeRules(it item, variant string) []Finding {
	var out []Finding
	subject := "just " + it.Path

	if it.R.Doc == nil || strings.TrimSpace(*it.R.Doc) == "" {
		out = append(out, Finding{Rule: RuleDocMissing, Severity: Error, Subject: subject, Message: "no [doc]", Fix: "add [doc('one-line description')] above the recipe"})
	}
	if variant == "native" && it.TopLevel && !hasGroup(it.R) {
		out = append(out, Finding{Rule: RuleGroupMissing, Severity: Error, Subject: subject, Message: "no [group]", Fix: "add [group('name')] above the recipe"})
	}
	// A recipe may keep {{ args }} on purpose: "$@" is a POSIX shell word, so a
	// justfile whose windows-shell is PowerShell or cmd cannot forward with it.
	// Such a recipe silences the rule with justz-ignore.
	if v := interpolatedVariadic(it.R); v != "" && !ignoredCheckRules(it.R)[RuleVariadic] {
		out = append(out, Finding{Rule: RuleVariadic, Severity: Error, Subject: subject, Message: fmt.Sprintf("interpolates {{ %s }}, which splits on whitespace", v), Fix: `add 'set positional-arguments' and use "$@"; a recipe that must keep {{ args }} for a PowerShell or cmd windows-shell silences this with [metadata('justz-ignore', 'variadic-interpolation')]`})
	}
	return out
}

// hasAttribute reports whether the recipe has an attribute with this name. An
// attribute is a JSON object such as {"group": "core"}, or a plain string for
// one without a value such as "no-cd".
func hasAttribute(r recipe, name string) bool {
	for _, raw := range r.Attributes {
		var obj map[string]json.RawMessage
		if json.Unmarshal(raw, &obj) != nil {
			continue
		}
		if _, ok := obj[name]; ok {
			return true
		}
	}
	return false
}

func hasGroup(r recipe) bool { return hasAttribute(r, "group") }

// groupsOf lists the values of a recipe's [group] attributes; a recipe can have
// several.
func groupsOf(r recipe) []string {
	var out []string
	for _, raw := range r.Attributes {
		var obj map[string]json.RawMessage
		if json.Unmarshal(raw, &obj) != nil {
			continue
		}
		if v, ok := obj["group"]; ok {
			var name string
			if json.Unmarshal(v, &name) == nil {
				out = append(out, name)
			}
		}
	}
	return out
}

// interpolatedVariadic returns the name of a variadic (* or +) parameter that
// the recipe body interpolates, or "".
func interpolatedVariadic(r recipe) string {
	vars := map[string]bool{}
	for _, p := range r.Parameters {
		if p.Kind == "star" || p.Kind == "plus" {
			vars[p.Name] = true
		}
	}
	if len(vars) == 0 {
		return ""
	}
	found := ""
	var walk func(v any)
	walk = func(v any) {
		arr, ok := v.([]any)
		if !ok {
			return
		}
		if len(arr) == 2 {
			if tag, ok := arr[0].(string); ok && tag == "variable" {
				if name, ok := arr[1].(string); ok && vars[name] && found == "" {
					found = name
				}
			}
		}
		for _, e := range arr {
			walk(e)
		}
	}
	for _, line := range r.Body {
		walk(line)
	}
	return found
}

// registryEntry is one command of the registry.
type registryEntry struct {
	Group, Key string
	Root       bool     // the entry is in a root group: a root recipe that runs bare
	OS         []string // the systems the command runs on, from its "os" field
	Desc       string
	HasDesc    bool
	DescUnsafe bool     // the description has control characters the terminal-safe text replaced
	Example    string   // the per-command example field
	Examples   []string // the cmd of each entry of the command's own examples
	Detail     string
	DetailText string // the detail with its line breaks, for the paragraph rule
	SeeAlso    []string
	ExitKeys   []string // the keys of the exits map, as written
	ExitBlank  []string // the keys whose meaning is blank
	Tags       []string // the tags as written, cleaned
	EnvNames   []string // the name of each env row as written, "" when it has none
	Extra      bool
	Args       []argEntry
}

type argEntry struct {
	Name   string
	Values []string
}

func registryEntries(reg *orderedjson.Value) []registryEntry {
	var out []registryEntry
	groups := reg.Get("groups")
	if groups == nil || groups.Kind != orderedjson.Object {
		return nil
	}
	for _, g := range groups.Obj {
		if g.Val == nil || g.Val.Kind != orderedjson.Object {
			continue
		}
		for _, kind := range []string{"commands", "extra"} {
			cmds := g.Val.Get(kind)
			if cmds == nil || cmds.Kind != orderedjson.Object {
				continue
			}
			for _, c := range cmds.Obj {
				e := registryEntry{Group: textsafe.Line(g.Key), Key: textsafe.Line(c.Key), Extra: kind == "extra", Root: registry.IsRootGroup(g.Key, g.Val)}
				if d := c.Val.Get("desc"); d != nil && d.Kind == orderedjson.String {
					e.Desc, e.HasDesc = textsafe.Line(d.Str), true
					e.DescUnsafe = e.Desc != d.Str
				}
				if sa := c.Val.Get("seeAlso"); sa != nil && sa.Kind == orderedjson.Array {
					for _, s := range sa.Arr {
						if s.Kind == orderedjson.String {
							e.SeeAlso = append(e.SeeAlso, textsafe.Line(s.Str))
						}
					}
				}
				e.Examples = exampleCommands(c.Val)
				e.OS = registry.CommandOS(c.Val)
				if ex := c.Val.Get("exits"); ex != nil && ex.Kind == orderedjson.Object {
					for _, m := range ex.Obj {
						e.ExitKeys = append(e.ExitKeys, textsafe.Line(m.Key))
						if m.Val != nil && m.Val.Kind == orderedjson.String && strings.TrimSpace(m.Val.Str) == "" {
							e.ExitBlank = append(e.ExitBlank, textsafe.Line(m.Key))
						}
					}
				}
				if ev := c.Val.Get("env"); ev != nil && ev.Kind == orderedjson.Array {
					for _, r := range ev.Arr {
						if r == nil || r.Kind != orderedjson.Object {
							continue
						}
						name := ""
						if n := r.Get("name"); n != nil && n.Kind == orderedjson.String {
							name = textsafe.Line(n.Str)
						}
						e.EnvNames = append(e.EnvNames, name)
					}
				}
				if tg := c.Val.Get("tags"); tg != nil && tg.Kind == orderedjson.Array {
					for _, s := range tg.Arr {
						if s != nil && s.Kind == orderedjson.String {
							e.Tags = append(e.Tags, textsafe.Line(s.Str))
						}
					}
				}
				if x := c.Val.Get("detail"); x != nil && x.Kind == orderedjson.String {
					e.Detail = textsafe.Line(x.Str)
					e.DetailText = strings.TrimSpace(strings.ReplaceAll(textsafe.Text(x.Str), "\r\n", "\n"))
				}
				if x := c.Val.Get("example"); x != nil && x.Kind == orderedjson.String {
					e.Example = textsafe.Line(x.Str)
				}
				if args := c.Val.Get("args"); args != nil && args.Kind == orderedjson.Array {
					for _, a := range args.Arr {
						ae := argEntry{}
						if n := a.Get("name"); n != nil && n.Kind == orderedjson.String {
							ae.Name = textsafe.Line(n.Str)
						}
						if vals := a.Get("values"); vals != nil && vals.Kind == orderedjson.Array {
							for _, v := range vals.Arr {
								if v.Kind == orderedjson.String {
									ae.Values = append(ae.Values, textsafe.Line(v.Str))
								}
							}
						}
						e.Args = append(e.Args, ae)
					}
				}
				out = append(out, e)
			}
		}
	}
	return out
}

func registryRules(in Input, items []item) []Finding {
	var out []Finding
	entries := registryEntries(in.Registry)

	byPath := map[string]registryEntry{}
	for _, e := range entries {
		byPath[e.path()] = e
	}
	for _, it := range items {
		if it.nested() {
			continue // nested modules have no registry group
		}
		e, ok := byPath[pathOf(it.Group, it.Name)]
		subject := "just " + it.Path
		if !ok {
			out = append(out, Finding{Rule: RuleRegistryMissing, Severity: Error, Subject: subject, Message: "missing from the registry", Fix: missingFix(in.Variant, it.Group)})
			continue
		}
		if it.R.Doc != nil && e.HasDesc && strings.TrimSpace(*it.R.Doc) != "" && strings.TrimSpace(textsafe.Line(docFor(in.Variant, *it.R.Doc))) != strings.TrimSpace(e.Desc) {
			f := Finding{Rule: RuleRegistryDesc, Severity: Error, Subject: subject,
				Message: fmt.Sprintf("[doc] diverges from the registry description\n      justfile: %s\n      registry: %s", textsafe.Line(*it.R.Doc), e.Desc),
				Fix:     descDivergesFix(in.Variant)}
			// The overlay of local-rich is derived from the [doc], so the way
			// out there is to regenerate it, not to edit the [doc]. A blank
			// description would make the recipe undocumented, and one with
			// control characters is not the text that was read (they are
			// replaced to keep the terminal safe), so there is no exact line.
			if in.Variant != "local-rich" && strings.TrimSpace(e.Desc) != "" && !e.DescUnsafe {
				f.Paste = DocLine(e.Desc)
			}
			out = append(out, f)
		}
	}

	recipePaths := map[string]bool{}
	for _, it := range items {
		if it.nested() {
			continue // would mask a stale entry for a parent recipe of the same name
		}
		recipePaths[pathOf(it.Group, it.Name)] = true
	}
	for _, e := range entries {
		subject := fmt.Sprintf("%s.%s", e.Group, e.Key)
		if strings.ContainsAny(e.Key, " <>[]*+") {
			out = append(out, Finding{Rule: RuleKeySignature, Severity: Error, Subject: subject, Message: "the key carries an argument signature, not a bare recipe name", Fix: "use the recipe name as the key and put the arguments in args"})
		}
		// A command for another system is not in this system's dump: just lists
		// only the recipes whose OS attributes hold here.
		if !e.Extra && !recipePaths[e.path()] && e.Key != "default" && registry.RunsHere(e.OS) {
			out = append(out, Finding{Rule: RuleRegistryStale, Severity: Error, Subject: subject, Message: "in the registry, but the justfile has no such recipe", Fix: "remove the entry, or restore the recipe"})
		}
		if n := utf8.RuneCountInString(e.Desc); n > MaxDescLength {
			out = append(out, Finding{Rule: RuleDescLong, Severity: Warning, Subject: subject, Message: fmt.Sprintf("the description is %d characters long (over %d)", n, MaxDescLength), Fix: descLongFix(in.Variant)})
		}
	}

	out = append(out, seeAlsoRules(entries)...)
	out = append(out, osRules(entries, items)...)
	out = append(out, exitsRules(entries)...)
	out = append(out, envRules(entries)...)
	out = append(out, tagsRules(entries, items)...)
	out = append(out, adviceRules(entries, items)...)

	if f, ok := orderFinding(in.RegistrySource); ok {
		out = append(out, f)
	}
	return out
}

// missingFix says how a recipe gets into the documentation. A local overlay is
// written by justz generate; a registry is edited by hand, and the group of a
// module named core has a key of its own, since "core" is the top-level commands.
func missingFix(variant, group string) string {
	if variant == "local-rich" {
		return "regenerate the overlay with: justz generate"
	}
	if group == registry.CoreModuleKey {
		return fmt.Sprintf("add it to commands.json in the group %q, the key for a module named core", registry.CoreModuleKey)
	}
	return "add it to commands.json"
}

// path is how the entry's recipe is run, after just: the key alone for core
// and a root group.
func (e registryEntry) path() string {
	if e.Root {
		return e.Key
	}
	return pathOf(e.Group, e.Key)
}

func pathOf(group, key string) string {
	if group == "core" {
		return key
	}
	return registry.GroupName(group) + " " + key
}

// orderFinding reports a registry whose keys are not in canonical order. It
// compares the file with its canonical form, ignoring whitespace.
func orderFinding(src []byte) (Finding, bool) {
	if len(src) == 0 {
		return Finding{}, false
	}
	a, err := orderedjson.Parse(src)
	if err != nil {
		return Finding{}, false
	}
	b, _ := orderedjson.Parse(src)
	registry.Canonicalize(b)
	as, err1 := orderedjson.Marshal(a)
	bs, err2 := orderedjson.Marshal(b)
	if err1 != nil || err2 != nil || string(as) == string(bs) {
		return Finding{}, false
	}
	return Finding{Rule: RuleUnsorted, Severity: Error, Subject: "registry", Message: "the registry is not in canonical order", Fix: "run: justz fmt"}, true
}

func sortFindings(f []Finding) {
	rank := map[Severity]int{Error: 0, Warning: 1}
	sort.SliceStable(f, func(i, j int) bool {
		if rank[f[i].Severity] != rank[f[j].Severity] {
			return rank[f[i].Severity] < rank[f[j].Severity]
		}
		if f[i].Rule != f[j].Rule {
			return f[i].Rule < f[j].Rule
		}
		return f[i].Subject < f[j].Subject
	})
}

// docFor is the part of a [doc] that the registry description must equal. The
// overlay of local-rich is generated, and justz generate keeps the first line
// of a [doc] as the description: the lines after it hold the example. A fresh
// overlay must pass, so only that line is compared there.
func docFor(variant, doc string) string {
	if variant == "local-rich" {
		return strings.SplitN(doc, "\n", 2)[0]
	}
	return doc
}

// descDivergesFix says how to make a [doc] and a registry description the same.
func descDivergesFix(variant string) string {
	if variant == "local-rich" {
		return "the overlay is out of date: run justz generate"
	}
	return `make them the same: keep a one-line description in both, and move the rest to "detail" in the registry`
}

// descLongFix says where the rest of a long description goes. A committed
// registry has the detail field; the generated overlay is derived from the
// justfile, so its text comes from the [doc].
func descLongFix(variant string) string {
	if variant == "local-rich" {
		return "shorten the [doc] in the justfile, then run: justz generate"
	}
	return `keep a one-line description equal to the [doc], and move the rest to "detail" in the registry`
}

// cleanFindings makes the text of the findings safe to print. A finding can
// carry registry keys and descriptions, and a terminal acts on escape
// sequences in them. The newlines the messages use themselves stay.
func cleanFindings(fs []Finding) {
	for i := range fs {
		fs[i].Subject = textsafe.Line(fs[i].Subject)
		fs[i].Message = cleanLines(fs[i].Message)
		fs[i].Fix = cleanLines(fs[i].Fix)
		fs[i].Paste = textsafe.Line(fs[i].Paste)
	}
}

func cleanLines(s string) string {
	if s == "" {
		return s
	}
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		lines[i] = textsafe.Line(l)
	}
	return strings.Join(lines, "\n")
}

// withoutImported drops the findings about a command, an extra or a whole
// group that came from an imported registry. The subject of a finding names
// its entry as "just <path>", as "<group>.<key>" with an optional field after
// it, or as the key of a group.
func withoutImported(fs []Finding, l *registry.Loaded) []Finding {
	if l == nil || len(l.Imported) == 0 {
		return fs
	}
	subjects, prefixes := map[string]bool{}, []string{}
	for group, keys := range l.Imported {
		for key := range keys {
			g, k := textsafe.Line(group), textsafe.Line(key)
			subjects["just "+pathOf(g, k)] = true
			if registry.IsRootGroup(group, l.Doc.Get("groups").Get(group)) {
				subjects["just "+k] = true // a root group runs its commands bare
			}
			subjects[g+"."+k] = true
			prefixes = append(prefixes, g+"."+k+".")
		}
	}
	for group := range l.ImportedGroups {
		g := textsafe.Line(group)
		subjects[g] = true
		prefixes = append(prefixes, g+".")
	}
	kept := fs[:0:0]
next:
	for _, f := range fs {
		if subjects[f.Subject] {
			continue
		}
		for _, p := range prefixes {
			if strings.HasPrefix(f.Subject, p) {
				continue next
			}
		}
		kept = append(kept, f)
	}
	return kept
}
