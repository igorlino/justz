package check

import (
	"testing"

	"github.com/igorlino/justz/internal/registry"
)

// onOS runs a test as if justz ran on goos.
func onOS(t *testing.T, goos string) {
	t.Helper()
	old := registry.CurrentOS
	registry.CurrentOS = goos
	t.Cleanup(func() { registry.CurrentOS = old })
}

// The registry of a justfile with a recipe for each system, checked on each
// system against the dump just gives there: only that system's recipes.
const osRegistry = `{"groups":{"core":{"label":"Core","commands":{
  "brew":{"desc":"Upgrade Homebrew","os":["macos"]},
  "build":{"desc":"Build it"},
  "rebuild":{"desc":"Rebuild NixOS","os":["linux"]},
  "tags":{"desc":"Make tags","os":["unix"]}}}}}`

func osDump(t *testing.T, goos string) []byte {
	recipes := map[string]any{"build": rc("Build it", nil)}
	attr := func(doc, os string) map[string]any {
		r := rc(doc, nil)
		r["attributes"] = []any{os}
		return r
	}
	switch goos {
	case "linux":
		recipes["rebuild"] = attr("Rebuild NixOS", "linux")
		recipes["tags"] = attr("Make tags", "unix")
	case "darwin":
		recipes["brew"] = attr("Upgrade Homebrew", "macos")
		recipes["tags"] = attr("Make tags", "unix")
	}
	return dumpOf(t, recipes, nil)
}

func TestOSEntriesPassOnEverySystem(t *testing.T) {
	for _, goos := range []string{"linux", "darwin", "windows"} {
		t.Run(goos, func(t *testing.T) {
			onOS(t, goos)
			res := run(t, Input{Dump: osDump(t, goos), Variant: "rich", Registry: parse(t, osRegistry), RegistrySource: []byte(osRegistry)})
			for _, f := range res.Findings {
				t.Errorf("unexpected finding %+v", f)
			}
		})
	}
}

func TestOSFindings(t *testing.T) {
	onOS(t, "linux")
	for _, tc := range []struct{ name, reg, rule, subject string }{
		{"no os on a recipe with an OS attribute",
			`{"groups":{"core":{"label":"Core","commands":{"build":{"desc":"Build it"},"rebuild":{"desc":"Rebuild NixOS"},"tags":{"desc":"Make tags","os":["unix"]}}}}}`,
			"warning", "core.rebuild"},
		{"os that disagrees with the attribute",
			`{"groups":{"core":{"label":"Core","commands":{"build":{"desc":"Build it"},"rebuild":{"desc":"Rebuild NixOS","os":["macos"]},"tags":{"desc":"Make tags","os":["unix"]}}}}}`,
			"error", "core.rebuild"},
		{"os on a recipe that runs everywhere",
			`{"groups":{"core":{"label":"Core","commands":{"build":{"desc":"Build it","os":["linux"]},"rebuild":{"desc":"Rebuild NixOS","os":["linux"]},"tags":{"desc":"Make tags","os":["unix"]}}}}}`,
			"error", "core.build"},
		{"an unknown system",
			`{"groups":{"core":{"label":"Core","commands":{"build":{"desc":"Build it"},"rebuild":{"desc":"Rebuild NixOS","os":["linux"]},"tags":{"desc":"Make tags","os":["unix"]},"brew":{"desc":"Upgrade Homebrew","os":["darwin"]}}}}}`,
			"error", "core.brew"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res := run(t, Input{Dump: osDump(t, "linux"), Variant: "rich", Registry: parse(t, tc.reg), RegistrySource: []byte(tc.reg)})
			for _, f := range res.Findings {
				if f.Rule == RuleOS && f.Subject == tc.subject {
					if string(f.Severity) != tc.rule || f.Fix == "" {
						t.Errorf("finding %+v, want a %s with a fix", f, tc.rule)
					}
					return
				}
			}
			t.Errorf("no %s finding on %s: %+v", RuleOS, tc.subject, res.Findings)
		})
	}
}

// An entry for this system whose recipe is gone is still stale.
func TestOSEntryForThisSystemCanBeStale(t *testing.T) {
	onOS(t, "linux")
	reg := `{"groups":{"core":{"label":"Core","commands":{"build":{"desc":"Build it"},"gone":{"desc":"Gone","os":["linux"]}}}}}`
	res := run(t, Input{Dump: dumpOf(t, map[string]any{"build": rc("Build it", nil)}, nil), Variant: "rich", Registry: parse(t, reg), RegistrySource: []byte(reg)})
	if !has(res, RuleRegistryStale, "core.gone") {
		t.Errorf("findings = %v", rules(res))
	}
}

// A recipe with one version per system: the dump here shows this system's,
// and the entry lists every system that has a version.
func TestOSOfARecipeWithAVersionPerSystem(t *testing.T) {
	onOS(t, "linux")
	attr := func(os string) map[string]any {
		r := rc("Open the app", nil)
		r["attributes"] = []any{os}
		return r
	}
	dump := dumpOf(t, map[string]any{"open": attr("linux")}, nil)
	reg := `{"groups":{"core":{"label":"Core","commands":{"open":{"desc":"Open the app","os":["linux","macos"]}}}}}`
	for _, f := range run(t, Input{Dump: dump, Variant: "rich", Registry: parse(t, reg), RegistrySource: []byte(reg)}).Findings {
		t.Errorf("unexpected finding %+v", f)
	}
}
