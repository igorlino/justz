package registry

import (
	"fmt"
	"os"
	"runtime"

	"github.com/igorlino/justz/internal/orderedjson"
)

// CLIName reads the top-level "cli" field of the registry at path: the name
// the project wants its command shim to have.
func CLIName(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	doc, err := orderedjson.Parse(data)
	if err != nil {
		return "", fmt.Errorf("%s is not valid JSON: %v", path, err)
	}
	cli := doc.Get("cli")
	if cli == nil || cli.Kind != orderedjson.String || cli.Str == "" {
		return "", fmt.Errorf(`%s has no "cli" field, so there is no shim name to use`, path)
	}
	return cli.Str, nil
}

// IsRootGroup reports whether a group of the registry is a root group: its
// commands are root recipes of the justfile, grouped with [group], and run as
// just <command>, with no group word. The core group is not one: its commands
// also run bare, but it is the group of the recipes that have no other.
func IsRootGroup(key string, group *orderedjson.Value) bool {
	if key == "core" || group == nil || group.Kind != orderedjson.Object {
		return false
	}
	r := group.Get("root")
	return r != nil && r.Kind == orderedjson.Bool && r.Bool
}

// CoreModule is the one module name the registry cannot use as a group key:
// "core" is the group of the top-level commands. CoreModuleKey is the key that
// documents a module of that name. It has a colon, which no module name of
// just can have, so it never collides with a real module.
const (
	CoreModule    = "core"
	CoreModuleKey = "mod:core"
)

// GroupKey is the registry key of the group that documents a top-level
// module: the name of the module, except for a module named core.
func GroupKey(module string) string {
	if module == CoreModule {
		return CoreModuleKey
	}
	return module
}

// GroupName is the word that selects a group of the registry on a command
// line, and what just runs: the key, except for the key of a module named
// core.
func GroupName(key string) string {
	if key == CoreModuleKey {
		return CoreModule
	}
	return key
}

// OSNames are the values a command's "os" field may hold: the names of the
// operating-system attributes of just ([linux], [macos], [windows], [unix],
// and the BSDs and Android, which just 1.37 does not know yet).
var OSNames = []string{"android", "dragonfly", "freebsd", "linux", "macos", "netbsd", "openbsd", "unix", "windows"}

// IsOSName reports whether name is one of OSNames.
func IsOSName(name string) bool {
	for _, n := range OSNames {
		if n == name {
			return true
		}
	}
	return false
}

// CurrentOS is the operating system justz runs on, as Go names it. Tests set
// it to see the views and checks of another system.
var CurrentOS = runtime.GOOS

// namesOf lists the OS attributes of just that hold on the Go operating
// system goos: its own name, and unix on every Unix.
func namesOf(goos string) []string {
	switch goos {
	case "linux":
		return []string{"linux", "unix"}
	case "darwin":
		return []string{"macos", "unix"}
	case "windows":
		return []string{"windows"}
	case "freebsd", "netbsd", "openbsd", "dragonfly", "android":
		return []string{goos, "unix"}
	}
	return []string{"unix"}
}

// RunsHere reports whether a command limited to the systems in os runs on
// the current one. An empty list is every system, as a recipe with no OS
// attribute.
func RunsHere(os []string) bool {
	if len(os) == 0 {
		return true
	}
	for _, here := range namesOf(CurrentOS) {
		for _, o := range os {
			if o == here {
				return true
			}
		}
	}
	return false
}

// CommandOS reads the "os" field of a command of the registry: the systems
// it runs on, or nil for every system.
func CommandOS(cmd *orderedjson.Value) []string {
	v := cmd.Get("os")
	if v == nil || v.Kind != orderedjson.Array {
		return nil
	}
	var out []string
	for _, s := range v.Arr {
		if s != nil && s.Kind == orderedjson.String {
			out = append(out, s.Str)
		}
	}
	return out
}
