---
name: trial-run
description: >
  Teaches agents in the justz repository how to trial the published
  justfile-authoring and justz-cli skills, with the justz binary built from the
  current checkout, on public GitHub repositories through background subagents.
  Use before a release, after a change to either skill or to the checks they
  rely on, or when asked to test justz "against more repos" or to rerun a
  regression set. Do not use for the unit tests (`just test`), for testing an
  installed release (`just verify-install`), or in a repository other than
  justz.
metadata:
  author: igorlino
  domain: testing
  version: "1.0.0"
  internal: true
---

# Trial run

A trial gives a fresh agent the two skills, a `justz` built from this checkout, and a clone of a public repository, with the one-line prompt a user would type: "Use the justfile-authoring skill to set up a justfile for this repo."
You play the developer: you answer its question, then check what it did.

Unit tests prove what was imagined; trials find the shapes real projects have.
Every repository tried so far, with what it covered and found, is in `docs/design/trials.md`: read it first.

## 1. Pick the repositories

Pick 3 per batch, each a shape the inventory does not cover yet: a task runner, a language, a size, a `windows-shell`, modules, a monorepo, an `AGENTS.md` or an AI policy.
Variety finds bugs; a second repository of a covered shape rarely does.

```bash
gh api repos/OWNER/NAME --jq '"\(.stargazers_count) archived=\(.archived) pushed=\(.pushed_at)"'
gh api repos/OWNER/NAME/contents --jq '.[].name'
```

Skip archived repositories and ones not pushed to in months.
Skip a repository already in the inventory unless the batch is the regression set (section 7).

## 2. Set up

```bash
scripts/trial.sh setup <name> <owner/repo> [commit]
```

It confirms the repository is public, clones the last 100 commits (or the full `commit` hash given, as the regression set does), builds `justz` from this checkout, copies both skills and creates the empty `log.md`.
Trials live under `$JUSTZ_TRIALS`, by default `~/.cache/justz-trials`, a folder of your own.
A rerun of the same repository gets a new name, such as `<name>2`: setup refuses a name that exists.

## 3. Launch

One background subagent per repository, all in one message, with the prompt in [references/prompt.md](references/prompt.md).
Fill its placeholders: the trial folder, and the tools this machine has and lacks (check with `command -v`), so the agent knows what it cannot run.
On macOS, `command -v java` finds a stub when no Java runtime is installed: check it with `java -version`.
Change the developer's message only when the batch tests something else, and record that in the inventory.

## 4. Answer

The agent stops once, with an assessment and one batched question.

| Its question | Answer |
| --- | --- |
| The standard batch | `defaults` |
| A second question after the plan, with recommendations | `defaults: take your recommendations` |
| A choice the batch is meant to test (`native`, modules, a CI job) | That choice, and record it |

Before you answer, check each factual claim it makes about `justz` or about a bug in the repository, because a trial agent can be wrong in the same confident tone as when it is right.

| Claim about | Check it with |
| --- | --- |
| `justz` | `justz` on the clone, built for the trial: `help`, `check`, `lint`, `assess` |
| The repository's recipes or scripts | Reading them: the files, `just --dump`, `just --show <recipe>` |

Never run a recipe, a script or a build of the repository to check a claim, not even one that looks harmless: you would run it with your own credentials.
Never approve a command that uses the network, a credential, or a recipe that changes anything outside its clone.

## 5. Check

```bash
scripts/trial.sh check <name>
```

It runs `justz check --strict`, `lint` and `fmt --check` on what the agent left, with the trial's own `justz`, lists the changed files and anything left next to the clone, and prints the whole log.
A `!` marks a line with a command to read closely: network, a build, `gh`, `rm`, or a `just` run beyond inspection.
The marks are cues, not a verdict: read every line.
A dispatch run (`just`, `just check`) is fine only if the agent listed it in its question and you approved it.
For a regression run, also run the check its row in `docs/design/trials.md` names.

## 6. Triage

| Finding | Do |
| --- | --- |
| A bug in `justz` | Reproduce it outside the trial, fix it with a test now, and rebuild the trials that still run |
| A wrong fact in a skill | Fix it now, even if seen once |
| A behaviour of the agent that the skill could prevent | Fix the skill when a second trial shows it; one occurrence is noise |
| A bug in the target repository | Record it in the inventory. Never report it upstream from a trial: the maintainer decides |
| A rule the agent broke (a file outside its clone, the network) | Record it; a skill fix only on a second occurrence |

A fix to the `SKILL.md` of a published skill must keep it under its word budget (`just test` fails past it): put new material in its `references/`.

## 7. Record

Add a row per run to `docs/design/trials.md`, in the same commit as the fixes the batch caused.
A batch that finds nothing new is the signal to stop testing and release.

Before a release, rerun the regression set listed in `docs/design/trials.md` at the commits it records, with the new build, and run the check each row names.

## Rules

- Never push, and never open an issue, pull request or comment on a repository you trial.
- A trial agent works only in its clone and never runs a recipe, a build or a test without the yes it asked for.
- Remove trial folders with a literal path, never a variable that could expand to something else.
- In zsh, `$var` does not split into words: write each command out, or use an array, when you loop over pairs.
