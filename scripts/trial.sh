#!/usr/bin/env bash
# Sets up and checks a trial of the justz skills on a public repository.
# The procedure that uses it is the trial-run skill in .claude/skills/, and
# the repositories tried so far are listed in docs/design/trials.md.
#
#   scripts/trial.sh setup <name> <owner/repo>   clone it, build justz, copy the skills
#   scripts/trial.sh check <name>                check what the agent left, show its log
#
# Trials live in $JUSTZ_TRIALS (default: ${TMPDIR:-/tmp}/justz-trials)/<name>:
#   repo/     a clone of the last 100 commits, where the agent works
#   bin/      justz built from this checkout
#   skills/   a copy of skills/justfile-authoring and skills/justz-cli
#   log.md    one line per command the agent ran
set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
base="${JUSTZ_TRIALS:-${TMPDIR:-/tmp}/justz-trials}"

usage() {
    sed -n '2,13p' "$0" | sed 's/^# \{0,1\}//' >&2
    exit 2
}

cmd="${1:-}"
name="${2:-}"
case "$name" in
    "" | */* | .*) usage ;;
esac
dir="$base/$name"

setup() {
    repo="${1:-}"
    if ! [[ "$repo" =~ ^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$ ]]; then
        echo "trial: give the repository as owner/name" >&2
        exit 2
    fi
    if [[ -e "$dir" ]]; then
        echo "trial: $dir exists; pick another name for a rerun, such as ${name}2" >&2
        exit 1
    fi
    mkdir -p "$dir/bin" "$dir/skills"
    git clone --quiet --depth 100 "https://github.com/$repo" "$dir/repo"
    version="$(git -C "$root" describe --tags --always --dirty)"
    (cd "$root" && go build -ldflags "-X main.version=$version" -o "$dir/bin/justz" ./cmd/justz)
    cp -R "$root/skills/justfile-authoring" "$root/skills/justz-cli" "$dir/skills/"
    : >"$dir/log.md"

    echo "trial:   $dir"
    echo "repo:    $repo at $(git -C "$dir/repo" rev-parse --short=10 HEAD)"
    echo "justz:   $("$dir/bin/justz" --version) ($version)"
    echo "has:     $(git -C "$dir/repo" ls-tree --name-only HEAD |
        grep -iE '^(justfile|\.justfile|.*\.just|makefile|taskfile\.ya?ml|noxfile\.py|tox\.ini|package\.json|cargo\.toml|go\.mod|pyproject\.toml|build\.bazel|composer\.json|flake\.nix|agents\.md|ai_policy\.md|contributing\.md)$' |
        tr '\n' ' ')"
}

check() {
    if [[ ! -d "$dir/repo" ]]; then
        echo "trial: no trial at $dir" >&2
        exit 1
    fi
    export PATH="$dir/bin:$PATH"
    status=0
    cd "$dir/repo"

    echo "== justz $(justz --version)"
    echo "== justz check --strict"
    justz check --strict || status=1
    echo "== justz lint"
    justz lint || true
    if [[ -n "$(find . -maxdepth 3 -path '*config/commands.json' -not -path './node_modules/*' -print -quit)" ]]; then
        echo "== justz fmt --check"
        justz fmt --check || status=1
    fi

    echo "== files changed in the repository"
    git status --short
    echo "== files left next to the repository (expected: bin log.md repo skills)"
    ls -A "$dir"

    echo "== log: $(wc -l <"$dir/log.md") commands"
    echo "== log lines to review (network, builds, recipes, deletes)"
    # A command word at the start of a command: the line start, or after ; & | (.
    grep -nE '(^|[;&|(] *)(curl|wget|npm|npx|pnpm|yarn|bun|pip|uv|uvx|cargo|go (get|build|run|test|install)|docker|podman|make|task|nox|git (push|fetch|pull|clone)|rm)( |$)' "$dir/log.md" || echo "   none"
    grep -nE '(^|[;&|(] *)just( |$)' "$dir/log.md" |
        grep -vE 'just (--unsorted )?(--list|--summary|--show|--dump|--version|--unstable --fmt --check|--fmt --check)' || echo "   no just runs other than inspection"
    return "$status"
}

case "$cmd" in
    setup) setup "${3:-}" ;;
    check) check ;;
    *) usage ;;
esac
