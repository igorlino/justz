package main

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/igorlino/justz/internal/orderedjson"
	"github.com/igorlino/justz/internal/registry"
	"github.com/igorlino/justz/internal/shim"
)

// projectCtx is what the commands that inspect a project share: the justfile,
// the output of just --dump, and the registry or overlay if there is one.
type projectCtx struct {
	Justfile     string
	Dump         string
	Variant      string // native, rich or local-rich
	RegistryPath string
	Registry     *orderedjson.Value
	Source       []byte // the registry file as written
	// Loaded is the registry with what it imports; nil without a registry.
	Loaded *registry.Loaded
}

// loadProjectCtx finds the project around the working directory.
func loadProjectCtx(e env) (*projectCtx, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return nil, err
	}
	justfile, err := shim.FindJustfile(cwd)
	if err != nil {
		return nil, err
	}
	justfile = documentedJustfile(justfile)
	dump, err := e.runCmd("just", "--justfile", justfile, "--dump", "--dump-format", "json")
	if err != nil {
		return nil, justReadError(e, err)
	}

	ctx := &projectCtx{Justfile: justfile, Dump: dump, Variant: "native"}
	if path, err := registry.Discover(filepath.Dir(justfile)); err == nil {
		ctx.Variant, ctx.RegistryPath = "rich", path
	} else if overlay := filepath.Join(projectRoot(filepath.Dir(justfile)), ".just-local-rich.json"); fileExists(overlay) {
		ctx.Variant, ctx.RegistryPath = "local-rich", overlay
	}
	if ctx.RegistryPath != "" {
		if ctx.Loaded, err = registry.Load(ctx.RegistryPath); err != nil {
			return nil, err
		}
		ctx.Source, ctx.Registry = ctx.Loaded.Source, ctx.Loaded.Doc
	}
	return ctx, nil
}

// loadSources reads the formatted text that just --dump prints for the root
// justfile and for each top-level module, keyed by module name ("" for the
// root). It keeps the whole comment block above each recipe, which the JSON
// dump does not. A file that cannot be dumped is left out.
func (c *projectCtx) loadSources(e env) map[string]string {
	out := map[string]string{}
	if text, err := e.runCmd("just", "--justfile", c.Justfile, "--dump"); err == nil {
		out[""] = text
	}
	var d struct {
		Modules map[string]struct {
			Source string `json:"source"`
		} `json:"modules"`
	}
	if json.Unmarshal([]byte(c.Dump), &d) == nil {
		for name, m := range d.Modules {
			if m.Source == "" {
				continue
			}
			if text, err := e.runCmd("just", "--justfile", m.Source, "--dump"); err == nil {
				out[name] = text
			}
		}
	}
	return out
}

// documentedJustfile is the justfile the project's registry documents. A
// registry documents the justfile next to it, and through it every module;
// from a subdirectory with a justfile of its own, such as a module file,
// the nearest justfile is only a part of it, and checking that part against
// the whole registry reports every other command as stale. With no registry,
// or no justfile next to it, the nearest justfile is used.
func documentedJustfile(nearest string) string {
	path, err := registry.Discover(filepath.Dir(nearest))
	if err != nil {
		return nearest
	}
	home := registry.Home(path)
	if filepath.Dir(nearest) == home {
		return nearest
	}
	if root, err := shim.FindJustfile(home); err == nil && filepath.Dir(root) == home {
		return root
	}
	return nearest
}
