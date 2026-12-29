# The command registry

The registry, `config/commands.json`, is where the `rich` variant keeps documentation that does not fit in a justfile attribute: examples, longer text, exit codes, environment variables and tags.
`justz help`, `check`, `fmt` and `completions` read it together with the justfile.

Editor support: `justz schema > commands.schema.json`, or add this at the top of the file:

```json
"$schema": "https://raw.githubusercontent.com/igorlino/justz/main/schema/commands.schema.json"
```

The schema checks shape only.
Whether the registry matches the justfile is `justz check`'s job.

## Minimal example

```json
{
  "groups": {
    "core": {
      "label": "Core",
      "commands": {
        "test": {
          "desc": "Run the test suite",
          "args": [
            { "name": "-k <pattern>", "desc": "Filter tests by name pattern" },
            { "name": "-w, --watch", "desc": "Re-run on file changes" }
          ]
        }
      }
    }
  }
}
```

`justz init --variant rich` writes a working registry.
A larger demo is in `testdata/help-reference/demo/config/commands.json`.

## Fields of a command

| Field | Purpose | Shown as |
| --- | --- | --- |
| `desc` | One line: what the command does. | The listing, completion, and the zoom heading. |
| `detail` | The few facts that do not fit in `desc`: what it needs, what it changes. Not steps. | **Details** in the zoom. With colors on, `` `command spans` ``, flags, `<placeholders>` and URLs are picked out. Listings stay one line each. |
| `args` | Arguments and flags: `name`, `desc`, optional `type` and `values` (for an enum). | **Options** |
| `exits` | Map from exit code to meaning. | **Exit codes**; `exits` in JSON |
| `env` | Environment variables the command reads: `name`, `desc`, `required`, `default`. A flag goes in `args`, a variable in `env`. | **Environment**; `env` in JSON |
| `tags` | Free words for what it touches: `read-only`, `idempotent`, `destructive`, `production`, `spends`, `asks-first`, `long-running`, `needs-terminal`, `needs-sudo`, `writes-files`. | **Tags** line; `tags` in JSON |
| `seeAlso` | Related commands by key (`group.command`). | **See also**; verified by `justz check` |
| `os` | The systems the command runs on, for a recipe with an OS attribute: `["macos"]`. See [commands for one system](#commands-for-one-system). | **Runs on**; `os` in JSON; the listings show only this system's commands |

A command with no `tags` is not declared safe.
`justz check` keeps `asks-first` in step with the recipe's `[confirm]` and warns on a contradiction or a duplicate.

## Read a command's text from a script or a test

`justz help <group> <command> -j` is the supported way to read what a command is documented as.
**`desc` plus `detail` is the text of a command.**
A sentence can move from `desc` to `detail` without any change to the command, so code that asserts a phrase in `desc` alone breaks when it does.

```sh
justz help core test -j | jq '{desc, detail}'
```

```json
{
  "desc": "Run the test suite",
  "detail": "Runs only the unit tests; integration tests need `test --integration`.\n\nNeeds no network."
}
```

Reading `config/commands.json` directly is not part of the contract: its layout can change, and a native project has no such file.

## Group fields

`label` (listing heading), `title`, `desc`, `root` (a [root group](#root-groups)), `commands`, `examples` (`cmd` and `desc` pairs) and `seeAlso` (other groups, by name).

| Field | Where it is shown |
| --- | --- |
| `label` | Next to the group's key in the summary, and in the heading of the group view. It is what readers see as the description of the group |
| `desc` | Only in the JSON of the group view (`justz help <group> -j`). No text view shows it |

## Root groups

A group is a module, run as `just <group> <command>`, unless it has `"root": true`.
A root group holds root recipes that the justfile groups with `[group('<key>')]`, and its commands run by their own name: `just coverage`.
It lets a flat justfile be grouped in the help without moving its recipes into modules, which would rename them and break the CI jobs, hooks and habits that call them.

```json
"quality": {
  "label": "Coverage, dependencies and test cleanup",
  "root": true,
  "commands": { "coverage": { "desc": "Open the HTML coverage report" } }
}
```

| Where | A module | A root group |
| --- | --- | --- |
| In the justfile | `mod quality 'just/quality.just'` | `[group('quality')]` on each root recipe |
| How a command runs | `just quality coverage` | `just coverage` |
| In the summary | Under Commands, one line with its label | Under Groups, one line with its label |
| `justz help quality` | The group | The group; its usage line is `just <command>` |
| A command's path in the JSON | `quality coverage` | `coverage` |
| `jz quality` | Runs `just quality`, which lists the module | Shows the group |

Labels, examples, footers, `seeAlso` and tiers work as for any group; a `seeAlso` key is still `quality.coverage`.
`justz check` keeps a root group and the `[group]` of its recipes in agreement (`registry-root-group`).
A `[group]` that no root group declares stays a heading over the core commands in the summary.

## A module named `core`

The key `core` is the group of the top-level commands, so a module named `core` is documented under the key `mod:core`.
Only the registry file has that key: everything you type, and everything `justz` shows, uses `core`, as `just` does.

```json
"core":     { "label": "Core", "commands": { "build": { "desc": "Build everything" } } },
"mod:core": { "label": "Engine build and tests", "commands": { "test": { "desc": "Run the engine tests" } } }
```

| Where | What is used |
| --- | --- |
| The group's key, a `seeAlso` key (`mod:core.test`), a name in `tiers`, and the `seeAlso` lists of the JSON | `mod:core` |
| The summary, the views, `path`, `invoke` and `name` in the JSON, completion, `justz resolve` and the shims | `core` |
| `justz help core` | The module |
| `justz help core test` | The module's `test`; a top-level command when the module has none of that name |
| `justz help build` | The top-level `build`, also when the module has a `build` |

`justz generate` writes the key by itself.
No other key may start with `mod:`: a module is documented under its name, and `justz check` reports any other as `registry-shape`.
A colon cannot be in the name of a module, so the key never collides with one.

## Commands for one system

A recipe with an OS attribute (`[linux]`, `[macos]`, `[windows]`, `[unix]` and the others of `just`) exists only on those systems, and `just --dump` lists only the recipes of the system it runs on.
Its entry says the same in `os`:

```json
"rebuild": { "desc": "Rebuild and switch this NixOS host", "os": ["linux"] },
"brew-upgrade": { "desc": "Upgrade the Homebrew packages", "os": ["macos"] }
```

| Where | What `os` changes |
| --- | --- |
| `justz check` | An entry whose `os` leaves out this system is skipped, not reported stale; where the recipe is present, `os` must include its attribute (`registry-os`) |
| `justz help` | The summary, the full reference, the view of a group and completion show only what runs here, as `just --list` does; the zoom of another system's command says so (`Runs on: macos (not on this system)`) |
| The JSON | Every command, with its `os` |

`unix` stands for Linux, macOS and the BSDs.
A recipe with one version per system, such as `[linux] open` and `[macos] open`, has one entry: list every system in `os`, and give each version the same `[doc]`, since each system's `check` compares its own version with the entry.

## Where an example is shown

A registry has three places for an example.

| Field | Holds | Shown in |
| --- | --- | --- |
| `example` of a command | One line, the most common call | The listings in wide mode, and the view of the command |
| `examples` of a group (`cmd` and `desc` pairs) | The few calls a reader of the group needs first | The view of the group, and the view of each command they mention |
| `examples` of a command (`cmd` and `desc` pairs) | The other ways to call one command, such as its modes | Only the view of the command (`justz help <group> <command>`) |

The view of a group never shows a command's own `examples`: that is what keeps it short for a command with many parameters.
The view of a command shows the three as one list, sorted by command line, so the shortest call of a kind comes first.
It lists a command line once; when a group example repeats the command's `example`, its `desc` is shown with it.
`justz check` reads all three with the same rules.

Top level: `cli` (the shim name), `name` (the help heading) and `tiers` (which groups are listed under a labeled heading, with a `hint`).
The full list is in `justz schema`.

## Document recipes that the justfile imports

A justfile can take recipes from another file with `import`.
`imports` in the registry does the same for their documentation: it names the registry that documents them.

```json
{
  "name": "my-project",
  "imports": [
    { "path": "${XDG_STATE_HOME:-~/.local/state}/tool/commands.json", "optional": true }
  ],
  "groups": {}
}
```

| Part of an entry | Meaning |
| --- | --- |
| `path` | The registry to add. A relative path starts at the directory of the project. |
| `optional` | `true` skips a file that does not exist, as `import?` does in a justfile. |

A path reads `~`, `$NAME`, `${NAME}` and `${NAME:-default}` as an `x'...'` string of `just` does, so the same text works in the justfile and in the registry.

| Rule | Detail |
| --- | --- |
| This file wins | An imported group adds only the commands that this file does not have. The heading, `name`, `cli` and the fields of a group are those of this file. |
| Tiers | A tier of an import comes after those of this file, without the groups that this file already placed. |
| One level | The `imports` of an imported registry is not read. |
| A missing file | An error that names it, unless the entry is `optional`. |

| Command | With `imports` |
| --- | --- |
| `justz help`, `jz`, a shim and completion | They use this file and its imports as one registry. |
| `justz check` | It compares every recipe with the merged registry, and reports nothing about an imported entry: that text belongs to another project. |
| `justz fmt` | It writes only this file. |

## Keep it sorted

`justz fmt` writes the registry in one stable order, so diffs stay small.
Run `justz fmt --check` in CI.

## What goes in `detail`

Write what the reader cannot see from the name and flags.
Do not restate `desc`, list steps, or write text that goes stale (a TODO, a count, a price, a date).
`justz check` warns on these: see [Checks](checks.md).
The [`justfile-authoring` skill](../skills/justfile-authoring/references/variant-rich.md) says what goes in each field.
