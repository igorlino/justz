package help

import (
	"strings"
	"testing"

	"github.com/igorlino/justz/internal/registry"
)

func onOS(t *testing.T, goos string) {
	t.Helper()
	old := registry.CurrentOS
	registry.CurrentOS = goos
	t.Cleanup(func() { registry.CurrentOS = old })
}

const osHelpRegistry = `{"name":"demo","groups":{
  "core":{"label":"Core","commands":{"build":{"desc":"Build it"},"rebuild":{"desc":"Rebuild NixOS","os":["linux"]},"brew":{"desc":"Upgrade Homebrew","os":["macos"]},"tags":{"desc":"Make tags","os":["unix"]}}},
  "mac":{"label":"macOS desktop: Homebrew and launchpad","commands":{"launchpad":{"desc":"Reset Launchpad","os":["macos"]}}},
  "tool":{"label":"Tooling: clean","commands":{"clean":{"desc":"Clean"},"wsl":{"desc":"Fix WSL paths","os":["windows"]}}}}}`

// The listings show what runs on this system, as just --list does; a zoom
// and the JSON still have every command.
func TestListingsShowThisSystemOnly(t *testing.T) {
	onOS(t, "linux")
	p := load(t, osHelpRegistry)
	s := Summary(p, Options{Width: 100})
	for _, want := range []string{"build", "rebuild", "tags", "tool"} {
		if !strings.Contains(s, want) {
			t.Errorf("the summary misses %s:\n%s", want, s)
		}
	}
	for _, not := range []string{"brew", "mac "} {
		if strings.Contains(s, not) {
			t.Errorf("the summary shows %q, which does not run here:\n%s", not, s)
		}
	}
	if e := Expanded(p, Options{Width: 100}); strings.Contains(e, "brew") || strings.Contains(e, "wsl") || strings.Contains(e, "launchpad") {
		t.Errorf("the full reference shows another system's commands:\n%s", e)
	}
	v := GroupView(p, p.Group("tool"), Options{Width: 100})
	if strings.Contains(v, "wsl") || !strings.Contains(v, "1 more for another system") {
		t.Errorf("group view:\n%s", v)
	}

	zoom := CommandView(p, p.Core, p.Core.FindCommand("brew"), Options{Width: 100})
	if !strings.Contains(zoom, "Runs on: macos (not on this system)") {
		t.Errorf("zoom of brew:\n%s", zoom)
	}
	if z := CommandView(p, p.Core, p.Core.FindCommand("rebuild"), Options{Width: 100}); !strings.Contains(z, "Runs on: linux") || strings.Contains(z, "not on this system") {
		t.Errorf("zoom of rebuild:\n%s", z)
	}
	if out, rows := p.Lookup("brew"); out != Found || rows[0].Command != "brew" {
		t.Errorf("lookup of brew = %v %+v", out, rows)
	}
	n := 0
	for _, it := range *InventoryJSON(p).Commands {
		if it.Path == "brew" && (len(it.OS) != 1 || it.OS[0] != "macos") {
			t.Errorf("inventory item %+v", it)
		}
		n++
	}
	if n != 7 {
		t.Errorf("the inventory lists %d commands, want all 7", n)
	}
	if j := CommandJSON(p, p.Core, p.Core.FindCommand("tags")); len(j.OS) != 1 || j.OS[0] != "unix" {
		t.Errorf("command JSON os = %v", j.OS)
	}
}

func TestUnixRunsOnLinuxAndMacOSNotWindows(t *testing.T) {
	for goos, want := range map[string]bool{"linux": true, "darwin": true, "freebsd": true, "windows": false} {
		onOS(t, goos)
		if got := registry.RunsHere([]string{"unix"}); got != want {
			t.Errorf("unix on %s = %v", goos, got)
		}
	}
	onOS(t, "darwin")
	if registry.RunsHere([]string{"linux"}) || !registry.RunsHere([]string{"macos"}) || !registry.RunsHere(nil) {
		t.Errorf("macos mapping is wrong")
	}
}
