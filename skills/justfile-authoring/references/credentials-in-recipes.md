# Credentials in recipes

Use this reference when a recipe needs a secret: a token, a password, an API key.
It covers where the read happens, how to hand the value to the one command that needs it, and how to keep it out of command lines and logs.
It works with any secret store; the examples use the 1Password CLI (`op`), and the read command of your store takes its place.

For the 1Password CLI itself (the approval prompt, sessions, empty values, WSL), use the `biometric-1password` skill: `npx skills add igorlino/agent-skills --skill biometric-1password`, <https://github.com/igorlino/agent-skills/tree/main/skills/biometric-1password>.

## Contents

- [Read the secret in the recipe, not at the top of the justfile](#read-the-secret-in-the-recipe-not-at-the-top-of-the-justfile)
- [Read it in the recipe that needs it](#read-it-in-the-recipe-that-needs-it)
- [A helper for several secrets](#a-helper-for-several-secrets)
- [Hand the secret to one command with `op run`](#hand-the-secret-to-one-command-with-op-run)
- [Keep the value out of command lines and logs](#keep-the-value-out-of-command-lines-and-logs)
- [What `justz lint` finds (0.6.0 or newer)](#what-justz-lint-finds-060-or-newer)
- [Summary](#summary)

## Read the secret in the recipe, not at the top of the justfile

A backtick at the top level of a justfile runs whenever `just` runs a recipe, including a recipe that never uses the value:

```just
# The mistake: every `just test` runs `op read`
registry_token := `op read --no-newline 'op://Vault/Registry/token'`

test:
    cargo test
```

With a store that asks for approval, every recipe then raises a prompt, and a recipe that needs no secret fails when nobody approves.
An agent that runs `just test` interrupts the operator for a secret the tests do not use.

Which commands run a top-level backtick, on just 1.59.0:

| Runs it | Does not run it |
| --- | --- |
| Any recipe, `just --evaluate`, `just --dump` | `just --list`, `--summary`, `--show`, `--groups`, `--dump --dump-format json`, and `justz help`, `check` and `lint` |

`set lazy` (just 1.48.0 or newer) runs a top-level backtick only for a recipe that uses its value; `--evaluate` and `--dump` still run it.
It limits the damage, and a read inside the recipe is still clearer: the recipe shows what it needs.

`env('REGISTRY_TOKEN')` at the top level reads the environment only, so it never prompts.
Its value reaches a recipe only through `{{ }}`, which puts it in the shell's command line (`justz lint` reports that as `secret-interpolated`), or as an environment variable with `set export`.
Without either, `$registry_token` in a recipe is an unset shell variable.
Read the variable in the recipe instead: `$REGISTRY_TOKEN`.

## Read it in the recipe that needs it

```just
helm env='sandbox':
    #!/usr/bin/env bash
    set -euo pipefail
    # A value already in the environment (CI, or the operator) skips the store.
    if [[ -z "${REGISTRY_TOKEN:-}" ]]; then
        REGISTRY_TOKEN="$(op read --no-newline 'op://Vault/Registry/token')"
    fi
    # A store can return an empty value with exit code 0: never use it.
    [[ -n "$REGISTRY_TOKEN" ]] || { echo "REGISTRY_TOKEN is empty" >&2; exit 1; }
    REGISTRY_PASSWORD="$REGISTRY_TOKEN" helmfile -f deploy/helmfile.yaml.gotmpl -e "{{ env }}" template
```

What it gives:

- The read happens only when someone runs `helm`.
- `REGISTRY_TOKEN=… just helm production` skips the store, so CI and an agent that already holds the value run it with no prompt.
- With `set -e`, a failed read stops the recipe; the length check stops an empty one.
- The value goes to `helmfile` as an environment variable, not as an argument.

Put the read before anything that costs time or money, so a refused prompt costs nothing.

## A helper for several secrets

When several recipes read secrets, put the references in one script that recipes source:

```bash
# scripts/secrets.sh: sourced by recipes. It holds references, never values.

# secret VAR REF prints $VAR when it is set, else reads REF from the store.
# It fails on a failed read and on an empty value.
secret() {
    local var="$1" ref="$2" value
    value="${!var:-}"
    if [[ -z "$value" ]]; then
        value="$(op read --no-newline "$ref")" || return 1
    fi
    [[ -n "$value" ]] || { echo "$var is empty" >&2; return 1; }
    printf '%s' "$value"
}
```

```just
sync:
    #!/usr/bin/env bash
    set -euo pipefail
    source scripts/secrets.sh
    SERVICE_TOKEN="$(secret SERVICE_TOKEN 'op://Vault/Service/token')"
    export SERVICE_TOKEN
    ./scripts/sync.sh
```

Assign first and export on the next line: `export SERVICE_TOKEN="$(secret …)"` returns the status of `export`, which is 0, so `set -e` misses a failed read.

The file is where to look for every secret a project uses, and where to change a reference.

## Hand the secret to one command with `op run`

`op run` reads an env file of references and starts one command with the values in its environment:

```bash
# .op.env: references, not values, so it is safe to commit
SERVICE_TOKEN=op://Vault/Service/token
DB_PASSWORD=op://Vault/Database/password
```

```just
sync:
    op run --env-file=.op.env -- ./scripts/sync.sh
```

Wrap the one command that needs the values, not `bash -c` around a script or a test runner whose output you will read: every process under it holds the values.
`op run` replaces a value in that output only where it appears unchanged; the `biometric-1password` skill covers that and the other limits.

## Keep the value out of command lines and logs

| Do not | Do |
| --- | --- |
| `echo "token: $TOKEN"` to confirm a read | `printf '%s' "$TOKEN" \| wc -c`: a length above zero confirms it |
| `curl -H "Authorization: Bearer $TOKEN" …`: the value is in `curl`'s arguments, which other local users can read | `printf 'Authorization: Bearer %s\n' "$TOKEN" \| curl -H @- …`: curl reads the header from stdin |
| `TOKEN="$(op read … 2>&1 \| tee -a deploy.log)"`: the error text, with the reference, goes to the log | Keep stderr on the terminal, and check the exit code and the length |
| `set -x` before the read: bash prints the assignment with its value (`+ TOKEN=…`) | Read first, then `set -x`; or wrap the read in `{ set +x; } 2>/dev/null` and `set -x` |

`$(cat)` does not keep a value off the command line: `curl -H "Authorization: $(cat)" < <(echo "$TOKEN")` expands `$(cat)` before `curl` starts, from the shell's own stdin, not from the redirect.

## What `justz lint` finds (0.6.0 or newer)

Two rules look at names only.
They never read, print or store a value.

- **`secret-parameter`**: a recipe parameter with a secret-like name (`token`, `password`, `secret`, `api_key`...).
  `just deploy S3CR3T` puts the value in the argument list of `just` itself, and with `set positional-arguments` in the recipe's shell too.
  It also stays in the shell history.
  Read the secret inside the recipe from the environment, a mode `0600` file or the secret store instead.
- **`secret-interpolated`**: a secret-like name inside `{{ }}` in a recipe that `just` runs line by line, including through an assignment (`tok := env('GH_TOKEN')`), a parameter default or a dependency argument.
  `just` replaces the text before the shell starts, so the value is in the shell's command line whatever the command is.
  Use the shell's own variable (`$GH_TOKEN`) so `just` does not put the value in the command line.
  What the shell then does with it is up to the command you run: a `curl -H "Authorization: $GH_TOKEN"` still shows it in `curl`'s arguments.
  Shebang and `[script]` recipes are not reported: their text goes to a temporary file.

What they do not see: a secret in the shell text itself (`curl -H "Authorization: Bearer $TOKEN"`, `docker run -e`, `sshpass -p`), a secret read through a backtick or `shell()`, a computed `env` name, and names such as `GH_PAT` or `DATABASE_URL` that no name list can tell from a plain value.
The table in "Keep the value out of command lines and logs" still applies to those.
Silence a wrong finding on one recipe with `[metadata('justz-ignore', 'secret-parameter')]` (or `secret-interpolated`), not to make the run pass.

## Summary

| Mistake | Effect | Fix |
| --- | --- | --- |
| A top-level backtick that reads a secret | Every recipe reads it, and with a prompting store every recipe prompts | Read it in the recipe that needs it, or `set lazy` |
| No environment override | CI and agents cannot run the recipe without the store | Check `${VAR:-}` first |
| No check of the exit code and the length | An empty value fails later, far from the cause | `set -e`, and `[[ -n "$VAR" ]]` |
| A secret as a parameter or in `{{ }}` | The value is in the process list and the shell history | Read it inside the recipe; `justz lint` reports both |
| A secret in a command's arguments | Other local users can read it | Environment variables, or stdin (`curl -H @-`) |
| A secret in a log or a trace | It stays there | Print lengths only; no `set -x` around the read |

See also [recipe-patterns.md](recipe-patterns.md) for environment overrides and validation, and [antipatterns.md](antipatterns.md) for other mistakes found in real justfiles.
