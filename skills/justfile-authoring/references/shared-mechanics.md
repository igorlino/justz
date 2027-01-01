# Shared mechanics

Applies to both variants.
Read after `references/choosing-a-variant.md` and alongside the chosen variant's reference.

## Choosing how to group

Grouping is a means: a reader should find a command on the first screen, and nobody's command should break.
Read four signals in step 1, and print them in the assessment:

| Signal | How to read it |
| --- | --- |
| How many public root recipes there are | `just --dump`, or `justz assess` |
| Whether the justfile already has modules or `[group]`s | `mod` lines and `[group('…')]` attributes |
| Whether something calls a recipe by name | Search CI workflows, hooks (`.pre-commit-config.yaml`, `.husky/`), scripts, `package.json`, a Makefile and the docs for `just <name>` |
| Whether names carry a prefix | Families such as `android_build`, `android_run`, `android_test` |

Then propose one of these as the default, with the reason in one line:

| Situation | Default | Why |
| --- | --- | --- |
| About ten public recipes or fewer | No groups: every recipe in Core | The summary fits one screen; a group would only add a word to remember |
| A new justfile, or recipes that nothing calls by name yet | Modules, `just <ns> <cmd>`, the layout `justz init` writes | Each group gets its own file, its own listing and its own names; nothing breaks |
| A flat justfile whose names are called, with a short list (about 20 root recipes or fewer) and clear group names such as `test`, `release`, `docs` | `[group]` headings: a `[group]` on each recipe, nothing else; the default | Names stay, `just --list` and `justz help` both show the groups, and the registry does not change |
| A flat justfile whose names are called, whose summary runs past one screen or whose group names say little (`misc`, `fix`) | In `rich`, a root group per `[group]`, with a label; in `native`, `[group]` headings | Names stay, and each group gets a label, one line in the summary and a view of its own (`references/variant-rich.md`) |
| A justfile that already has modules | Keep them; group its flat recipes as above | A module is already a group and a name |

The three middle rows keep the justfile flat: no recipe moves, so every caller, alias and habit keeps working, and the plain `just --list` shows the same groups.

### When to offer modules as well

Modules are the more powerful shape: a real namespace (two groups can each have a `test`), one file per group, settings per group (`working-directory`, a shell, exported variables), and a `just <ns>` listing that works without `justz`.
For a flat justfile they cost renames, so they are never the default there, but offer them as the alternative, in the same question, when the content of the justfile points to them:

| Signal in the justfile | Example |
| --- | --- |
| Families of prefixed names | `android_build`, `android_run`, `android_test` would read `just android build` |
| A group of more than about ten recipes | 15 recipes in `[group('android')]` |
| Recipes of one group that share a setting or a directory | Each one starts with `cd frontend &&`, or exports the same variables |
| A name that two groups would each want | A `test` for the backend and another for the frontend |

Offer it with its cost written out: the list of renames (`android_build` becomes `android build`), and every caller that would change, file by file (CI workflows, hooks, scripts, docs).
Show the caller edits in the plan of edits if the user chooses it.
An alias can keep an old name working (`alias android_build := android::build`), but `just` 1.37.0 rejects an alias to a recipe in a module, so check the version the project needs before you propose one.

Mixing is fine: modules for families of commands, Core for the daily ones, `[group]` headings or root groups for flat recipes that must keep their names.
Root groups exist only in `rich` (0.12.0 or newer).

## Namespace submodules (`mod`)

Use `just`'s native `mod` system: one `.just` file per namespace under a `just/` directory, linked from the root justfile.
This gives each group its own file, clean `just <ns> <cmd>` invocation, and avoids monolithic `case` dispatchers.

**Root justfile — link each module:**

```just
import 'just/preamble.just'     # shared settings, see below

mod trading  'just/trading.just'
mod strategy 'just/strategy.just'
mod quality  'just/quality.just'
```

**Submodule file — `just/<ns>.just`:**

```just
import 'preamble.just'          # the settings every file shares (see below)
set working-directory := '..'

py := ".venv/bin/python"

_default:
    # the `rich` variant: @justz help <ns>
    # the `native` variant: @just --unsorted --list <ns>

subcommand-a *args:
    {{py}} -m some.module "$@"
```

Key rules:

