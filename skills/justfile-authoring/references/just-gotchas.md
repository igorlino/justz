# `just` gotchas that break discoverability

This skill does not teach `just` syntax: run `just --man` or read the manual.
These are the traps that break listings, arguments and modules, each **verified on `just` 1.59.0** unless marked *(manual)*.
Re-check them against `just --version` before relying on one.

## Listings and documentation

- **A comment block above a recipe shows only its last line in `just --list`.**
  Use `[doc('…')]` for the text you want shown.
  `justz check` reports this as `doc-multiline-comment` *(manual, reported by `justz check`)*.
- **`--list` shows only the whole `[doc]` or nothing.**
  A multi-line `[doc]` prints its block above the recipe and drops the inline description.
  Keep `[doc]` one line and put long prose elsewhere (`references/variant-native.md`, section 5).
- **Private is not protected.**
  `[private]` and a leading underscore hide a recipe from `just --list` and `--summary` only.
  `just p` and `just _q` still run.
- **`--include-private` lists what is private** (1.60.0 or newer).
  `just --list --include-private`, or `JUST_INCLUDE_PRIVATE=true` in the environment, shows the private recipes in `--list` and `--summary`.
  The JSON dump is the same with and without it, so what `justz` prints does not change.
- **A leading underscore does not hide a module.**
  `mod _int` still lists as `_int ...`.
  `[private]` above `mod pm` hides it, and `just pm y` still runs.
- **`--list` shows a module as `name ...`.**
  Use `just --list name` or `just --list --list-submodules` to see its recipes.
  A module with no `_default` runs its first recipe when called bare, so give each module a private `_default` that runs `justz help <module>`.
  `justz lint` reports a module whose first recipe is not `default` or `_default` (`module-dispatcher-missing`).
  Do not write `just --list --justfile {{ justfile() }}` there: inside a module `justfile()` and `justfile_directory()` are the root's, so the module lists the root recipes (`module-dispatcher-lists-root`).
- **A public `default` recipe appears as a row.**
  Use `_default`, first in the file.
- **Flag order:** `just --unsorted --list <ns>` works; `just --list --unsorted <ns>` fails because `<ns>` is parsed as a recipe argument.
- **A comment inside parentheses is lost by the formatter.**
  `just` 1.60.0 reads a comment between the `(` and `)` of a parameter default; 1.59.0 rejects it as a syntax error.
  `just --dump` prints the justfile without that comment, and `just --fmt` refuses the file with `formatting would drop comment`.
  Keep a comment on its own line, above the recipe.

## Arguments

- **Interpolating a variadic splits on whitespace.**
  `{{ args }}` shreds an argument that contains a space.
  Use `set positional-arguments` and `"$@"`, which keeps each argument one word (`[positional-arguments]` does the same for one recipe).
- **Required and optional variadics.**
  `+files` with no argument fails with `got 0 positional arguments but takes at least 1`; `*flags` accepts none.
  With `name="w" *rest`, `just c n x y` gives `name=n` and `rest="x y"`.
- **Never put a positional ahead of a variadic** in a wrapper; it swallows the first forwarded token.
  Make it a flag.
- **`[arg('n', long='num')]`** makes `just al --num 5` work and lists the recipe as `al [OPTIONS]`.
  It is recent: set `set minimum-version` if the repo must support older `just`.
- **`just` forwards `--` to the recipe.**
  `just r -- --group 3` gives the recipe `"$@"` as `-- --group 3`.
  A wrapped parser then reads `--group` as a positional: argparse fails with `unrecognized arguments: -- --group 3`.
  Drop a leading `--` in the recipe, or write the example without it.
- **`--help` after a recipe name is not always help.**
  On 1.60.0, `just <recipe> --help` prints the usage and runs nothing only when the recipe declares an option with `[arg]`.
  A recipe with only positionals or a variadic runs, with `--help` as its argument.
  On 1.59.0 the recipe with an option fails with `recipe 'opt' does not have option '--help'`.
  `just --usage <recipe>` prints the parameters on both versions and runs nothing.
- **`just <module> --help` prints the usage of the module's recipes** on 1.60.0.
  On 1.59.0 it fails with `justfile does not contain recipe 'm --help'`.
- **`just FOO=bar <ns> <cmd>` cannot set a module variable.**
  On 1.59.0 it fails with `variable 'FOO' overridden on the command line but not present in justfile`; 1.58.0 ignored it silently.
  Anything a caller overrides must be an environment variable.

