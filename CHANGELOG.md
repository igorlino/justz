# Changelog

What changed in each release of `justz`, for people who use it.
The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).
Each release on the [releases page](https://github.com/igorlino/justz/releases) lists every commit.

## Unreleased

## 0.15.1 - 2027-01-01

### Changed

- In a command of the help, an operator (`&&`, `||`, `|`, `;`) has no color and a `NAME=value` before the command is magenta.
  Both were green like the command, so two commands on one line looked like one.

## 0.15.0 - 2027-01-01

### Added

- `justz init --registry <path>` puts the registry in `just/commands.json` or `.<name>/config/commands.json`, for a project whose `config/` belongs to something else.
  Any path that `justz` would not find is a usage error.
  See [where `init` puts the registry](docs/commands.md#where-init-puts-the-registry).
- `justz init` writes a note that names the flag when `config/` exists and holds other files.

### Changed

- `justz init` refuses to write when the directory holds another registry that `justz` reads before the new one.

### Fixed

- `justz generate` writes `os` for a recipe with an OS attribute, such as `[unix]` or `[windows]`.
  `justz check` reported `registry-os` on the file that `justz generate` had just written, and `--strict` failed on it.
- `justz assess` no longer advises a project with only a personal `.just-local-rich.json` to run `justz help` in its default recipe: that justfile must work with `just` alone.
- The `justfile-authoring` skill's `doctor` script shows the version of ShellCheck, not its name: it takes the first line of the version output that has a digit.
- The `justfile-authoring` skill gives the page with the CI job as a full link, and asks before it reads it over the network.
- The `justfile-authoring` skill's lint of the shell scripts passes `-r` to `xargs`, so it does not fail on Linux when git tracks no script yet.

## 0.14.2 - 2026-12-31

### Added

- `winget install igorlino.justz` installs `justz` on Windows, with `just` as a dependency.
  See [Installation](docs/installation.md#install-justz).

### Changed

- The cleaning of text for the terminal and the colors of a command line come from the module [`termtext`](https://github.com/igorlino/termtext), which holds what was the package `internal/textsafe`.
  In an example of `justz help`, a `<placeholder>` inside a word, as in `--out=<dir>`, is yellow now, and a word after a `--` that stands alone is no flag.
- The completion no longer offers a value with a `~`, or with `=` at its start: a shell expands both.

### Security

- A row of variation selectors, which can carry hidden text, and the interlinear annotation characters are replaced like the other characters that a terminal must not get.

## 0.14.1 - 2026-12-31

### Fixed

- Registry discovery treats the project directory literally when its name contains glob characters such as brackets.
  Commands including `justz fmt` no longer select a similarly named neighboring project.

## 0.14.0 - 2026-12-29

### Added

- A registry can name other registries in `imports`, for the recipes that the justfile takes from another file with `import`.
  The help, `jz`, a shim and completion use the file and its imports as one registry.
  `justz check` reports nothing about an imported entry, and `justz fmt` writes only the file itself.
  See [Document recipes that the justfile imports](docs/registry.md#document-recipes-that-the-justfile-imports).
- A shim and `jz` run the recipe `help` for `--help` and `-h`, and the recipe `version` for `--version` and `-V`, when the justfile has one.
  The recipe can be private.
  Without it the flag goes to `just`, as before.

### Changed

- A shim and `jz` in a project with a registry answer a first word that is no command with exit code `2` and the nearest command.
  Before, the word went to `just`, which printed its own error with exit code `1`.
  A recipe, an alias, a module, a variable override and a path still go to `just`.

## 0.13.0 - 2026-12-23

### Added

- A [code signing policy](docs/code-signing.md) and a signing step in the release workflow, so `justz.exe` in the Windows archives can be signed by SignPath Foundation.
  Windows Smart App Control blocks the unsigned binary; the [FAQ](docs/faq.md#windows-blocks-justzexe) says what to do until releases are signed.

### Changed

- The `justfile-authoring` skill covers `just` 1.60.0.
  `just <recipe> --help` prints the usage only for a recipe that declares an `[arg]` option, and runs any other recipe with `--help` as its argument, so the skill points to `just --usage <recipe>`.
  The skill lists the `.env` lines that load differently under the new parser of `just`.
  It adds `[dotenv(path=…)]`, `--include-private`, the global fallback justfile and comments inside parentheses.
  It says that `set dry-run := "recipes"` makes `just --dry-run` run the backticks.
  `justz` itself needs no change for `just` 1.60.0.

### Fixed

- The `justfile-authoring` skill checks every shell script, and its commands for that were wrong.
  `bash -n scripts/**/*.sh` parsed the first file only, the glob skipped nested scripts in bash, and `shellcheck -S warning` hid the notes, such as an unquoted variable.
  It now lists the scripts with `git ls-files`, lets every finding fail, and makes the lint a step of `check` and `ci` that fails when ShellCheck is missing, with the policy in `.shellcheckrc`.
  In an existing justfile the lint is a proposal, with the count of findings.

- The `justfile-authoring` skill's credentials reference works with any secret store and no longer teaches the 1Password CLI itself: for that it points to the `biometric-1password` skill, with its install command.
  It also corrects what it taught.
  `just --list` does not run a top-level backtick; any recipe does, including one that never uses the value, and `set lazy` (just 1.48.0 or newer) limits that.
  Its "hidden" `curl -H "Authorization: $(cat)"` put the token on the command line; it now uses `curl -H @-`.
  The recipe examples check the exit code and an empty value, skip the store when the variable is already set, and no longer wrap `op run` around `bash -c`.
  A code block that never closed made the end of the file render as code.

- The fix printed for a recipe missing from the documentation (`registry-missing`) now fits the project: "add it to commands.json" with a registry, "regenerate the overlay with: justz generate" with a local overlay.
  Before, both were printed in every project.

## 0.12.0 - 2026-12-04

### Added

- Root groups: a group of the registry with `"root": true` holds root recipes that the justfile groups with `[group('<key>')]`.
  It has a label, shows as one line in the summary and has its own view, like a module, but its commands run by their own name, `just coverage`.
  A flat justfile can be grouped in the help without renaming its recipes.
  `justz check` keeps the registry and the `[group]`s in agreement (`registry-root-group`), and `jz <group>` shows the group.
  The JSON of a group node and of the overview gains `root`.
- `justz check` warns about a group whose `label` is missing, empty or equal to its key (`registry-label`): the summary shows the label as the description of the group.
  It reads a registry, not a local overlay, and leaves `core` alone.
  A registry that was clean can now show this warning, and `justz check --strict` then exits 1: write what the group holds in its `label`.
  There is no opt-out, and `--rule` is not one, since it only filters what is shown.
- A command can have its own `examples` in the registry, a list of `cmd` and `desc` pairs like a group's.
  Only the view of the command shows them (`justz help <group> <command>`), so a command with many ways to call it no longer fills the view of its group.
  `justz fmt` sorts the list, and `justz check` reads it with the example rules.
- A command can say the systems it runs on with `os`, such as `["macos"]`, for a recipe with an OS attribute.
  `just --dump` lists only the recipes of the system it runs on, so `justz check` on Linux reported every macOS-only entry stale, and on macOS the reverse; it now skips an entry for another system, and checks `os` against the recipe where it can (`registry-os`).
  The listings of `justz help` and completion show only what runs on this system, and the JSON carries `os` on every command.
- A module named `core` works: the registry documents it under the key `mod:core`, since `core` is the group of the top-level commands.
  Everything typed and shown stays `core`, as for `just`: `justz help core`, `just core test`, completion, `justz resolve` and the JSON.
  `justz generate` writes the key, and `justz check` reports any other key that starts with `mod:` (`registry-shape`).
  Before, the help of such a project listed the module's recipes as top-level commands, and `justz generate` wrote the key `core` twice.
- The recommended tags gain `writes-files`, for a command that changes tracked files that `git` can restore, such as a formatter or a version bump, and `needs-sudo`, for a command that runs a command as root, so it can change the machine outside the repository and may ask for a password.
- The `justfile-authoring` skill proposes the recipes a repository should have, from its package scripts, CI, README and recent commits, each with its exact invocation and its evidence.
  A recipe that publishes, deploys or needs a credential is listed and never added by default.
- The `justfile-authoring` skill writes a label for every group and an example for every command that takes a value, then reviews its own text and reports the result as a newcomer, an agent and a daily user would read it.
  It says where each example goes: one on the command, a short list on the group, the rest in the command's own `examples`.

### Changed

- `justz fmt`, and the help that reads a registry, keep positional arguments in the order they are written, which is the order a caller types them.
  Before, they were sorted A to Z, so `deploy <target> <env>` was documented as `<env> <target>`.
  A registry that `justz fmt` already sorted keeps the wrong order: put its positional arguments back in calling order once.
- A `rich` project written by `justz init` with `--module` has one `registry-label` warning per module, because each label is the module's name until you write it.
  It still has no errors.
- `justz generate`, and `justz help` and shell completion in a `native` project, take the label of a group from the doc of its module (the `[doc]` of the `mod` statement, or the comment above it) when that is one line of 60 characters or fewer.
  Before, the label was the module's name.
  An overlay on disk keeps its labels until `justz generate` runs again.
- In a `rich` or `local-rich` project, `justz help` lists the core commands under the `[group]` of their recipe, as it already did in a `native` project, so a flat justfile that groups its recipes no longer shows them in one long list.
  It reads the headings with `just --dump`; a `[group('core')]` stays under Core.
  The JSON is unchanged.
- `justz help <name>` selects the top-level command of that name, also when a module has a command of the same name, as `just <name>` runs it.
  Before, it was ambiguous and exited 2, so the `path` of such a command in the JSON could not be zoomed.
  A name in several modules and not at the top level is still ambiguous.
- An ambiguous `justz help <name>` lists its matches sorted by path, in text and in JSON.
  Before, they followed the order of the registry's groups.
- The view of a command shows its `example`, its own `examples` and the examples of the group that mention it as one list, sorted by command line, each command line once.
  Before, the `example` was hidden as soon as a group example mentioned the command; a command whose `example` is also a group example looks as it did.
  The `examples` array of `justz help <group> <command> -j` follows the same list.
- The view of a command shows a group example that sets a variable of `just` before the recipe, such as `just rootdir=debian/pkg install`, and one written with two spaces.
  Before, both were missed.
- In a `rich` project written by `justz init`, a bare `just` and `just <module>` fall back to the plain `just` listing, with a one-line note, when `justz` is not installed.
  Before, they failed with `justz: command not found`.
- `variadic-interpolation` can be silenced on one recipe with `[metadata('justz-ignore', 'variadic-interpolation')]`, for a recipe that keeps `{{ args }}` because the justfile's `windows-shell` is PowerShell or `cmd`, which cannot expand `"$@"`.
- The `justfile-authoring` skill no longer runs a recipe, an example or the project's tests to verify its work without your yes.
  It verifies with commands that only inspect, since bare `just` and `just check` run every backtick assignment of a justfile.
- The `justfile-authoring` skill asks once: the recipes to add and the list of files to create are part of its one batched question, and it skips what your prompt already answered.
- `justz check --strict` fails on the new `registry-label` warning, so a project that runs it in a hook or in CI can fail where it passed on 0.11.0.
  Run `justz check` before you upgrade to see them.

### Fixed

- `justz check` and `justz lint` run from a subdirectory with a justfile of its own, such as a module's `backend/justfile`, read the justfile the registry documents, next to it.
  Before, they checked the nearest justfile against the whole registry and reported every command of the other modules as stale.
- `justz check` accepts an `env` name in lower or mixed case, such as `BOOTC_variant` or `http_proxy` (`registry-env`): the warning is now for a name that is not a shell variable name, such as `--flag`.
  Before, it wanted upper case only, and `check --strict` failed on a project's real variable names.
- `justz lint` no longer reports a variable named `pwd` alone as a secret (`secret-interpolated`): ``pwd := `pwd` `` is the working directory.
  `DB_PWD` and `mysqlPwd` still count.

## 0.11.0 - 2026-11-23

### Added

- `justz check` warns about an example that gives a value with `=` to a flag declared without one, such as `-tail=200` (`example-boolean-value`).
- `justz check` warns about tiers that do not match the groups (`registry-tiers`): a group in no tier is hidden from the summary, and a name that is not a group is dropped without a word.
- The `justfile-authoring` skill has a procedure for reviewing a registry that already passes `justz check` (`references/reviewing-a-registry.md`).

### Changed

- The `justfile-authoring` skill says that a command's zoom shows only the group's examples once the group has one for it, so the `example` belongs among them too.
- The `justfile-authoring` skill no longer recommends `-- …` examples as such: `just` forwards the `--`, which a wrapped parser such as argparse rejects (a new entry in `references/just-gotchas.md`).
- `justz check --strict` fails on the two new warnings, so a project that runs it in a hook or in CI can fail where it passed on 0.10.0.
  Run `justz check` before you upgrade to see them.

## 0.10.0 - 2026-11-17

### Added

- `justz help -j --expanded` prints every command of the project in one document: `commands`, each with its `path`, `desc`, `hasDetail` and `tags`.
- `justz doctor --help`.
- `CONTRIBUTING.md`.
- `jz --help`, and the same for a shim, says on stderr what the shortcut adds, before the help of `just`.
  `JUSTZ_QUIET=1` silences it.

### Changed

- The website keeps its section links on a phone, has a control that pauses the demo, no longer moves the page when the demo changes, and announces a copied command to a screen reader.
  It serves `llms.txt` at its root.
- The installation page and the install script name `justz setup` as the step after an install, as the README does.
  The quickstart of the README and of the website shows `jzh <command>` and `jz <command>`, and the website's starts with the install.

### Fixed

- In a project with no registry and no overlay, `justz help` shows every parameter of a recipe, in its order, not only those with help text.
  `args` in `help -j` has them too, with an empty `desc`.
- In a project with no registry, with or without an overlay, the summary of `justz help` says "run without args to see sub-commands" only when every module has a default recipe.
  Without one, a bare `just <module>` runs the first recipe of the module.
- `justz help` no longer prints a `#` after a command that has no description, in the summary, the expanded reference and a group.
- `justz check` passes on an overlay that `justz generate` has just written, when a `[doc]` has an `example:` line.
  It reported `registry-desc-diverges` and told you to run `justz generate` again.
- `justz resolve --json` prints its document in a project with no registry: `"status": "none"`, `"reason": "no-registry"`, exit `3`.
  It printed a plain message.
- **Breaking.**
  `justz help` with more than two words exits `2`, as every usage error does.
  It exited `1`.
- `justz --help` lists exit code `3`, and `justz help --help` says that the commands can come from the justfile alone.
- `justz init` with a wrong `--variant` no longer suggests `--name`.

## 0.9.0 - 2026-11-17

### Changed

- **Breaking.**
  `justz init` writes a `rich` project by default: a justfile and the registry, `config/commands.json`.
  Pass `--variant native` for a project that needs only `just`.
- **Breaking.**
  `justz assess` recommends `rich` on every project, on one condition: every machine that shows the help can install `justz`.
  The size of the project no longer decides.
  In `assess --json`, `recommendation.variant` is always `rich`: read the condition before you act on it.
- The `justfile-authoring` skill recommends `rich` by the same rule.
- The README is rewritten, and the documentation is split into pages under `docs/`: getting started, installation, command reference, registry, checks, shims, for agents, ecosystem and FAQ.
- The `justz-cli` skill is restructured: a short `SKILL.md` with a quick start and tables, and the long material in three reference files.
- Release archives include the `docs/` directory and this changelog.
- The `justz-cli` skill no longer carries install commands that fetch an unpinned source (`go install ...@latest`, and the install script piped to a shell).
  It names Homebrew, links to the installation page, and says how to verify a release.

### Added

- `justz setup` adds the `jz` and `jzh` shortcuts to the shim directory, so they exist after any install, not only with Homebrew.
  It adds nothing when a shortcut is already installed, or when another command or a registered shim has the name, and the two are added together.
  `setup --json` reports them in `shortcuts`, and `justz doctor` checks them.
- A showcase website in `site/`, deployed to GitHub Pages by `.github/workflows/pages.yml`.
  Its quickstart and its terminal demo show `justz setup`, `jz` and `jzh`, like the README.
- `AGENTS.md` and `llms.txt`.
- `assess --json` has `condition` and `otherwise` in `recommendation`: what the recommended variant needs, and the variant to use when the project cannot give it.
- `docs/variants.md`: what `rich`, `native` and `local-rich` each give, how to choose, and how to move a `native` project to `rich`.
- A test that fails when a relative link in the documentation or the skills points at a file that does not exist.
- `docs/writing-docs.md`, and tests that fail when a command or a rule is undocumented, or when the README or a `SKILL.md` grows past its budget.

## 0.8.1 - 2026-11-15

### Fixed

- `justz doctor` shows `just`'s own error, and warns about a `just` older than 1.37.0.
- `justz check` no longer reports a bare or single-flag example that sets an environment variable.

## 0.8.0 - 2026-11-15

### Added

- Commands in the registry can declare `exits`, `env`, `tags` and `seeAlso`.
  The zoom shows them, and `help -j` carries them.
- The group listing of `help -j` has `hasDetail` per command.
- `justz check`: the rules `registry-shape`, `registry-exits`, `registry-env`, `registry-tags`, `tags-confirm`, `volatile-text`, `detail-flag-no-row`, `detail-env-no-row`, `detail-long`, `detail-no-paragraphs` and `detail-restates-desc`.
- `justz check` verifies example flags against the argument rows.
- `justz check` and `justz lint`: `--rule <name>` shows one rule, and the text output prints a fix once per rule.
- A `registry-desc-diverges` finding prints the exact `[doc]` line to paste.
- `justz lint`: `module-dispatcher-missing` and `module-dispatcher-lists-root`.
  `recipe-long` reports interpolation counts.
- A pre-commit framework hook, a plain git hook and a GitHub Actions snippet that run `justz check`.

### Changed

- `justz assess` agrees with `check` on `default` recipes, and advises when the help is not rendered by `justz`.

### Fixed

- `justz check` skips recipes of nested modules when it maps advice and stale entries.

## 0.7.0 - 2026-11-15

### Added

- A command's `detail` field: longer text shown only in the command zoom, with URLs, flags, placeholders and command spans highlighted.

### Fixed

- Text from a project is safe to print on a terminal: control characters are replaced.
- `justz resolve` never reports a command key that is not a plain name.
- `justz setup` treats curly double quotes as quotes in the PowerShell PATH hint.

## 0.6.0 - 2026-11-14

### Added

- `justz init` scaffolds a justfile that documents itself.
- `justz lint`, with `recipe-long`, `secret-parameter`, `secret-interpolated`, `module-shell-unset` and the `justz-ignore` opt-out.
- `justz schema` prints the JSON Schema of the registry.
- The `justz-cli` and `justfile-authoring` agent skills, published as a Claude Code plugin marketplace.

### Fixed

- `justz help` wraps long descriptions under the description column on a terminal.

## 0.5.1 - 2026-11-14

### Fixed

- A foreign shim stub is reported once, and `--replace` is no longer suggested for it.
- The Windows binary passes the winget post-install checks.

## 0.5.0 - 2026-11-13

### Added

- `justz check` finds documentation drift, including a multi-line comment block used as a recipe doc.
- `justz completions` for bash and zsh.

## 0.4.0 - 2026-11-13

### Added

- `justz help`: the summary and expanded views, the zoom into a group or a command, `--json` and `--browse`.
- `justz help` renders native projects from the justfile.
- Shims run help: `jzh`, and the help names of pinned shims.

## 0.3.0 - 2026-11-13

### Added

- `justz shim add`, `list`, `remove` and `doctor`, with collision checks, and `justz setup`.
- `justz resolve`, `justz generate` and `justz assess`.
- `justz` acts as `jz`, and Homebrew installs the `jz` link.

## 0.2.0 - 2026-11-13

### Added

- `justz fmt` rewrites the registry in its canonical order.

### Fixed

- `justz fmt` finds the registry from a subdirectory.

## 0.1.0 - 2026-11-13

### Added

- `justz --version`, `justz doctor`, and the install script with checksum verification.
