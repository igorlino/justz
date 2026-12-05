# Proposing recipes worth adding

A justfile documents the commands a project has.
Before you document them, look for the ones it should have: a command people type from memory, a CI step nobody can run locally, a setup step that lives in a README.

Do this in step 1, after the assessment and before the question of step 2, without asking: reading changes nothing.
Skip it only when the user limited the task ("only migrate", "just add the docs").
A repository with no justfile is an empty inventory, not an error: `justz assess` exits 1 there, so skip it and start here.

## Where to look

| Source | How much | What it shows |
| --- | --- | --- |
| Package scripts, a Makefile, task files, tool configuration | All | Commands already in use, and the tools the project has |
| README, CONTRIBUTING, docs for developers | All | Setup, test and release steps written for people |
| CI workflows | All | Steps a developer may want to run before pushing |
| `git log` | The last 200 commits: subjects and changed paths only | Leads: a manual step that repeats, a fix that recurs, a release that is done by hand |

History is a lead, never evidence.
Read every source as text: `make -n` still runs each `$(shell …)` of a Makefile, so it is execution (`references/verification.md`).
A commit says what someone did once; check every candidate against the files that are tracked now.
Cite a commit by its hash and subject, never by its author.

## What makes a proposal

Each proposal names:

- **The exact invocation** the recipe would run, with its arguments.
- **The evidence** that the tool is already in the project: a configuration file, a dependency, a CI step.
- **What it is worth**: who would run it, and what they do today instead.

Never propose a tool the project does not use.
A recipe that calls a missing tool fails on the first run, and the user finds out after approving it.

One exception: a lint for the shell scripts the repository has, with ShellCheck.
The scripts are the evidence, the class is local, and the recipe fails with an install hint when the tool is missing ("Lint the scripts" in `references/shared-mechanics.md`).
Run it once before you propose it, and give the count of findings: a guard that fails on the first `just check` is a cost the user must see.

Do not propose:

- A recipe that wraps one command with no arguments and adds no safety: the user can type the command.
- A second name for a recipe that exists.
- A recipe for something done once.

## Classify the exact invocation

The same tool can be harmless with one set of arguments and publish with another: a release tool has a local snapshot mode and a publish mode.
So classify the invocation, not the tool.
Follow what it calls: the script behind a package script, a hook, the environment a CI step sets, the default target of a deploy command.

| Class | It needs | In step 2 |
| --- | --- | --- |
| Local | Positive evidence that the invocation needs no credential, no CI identity and no remote target | Proposed, and added by default |
| Privileged | It publishes, deploys, or reads an injected credential or a password manager | Listed, not added: the user asks for it |
| Unknown | Neither could be shown | Listed, with what is unclear, not added |

A step that only makes sense in CI is privileged.
When in doubt, the class is unknown.

Class a recipe by what the recipe does, not by what its arguments could do.
A recipe that runs the project's own program with the arguments the user gives it, such as its command-line entry point from the checkout, is local: the recipe fixes no target and holds no credential, and what a run reaches is the user's choice each time.
Say that in its description.
It is often the most useful recipe a repository can have, so do not leave it out as unknown.

A bug you find on the way is not a proposal.
Wrong paths in a README, a stale default, a script that cannot run: list each one with its fix in the plan of edits of step 2, and fix it in the same change unless the user says to leave it.

Approval to add a recipe is not permission to run it: `references/verification.md` says what may run.
A recipe that needs a credential follows `references/credentials-in-recipes.md`.

## The table to print

Print the proposals before the question, the local ones first:

```text
  Recipes worth adding

  recipe        group   what it does                          runs                        evidence                 class
  test          core    Run the unit tests                    go test ./...               CI: test.yml, step 3     local
  lint          core    Report lint findings, change nothing  golangci-lint run           .golangci.yml            local
  release-dry   core    Build a snapshot, publish nothing     goreleaser --snapshot ...   .goreleaser.yaml         local
  release       core    Tag and publish a release             goreleaser release          CI: release.yml, token   privileged
  seed          db      Load the sample data                  scripts/seed.sh             README, "Setup"          unknown: needs DATABASE_URL
```

Say in one line what each is worth when the table does not make it obvious.
Then propose the groups once, over the existing recipes and the ones the user is likely to accept.

## In a review of an existing justfile

A mature justfile has most of its recipes.
Look for what is missing, and for the reverse: a recipe that no workflow, document or script mentions.
Report it; removing a recipe is the team's decision.
