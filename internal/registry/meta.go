package registry

import (
	"fmt"
	"os"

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
