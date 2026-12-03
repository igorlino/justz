# Getting started

In about ten minutes you go from nothing to a project whose commands are discoverable, checked on every commit and completed in your shell.
Each step says what you should see.

## 1. Install and check the machine

```sh
brew install igorlino/tap/justz     # other ways: installation.md
justz setup
```

`justz setup` confirms that `just` is on your PATH and new enough (1.37.0 or newer), and adds the `jz` and `jzh` shortcuts if your install did not bring them.
If it warns, see [FAQ](faq.md#unknown-attribute-errors).

## 2. Look at a project

In a directory that has a justfile:

```sh
justz help                    # a compact summary: core commands, then each group
justz help --expanded         # the full reference
justz help <group>            # one group
justz help <group> <command>  # one command: how to invoke it, examples, options, details
justz help --browse           # pick interactively (fzf if installed)
```

With the shortcuts, `jzh` is `justz help` and `jz <command>` runs a command.
In a project from `justz init --variant rich`, plain `just` and `just help <group> <command>` show the same help, because its recipes call `justz`.

A group or command can be an exact name or a unique start of it: in a project with a `tool git` command, `justz help to gi` finds it.

## 3. Check the documentation

```sh
justz check
```

A project with no problems prints `ok: <n> public recipes checked (<variant>), no problems`.
Otherwise each finding names the recipe, the rule and a fix.
Errors exit `1`.
Warnings fail the run only with `--strict`.
What each rule means: [Checks and lint rules](checks.md).

## 4. Document your commands

Ask an agent that has the `justfile-authoring` skill: it reads the recipes and writes the documentation, on a new project or an existing one.
See [For agents](for-agents.md).

Without an agent, scaffold a new project:

```sh
justz init --module build --module test my-project
cd my-project && justz check
```

`init` writes a justfile, a shared `just/preamble.just`, one module per `--module` and the registry, `config/commands.json`.
It never overwrites a file.
Use `--dry-run` to list the files first.

The registry lists only `help` and `check`: you add your own commands to it.
The label of each module's group is a placeholder, the module's name: `justz check` warns about it (`registry-label`) until you write what the group holds.
For a justfile that exists, follow [From `native` to `rich`, by hand](variants.md#from-native-to-rich-by-hand).

This project is `rich`, so it needs `justz` wherever its help is shown.
If that is not possible, `--variant native` keeps the documentation in the justfile.
What you gain and lose: [Variants](variants.md).

## 5. Run the check automatically

Add the pre-commit hook or the CI job from [Hooks and CI](hooks-and-ci.md), so drift fails a commit instead of surviving for months.

## 6. Add completion and a shortcut

```sh
eval "$(justz completions zsh)"   # in ~/.zshrc, after compinit (bash: ~/.bashrc)
justz shim add --name tz          # a short command pinned to this project, from any directory
```

See [Shims](shims.md).

## Next

- Choose where the documentation lives: [Variants](variants.md).
- Write richer documentation: [The command registry](registry.md).
- Let an agent use all of this: [For agents](for-agents.md).
