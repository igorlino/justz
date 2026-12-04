package doclinks

import (
	"encoding/json"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

const maxSkillDescription = 1024

var (
	skillName = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	semver    = regexp.MustCompile(`^\d+\.\d+\.\d+(-[0-9A-Za-z.-]+)?$`)
	// releaseHeading is the heading of a released version in CHANGELOG.md.
	releaseHeading = regexp.MustCompile(`(?m)^## (\d+\.\d+\.\d+) - \d{4}-\d{2}-\d{2}$`)
)

// skillDirs returns the name of every directory in skills/ with a SKILL.md.
func skillDirs(t *testing.T) []string {
	t.Helper()
	paths, err := filepath.Glob(filepath.Join("..", "..", "skills", "*", "SKILL.md"))
	if err != nil || len(paths) == 0 {
		t.Fatalf("no skills found: %v", err)
	}
	names := make([]string, len(paths))
	for i, p := range paths {
		names[i] = filepath.Base(filepath.Dir(p))
	}
	return names
}

// frontmatter returns the YAML between the two --- lines at the top of a SKILL.md.
func frontmatter(t *testing.T, rel string) (string, bool) {
	t.Helper()
	text := strings.ReplaceAll(read(t, rel), "\r\n", "\n")
	rest, ok := strings.CutPrefix(text, "---\n")
	if !ok {
		return "", false
	}
	yamlText, _, ok := strings.Cut(rest, "\n---\n")
	return yamlText, ok
}

// field returns the value node of key in a YAML mapping node, or nil.
func field(m *yaml.Node, key string) *yaml.Node {
	if m == nil || m.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			return m.Content[i+1]
		}
	}
	return nil
}

// skillVersion returns the metadata.version of a skill, or "" when it has none.
func skillVersion(t *testing.T, name string) string {
	t.Helper()
	text, ok := frontmatter(t, "skills/"+name+"/SKILL.md")
	if !ok {
		return ""
	}
	var doc yaml.Node
	if yaml.Unmarshal([]byte(text), &doc) != nil || len(doc.Content) == 0 {
		return ""
	}
	if v := field(field(doc.Content[0], "metadata"), "version"); v != nil {
		return v.Value
	}
	return ""
}

// An agent loads a skill with a YAML parser, so the frontmatter must be valid
// YAML with the fields the loaders and the marketplace read. A text check
// passes YAML that a loader rejects, such as an unquoted colon in a line.
func TestSkillFrontmatter(t *testing.T) {
	for _, name := range skillDirs(t) {
		rel := "skills/" + name + "/SKILL.md"
		text, ok := frontmatter(t, rel)
		if !ok {
			t.Errorf("%s: no frontmatter between --- lines at the top", rel)
			continue
		}
		var doc yaml.Node
		if err := yaml.Unmarshal([]byte(text), &doc); err != nil {
			t.Errorf("%s: the frontmatter is not valid YAML: %v", rel, err)
			continue
		}
		if len(doc.Content) == 0 || doc.Content[0].Kind != yaml.MappingNode {
			t.Errorf("%s: the frontmatter is not a YAML mapping", rel)
			continue
		}
		root := doc.Content[0]

		if n := field(root, "name"); n == nil || n.Value != name {
			t.Errorf("%s: name must be %q, the name of its directory", rel, name)
		} else if !skillName.MatchString(n.Value) {
			t.Errorf("%s: name %q must be lowercase letters, digits and single hyphens", rel, n.Value)
		}

		d := field(root, "description")
		if d == nil || d.Kind != yaml.ScalarNode || strings.TrimSpace(d.Value) == "" {
			t.Errorf("%s: description is missing or empty", rel)
		} else if n := len([]rune(d.Value)); n > maxSkillDescription {
			t.Errorf("%s: description has %d characters (limit %d)", rel, n, maxSkillDescription)
		}

		v := field(field(root, "metadata"), "version")
		switch {
		case v == nil:
			t.Errorf("%s: metadata.version is missing", rel)
		case v.Kind != yaml.ScalarNode || v.Style&(yaml.DoubleQuotedStyle|yaml.SingleQuotedStyle) == 0:
			t.Errorf(`%s: metadata.version must be a quoted string, such as version: "1.0.0"`, rel)
		case !semver.MatchString(v.Value):
			t.Errorf("%s: metadata.version %q is not SemVer", rel, v.Value)
		}
	}
}

// Claude Code reads the version in plugin.json first and skips an update while
// it is unchanged. The plugin follows main, so the version is what moves plugin
// users to new skills: it is set to each release, with the justz-cli skill, and
// a forgotten bump leaves them on the old copy.
func TestPluginVersionIsTheRelease(t *testing.T) {
	var plugin struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal([]byte(read(t, ".claude-plugin/plugin.json")), &plugin); err != nil {
		t.Fatalf(".claude-plugin/plugin.json: %v", err)
	}
	m := releaseHeading.FindStringSubmatch(read(t, "CHANGELOG.md"))
	if m == nil {
		t.Fatal("CHANGELOG.md has no release heading such as ## 1.2.3 - 2026-01-31")
	}
	release := m[1]
	if plugin.Version != release {
		t.Errorf(".claude-plugin/plugin.json has version %q, the latest release in CHANGELOG.md is %s: set it to %s", plugin.Version, release, release)
	}
	if v := skillVersion(t, "justz-cli"); v != release {
		t.Errorf("skills/justz-cli/SKILL.md has metadata.version %q, the latest release in CHANGELOG.md is %s: set it to %s", v, release, release)
	}

	// A version in the marketplace entry would be a second place to bump.
	var market struct {
		Plugins []map[string]any `json:"plugins"`
	}
	if err := json.Unmarshal([]byte(read(t, ".claude-plugin/marketplace.json")), &market); err != nil {
		t.Fatalf(".claude-plugin/marketplace.json: %v", err)
	}
	for _, p := range market.Plugins {
		if _, ok := p["version"]; ok {
			t.Errorf(".claude-plugin/marketplace.json: the entry of plugin %v has a version: remove it, plugin.json holds the only one", p["name"])
		}
	}
}