- `set working-directory := '..'` makes paths relative to the repo root, not the `just/` dir.
- Settings are shared by `import`, not repeated.
  A module does not inherit the root's settings, so without the import it runs its recipes with `sh -cu` and no `pipefail`.
  Put `set shell := ["bash", "-eu", "-o", "pipefail", "-c"]` and `set positional-arguments` in `just/preamble.just`, and `import 'just/preamble.just'` in the root and `import 'preamble.just'` in each module (`justz init` writes both imports; the module's `working-directory` line is yours to add).
  A `set` line in an imported file applies to the importing file and to every module that imports it; verified on `just` 1.59.0.
  Two things cannot be shared: `set working-directory` (the root runs in the project directory and a module in the directory of its file, so a relative value fits only one) and `_default` (an imported one collides with the module's own).
  `justz lint` reports a module that sets no shell (`module-shell-unset`).
- A `_default` recipe, **first in the file and private**, makes `just <ns>` list instead of running the module's first recipe.
  See the variant reference for its body.
- The `rich` variant only: add the namespace as a group in `commands.json` (and to a tier's `groups` array if the registry uses tiers), then run `justz fmt`.

**Recipe argument shape** — decide this before writing the `args` rows, because the wrong shape cannot be fixed by documentation afterwards:

| Input | Shape |
| --- | --- |
| The primary, repeatable, or wrapped-tool-native input (paths, files, a target) | Positional variadic — `*paths` |
| A modifier, a boolean, anything optional | A named flag the recipe parses — `--force`, `--filter until=…` |
| Something whose value is an enum with exactly one member today | **Nothing.** Drop it; a knob with one legal value is noise |

Two hard rules:

- **Never put a positional parameter in front of a variadic.**
  The positional eats the first forwarded token, so `just <ns> run -- --resume` becomes impossible without first typing the positional's only sensible value.
  Once a recipe has a variadic, every *other* input has to be a flag or an environment variable.

- **A recipe that wraps a single command must not consume the wrapped tool's flags.**
  Detect and forward instead, so the tool keeps its own flag namespace:

  ```just
  prune *flags:
      #!/usr/bin/env bash
      set -euo pipefail
      for f in "$@"; do
          case "$f" in --force|-f) exec sometool prune "$@" ;; esac
      done
      exec sometool prune --dry-run "$@"
  ```

  A recipe that terminates (it is not a thin wrapper) may consume its own flags.

**`set positional-arguments`** — add it to any module whose recipes parse or forward arguments, and iterate `"$@"` rather than `{{ var }}`:

```just
set positional-arguments

run *paths:
    #!/usr/bin/env bash
    set -euo pipefail
    for p in "$@"; do echo "got <$p>"; done
```

Interpolating a variadic re-splits it on whitespace, so `{{ paths }}` shreds any argument containing a space — `just m naive "a dir with spaces"` arrives as four separate tokens.
Iterating `"$@"` preserves exactly what the caller quoted.
Verified on just 1.58.0 and 1.59.0, including inside a `mod` submodule and on `[no-cd]` recipes.
Three details that matter:

- `{{ var }}` interpolation keeps working; this only *adds* `"$@"`.
- **`"$@"` is every recipe argument, not just the variadic.**
  A recipe declared `deploy env *rest:` sees `$1` as `env`, so `shift` past the named parameters before iterating, or you will treat them as forwarded input.
- It is module-scoped, so adding it affects every recipe in that file.
- **Not with a `windows-shell` of PowerShell or `cmd`.**
  `"$@"` is a POSIX shell word, so a justfile that sets `set windows-shell := ["powershell.exe", …]` and forwards with `"$@"` breaks every forwarding recipe on Windows.
  Before you add `set positional-arguments` to an existing justfile, look for `windows-shell` and `[windows]` recipes.
  If there are any, leave the forwarding recipes as they are, or move their bodies to a `#!/usr/bin/env bash` recipe or a script, and say so.
  A recipe left with `{{ args }}` silences `variadic-interpolation` with `[metadata('justz-ignore', 'variadic-interpolation')]` and a comment saying why (0.12.0 or newer).

**`mod` behaviour that will surprise you** (verified on just 1.58.0; `justfile_directory()`, `source_directory()` and `[no-cd]` re-checked on 1.59.0):

| Expression | Inside a `mod` submodule |
| --- | --- |
| `justfile_directory()` | Returns the **root** justfile's directory, not the submodule's — use it to build repo-root paths |
| `source_directory()` | Returns the submodule's own directory (`just/`) |
| `set working-directory := '..'` | Resolved relative to `source_directory()`, so `..` is the repo root |
| `[no-cd]` on a recipe | Overrides the above and runs in the user's current directory — required for recipes that act on wherever the user happens to be |
| `just FOO=bar <ns> <cmd>` | **Does not work.** Module variables cannot be set from the CLI: 1.58.0 ignored it and exited 0, 1.59.0 fails with an error. Anything a caller must override has to be an environment variable |

## Recipe bodies belong in `scripts/<ns>/`

A justfile is a dispatch table, not a place to store shell.
Inline bodies cannot be syntax-checked, linted, unit-tested, or run without `just`, and they hide quoting bugs until the recipe is first invoked.

**Extract** when a body has a `#!/usr/bin/env bash` shebang, shell control flow, more than one statement, or non-trivial quoting.
**Keep inline** when it is a single tool invocation — `npm run build`, `{{py}} -m pytest "$@"`.

In a justfile you write, extract by default.
In a justfile that exists and works, moving its bodies is a large diff that the maintainers did not ask for and must review line by line.
There, propose it as a row of the plan of edits, with the recipes it would touch, and default to extracting only the bodies you change anyway, such as a bug fix.

```just
set positional-arguments
sh := justfile_directory() / "scripts/deploy"

staging *ARGS:
    @{{ sh }}/staging.sh "$@"
```

Each extracted script then stands on its own:

```bash
bash -n scripts/deploy/staging.sh           # parses
shellcheck scripts/deploy/staging.sh        # lints
scripts/deploy/staging.sh --help            # runs without just
```

"Lint the scripts" below has the commands for all of them.

When moving existing scripts, use `git mv` to preserve history and grep for references first — shell files are routinely pinned by paths outside the repo's control (`.envrc`, CI config, editor tasks, other scripts).
Sourced-only helpers stay non-executable; prefix them with `_` so they do not read as commands.

Derive `$ROOT` inside each script from its own `BASH_SOURCE`, never from the caller's working directory — `[no-cd]` recipes deliberately run elsewhere.
Once three or more scripts share a preamble, factor it into a single `scripts/lib/bootstrap.sh` that they all source.

## Lint the scripts

Extracted scripts are code that nothing checks until a recipe runs them.
Check all of them with two commands, from the repository root:

```bash
git ls-files -z '*.sh' | xargs -0 -r -n1 bash -n # every tracked script parses
git ls-files -z '*.sh' | xargs -0 -r shellcheck  # every tracked script lints
```

Tested with ShellCheck 0.12.0 and bash 5.3.
Each part of those lines is there for a reason:

| Do not write | Because |
| --- | --- |
| `bash -n scripts/**/*.sh` | `bash -n` reads one script; the other paths become its arguments. A broken second file passes with exit code 0 |
| `scripts/**/*.sh` as the file list | bash expands `**` like `*` unless `globstar` is on, so a script two levels down is skipped, and so is one outside `scripts/`, such as a test. zsh expands it fully, so the result depends on the shell. `git ls-files` gives the same list everywhere; it lists tracked files, so a new script counts from `git add` |
| `xargs -0` without `-r` | With no tracked script, GNU `xargs` still runs the command once, and `shellcheck` with no file is an error. That is the state of a new project on Linux before the first `git add`. The `xargs` of macOS takes `-r` and needs none |
| `shellcheck -S warning` | It hides the notes, and the notes are the common mistakes of a recipe script: an unquoted variable (SC2086), a variable in a `printf` format (SC2059). Without `-S`, every finding fails the run |
| One `shellcheck` call for each file, when the scripts source a shared library | A variable that one file sets and another reads is then reported as unused or unassigned. One call with all the files reads them together |

Make the lint a guard, not a step you ran once:

- Put the lint in a recipe and make it a step of `check` and `ci`, next to the documentation check.
- Let the recipe fail when `shellcheck` is not installed, with the install hint.
  A lint that skips itself passes on the machine that needs it most.
- Add `shellcheck` to `doctor` as a required tool.
- Keep the policy in a `.shellcheckrc` at the repository root: a rule that is noise for the whole repository is disabled there, with its reason in a comment.
  One justified case gets `# shellcheck disable=SCxxxx` on the line above it, with the reason.
  Never disable a rule to make the run pass.
- When CI and the developers can have different ShellCheck versions, name the version the project tested: a newer release adds checks, so the same script passes on one machine and fails on the other.
- See it fail once: add an unquoted `$1` to a script, confirm that the recipe exits 1 and names SC2086, and remove it.

```just
[doc('Run ShellCheck on every shell script git tracks')]
[group('check')]
sh-lint:
    @command -v shellcheck >/dev/null || { echo "shellcheck not found: install it, see https://github.com/koalaman/shellcheck#installing" >&2; exit 1; }
    git ls-files -z '*.sh' | xargs -0 -r shellcheck
```

In a justfile you write, add the lint with the scripts you extract.
In a justfile that exists, it is a proposal (`references/proposing-recipes.md`): the first run can report many findings in scripts the maintainers did not ask you to change.
Report the count for each rule, and fix only what the user approves.

## The `doctor` recipe

Add a `doctor` recipe that checks every tool a contributor needs.
Its body goes in `scripts/core/doctor.sh`, per "Recipe bodies belong in `scripts/<ns>/`" above.
Include `justz` in a `rich` repo, since `help`, `check` and the shims need it (it needs only `just` itself); derive everything else from the project rather than hardcoding a generic list.

```just
doctor:
    @{{ sh }}/doctor.sh
```

Not every tool reports its version through `--version`: `kubectl`, `kustomize` and `go` use a subcommand, and guessing wrong prints an error message into the version column instead of a version.
Take the version arguments per tool.
Not every tool prints its version on the first line either: `shellcheck --version` starts with its name, so take the first line that has a digit.
`awk` reads all of the output: `grep -m1` or `head -1` in a pipe stops early, which ShellCheck reports under `pipefail` (SC2337).

```bash
check() {   # check <tool> <install-hint> [version-args...]
    local tool="$1" hint="$2"; shift 2
    if command -v "$tool" &>/dev/null; then
        printf "  ✅  %-12s %s\n" "$tool" "$("$tool" "${@:---version}" 2>&1 | awk '!seen && /[0-9]/ { print; seen = 1 }')"
    else
        printf "  ❌  %-12s not found — %s\n" "$tool" "$hint"
        ok=0
    fi
}

check justz   "brew install igorlino/tap/justz"
check kubectl "https://kubernetes.io/docs/tasks/tools/" version --client
```

Check more than binaries: a missing `.env`, an uninitialised direnv, or an absent config file strands a new contributor just as effectively.
Separate required tools from optional ones so an optional gap does not fail the run.

Document `doctor` the same way as every other recipe: a `[doc]`/`[group]` pair, and also a `commands.json` entry in the `rich` variant.

`justz` is a hard dependency of a `rich` repo's `help` and `check` recipes.
Put the check in the scaffolded `doctor` script itself — a dependency that was only a prose checklist item was never added in the one repo we can audit.
`justz doctor` and `justz shim doctor` check `just` and the shims.

## Update developer workflow docs

Search the repository for any documentation or agent instructions that still reference raw tool commands (e.g. `make build`, `python -m pytest`, `npm run`, `cargo test`) and replace them with their `just` equivalents.
Common locations:

- `README.md`
- `AGENTS.md` (or equivalent agent instructions file)
- Any skill checklists under `.agents/skills/*/SKILL.md`

Then add a concise `## Running Tasks (just)` contract to `AGENTS.md`:

- **Discover from the CLI, never from `scripts/*/*.sh`**: `just` (summary), `just <ns>` (a namespace), and `justz help [group] <cmd>` (`rich`) or `just --explain <ns>::<cmd>` (`native`).
- **Pass flags directly, without `--`**: `just <ns> <cmd> -f val`.
- **Single-quote free-text arguments** containing `!`, `$`, `*` or spaces, so interactive Zsh history expansion and globbing never fail.

Read the repository's rules for AI-generated contributions too: an `AI_POLICY.md`, the pull request template, `CONTRIBUTING`.
When they forbid such a change or set conditions on it (an approved issue first, a disclosure in the pull request), name them in the report: the user decides whether and how to submit the change.

## Avoid these mistakes

### Arguments and examples

- Do not declare a positional parameter ahead of a variadic; it swallows the first forwarded argument.
  Make it a flag.
- Do not author flags without short single-letter aliases (`-x, --long`) unless the flag name is already two letters (`--id`, `--ci`, `--ui`) or there is a collision.
  Ask before aliasing a two-letter parameter.
- Do not use long flags in examples when short aliases exist.
- Do not write redundant examples: a bare command, or a single boolean flag the argument rows already show.
  `justz check` reports both.
  An example that sets an environment variable (`NAME=value just ...` or `env NAME=value just ...`) is exempt, since the rows do not show the environment.
- When an `args` entry takes a bounded set of values, declare `"values": [...]` (it drives shell completion and renders as `(a|b|c)`) and show it in at least one group example.
- Do not interpolate a variadic (`for x in {{ args }}`) when the recipe parses or forwards it.
  Use `set positional-arguments` and iterate `"$@"`.
- Do not let a recipe consume the flags of a single tool it wraps.
  Detect and forward them so the tool keeps its own flag namespace.

### Recipes and modules

- Do not create a public `default` recipe: it appears as a row in every listing.
  Use `_default`, first in the file.
- Do not leave multi-line shell in a recipe body.
  Extract it to `scripts/<ns>/<cmd>.sh` so it can be parsed, linted and run without `just`.
- Do not leave an orphaned indented block after a `#!/usr/bin/env bash` recipe: `just` silently absorbs it into the preceding recipe.
  Cross-check `just --list`.
- Do not leave a module that has line-by-line recipes without a `set shell`: it runs them with `sh -cu` and no `pipefail`, whatever the root chose.
  Import the shared settings file (`justz init` writes `just/preamble.just`) or set the shell in the module.
