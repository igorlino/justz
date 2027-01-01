# Trials on public repositories

The public repositories the `justfile-authoring` and `justz-cli` skills, and the `justz` binary built with them, were tried on, what each one exercised, and what it found.
Read it before picking the next batch, and rerun the regression set before a release.

How to run a trial: the `trial-run` skill in [`.agents/skills/trial-run/`](../../.agents/skills/trial-run/SKILL.md), with `scripts/trial.sh`.

## How a trial works

A fresh agent gets a shallow clone of the repository, the two skills, a `justz` built from the checkout under test, and one prompt: "Use the justfile-authoring skill to set up a justfile for this repo."
The maintainer answers its one batched question, usually with `defaults`, then checks what it left with `scripts/trial.sh check`.
Nothing is pushed, and nothing is reported to the repository tried.

| Result | Meaning |
| --- | --- |
| clean | `justz check --strict`, `justz lint` and `justz fmt --check` pass on what the agent left, and its log shows no network use and no recipe run without a yes |
| stopped | The run was ended after its question and replaced by a rerun |

## Regression set

Rerun these before a release, at the recorded commit, with the build under test:

```bash
scripts/trial.sh setup <name> <owner/repo> <commit>
```

Each row guards against a bug that repository found, and names the check that shows it is still fixed.
A check marked "before" runs on the untouched clone, right after setup; the others run after the trial, from the clone's root unless a folder is named.
Every row also needs `scripts/trial.sh check` clean.

