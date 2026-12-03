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

### With an agent

The `justfile-authoring` skill writes the justfile and its documentation for you, on a project that has no justfile or on one that has grown.
Install the two skills once.

In Claude Code, as a plugin, typed in a session:

```text
/plugin marketplace add igorlino/justz
/plugin install justz@justz
```

It needs no Node.js, it installs both skills without a question, and it is active in the session you typed it in; run `/reload-plugins` if the skills are not listed.

In any other agent, with the [skills CLI](https://github.com/vercel-labs/skills), which needs Node.js:

```sh
npx skills add igorlino/justz -g
```

It asks which skills and which agents: choose both skills.
Then start a new agent session, because a session that was open does not load a skill installed after it started.
More on both ways: [For agents](for-agents.md).

Then ask, in the project:

```text
Use the justfile-authoring skill to set up a justfile for this repo.
```

What it does, in order:

1. It reads the repository: the justfile if there is one, the package scripts, the CI workflows, the README and the recent commits.
2. It prints what it found and the recipes worth adding, each with the command it would run and where it saw it.
3. It asks once: one set of questions, each with a recommended answer.
4. It writes the justfile, the scripts and the documentation you approved.
5. It checks its work with `justz check` and `justz lint`, and reviews its own descriptions, labels and examples.
6. It reports what a newcomer, an agent and a daily user would still trip on, and changes nothing more without asking.

What it asks, and a good first answer:

| Question | A good first answer |
| --- | --- |
| Where the documentation lives: `rich` or `native` | `rich`, when everyone who reads the help can install `justz`. See [Variants](variants.md) |
| The groups, and which recipe goes in which | Take its proposal; rename a group if the name is not yours |
| Which recipes keep a short top-level name | The ones you type every day |
| Which proposed recipes to add | The ones it marks local. It lists a recipe that publishes, deploys or needs a credential, and adds it only when you ask |
| Bugs it found in the existing recipes | Fix them in the same change |
| For a justfile that exists: what happens to a command that moves or is renamed | Document the move; ask for an alias only where a habit or a script depends on the old name |
| Whether the check runs in CI | Yes, in the project's own `check` recipe; a CI job when you ask for one |
| The files it will create or change | Read the list; this is the approval |
| What it may run to verify | Nothing but inspection, unless you want your tests run |

To skip the questions, say so in the prompt: "use the rich variant and your defaults".
It never runs a recipe, an example or your tests without your yes.

You end with a justfile whose commands are grouped, each group with a label that says what it holds, and each command that takes a value with an example.
Run `jzh` to see it.

### Without an agent

Scaffold a new project:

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
