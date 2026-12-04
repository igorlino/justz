# Why just, and why justz

`just` gives a project one documented front door for its commands, and `justz` keeps that door readable and honest once it has many of them.
This page is for the developer who asks "why not `make`, npm scripts or plain `just`?": what each tool is good at, when to keep the one you have, and what adding `just` and `justz` costs.

## Contents

- [In short](#in-short)
- [What just is, and what it is not](#what-just-is-and-what-it-is-not)
- [What just gives you](#what-just-gives-you)
- [Compared with the tools you may already use](#compared-with-the-tools-you-may-already-use)
- [Keep your build tool, put just in front of it](#keep-your-build-tool-put-just-in-front-of-it)
- [What justz adds to just](#what-justz-adds-to-just)
- [When plain just is enough](#when-plain-just-is-enough)
- [What it costs](#what-it-costs)
- [Where to go next](#where-to-go-next)

## In short

| Question | Answer |
| --- | --- |
| Why `just`? | Commands with arguments and descriptions, listed with `just --list`, runnable from any directory of the project, in one file that is not a build system |
| Why not `make`? | `make` is a build system: it is the right tool to build files from files. For a list of commands it needs `.PHONY`, tabs and variables where arguments belong |
| Why not npm scripts? | Fine in a JavaScript-only project with a few scripts. They have no descriptions, and the other half of a polyglot repository does not live in `package.json` |
| Does `just` replace Maven, Gradle, Cargo or Go? | No. Recipes call them. `just` is the short, documented way in |
| Why `justz` on top? | Grouped help with examples, a check that fails CI when the docs drift from the recipes, and JSON with safety tags for agents |
| When is plain `just` enough? | A small project, where `just --list` fits on one screen and nobody needs more than a description per command |

## What just is, and what it is not

[`just`](https://github.com/casey/just) is a command runner.
A recipe is a named command: it runs every time you call it.

It is not a build system.
It does not compare file timestamps, cache results or skip work that is up to date.
When you need that, a build tool does it, and a recipe calls the build tool.

## What just gives you

A justfile with three recipes:

```just
# Run the tests, optionally only those matching a pattern
test pattern="":
    go test ./... -run '{{pattern}}'

# Start the app against an environment
run env="dev":
    ./bin/app --env {{env}}

# Delete build output
clean:
    rm -rf bin
```

`just --list` prints, from the project root or any directory below it:

```text
Available recipes:
    clean           # Delete build output
    run env="dev"   # Start the app against an environment
    test pattern="" # Run the tests, optionally only those matching a pattern
```

| Feature | What it means for you |
| --- | --- |
| Arguments with defaults | `just test Login` and `just run prod`, not variables set on the command line |
| A description per recipe | The comment above a recipe, or a `[doc]` attribute, is shown by `just --list` |
| Runs from any subdirectory | `just` walks up to find the justfile, so `just test` works in `src/` too |
| Groups and modules | `[group('...')]` headings, and `mod name` for a justfile per area, called as `just name recipe` |
| Any language per recipe | A recipe can start with a shebang and be Python, Node or Nushell |
| Errors before anything runs | An unknown recipe or variable is reported when the justfile is read |
| Settings for the whole file | `set dotenv-load`, `set shell`, `set windows-shell`, `set positional-arguments` |
| Safety attributes | `[confirm]` asks before a recipe runs; `[linux]`, `[macos]` and `[windows]` limit one to a system |
| One binary | Installed by a package manager or a single download, the same on Linux, macOS and Windows |

## Compared with the tools you may already use

| You use | What `just` adds | Keep yours when |
| --- | --- | --- |
| `make` | Arguments, descriptions in the listing, no tab rules, no `.PHONY` | You build files from files and rely on timestamps. That is what `make` is for |
| npm, pnpm or yarn scripts | Descriptions, arguments without `--`, one entry point for the parts that are not JavaScript | A JavaScript-only repository with a handful of scripts |
| Taskfile (`go-task`) | A smaller syntax than YAML templates, arguments as parameters | You use its `sources` and `generates` to skip work, or you are happy with it |
| mise tasks | A runner that does not also manage tool versions | You already use mise for tool versions and want one file |
| A `scripts/` folder | A listing of what exists, and arguments in one place | There are few scripts and CI calls them by path |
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
    go test ./... -run '{{pattern}}'
```

You call the first as `make test PATTERN=Login`, and `make` has no listing of its targets.
You call the second as `just test Login`, and `just --list` shows it with its description.

## Keep your build tool, put just in front of it

`just` does not replace the tool that builds your code.
A recipe gives its long command a short, documented name:

```just
# Run the tests of one Maven module
test module="core":
    ./mvnw -pl {{module}} -am test

# Build the frontend for production
web-build:
    pnpm --dir web build
```

A repository that mixes Java, a web frontend and deployment scripts then has one place to look, whatever language a command is written in.
When CI already calls `make`, `npm` or `task`, keep those calls: the justfile can wrap them for people, and nothing breaks.
Two runners that both define the same commands do drift, though, so prefer recipes that call the existing tool over copies of its commands.

## What justz adds to just

`just --list` is one flat list with one line per recipe.
That is enough for a dozen recipes.
Past that, people and agents struggle to find the right command, and the descriptions slowly stop matching the recipes.

| `justz` gives you | What it solves |
| --- | --- |
| `justz help` | Commands grouped, with labels, examples, argument rows and a longer `detail` per command |
| `justz check` | CI fails when a recipe has no description, the docs and the recipes disagree, or a recipe splits its arguments on spaces |
| `justz lint` | Advice on recipes: bodies too long to read, secrets on command lines, modules without `pipefail` |
| JSON output and tags | An agent reads what a command does, and whether it is `destructive` or touches `production`, before it runs it |
| Completion and shortcuts | Groups and commands complete in zsh and bash, and `jz` and `jzh` work from any directory |

`justz help` on a small project:

```text
  demo

  Core
    build               # Compile the project
    deploy              # Deploy to an environment
    test                # Run the test suite

  Commands  (run without args to see sub-commands)
    tool                # Maintenance: clean build output and caches

  Run justz help --expanded for the full command reference.
```

`justz check` after someone adds a recipe and documents nothing:

```text
justz check: 2 errors, 0 warnings (3 public recipes checked, rich)

  error   just lint: no [doc]  [doc-missing]
          fix: add [doc('one-line description')] above the recipe
  error   just lint: missing from the registry  [registry-missing]
          fix: add it to commands.json (or regenerate the overlay with: justz generate)
```

`justz` never edits your justfile and never runs a recipe for you: you keep typing `just`.
How its tools fit with `just-lsp`, `just-mcp` and others: [Ecosystem](ecosystem.md).

## When plain just is enough

- **The listing fits on one screen,** and each command needs no more than a line of description.
- **Nobody relies on the docs in CI,** and no agent reads the commands.

For such a project, the `native` variant keeps everything in the justfile, and `justz check` still works there when you want it: [Variants](variants.md).

## What it costs

| Cost | How large |
| --- | --- |
| One more tool to install | `make` comes with most Unix systems; `just` does not. It is one binary from a package manager: [Installation](installation.md) |
| A second runner can drift | A justfile next to a Makefile or a Taskfile that define the same commands needs both kept in step. Wrap the existing tool instead of copying it |
| `justz` is optional, and a second binary | Contributors without it still get `just --list`. The checks and the richer help need it on the machines that run them |
| A registry is one more file | The `rich` variant keeps details, examples and tags in `commands.json`, and `justz check` keeps it in step with the justfile |

## Where to go next

| You want to | Read |
| --- | --- |
| Try it on a project | [Getting started](getting-started.md) |
| Let an agent write the justfile | The `justfile-authoring` skill: [For agents](for-agents.md) |
| Choose where the documentation lives | [Variants](variants.md) |
| See how `justz` fits with other `just` tools | [Ecosystem](ecosystem.md) |