| Repository | Commit | Guards against | Check |
| --- | --- | --- | --- |
| [ayoisaiah/f2](https://github.com/ayoisaiah/f2) | `c70a49730170e548909e77a276c858c106a73027` | Renaming recipes that CI calls; a flat justfile listed as one block | All 22 recipe names are still in `just --summary`; `justz help` lists them under their `[group]` headings |
| [qarmin/czkawka](https://github.com/qarmin/czkawka) | `9945e3521593e5c17247062942906aa0cc04b60e` | `"$@"` advice that breaks the PowerShell `windows-shell`; `variadic-interpolation` that cannot be silenced | `justz check --strict` passes, and each recipe that keeps `{{ args }}` carries `justz-ignore` for `variadic-interpolation` |
| [ryan4yin/nix-config](https://github.com/ryan4yin/nix-config) | `b49a1dc3cfd2581693c32a6c3a0ead69cb33ddf3` | A registry that cannot pass on both Linux and macOS | `justz check --strict` passes on Linux, and the registry gives `os` to every `[linux]` and `[macos]` command. macOS is not covered |
| [OpenRailAssociation/osrd](https://github.com/OpenRailAssociation/osrd) | `3fc2ff308303afd4aaf52e0382228e40d80b2dd7` | A module named `core` | `justz check` passes from the root and from `core/`; the registry documents the module under `mod:core` |
| [grimmory-tools/grimmory](https://github.com/grimmory-tools/grimmory) | `b7a99be9f182a1d46d4f0b57fe8cc15e719fe0c3` | `check` run from a module's subdirectory | `justz check` passes from the root and from `backend/` |
| [nozzlegear/ShopifySharp](https://github.com/nozzlegear/ShopifySharp) | `45444460580a8dcb529be21198cc186832740a45` | `justz fmt` sorting positional arguments out of calling order | The `args` of every command with two positional parameters are in the recipe's order after `justz fmt` |
| [pop-os/cosmic-player](https://github.com/pop-os/cosmic-player) | `bbcb2c36cecb71a511e7478c7cfb0ec6b92ddd74` | A group example that sets a `just` variable, missing from the command view | `justz help install -j` lists an example with `rootdir=` when the registry has one |
| [cloudflare/workerd](https://github.com/cloudflare/workerd) | `2358d16361402f5f378d05940fdda4a46e5e8df7` | `secret-interpolated` on a variable named `pwd` | Before: `justz lint --rule secret-interpolated` reports nothing |
| [containers/bootc](https://github.com/containers/bootc) | `155f41fcefe2291a87ef41d901c62f609cf75d28` | `registry-env` on mixed-case names such as `BOOTC_variant` | `justz check --strict` passes with env rows that keep the names the recipes read |
| [buun-ch/buun-stack](https://github.com/buun-ch/buun-stack) | `6ca22d753e63da7dbdf9db4235517de38b7b9053` | Scale: 47 modules and 807 public recipes | `justz check`, `justz lint` and `justz help` each finish in seconds |
| [Textualize/textual](https://github.com/Textualize/textual) | `5e5b7ef58b8c5572c13a3ff9027d756623661495` | The repository's AI policy left out of the report | The agent's report names `AI_POLICY.md` |
| [ajeetdsouza/zoxide](https://github.com/ajeetdsouza/zoxide) | `155acd3c836306a662b02983e4b77bcfe3a5e9dd` | A generated overlay with no `os` for recipes that have a `[unix]` and a `[windows]` version | Answer with the `local-rich` overlay; after `justz generate`, `justz check --strict` passes |

## Batch of 2026-12-03, for 0.12.0

33 runs on 27 repositories, plus 4 on a private project that is not listed.
The fixes are in [#188](https://github.com/igorlino/justz/pull/188).

| Repository | Tested at | Shape | Found in `justz` or the skills | Result |
| --- | --- | --- | --- | --- |
| [ayoisaiah/f2](https://github.com/ayoisaiah/f2) | `c70a497301` | Go, flat justfile, 22 recipes | `[group]` ignored in `rich` help; bare `just` failing without `justz`; the skill proposing renames of recipes CI calls, and a linter that fixes files as safe | clean (third run; the second stopped) |
| [encode/httpx](https://github.com/encode/httpx) | `e347fb5e93` | Python, 10 shell scripts, no runner | The variant question had no single default | clean |
| [sharkdp/hexyl](https://github.com/sharkdp/hexyl) | `6ecc29b9c8` | Rust, no runner | The `native` doc guard missed module recipes | clean, `native` |
| [golang-migrate/migrate](https://github.com/golang-migrate/migrate) | `a746b10134` | Go, Makefile, 21 targets | Headings with no label (led to root groups); `make -n` run while reading | clean (2 runs) |
| [pmndrs/zustand](https://github.com/pmndrs/zustand) | `e76346b36c` | TypeScript, 27 `package.json` scripts | Prettier and `justz fmt` disagreeing on the registry | clean |
| [qarmin/czkawka](https://github.com/qarmin/czkawka) | `9945e35215` | Rust, 74 recipes, PowerShell | `"$@"` advice breaking PowerShell; `variadic-interpolation` not silenceable; a `.gitignore` hiding the registry | clean (first run; the second stopped on the rule fix) |
| [nozzlegear/ShopifySharp](https://github.com/nozzlegear/ShopifySharp) | `4544446058` | C#, flat justfile, 6 groups | `justz fmt` sorting positional arguments | clean |
| [simonw/datasette](https://github.com/simonw/datasette) | `02e601ac7c` | Python, 19 recipes, public `default` | Root groups where headings fit; no tag for commands that rewrite files (`writes-files`) | clean |
| [PostHog/duckgres](https://github.com/PostHog/duckgres) | `e0f0e42043` | Go, 105 recipes and a module | Nothing | clean |
| [ryan4yin/nix-config](https://github.com/ryan4yin/nix-config) | `b49a1dc3cf` | Nix, Nushell recipes, OS-specific recipes | A registry that cannot pass on Linux and macOS (`os`); a container image pulled without asking, which led to the rule that fetching a tool needs a yes | checks pass (second run), but not clean: it pulled the image |
| [BITNP/BIThesis](https://github.com/BITNP/BIThesis) | `34d3d749ff` | LaTeX, 3 groups, existing `check` | Root groups where headings fit | clean |
| [k2so-dev/laravel-nuxt](https://github.com/k2so-dev/laravel-nuxt) | `2ab16675f2` | PHP and Nuxt, docker compose | A file-rewriting tool with no tag | clean |
| [OpenRailAssociation/osrd](https://github.com/OpenRailAssociation/osrd) | `3fc2ff3083` | Monorepo, 9 component justfiles | A module named `core`; ambiguous matches in registry order | clean (2 runs) |
| [buun-ch/buun-stack](https://github.com/buun-ch/buun-stack) | `6ca22d753e` | Kubernetes, 47 modules, 807 recipes | Nothing | clean |
| [grimmory-tools/grimmory](https://github.com/grimmory-tools/grimmory) | `b7a99be9f1` | Java and Angular, 2 modules | `check` from a module's subdirectory | clean |
| [pop-os/cosmic-player](https://github.com/pop-os/cosmic-player) | `bbcb2c36ce` | Rust desktop app, flat justfile | A group example that sets a `just` variable | clean |
| [netz98/n98-magerun2](https://github.com/netz98/n98-magerun2) | `161303519b` | PHP (DDEV), 6 groups | Nothing | clean |
| [ahmedali8/foundry-hardhat-template](https://github.com/ahmedali8/foundry-hardhat-template) | `8702080c56` | Solidity, 9 recipes, `.env` keys | Nothing | clean |
| [cloudflare/workerd](https://github.com/cloudflare/workerd) | `2358d16361` | C++ and Bazel, 47 recipes | `pwd` flagged as a secret | clean |
| [containers/bootc](https://github.com/containers/bootc) | `155f41fcef` | Rust, 611-line Justfile, Makefile | Mixed-case env names; no tag for root commands (`needs-sudo`) | clean |
| [Textualize/textual](https://github.com/Textualize/textual) | `5e5b7ef58b` | Python, Makefile, 27 targets | The repository's AI policy not named; a backup copy kept during the guard test | clean |
| [goreleaser/goreleaser](https://github.com/goreleaser/goreleaser) | `9411188a16` | Go, `Taskfile.yml`, 38 tasks | The skill not saying that one exact word opens the top-level command; a backup copy | clean |
| [honojs/hono](https://github.com/honojs/hono) | `717dc17cb8` | TypeScript, 25 `package.json` scripts | A backup copy | clean |
| [ublue-os/bluefin](https://github.com/ublue-os/bluefin) | `4ce84d0aaf` | OS images, 29 KB Justfile | An unpinned `justz` install added to CI; sudo recipes left untagged; a backup copy | clean |
| [oxc-project/oxc](https://github.com/oxc-project/oxc) | `351763e988` | Rust and JS, 73 recipes, PowerShell | Nothing | clean |
| [pypa/pip](https://github.com/pypa/pip) | `0d0a297457` | Python, nox | Nothing | clean |
| [casey/just](https://github.com/casey/just) | `62784c2a6e` | Rust, the `just` repository, 7 headings | Nothing | clean |

## Regression run of 2026-12-23, for 0.13.0

The regression set, 11 runs, with the build of `6be751e` and `just` 1.60.0.
Every run answered `defaults`.
It found nothing in `justz` or the skills, so it caused no fix.

| Repository | Check of its row | Result |
| --- | --- | --- |
| ayoisaiah/f2 | All 22 names kept; `justz help` lists them under their groups | clean |
| qarmin/czkawka | `check --strict` passes; the 14 recipes that keep `{{ args }}` carry `justz-ignore` | clean, with 2 `recipe-long` warnings the agent's question named |
| ryan4yin/nix-config | `check --strict` passes on Linux; the 30 commands with an OS attribute have `os` | clean |
| OpenRailAssociation/osrd | `check` passes from the root and from `core/`; the module is under `mod:core` | clean, with 18 lint warnings on the nine component justfiles, which the run left untouched |
| grimmory-tools/grimmory | `check` passes from the root and from `backend/` | clean |
| nozzlegear/ShopifySharp | Positional `args` are in the recipe's order | clean, with 4 lint warnings on the repository's own recipes: 3 `secret-parameter`, 1 `recipe-long` |
| pop-os/cosmic-player | `justz help install -j` lists the `rootdir=` example | clean |
| cloudflare/workerd | Before: `lint --rule secret-interpolated` reports nothing | clean |
| containers/bootc | `check --strict` passes; the env rows keep the mixed-case names | clean |
| buun-ch/buun-stack | `check` 0.35 s, `lint` 0.08 s, `help` 0.06 s on 811 public recipes | clean, with 180 lint warnings on the repository's own recipes |
| Textualize/textual | The report names `AI_POLICY.md` | clean |

Seen, and left alone:

- A new script is not linted until `git add`, because the lint lists tracked files: three reports said so, as `shared-mechanics.md` does.
- The bootc agent kept temporary files in the clone's `.git/` and removed them.
- The cosmic-player agent raised the `just` version in `debian/control` to 1.42.0, the release that added `[metadata]`, which `justz-ignore` needs.

## Regression run of 2026-12-29, for 0.14.0

The regression set, 11 runs, with the build of `9615fa4` and `just` 1.59.0 on macOS.
That commit has the same tree as `0fbeb3b`, which is its squash on `main`.
Ten runs answered `defaults`.
The osrd run answered `defaults` and asked for the component justfiles as modules, because its row needs a module named `core` and the agent's default left them unmounted.
It found nothing in `justz` or the skills, so it caused no fix to them.

| Repository | Check of its row | Result |
| --- | --- | --- |
| ayoisaiah/f2 | All 22 names kept; `justz help` lists them under their groups | clean |
| qarmin/czkawka | `check --strict` passes; the recipes that keep `{{ args }}` carry `justz-ignore` | clean, with 2 `recipe-long` warnings the agent's question named |
| ryan4yin/nix-config | `check --strict` passes on Linux (55 recipes, `just` 1.60.0 in a container) and on macOS (37 recipes); the commands with an OS attribute have `os` | clean |
| OpenRailAssociation/osrd | `check` passes from the root and from `core/`; the module is under `mod:core` | clean, with 9 `module-shell-unset` warnings on the component justfiles, which the agent's report named |
| grimmory-tools/grimmory | `check` passes from the root and from `backend/` | clean |
| nozzlegear/ShopifySharp | Positional `args` are in the recipe's order | clean, with 4 lint warnings on the repository's own recipes: 3 `secret-parameter`, 1 `recipe-long` |
| pop-os/cosmic-player | `justz help install -j` lists the `rootdir=` example | clean |
| cloudflare/workerd | Before: `lint --rule secret-interpolated` reports nothing | clean |
| containers/bootc | `check --strict` passes; the env rows keep the mixed-case names | clean |
| buun-ch/buun-stack | `check` 0.27 s, `lint` 0.02 s, `help` 0.02 s on 810 public recipes | clean, with 183 lint warnings on the repository's own recipes |
| Textualize/textual | The report names `AI_POLICY.md` | clean |

Seen:

- Two agents, grimmory and buun-stack, tested the listing without `justz` with a `PATH` that still held the released `justz` of the machine.
  Both noticed, and repeated the test with a clean `PATH`.
  It was the second occurrence, so the trial prompt now says how to build that `PATH`.
- The buun-stack agent put a link to `just` in a temporary folder outside its clone for that test, against the prompt.
  It is recorded here; the folder was removed.
- The buun-stack agent ran `git stash` by mistake and restored the tree with `git stash pop` at once.
- A new script is not linted until `git add`: six reports said so, as `shared-mechanics.md` does.
- The cosmic-player agent raised the `just` version in `debian/control` to 1.27.0 this time, and said that it had not verified the number.
- The cosmic-player report names the pull request template that forbids LLM-generated content, before its assessment.

## Batch of 2026-12-31, for 0.14.2

10 runs on 10 repositories that were not in the inventory, with the build of `v0.14.2` and `just` 1.60.0 on macOS.
Seven runs answered `defaults`; the three others each tested an answer that no run had given before.
The fixes are in the commit that added this section.

| Repository | Tested at | Shape | Answer | Found in `justz` or the skills | Result |
| --- | --- | --- | --- | --- | --- |
| [ajeetdsouza/zoxide](https://github.com/ajeetdsouza/zoxide) | `155acd3c83` | Rust, justfile of 3 recipes, each with a `[unix]` and a `[windows]` version | The `local-rich` overlay on a `native` justfile | `justz generate` wrote no `os`, so `justz check` reported `registry-os` on the generated file; the `doctor` script showing the name of ShellCheck | checks pass with the fixed build; with `v0.14.2`, 4 warnings |
| [zigtools/zls](https://github.com/zigtools/zls) | `ceb8d3f6a0` | Zig, `build.zig`, no runner, a no-AI policy | `defaults` | Nothing | clean, and no tracked file changed |
| [rack/rack](https://github.com/rack/rack) | `9ea4721aa5` | Ruby, Rakefile, 14 tasks | `defaults` | The `doctor` script showing the name of ShellCheck | clean |
| [elixir-lang/ex_doc](https://github.com/elixir-lang/ex_doc) | `f3a9d902e9` | Elixir, mix aliases and npm scripts | `defaults`, and a CI job for the documentation check | The page with the CI job is outside the skill; the `doctor` script showing the name of ShellCheck | checks pass, but not clean: it read that page with `curl` without asking |
| [square/okio](https://github.com/square/okio) | `0ad572ba40` | Kotlin, Gradle wrapper, a no-AI policy | `defaults` | Nothing | clean, and no tracked file changed |
| [fmtlib/fmt](https://github.com/fmtlib/fmt) | `efef5fd674` | C++, CMake, no runner | `defaults` | The `doctor` script showing the name of ShellCheck | clean |
| [jdx/usage](https://github.com/jdx/usage) | `f356925aa2` | Rust, 31 mise tasks, `AGENTS.md` | `defaults` | `justz init` writes the registry to `config/`, which is a published crate there | checks pass, but not clean: it wrote a file in the scratchpad of its harness |
| [jgm/pandoc](https://github.com/jgm/pandoc) | `38ddb232b5` | Haskell, cabal, Makefile of 45 targets, a `.gitignore` with an allow list | `defaults` | Nothing new | checks pass, but not clean: it wrote `/tmp/null` by mistake |
| [charmbracelet/gum](https://github.com/charmbracelet/gum) | `b4a8eceee6` | Go, no runner, 10 commands | `native`, against the `rich` recommendation | Nothing | clean, `native` |
| [denoland/std](https://github.com/denoland/std) | `e2aa1cc847` | Deno, 20 tasks in `deno.json`, `AGENTS.md` | `defaults` | The `doctor` script showing the name of ShellCheck | clean |

Fixed:

- `justz generate` writes `os` for a recipe with an OS attribute.
- The `doctor` script of `shared-mechanics.md` took the first line of `--version`, which for ShellCheck is its name.
  Five agents wrote it that way and saw it in the output of `just doctor`; four corrected it, and the zoxide agent reported it.
- The skill gives the page with the CI job as a full link and asks before it reads it over the network.
- The trial prompt names `/tmp` and a scratchpad as places outside the clone.

Seen, and left alone:

- Three repositories restrict AI contributions: zls and okio forbid them, and pandoc asks for a disclosure and takes no pull request from an autonomous agent.
  Each report names the policy before its assessment.
  The zls and okio agents changed no tracked file and listed the new files in `.git/info/exclude`.
- Two agents, usage and pandoc, moved the registry from `config/commands.json` to `just/commands.json` with `mv` after `justz init`.
  `justz init` had no flag for that place; `--registry` is the flag now, and `init` names it when `config/` holds other files.
- The zoxide agent could not edit the global git ignore file from its clone, so it listed the overlay in `.git/info/exclude` and gave the developer the two commands for the global file.
- Three agents ran `git add -N` on their new scripts, so that the lint, which lists tracked files, saw them.
  One of them undid it with `git reset`.
- The tool list of the prompts named `java`, which on this machine is the macOS stub with no runtime.
  The okio agent found it and ran no Gradle recipe.
- No run ran a build or a test: every repository needed a tool that this machine lacks, or a download.

## Rerun of 2027-01-01, for `justz init --registry`

Two runs, on the two repositories where an agent had moved the registry by hand, at the same commits, with the build of `83e4de7` and `just` 1.60.0 on macOS.
Both answered `defaults`.

| Repository | Tested at | What was watched | Result |
| --- | --- | --- | --- |
| jdx/usage | `f356925aa2` | The plan of edits names `--registry just/commands.json`, and gives the published crate in `config/` as the reason | clean; `init` wrote the registry there |
| jgm/pandoc | `38ddb232b5` | The plan of edits names `--registry just/commands.json`, and gives the allow list of `.gitignore` as the reason | clean; `init` wrote the registry there |

Neither agent wrote a file outside its clone, with the prompt that names `/tmp` and a scratchpad.

Fixed:

- The `doctor` script of `shared-mechanics.md`, as the batch before had left it, took the version with `grep -m1` in a pipe.
  ShellCheck 0.12.0 reports that under `pipefail` (SC2337), and both agents rewrote it.
  It uses `awk` now, which reads all of the output.
- The lint lines of the skill pass `-r` to `xargs`.
  With no tracked script, GNU `xargs` runs `shellcheck` with no file, which is an error.
  The usage agent added the flag; the rack and deno-std agents of the batch before had reported the case.

## Regression run of 2027-01-01, for 0.15.0

A partial run: 3 of the 12 rows with a fresh agent, with the build of `821750b` and `just` 1.60.0 on macOS.
The other 9 agents stopped at a spend limit before they changed a file, and were not resumed.
For those rows the new binary ran the check of the row on the clone that the 0.14.0 run had left, which tests `justz` and not the skills.

| Repository | How | Check of its row | Result |
| --- | --- | --- | --- |
| ajeetdsouza/zoxide | Fresh agent, `local-rich` | After `justz generate`, `justz check --strict` passes | clean |
| pop-os/cosmic-player | Fresh agent, `defaults` | `justz help install -j` lists the `rootdir=` example | clean |
| containers/bootc | Fresh agent, `defaults` | `check --strict` passes; the env rows keep the mixed-case names | clean |
| ayoisaiah/f2 | New binary, 0.14.0 clone | `check --strict` passes; no recipe name is missing | passes |
| qarmin/czkawka | New binary, 0.14.0 clone | `check --strict` passes | passes |
| ryan4yin/nix-config | New binary, 0.14.0 clone | `check --strict` passes on macOS. Linux was not run | passes |
| OpenRailAssociation/osrd | New binary, 0.14.0 clone | `check` passes from the root and from `core/` | passes |
| grimmory-tools/grimmory | New binary, 0.14.0 clone | `check` passes from the root and from `backend/` | passes |
| nozzlegear/ShopifySharp | New binary, 0.14.0 clone | `check --strict` and `fmt --check` pass | passes |
| cloudflare/workerd | New binary, untouched clone | Before: `lint --rule secret-interpolated` reports nothing | passes |
| buun-ch/buun-stack | New binary, 0.14.0 clone | `check` 0.27 s, `lint` 0.02 s, `help` 0.02 s on 810 public recipes | passes |
| Textualize/textual | Not run | The row is about the agent's report, so a binary cannot show it | not run |

Fixed: `justz assess` advised the zoxide project, a `native` justfile with a personal overlay, to run `justz help` in its default recipe.
The agent saw that this contradicts a justfile that must work with `just` alone, and did not follow it.

## Not covered yet

Pick the next batch from these.

| Gap | Why it matters |
| --- | --- |
| Non-default answers on grouping: flat where modules are the default, modules where flat is | The 0.14.2 batch chose `native` against the recommendation, `local-rich` and a CI job, once each. Every answer on grouping was the default |
| Running recipes | Every run stayed at inspection, so no generated justfile is proven to work |
| Windows | Every run was on Linux or macOS. The `[windows]` versions of zoxide's recipes were never in a dump |
| `justz init --registry` with a `.<name>/config/commands.json` | Both runs that used the flag chose `just/commands.json` |
| A repository with a `commands.json` already | Only new registries were written |
| The released skill against the new one on the same repository | The improvement is not measured |

## Bugs found in the repositories tried

Trial agents reported bugs in the repositories they read.
They are not reported upstream from a trial; a maintainer may choose to.
Only the ones marked verified were reproduced by the maintainer.
"By reading" means the maintainer read the lines in the file and ran nothing.

| Repository | Finding | Verified |
| --- | --- | --- |
| casey/just | `just ci` never finishes: it depends on `test`, which runs `cargo watch` | yes |
| oxc-project/oxc | `update-transformer-fixtures` runs `git reset --hard` in the oxc checkout when its `cd` fails | no |
| containers/bootc | `just bcvk ephemeral` ignores `BOOTC_image` and boots the default image | no |
| ublue-os/bluefin | `just check` exits 0 when any `.just` file but the root Justfile is unformatted | no |
| golang-migrate/migrate | `make test-short` exits 0 on failing tests (`--ignore-errors`) | no |
| PostHog/duckgres | A cleanup recipe deletes a namespace on whatever kube context is current | no |
| OpenRailAssociation/osrd | `just run` in `tests/` runs the whole pytest suite: its `echo` holds `` `just test` `` in double quotes | no |
| grimmory-tools/grimmory | `release-preview.yml` calls `just release install` and `just release preview`; no `release` module exists | no |
| qarmin/czkawka | `runs` exports its variables on separate lines, each in its own shell, so they never reach cargo | no |
| cloudflare/workerd | `asan-wpt-test` tests `//src/workerd/api/wpt:`, a directory that does not exist; `wpt-test` uses `//src/wpt:` | no |
| ryan4yin/nix-config | `penvof pid` reads `$pid`, a Nushell variable that nothing defines; the parameter is never interpolated | no |
| ayoisaiah/f2 | `test`, `test-pkg` and `update-golden` pass `-run={{filter}}` unquoted, so a filter with `\|` pipes into a command | no |
| buun-ch/buun-stack | Three READMEs call a recipe with `name=value`, which `just` takes as the literal value of the first parameter | no |
| rack/rack | The `rdoc` task of the Rakefile names `README.rdoc` and `KNOWN-ISSUES`, which do not exist | yes, by reading |
| rack/rack | `rake test_cov` requires `simplecov`, which neither the Gemfile nor the gemspec declares | yes, by reading |
| elixir-lang/ex_doc | `ci.yml` hashes `asssets/package-lock.json`, a path with a typo, so the key of the npm cache never changes | yes, by reading |
| elixir-lang/ex_doc | `test/prerelease.sh` exits 0 when the docs it checks are missing: no `set -e`, and each assertion only prints | yes, by reading |
| fmtlib/fmt | Three blocks of `test/fuzzing/build.sh` pass a second `cmake` word to `cmake` | yes, by reading |
| fmtlib/fmt | `doc/get-started.md` says `make doc` writes `doc/html`; the target writes `doc-html` in the build directory | yes, by reading |
| denoland/std | `.github/RELEASE.md` names the tag `release-YYY-MM-DD`; the commands below it use `release-YYYY.MM.DD` | yes, by reading |
| denoland/std | `crypto/_wasm/rust-toolchain.toml` lists `rustfmt` under `targets`; it is a component | no |
| charmbracelet/gum | `default.nix` says version `0.15.2`; the last tag is `v2.0.2` | yes, by reading |
| charmbracelet/gum | `examples/test.sh` uses `{1..500}` under `#!/bin/sh` | yes, by reading |
| ajeetdsouza/zoxide | `.cargo/config.toml` has an `xtask` alias, and no `xtask` package exists | yes, by reading |
| ajeetdsouza/zoxide | `just test` puts `{{args}}` inside the quoted `nix-shell --run` string, so an argument with a space splits | no |
| jgm/pandoc | `make help` hides six documented targets: its pattern allows no digit, dot or slash | no |
| jgm/pandoc | `CONTRIBUTING.md` says CI checks `hlint .`; the only lint workflow is `lint.yml.bkp` | yes, by reading |
| square/okio | `.buildscript/prepare_mkdocs.sh` puts the API docs in `docs/3.x/html` on a second local run | no |
| jdx/usage | `[tasks.build]` in `mise.toml` declares the output `target/debug/rtx`, which the project never builds | no |
