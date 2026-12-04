#!/usr/bin/env bash
# Sets up and checks a trial of the justz skills on a public repository.
# The procedure that uses it is the trial-run skill in .agents/skills/, and
# the repositories tried so far are listed in docs/design/trials.md.
#
#   scripts/trial.sh setup <name> <owner/repo> [commit]   clone it, build justz, copy the skills
#   scripts/trial.sh check <name>                         check what the agent left, show its log
#
# Trials live in $JUSTZ_TRIALS (default: ${XDG_CACHE_HOME:-~/.cache}/justz-trials)/<name>:
#   repo/     a clone of the last 100 commits, or of [commit], where the agent works
#   bin/      justz built from this checkout
#   skills/   a copy of skills/justfile-authoring and skills/justz-cli
#   log.md    one line per command the agent ran
set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"

usage() {
    sed -n '2,13p' "$0" | sed 's/^# \{0,1\}//' >&2
    exit 2
}

fail() {
    echo "trial: $*" >&2
    exit 1
}

# One path component: a letter or digit first, so never "." or "..".
component='[A-Za-z0-9][A-Za-z0-9_.-]*'

# review_log prints every command of the log, and marks with "!" each line
# that holds a command to read closely: network, a build, a delete, gh, or a
# just run that is not inspection. Each command of a line is judged on its own,
# so "just --list && just build" is marked. The marks are cues for a reader,
# not a verdict: read the whole log.
review_log() {
    awk '
    function trim(s) { sub(/^[ \t(]+/, "", s); sub(/[ \t)]+$/, "", s); return s }
    {
        n = split($0, parts, /&&|\|\||;|\|/); mark = " "
        for (i = 1; i <= n; i++) {
            c = trim(parts[i])
            sub(/^(command|exec|env|sudo|time) +/, "", c)
            while (c ~ /^[A-Za-z_][A-Za-z0-9_]*=[^ ]* /) sub(/^[^ ]+ +/, "", c)
            if (c ~ /^(curl|wget|npm|npx|pnpm|yarn|bun|pip3?|uvx?|cargo|go|docker|podman|make|task|nox|gh|rm|bazel|bazelisk|mvn|gradle)( |$)/) mark = "!"
            if (c ~ /^\.\/(mvnw|gradlew)( |$)/) mark = "!"
            if (c ~ /^git( |$)/ && c ~ / (push|fetch|pull|clone|submodule)( |$)/) mark = "!"
            if (c ~ /^just( |$)/ && c !~ /^just( --unsorted)? (--list|--summary|--show|--dump|--version|--usage|--fmt --check|--unstable --fmt --check)( |$)/) mark = "!"
        }
        printf "%s %3d  %s\n", mark, NR, $0
    }' "$1"
}

cmd="${1:-}"
name="${2:-}"
if [[ "$cmd" == "review-log" ]]; then
    # For testing the marks: scripts/trial.sh review-log <file>
    review_log "$name"
    exit 0
fi
[[ "$name" =~ ^${component}$ ]] || usage

# The trial root must be a real directory owned by this user, so another user
# of the machine cannot redirect the clone or supply the binaries.
base="${JUSTZ_TRIALS:-${XDG_CACHE_HOME:-$HOME/.cache}/justz-trials}"
mkdir -p "$base"
[[ -L "$base" ]] && fail "$base is a symlink; use a real directory"
[[ -O "$base" ]] || fail "$base is not owned by you"
base="$(cd "$base" && pwd -P)"
dir="$base/$name"

setup() {
    repo="${1:-}"
    commit="${2:-}"
    [[ "$repo" =~ ^${component}/${component}$ ]] || fail "give the repository as owner/name"
    command -v gh >/dev/null || fail "gh is needed to confirm the repository is public"
    visibility="$(gh api "repos/$repo" --jq '.visibility')" || fail "cannot read $repo on GitHub"
    [[ "$visibility" == "public" ]] || fail "$repo is $visibility: trials run on public repositories only"

    # mkdir without -p claims the folder: it fails if a trial of that name exists.
    mkdir "$dir" 2>/dev/null || fail "$dir exists; pick another name for a rerun, such as ${name}2"
    mkdir "$dir/bin" "$dir/skills"
    git clone --quiet --depth 100 "https://github.com/$repo" "$dir/repo"
    if [[ -n "$commit" ]]; then
        git -C "$dir/repo" fetch --quiet --depth 100 origin "$commit"
        git -C "$dir/repo" checkout --quiet --detach FETCH_HEAD
    fi
    version="$(git -C "$root" describe --tags --always --dirty)"
    (cd "$root" && go build -ldflags "-X main.version=$version" -o "$dir/bin/justz" ./cmd/justz)
    cp -R "$root/skills/justfile-authoring" "$root/skills/justz-cli" "$dir/skills/"
    : >"$dir/log.md"

    echo "trial:   $dir"
    echo "repo:    $repo at $(git -C "$dir/repo" rev-parse --short=10 HEAD)"
    echo "justz:   $("$dir/bin/justz" --version) ($version)"
    echo "has:     $(git -C "$dir/repo" ls-tree --name-only HEAD |
        grep -iE '^(justfile|\.justfile|.*\.just|makefile|taskfile\.ya?ml|noxfile\.py|tox\.ini|package\.json|cargo\.toml|go\.mod|pyproject\.toml|build\.bazel|composer\.json|flake\.nix|agents\.md|ai_policy\.md|contributing\.md)$' |
        tr '\n' ' ' || true)"
}

check() {
    [[ -d "$dir/repo" ]] || fail "no trial at $dir"
    justz="$dir/bin/justz"
    [[ -x "$justz" ]] || fail "$justz is missing: the setup did not finish, so the check would use another justz"
    status=0
    cd "$dir/repo"

    echo "== $("$justz" --version), built for this trial"
    echo "== justz check --strict"
    "$justz" check --strict || status=1
    echo "== justz lint"
    "$justz" lint || status=1
    registry="$("$justz" assess --json | python3 -c 'import json,sys; print(json.load(sys.stdin).get("registryPath") or "")')"
    if [[ -n "$registry" ]]; then
        echo "== justz fmt --check $registry"
        "$justz" fmt --check "$registry" || status=1
    else
        echo "== no registry, so no fmt --check"
    fi

    echo "== files changed in the repository"
    git status --short
    echo "== files left next to the repository (expected: bin log.md repo skills)"
    ls -A "$dir"

    if [[ ! -r "$dir/log.md" ]]; then
        echo "== no readable log.md: the run cannot be audited" >&2
        return 1
    fi
    echo "== log: $(wc -l <"$dir/log.md") commands; ! marks one to read closely"
    review_log "$dir/log.md"
    return "$status"
}

case "$cmd" in
    setup) setup "${3:-}" "${4:-}" ;;
    check) check ;;
    *) usage ;;
esac