## Modules and settings

- **A module recipe runs with its working directory set to the module's directory.**
  `justfile_directory()` inside a module is still the **project root**, and `source_directory()` is the module's own directory.
  `[no-cd]` runs the recipe where the user is.
- **Settings do not carry into modules.**
  With `set quiet` in the root, `just m up` still echoed its command, because the module had no `set quiet`.
  Put `set shell` and `set positional-arguments` in a shared file and `import` it from the root and each module (`references/shared-mechanics.md`), or repeat them in each module that needs them.
  A module with no `set shell` runs with `sh -cu` and no `pipefail`; `justz lint` reports it as `module-shell-unset`.
- **`mod? maybe`** (optional module) lets a justfile load when the file is missing.
- **`set fallback`**: running `just g` from `m/` found the parent's recipe `g`.
- **`justz` does not read a global fallback justfile.**
  With `JUST_GLOBAL_FALLBACK_JUSTFILE` set (1.60.0 or newer), `just --list` in a directory with no justfile lists the recipes of that file.
  `justz help` and `justz check` report that there is no justfile.
- **Modules parse on every invocation**, even when you run a different recipe.
  Avoid load-time work in them (backticks in assignments, asserts) *(manual)*.
- **A top-level backtick assignment runs on every recipe run, even for recipes that never use the variable.**
  It does not run for `just --list`, and a backtick variable is not allowed in a `set` value.
  Keep slow or failing commands inside a recipe.

## Recipe bodies

- **Each body line runs in its own shell.**
  `cd build` on one line does not reach the next.
  Use a shebang recipe, `[script]`, or one `&&` line *(manual)*.
- **Shebang recipes ignore `set shell`.**
  Add `set -euo pipefail` in the body *(manual)*.
- **`[script("python3")]`** names the interpreter in the attribute and runs the body as one file (`print("script ok")` ran).
- **Interpolation is not quoting.**
  `{{ x }}` pastes text; use `quote()` for values that may contain spaces, or `"$@"` with `set positional-arguments` *(manual)*.
- **An orphaned indented block after a shebang recipe** is absorbed into the preceding recipe.
  Cross-check `just --list` *(manual)*.
- **Prefer `env('NAME', 'default')`** over the older `env_var()` and `env_var_or_default()`; the two-argument form works on 1.59.0.
- **`.env` loading with `set dotenv-load` is global** to every recipe, so keep real credentials out of it and resolve them per recipe (`references/credentials-in-recipes.md`).
- **`[dotenv(path='.env')]` loads a file for one recipe** (1.60.0 or newer).
  1.59.0 does not read a justfile that has it: `unknown attribute 'dotenv'`, for `just` and so for `justz`.

## `.env` files

`just` 1.60.0 reads a `.env` file with a parser of its own.
A file that loaded on 1.59.0 can fail on 1.60.0, or give another value with no error:

| Line of the `.env` file | 1.59.0 | 1.60.0 |
| --- | --- | --- |
| `A=pa$$word` | `pa` | fails: `invalid variable substitution` |
| `A=$(whoami)` | `(whoami)` | fails: `invalid variable substitution` |
| `B=$V_A/x`, after `V_A=one` | `_A/x` | `one/x` |
| `A=${UNSET:-d}`, with `UNSET` not set | empty | `d` |
| A file that starts with a byte order mark | fails | loads |

A `$` that is not a reference needs single quotes around the value, or a backslash before it: both versions load `A='pa$$word'` and `A=pa\$word`.
Both versions fail on an unquoted space, on an unclosed quote and on a backslash that starts no escape, as in `A=C:\Users\me`.
Both load a file with CRLF line endings.

## Verified here

On `just` 1.59.0: private recipes and modules, variadic argument behaviour, `[arg]` with `long=`, `[script]`, `[no-cd]`, `mod?`, module working directory and `justfile_directory()`/`source_directory()`, settings not inheriting into a module, `set fallback`, `just --dump --dump-format json`, `--groups`, `--summary`, `--show`, `--fmt --check`, the command-line override of a module variable, `--` forwarded to a recipe, and top-level backtick evaluation.

On `just` 1.60.0, with the same result: every item of that list.
The bullets that name 1.60.0 were run on both versions.
