# Verifying without running the project

Verifying a justfile's documentation is reading, and reading must not run the project.
A recipe can deploy, delete, spend money or read a credential, and so can a line of the justfile that is not in any recipe.
This page says which commands only inspect, which ones run something, and when each is allowed.

## What `just` runs before any recipe

A backtick assignment (``x := `command` ``) is a command.
`just` runs it whenever it runs a recipe, whether or not the recipe uses the variable.

Tested on `just` 1.59.0 and 1.60.0, with an assignment that leaves a marker file:

| Command | The backtick ran |
| --- | --- |
| `just --list`, `just --summary`, `just --show <recipe>`, `just --dump` | No |
| `just --usage <recipe>` | No |
| `just --dry-run <recipe>` | No |
| `just --dry-run <recipe>`, in a justfile with `set dry-run := "recipes"` (1.60.0 or newer) | Yes |
| `just -c <command>` | Only when the assignment is exported (`export x := …`, or `set export`) |
| Bare `just`, or any recipe, even one that does not use the variable | Yes |
| `just --evaluate` | Yes |

Older versions of `just` are not tested, and neither is a `dotenv-command` setting: treat both as "it runs".

Other task runners have the same trap.
`make -n` prints the commands of a target without running them, but `make` still expands every `$(shell …)` of the Makefile to read it, and runs the recipes of targets that remake an included file.
Read a Makefile as text; treat `make -n` and `make -p` as execution.

## Three classes of command

| Class | Commands | When |
| --- | --- | --- |
| Inspection | `just --list`, `just --summary`, `just --show`, `just --dump`; `justz help`, `justz check`, `justz lint`, `justz fmt --check`, `justz assess` | Always. `justz` reads the justfile through `just --dump` and runs no recipe |
| Dispatch | Bare `just`, `just <ns>`, `just help`, `just check` | Only after the checks below, or with the user's yes |
| Execution | Any other recipe, an example, `just --dry-run`, `just --evaluate`, the project's test suite | Only with the user's yes, and after reading the recipe and the script it calls |

Before a dispatch command, read the whole justfile and every file it imports or loads as a module, and confirm all of these:

- No backtick assignment, no `shell()` call and no dotenv command at file scope.
- Every module has a `_default` first, so `just <ns>` lists the module and does not run its first recipe.
- The recipe the command runs only lists or checks: its body calls `just --list`, `justz help` or `justz check`, and has no dependency that does more.

In a project you scaffolded in this session you wrote those files, so the checks are quick.
In an existing project, when one of them fails, use the inspection command that gives the same answer, or ask.

| Instead of | Use |
| --- | --- |
| Bare `just`, `just <ns>` | `justz help`, `justz help <ns>`, or `just --list`, `just --list <ns>` |
| `just check` in a `rich` project | `justz check` and `justz fmt --check` |
| `just -c pwd`, to find the justfile root | The directory of the `source` field of `just --dump --dump-format json`, or of the `justfile` field of `justz assess --json`. Both follow `just`'s own lookup from a subdirectory |

Two things are never a reason to run a command:

- **A tag.**
  `read-only` is a claim by whoever wrote the registry, and may be one you wrote a minute ago.
- **"It writes nothing in the working tree."**
  A network call or a credential lookup writes nothing.

Ask for the yes once, in the batched question of step 2, and name what you would run.
Approval to add a recipe is not permission to run it.
A tool you fetch to test your own work needs the same yes: pulling a container image or installing a package is network use.

Recommend a yes for the recipes that prove the justfile works and can do no harm, and name each one:

| Recommend running | Do not recommend |
| --- | --- |
| A recipe that needs no network, no port and no credential, and changes no file that git tracks: the unit tests, a lint or format in its check mode, `doctor` | A recipe that downloads, installs, binds a port, starts a server, publishes, deploys, or rewrites files, such as a linter configured to fix |

Check "needs no network" before you claim it: a package manager downloads on its first run (`go test` fetches modules, `npm test` may need `npm ci` first) unless the dependencies are already on the machine, and a linter can be configured to fix files (`fix: true`).
When you cannot tell, do not recommend it.

A justfile whose recipes nobody ran is unproven: say so in the report for every recipe you did not run, and report "works" only for the ones you did.
When the user's prompt said to take the defaults and no question was asked, they never saw that list: stay at inspection.

## What to verify, by variant

Both variants:

```bash
just --list --list-submodules    # the justfile and every module load; no orphaned recipe bodies, no `default` row
git ls-files -z '*.sh' | xargs -0 -n1 bash -n    # every tracked script parses
git ls-files -z '*.sh' | xargs -0 shellcheck     # every tracked script lints, notes included
```

`bash -n` checks one file for each call, and `scripts/**/*.sh` skips files in bash: "Lint the scripts" in `references/shared-mechanics.md` has the reasons.

`rich`:

```bash
justz help                       # the summary
justz help <ns>                  # one group
justz help <ns> <cmd>            # one command
justz check                      # documentation and registry
justz fmt --check                # the registry is in canonical order
justz lint                       # advice on recipes
```

`native`, where `justz` may not be installed:

```bash
just --unsorted --summary        # source order, private recipes absent
just --list <ns>                 # one namespace
just --show <ns>::<recipe>       # the recipe and its doc
```

Then the dispatch commands, when the checks above allow them: bare `just`, `just <ns>`, `just help`, and `just check` in `native`.
From a subdirectory, the same inspection commands must give the same output: `just` finds the justfile by walking up.

Whether a declared option parses (`just <ns> <cmd> --flag`) and an undeclared one is rejected is execution: it runs the recipe.
Compare the example with the recipe's parameters in the dump instead, and run it only with a yes.

`just <recipe> --help` is execution too.
On `just` 1.60.0 it prints the usage and runs nothing only for a recipe that declares an option with `[arg]`.
Every other recipe runs, with `--help` as its argument.
`just --usage <recipe>` prints the parameters of any recipe and runs nothing.

## See the guard fail

A guard nobody has seen fail is a guard nobody can trust.

1. Add a recipe with no doc and, in `rich`, no registry entry.
2. Run `justz check`, or `just check` in `native` under the dispatch rule: it must exit 1 and name the recipe.
3. Remove the recipe and run it again.

Add the recipe at the end of the file and delete those lines to undo it.
Make no backup copy: a copy outside the repository is a file the user did not ask for, and one inside it can be committed.

## The project's tests

A test may pin a label or a `desc`, so the suite is worth running after a change of wording.
It is execution: search the tests for `commands.json`, `just --list` and `justz help` to see what they assert, and run them with the user's yes.
