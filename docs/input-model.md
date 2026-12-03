# Input model

What `justz` reads, where it looks, and how the pieces combine.
The renderers, `check`, `fmt`, `completions` and `generate` are built on this, so it is written down before they are.

## The three variants

A project documents its commands in one of three ways, `native`, `rich` or `local-rich`, and `justz` supports all of them.
What each one is, and how to choose: [Variants](variants.md).
Fixtures for each are in `testdata/variants/`.

## Inputs

1. **The justfile dump (always).**
   `justz` reads the justfile through `just --dump --dump-format json`, including nested `modules`.
   It never parses justfile text itself.
   `just` is called with a fixed argument list and never through a shell.
2. **The registry, `commands.json` (rich).**
   Found by walking up from the working directory to the project root, looking in each directory for `.*/config/commands.json` (sorted by name), then `config/commands.json`, then `just/commands.json`.
   There is no flag or variable that overrides the search for `help`, `check`, `generate` and the rest.
   A registry documents the justfile in the directory where it was found, and every module of it.
   So from a subdirectory that has a justfile of its own, such as a module's `backend/justfile`, `check` and `lint` read the justfile next to the registry, not the nearest one.
   Only `justz fmt` is different: it looks in the current directory only, or takes a path argument or `$JUSTZ_CONFIG`.
3. **The local overlay, `.just-local-rich.json` (local-rich).**
   Found in the project root.
   It has the same shape as the registry.

The project root is the first directory that contains a `.git` entry, or the filesystem root if there is none.

## Which variant is in effect

Decided in this order, first match wins:

1. A registry (input 2) exists: the project is `rich`.
   The overlay is ignored, because a committed registry is the team's choice and a personal file should not disagree with it.
2. Otherwise a local overlay (input 3) exists: `local-rich`.
3. Otherwise: `native`.
   Help is rendered from the dump alone.

`justz doctor` will report the variant it found and the files it used.

## Headings of core commands

The summary and the full reference split the core commands under headings taken from the `[group]` attribute of each root recipe, in every variant.
In `rich` and `local-rich`, `justz help` reads them with `just --dump`; when `just` cannot read the justfile, the help is shown without them.

| `[group]` of the recipe | Listed under |
| --- | --- |
| None, or `core` in any case, in `rich` and `local-rich` | Core |
| Any other name | That name, after Core, in alphabetical order |

A heading only sorts the text listing: the command still runs as `just <name>`, and the zoom, `jz` and completion find it by its name.
The JSON does not carry it.

A registry can make a `[group]` a full group, with a label and a view of its own, without moving its recipes into a module: a [root group](registry.md#root-groups).
A recipe of a root group is listed there, and not under a heading.

## How `native` is rendered from the dump

| Shown | Comes from |
| --- | --- |
| Group heading | The recipe's `[group]` attribute |
| Group label | The module's doc, see [The label of a group](#the-label-of-a-group) |
| Description | The recipe's `[doc]`, first line |
| Example | A `[doc]` line starting with `example:`, text before a `\|` is the command |
| Arguments | The recipe's `[arg(..., help=...)]` attributes. A flag is `-s, --long`, a positional is its name |

## The label of a group

A top-level module is a group.
`justz help` in a `native` project, shell completion and `justz generate` take its label from the module's doc: the `[doc('…')]` attribute of the `mod` statement, or the comment line above it.
`just` resolves which of the two applies, and a bare `[doc]` suppresses both.

| The module's doc | Label |
| --- | --- |
| One line of 60 characters or fewer, after trimming | The doc |
| None, empty, more than one line, or longer | The module's name |

This is a check of shape, not of meaning.

- For a block of comment lines, `just` keeps only the last line, so that line becomes the label.
  Write one line above a `mod`.
- The doc of a `[private]` module is in the dump, and is used like any other.
- An overlay already on disk keeps its labels until `justz generate` runs again.

The rule is tested on dumps from `just` 1.37.0 and 1.59.0.

A module named `core` gets the key `mod:core` in what `justz generate` writes, since `core` is the group of the root recipes: see [a module named `core`](registry.md#a-module-named-core).

## What the old generator did, and what we do differently

The shell generator that produced the overlay behaves in ways we should not copy without deciding.
Each is checked against `testdata/variants/native/local-rich.reference.json`.

| Observed behavior | Decision for `justz generate` |
| --- | --- |
| Every root recipe lands in `core`, ignoring its `[group]` attribute (a recipe grouped `deploy` ends up under `core`). Only submodules become groups | Keep it. In a registry a group is also the path used to run a command (`just <group> <command>`), so a `[group]` attribute, which is only a display heading, must not become a registry group: it would break name resolution and shims. Groups are modules, root recipes are `core`. Only top-level modules are generated; nested ones are skipped with a warning, because a group name is a single word. |
| A flag declared with `value='true'` is rendered as `-w, --watch <watch>`, as if it took a value. The dump marks such a parameter with `value` set while `flag` is `false`, and the old generator only looked at `flag` | Treat a parameter with a `value` as a flag with no placeholder. |
| The output is derived and nothing survives a re-run, except that people hand-add `values: [...]` for enum completion and lose them | Preserve hand-added `values` when regenerating. |
| Multi-line `[doc]` text is cut to its first line | Keep that, and have `check` warn about multi-line comments, because `just --list` shows only their last line. |

The reference file is what the shell generator produced, so the first two rows can be seen in it.

## Versioning and failure

- The registry gets an optional `schemaVersion`.
  A newer major version than `justz` understands is an error, not a guess.
- If `just` is missing, every command that needs the dump stops with a clear message and a distinct exit code.
  `justz doctor` reports the same.
- If the dump format changes, `justz` stops with the `just` version it saw, rather than rendering something wrong.
- Unknown fields in the registry are kept and written back unchanged by `fmt`.

## Open questions

- Should `justz` write a `schemaVersion` when `fmt` rewrites a registry that has none?
  Leaning no: `fmt` should not add fields.
- Do we want a way to name the variant explicitly (a flag or a registry field), for projects that have both a registry and an overlay and want the overlay?
