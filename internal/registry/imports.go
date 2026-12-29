package registry

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/igorlino/justz/internal/orderedjson"
)

// Loaded is a registry as justz uses it: the file as written, and the document
// with the registries that it imports merged in.
type Loaded struct {
	Path   string
	Source []byte             // the file as written
	Local  *orderedjson.Value // the file alone
	Doc    *orderedjson.Value // the file with its imports
	// Imported names what came from an import: group key -> command or extra
	// key. A group that the file does not have at all is in ImportedGroups too.
	Imported       map[string]map[string]bool
	ImportedGroups map[string]bool
}

// IsImported reports whether the command (or extra) of the group came from an
// imported registry.
func (l *Loaded) IsImported(group, key string) bool {
	return l != nil && l.Imported[group][key]
}

// Load reads the registry at path and merges the registries that its top-level
// "imports" names. An import documents the recipes that the justfile takes
// from another file with "import": a justfile can import recipes, and without
// this their documentation would have to be copied.
//
// The file wins: an imported group adds only the commands that the file does
// not have, and the heading, the name and every other top-level field are
// those of the file. A tier of an import is added after those of the file,
// without the groups that the file already placed. An import is not followed
// further: its own "imports" is not read.
func Load(path string) (*Loaded, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	doc, err := orderedjson.Parse(data)
	if err != nil {
		return nil, fmt.Errorf("%s is not valid JSON: %v", path, err)
	}
	l := &Loaded{Path: path, Source: data, Local: doc, Doc: doc, Imported: map[string]map[string]bool{}, ImportedGroups: map[string]bool{}}
	imports := doc.Get("imports")
	if imports == nil || imports.Kind != orderedjson.Array || doc.Kind != orderedjson.Object {
		return l, nil
	}
	merged := &orderedjson.Value{Kind: orderedjson.Object, Obj: append([]*orderedjson.Member(nil), doc.Obj...)}
	for _, item := range imports.Arr {
		target, optional, ok := importOf(item)
		if !ok {
			continue // justz check reports the shape
		}
		file := resolveImport(target, Home(path))
		other, err := os.ReadFile(file)
		if err != nil {
			if optional && os.IsNotExist(err) {
				continue
			}
			return nil, fmt.Errorf("%s imports %s, which cannot be read: %v", path, file, err)
		}
		otherDoc, err := orderedjson.Parse(other)
		if err != nil {
			return nil, fmt.Errorf("%s imports %s, which is not valid JSON: %v", path, file, err)
		}
		l.merge(merged, otherDoc)
	}
	l.Doc = merged
	return l, nil
}

// importOf reads one entry of "imports": an object with path and optional.
func importOf(v *orderedjson.Value) (path string, optional, ok bool) {
	if v == nil || v.Kind != orderedjson.Object {
		return "", false, false
	}
	p := v.Get("path")
	if p == nil || p.Kind != orderedjson.String || p.Str == "" {
		return "", false, false
	}
	o := v.Get("optional")
	return p.Str, o != nil && o.Kind == orderedjson.Bool && o.Bool, true
}

var importVar = regexp.MustCompile(`\$\{([A-Za-z_][A-Za-z0-9_]*)(?::-([^}]*))?\}|\$([A-Za-z_][A-Za-z0-9_]*)`)

// resolveImport turns the path of an import into a file. It reads ${NAME},
// ${NAME:-default} and $NAME from the environment and a leading ~ as the home
// directory, as an x'...' string of just does; a relative path starts at the
// directory of the project.
func resolveImport(path, home string) string {
	path = importVar.ReplaceAllStringFunc(path, func(m string) string {
		parts := importVar.FindStringSubmatch(m)
		name := parts[1]
		if name == "" {
			name = parts[3]
		}
		if v := os.Getenv(name); v != "" {
			return v
		}
		return parts[2]
	})
	if path == "~" || strings.HasPrefix(path, "~/") {
		if user, err := os.UserHomeDir(); err == nil {
			path = filepath.Join(user, strings.TrimPrefix(path, "~"))
		}
	}
	if !filepath.IsAbs(path) {
		path = filepath.Join(home, path)
	}
	return filepath.Clean(path)
}

