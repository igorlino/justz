# Why just, and why justz

`just` gives a project one documented front door for its commands, and `justz` adds what a large project needs on top: richer help, a check that keeps the docs honest, and JSON for agents.
This page is for the developer who asks "why not `make`, npm scripts or plain `just`?": what each tool is good at, when to keep the one you have, and what adding `just` and `justz` costs.

## Contents

- [In short](#in-short)
- [What just is, and what it is not](#what-just-is-and-what-it-is-not)
- [What just gives you](#what-just-gives-you)
- [Compared with the tools you may already use](#compared-with-the-tools-you-may-already-use)
- [Keep your build tool, put just in front of it](#keep-your-build-tool-put-just-in-front-of-it)
- [What justz adds to just](#what-justz-adds-to-just)
- [Plain just, or just with justz](#plain-just-or-just-with-justz)
- [What it costs](#what-it-costs)
- [Where to go next](#where-to-go-next)

## In short

| Question | Answer |
| --- | --- |
| Why `just`? | Commands with parameters and descriptions in one file, listed with `just --list`, runnable from any directory of the project |
| Why not `make`? | `make` is a build system: it is the right tool to build files from files. As a list of commands, it takes arguments as variables and has no listing with descriptions |
| Why not npm scripts? | They suit a project whose entry point is `package.json`. JSON has no place for a description, and a repository that is not mainly JavaScript gains a separate front door |
| Does `just` replace Maven, Gradle, Cargo or Go? | No. Recipes call them. `just` is the short, documented way in |
| Why `justz` on top? | Help you can search and tab-complete, with examples and details per command, a check that CI can run to catch docs that drift from the recipes, and JSON for agents |
| Do I need `justz`? | No. `just` works without it. [Plain just, or just with justz](#plain-just-or-just-with-justz) says when it helps |

## What just is, and what it is not

[`just`](https://github.com/casey/just) is a command runner.
A recipe is a named command, and calling it runs it.
Within one invocation, a recipe that several others depend on runs once.

It is not a build system.
It does not compare file timestamps to skip work that is up to date.
Builds belong to a build tool, and a recipe calls it.
(`just` also has an opt-in `[cache]` attribute for script recipes, an unstable feature.)

## What just gives you

A justfile with three recipes:

```just
# Run the tests, optionally only those matching a pattern
test pattern="":
    go test ./... -run {{quote(pattern)}}

# Start the app against an environment
run env="dev":
    ./bin/app --env {{quote(env)}}

# Delete build output
clean:
    rm -rf bin
```

`quote()` passes each value to the shell as one argument, so a pattern with a space or an apostrophe stays intact.

`just --list` prints, from the project root or any directory below it:

```text
Available recipes:
    clean           # Delete build output
    run env="dev"   # Start the app against an environment
    test pattern="" # Run the tests, optionally only those matching a pattern
```

| Feature | What it means for you |
| --- | --- |
| Parameters with defaults | `just test Login` and `just run prod`; `just --usage test` shows a recipe's parameters |
| A description per recipe | The comment above a recipe, or a `[doc]` attribute, is shown by `just --list` |
| Runs from any subdirectory | `just` walks up to find the justfile, so `just test` works in `src/` too |
| Groups and modules | `[group('...')]` puts recipes under headings in the listing; `mod name` loads a justfile per area, called as `just name recipe` |
| Any language per recipe | A recipe can start with a shebang and be Python, Node or Nushell |
| Errors before anything runs | An unknown recipe or variable is reported when the justfile is read |
| Settings for the whole file | `set dotenv-load`, `set shell`, `set windows-shell`, `set positional-arguments` |
| Safety attributes | `[confirm]` asks before a recipe runs; `[linux]`, `[macos]` and `[windows]` limit one to a system |
| One binary | Installed by a package manager or a single download, the same on Linux, macOS and Windows |

## Compared with the tools you may already use

Each of these tools can run a project's commands.
The table says what `just` does differently, and when the tool you have is the better choice.

| You use | What `just` does differently | Keep yours when |
| --- | --- | --- |
| `make` | Recipe parameters instead of variables, and a listing with descriptions | You build files from files and rely on timestamps. That is what `make` is for |
| npm, pnpm or yarn scripts | A description per command, and an entry point that is not tied to one package manager. npm needs `--` before flags meant for a script; pnpm and yarn pass them on | The repository is mainly JavaScript and `package.json` is where people look |
| Taskfile (`go-task`) | Parameters declared on the recipe line, instead of YAML and templates. Both have descriptions, arguments and a listing | You use its `sources` and `generates` to skip work, or you are happy with it |
| mise tasks | A runner on its own. Both have descriptions, declared arguments and per-task help | You already use mise for tool versions and want one file |
| A `scripts/` folder | A listing of what exists, with descriptions and parameters in one place | There are few scripts and CI calls them by path |
| A README section of commands to copy | Commands that run as written, and a listing that cannot go out of date | Never: a copied command drifts silently |

The same `test` command in `make` and in `just`:

```make
.PHONY: test
PATTERN ?=

# Run the tests, optionally only those matching a pattern
test:
	go test ./... -run '$(PATTERN)'
```

```just
# Run the tests, optionally only those matching a pattern
test pattern="":
    go test ./... -run {{quote(pattern)}}
```

You call the first as `make test PATTERN=Login`.
`.PHONY` keeps a file named `test` from stopping it, and `make` prints no list of its targets with their comments.
You call the second as `just test Login`, and `just --list` shows it with its description.

## Keep your build tool, put just in front of it

`just` does not replace the tool that builds your code.
A recipe gives its long command a short, documented name:

```just
# Run the tests of one Maven module
test module="core":
    ./mvnw -pl {{quote(module)}} test

# Build the frontend for production
web-build:
    pnpm --dir web build
```

A repository that mixes Java, a web frontend and deployment scripts then has one place to look, whatever language a command is written in.
When CI already calls `make`, `npm` or `task`, keep those calls: the justfile can wrap them for people, and nothing breaks.
Two runners that both define the same commands do drift, though, so prefer recipes that call the existing tool over copies of its commands.

## What justz adds to just

`just --list` shows one line per recipe, under `[group]` headings, and `just --usage` shows a recipe's parameters.
For many projects that is all a reader needs.
`justz` adds what a justfile has no place for, and a check that keeps it true.

| `justz` gives you | What it solves |
| --- | --- |
| `justz help` | Find the right command fast: a one-screen summary by group, then the view of one command with its examples, options and allowed values, details and declared tags. A unique start of a name is enough (`justz help dep`), and `-b` picks one with fzf |
| `justz check` | A check CI can run: it fails when a recipe has no description, the docs and the recipes disagree, or a variadic parameter is split on spaces. Every rule: [Checks and lint rules](checks.md) |
| `justz lint` | Advice on recipes, such as bodies too long to read, a secret-like name on a command line, or a module with no shell set |
| JSON output and declared tags | An agent reads a command's description and the tags its author declared, such as `destructive` or `production`, before it runs it. A command with no tags is unknown, not safe: [For agents](for-agents.md) |
| Completion and shortcuts | Tab completes groups, commands with their descriptions, a command's flags and the values it allows, always for the project you are in (`just` completes recipe names on its own). `jz` and `jzh` work from any directory inside a project, and a [shim](shims.md) from anywhere |

The view of one command, `justz help deploy`:

```text
  just deploy
  ────────────────────────────────────────────────────────────────────────────
  Deploy the app to an environment
  Tags: asks-first, production

  Examples

    Release to production
    $ just deploy prod

    Preview a staging deploy
    $ just deploy staging -n

  Options
    <env>          Target environment (staging|prod)
    -n, --dry-run  Show what would change, change nothing

  Details
    Builds the image, pushes it, and rolls it out. It asks before it starts,
    and stops if the environment has a deploy in progress.
```

`justz check` on a project that documents in the justfile, after someone adds a recipe and documents nothing:

```text
justz check: 2 errors, 0 warnings (2 public recipes checked, native)

  error   just lint: no [doc]  [doc-missing]
          fix: add [doc('one-line description')] above the recipe
  error   just lint: no [group]  [group-missing]
          fix: add [group('name')] above the recipe
```

`justz` never edits your justfile and never runs a recipe for you: you keep typing `just`.
How its tools fit with `just-lsp`, `just-mcp` and others: [Ecosystem](ecosystem.md).

## Plain just, or just with justz

Plain `just` is enough when a description per recipe and the `[group]` headings tell a reader all they need, and nothing has to keep those descriptions true.

`justz` helps when a command needs more than a line (examples, details, declared tags), when CI should fail on docs that drift, or when agents read the commands.
Where that documentation lives, and what each choice needs installed, is the subject of [Variants](variants.md).

## What it costs

| Cost | How large |
| --- | --- |
| One more tool to install | `make` comes with most Unix systems; `just` does not. It is one binary from a package manager: [Installation](installation.md) |
| A second runner can drift | A justfile next to a Makefile or a Taskfile that define the same commands needs both kept in step. Wrap the existing tool instead of copying it |
| `justz` is optional, and a second binary | Contributors without it still get `just --list`. The checks and the richer help need it on the machines that run them |
| A registry is one more file | A registry keeps details, examples and tags in `commands.json`, and `justz check` keeps it in step with the justfile |

## Where to go next

| You want to | Read |
| --- | --- |
| Try it on a project | [Getting started](getting-started.md) |
| Let an agent write the justfile | The `justfile-authoring` skill: [For agents](for-agents.md) |
| Choose where the documentation lives | [Variants](variants.md) |
| See how `justz` fits with other `just` tools | [Ecosystem](ecosystem.md) |
