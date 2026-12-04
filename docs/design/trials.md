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

Rerun these before a release, each in a new folder, and compare with the result recorded below.
Each one guards against a bug it found.

| Repository | Shape | Guards against |
| --- | --- | --- |
| [ayoisaiah/f2](https://github.com/ayoisaiah/f2) | Flat justfile, CI calls recipes by name | Renaming recipes that callers use; a flat justfile listed as one block |
| [qarmin/czkawka](https://github.com/qarmin/czkawka) | 74 recipes, PowerShell `windows-shell` | `"$@"` advice that breaks PowerShell; `variadic-interpolation` that cannot be silenced |
| [ryan4yin/nix-config](https://github.com/ryan4yin/nix-config) | Nushell recipes, `[linux]` and `[macos]` recipes | A registry that cannot pass on both systems (the `os` field) |
| [OpenRailAssociation/osrd](https://github.com/OpenRailAssociation/osrd) | Monorepo, 9 component justfiles, one named `core` | A module named `core` (the `mod:core` key) |
| [grimmory-tools/grimmory](https://github.com/grimmory-tools/grimmory) | Root justfile with modules | `check` run from a module's subdirectory |
| [nozzlegear/ShopifySharp](https://github.com/nozzlegear/ShopifySharp) | Flat justfile, positional parameters | `justz fmt` sorting positional arguments out of calling order |
| [pop-os/cosmic-player](https://github.com/pop-os/cosmic-player) | Flat justfile, `debian/rules` calls recipes | A group example that sets a `just` variable, missing from the command view |
| [cloudflare/workerd](https://github.com/cloudflare/workerd) | Bazel, 47 recipes, ``pwd := `pwd` `` | `secret-interpolated` on a variable named `pwd` |
| [containers/bootc](https://github.com/containers/bootc) | 611-line Justfile and a `.just` module, mixed-case env | `registry-env` on names such as `BOOTC_variant` |
| [buun-ch/buun-stack](https://github.com/buun-ch/buun-stack) | 47 modules, 807 public recipes | Scale: check, lint and help on a very large project |
| [Textualize/textual](https://github.com/Textualize/textual) | Makefile only, Python | A new justfile beside a Makefile, and an `AI_POLICY.md` |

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
| [ryan4yin/nix-config](https://github.com/ryan4yin/nix-config) | `b49a1dc3cf` | Nix, Nushell recipes, OS-specific recipes | A registry that cannot pass on Linux and macOS (`os`); a container image pulled to test its own code | clean (second run) |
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

## Not covered yet

Pick the next batch from these.

| Gap | Why it matters |
| --- | --- |
| Non-default answers: `native`, `local-rich`, a CI job | Every run answered `defaults`, so those paths are untested |
| Running recipes | Every run stayed at inspection, so no generated justfile is proven to work |
| macOS and Windows | Every run was on Linux |
| A repository with a `commands.json` already | Only new registries were written |
| The released skill against the new one on the same repository | The improvement is not measured |
| Small repositories with under 10 commands | Most runs had 15 or more |

## Bugs found in the repositories tried

Trial agents reported bugs in the repositories they read.
They are not reported upstream from a trial; a maintainer may choose to.
Only the ones marked verified were reproduced by the maintainer.

| Repository | Finding | Verified |
| --- | --- | --- |
| casey/just | `just ci` never finishes: it depends on `test`, which runs `cargo watch` | yes |
| oxc-project/oxc | `update-transformer-fixtures` runs `git reset --hard` in the oxc checkout when its `cd` fails | no |
| containers/bootc | `just bcvk ephemeral` ignores `BOOTC_image` and boots the default image | no |
| ublue-os/bluefin | `just check` exits 0 when any `.just` file but the root Justfile is unformatted | no |
| golang-migrate/migrate | `make test-short` exits 0 on failing tests (`--ignore-errors`) | no |
| PostHog/duckgres | A cleanup recipe deletes a namespace on whatever kube context is current | no |