// merge adds the groups and the tiers of other to doc, a copy of the top
// object of the file.
func (l *Loaded) merge(doc, other *orderedjson.Value) {
	if g := other.Get("groups"); g != nil && g.Kind == orderedjson.Object {
		groups := copyObject(doc, "groups")
		for _, m := range g.Obj {
			if m.Val == nil || m.Val.Kind != orderedjson.Object {
				continue
			}
			have := groups.Get(m.Key)
			if have == nil || have.Kind != orderedjson.Object {
				if have == nil {
					groups.Obj = append(groups.Obj, &orderedjson.Member{Key: m.Key, Val: m.Val})
					l.ImportedGroups[m.Key] = true
					l.note(m.Key, m.Val)
				}
				continue
			}
			// The group is in both: the file keeps its fields, and gets the
			// commands that it lacks.
			own := &orderedjson.Value{Kind: orderedjson.Object, Obj: append([]*orderedjson.Member(nil), have.Obj...)}
			for _, kind := range []string{"commands", "extra"} {
				theirs := m.Val.Get(kind)
				if theirs == nil || theirs.Kind != orderedjson.Object {
					continue
				}
				mine := copyObject(own, kind)
				for _, c := range theirs.Obj {
					if mine.Get(c.Key) != nil {
						continue
					}
					mine.Obj = append(mine.Obj, c)
					l.mark(m.Key, c.Key)
				}
			}
			set(groups, m.Key, own)
		}
	}
	if t := other.Get("tiers"); t != nil && t.Kind == orderedjson.Array {
		placed := map[string]bool{}
		var tiers []*orderedjson.Value
		if mine := doc.Get("tiers"); mine != nil && mine.Kind == orderedjson.Array {
			tiers = append(tiers, mine.Arr...)
			for _, tier := range mine.Arr {
				for _, key := range stringsOf(tier.Get("groups")) {
					placed[key] = true
				}
			}
		}
		for _, tier := range t.Arr {
			if tier == nil || tier.Kind != orderedjson.Object {
				continue
			}
			var keep []*orderedjson.Value
			for _, key := range stringsOf(tier.Get("groups")) {
				if !placed[key] {
					placed[key] = true
					keep = append(keep, &orderedjson.Value{Kind: orderedjson.String, Str: key})
				}
			}
			if len(keep) == 0 {
				continue
			}
			added := &orderedjson.Value{Kind: orderedjson.Object, Obj: append([]*orderedjson.Member(nil), tier.Obj...)}
			set(added, "groups", &orderedjson.Value{Kind: orderedjson.Array, Arr: keep})
			tiers = append(tiers, added)
		}
		set(doc, "tiers", &orderedjson.Value{Kind: orderedjson.Array, Arr: tiers})
	}
}

// note marks every command and extra of an imported group.
func (l *Loaded) note(group string, v *orderedjson.Value) {
	for _, kind := range []string{"commands", "extra"} {
		if cmds := v.Get(kind); cmds != nil && cmds.Kind == orderedjson.Object {
			for _, c := range cmds.Obj {
				l.mark(group, c.Key)
			}
		}
	}
}

func (l *Loaded) mark(group, key string) {
	if l.Imported[group] == nil {
		l.Imported[group] = map[string]bool{}
	}
	l.Imported[group][key] = true
}

// copyObject gives the object at key of parent as a copy that parent then
// holds, so that adding to it leaves the parsed file as it was. A key that is
// missing, or no object, becomes an empty object.
func copyObject(parent *orderedjson.Value, key string) *orderedjson.Value {
	out := &orderedjson.Value{Kind: orderedjson.Object}
	if have := parent.Get(key); have != nil && have.Kind == orderedjson.Object {
		out.Obj = append(out.Obj, have.Obj...)
	}
	set(parent, key, out)
	return out
}

// set replaces the member key of an object, or appends it.
func set(obj *orderedjson.Value, key string, val *orderedjson.Value) {
	for i, m := range obj.Obj {
		if m.Key == key {
			obj.Obj[i] = &orderedjson.Member{Key: key, Val: val}
			return
		}
	}
	obj.Obj = append(obj.Obj, &orderedjson.Member{Key: key, Val: val})
}

func stringsOf(v *orderedjson.Value) []string {
	if v == nil || v.Kind != orderedjson.Array {
		return nil
	}
	var out []string
	for _, item := range v.Arr {
		if item != nil && item.Kind == orderedjson.String {
			out = append(out, item.Str)
		}
	}
	return out
}
