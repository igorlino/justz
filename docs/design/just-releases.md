# Releases of `just`

What each release of `just` changed for `justz` and its skills: what was compared, what was found, and what was done about it.
Read the latest entry and the watch list before you check the next release.

CI installs the version that `just-version` names in `.github/workflows/ci.yml`.
A new `just` reaches CI in the pull request that raises that version and adds an entry here.

The `release-report` workflow comments on that pull request with the breaking and security lines of the release notes, and with the output of the comparison below.
It also names license files that changed between the two tags, and the lines of this repository that point to an issue or a pull request of `just`.

## How to check a release

1. Run the comparison, on Linux or macOS:

   ```bash
   just just-compare <old> <new>
   ```

   [`scripts/just-compare.sh`](../../scripts/just-compare.sh) downloads both releases and checks them against their checksums.
   It prints `same` or `DIFF` for the help text and the completions of `just`, for its dumps and listings of every justfile here, for what `justz` prints on each fixture project, and for the probes of what the `justfile-authoring` skill states.
   It ends with the unit tests on the new release.
   A `DIFF` is not a failure: read each one.

2. Read what the comparison cannot see: new syntax, new settings and new flags.

   ```bash
   gh release view <new> --repo casey/just
   ```

   The README of `just` marks each feature with the version that added it, so compare the README of the two tags as well.

3. Try each new piece of syntax in a small justfile, through `justz check`, `justz help` and `justz lint`.
   `justz` reads `just --dump --dump-format json`, so a new attribute or setting usually passes through.

4. Sort each finding:

   | Finding | Where it goes |
   | --- | --- |
   | It breaks `justz`, or changes what `justz` prints | A fix with a test, and `CHANGELOG.md` |
   | It changes what a skill states | The reference that owns the statement, a probe in the script, and `CHANGELOG.md` |
   | A feature needs this version | [installation.md](../installation.md), when `justz` itself needs it |
   | Nothing changes | The entry here, so that nobody checks it again |

5. Raise `just-version` in `.github/workflows/ci.yml` in the same pull request, and wait for its CI: the script does not run on Windows.

6. Add the entry here, above the older ones, and update the watch list.

## Watch list

Changes that are merged in `just` and not released, or not stable yet.

| Change | Why it matters here | State |
| --- | --- | --- |
| Inline modules ([#3818](https://github.com/casey/just/pull/3818), [#3819](https://github.com/casey/just/pull/3819)) | `justz check` reads the text of a module from the file its `source` field names, and `justz lint` has rules for each module. A module with no file of its own is not tested | Merged 2026-12-22, not released |
| `script_interpreter` in the JSON dump ([#3815](https://github.com/casey/just/pull/3815)) | A new field of a recipe. `justz` ignores the fields it does not know | Merged 2026-12-22, not released |
| Glob imports, `import glob 'parts/*.just'` | `justz check` and `justz help` read a justfile that uses one. The skill does not recommend them while they need `set unstable` | Unstable in 1.60.0 |

## 1.60.0

Released 2026-12-20, compared with 1.59.0 on 2026-12-23.

| Where | How | Result |
| --- | --- | --- |
| Linux x86_64 | `scripts/just-compare.sh 1.59.0 1.60.0` | 152 comparisons, 27 differences, unit tests pass |
| Linux, macOS and Windows | `just ci` in CI, on `main` at `05967fc`, with `just` 1.60.0 | Pass |

Nothing breaks `justz`, and no Go code changed.
The `justfile-authoring` skill changed: `references/just-gotchas.md` and `references/verification.md`.

### What differed

| Change in `just` | Effect here | Done |
| --- | --- | --- |
| The JSON dump has a new setting, `dry_run` | It is the only difference in the dump of every justfile here. `justz` ignores it | Nothing |
| `just --dump` and `just --show` keep a trailing comment on a recipe line and on an attribute line | `justz check` reads that text for `doc-multiline-comment`. Its findings are the same on both versions, and a trailing comment does not become the `doc` of a recipe | Nothing |
| `just <recipe> --help` prints the usage of a recipe that declares an `[arg]` option. It was an error | A recipe with only positionals or a variadic still runs, with `--help` as its argument. An agent that tries `--help` to learn about a recipe can run it | Both references, which point to `just --usage <recipe>` |
| `just <module> --help` prints the usage of the module's recipes. It was an error | None for `justz`. A shim passes it to `just` | `just-gotchas.md` |
| A `.env` file is read by a new parser | Some lines that loaded now fail, and `$NAME` with an underscore in the name gives another value: 1.59.0 cut the name at the underscore | The `.env` table of `just-gotchas.md` |
| `just --help` lists three new flags: `--global-fallback-justfile`, `--include-private`, `--fmt-files` | See the next table | |

### New features tried

| Feature | With `justz` | Done |
| --- | --- | --- |
| `[dotenv(path='.env')]` on a recipe | `check`, `help`, `lint` and `generate` read the justfile. 1.59.0 does not: `unknown attribute` | `just-gotchas.md` |
| `set dry-run := "recipes"` | With it, `just --dry-run <recipe>` runs the backticks | The table of `verification.md`, which already counts `--dry-run` as execution |
| A comment inside the parentheses of a parameter default | `check` reads the justfile. `just --dump` drops the comment, and `just --fmt` refuses the file | `just-gotchas.md` |
| `import glob`, with `set unstable` | `check` and `help` read the justfile | The watch list |
| `--include-private` and `JUST_INCLUDE_PRIVATE=true` | The JSON dump is the same, so `help` and `check` print the same. `just --list` and `just --summary` show the private recipes | `just-gotchas.md` |
| `JUST_GLOBAL_FALLBACK_JUSTFILE` | In a directory with no justfile, `just --list` lists the recipes of that file, and `justz help` and `justz check` report no justfile. `justz` passes `--justfile` to `just`, which then ignores the variable | `just-gotchas.md`. No change to `justz`: the variable is an opt-in of one user, not a part of a project |
| `--fmt-files`, and the changes to `[cache]` | Not tried: `justz` uses neither | |

### The same on both versions

- The completion scripts of `just` for bash, zsh, fish, PowerShell, elvish and nushell.
- `--list`, `--summary` and the text of `--dump` for every justfile here.
- `justz check --json`, `justz lint --json`, `justz help` and `justz help --expanded` on every fixture project and on this repository.
- The error texts that `justz` matches (`unknown attribute`, `unknown setting`) and the ones the skill quotes.
- Which commands run a top-level backtick, with and without `set lazy`: the table of `verification.md`.
- Every item under "Verified here" in `just-gotchas.md`.
- `check`, `lint`, `just --list` and `justz help` on what `justz init` writes for `rich` and for `native`, run by hand.

### Not done

- The regression set of [trials.md](trials.md) was not rerun: the dump has one new field, which `justz` does not read.
- The probes ran on Linux only.
  Windows and macOS have the result of `just ci`.

### Found on the way

- `references/credentials-in-recipes.md` listed `just --dump` among the commands that run a top-level backtick.
  The probes show that it does not run one, on 1.59.0 and on 1.60.0, with and without `set lazy`, and `verification.md` says the same.
  The table of that page is corrected.
- `just --fmt --check` reports a difference on what `justz init` writes, on both versions.
