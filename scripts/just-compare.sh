#!/bin/sh
# Compare two releases of just on what justz and its skills rely on: the help
# text and the completions of just, its dumps and listings of every justfile
# in this repository, what justz prints for each fixture project, and a set of
# probes for the behaviour the justfile-authoring skill states. Then run the
# unit tests on the newer release.
#
# It prints "same" or "DIFF" for each comparison. A difference is not a
# failure: read each one and record it in docs/design/just-releases.md. The
# script fails only when it cannot run, or when the unit tests fail.
#
# It downloads both releases from github.com/casey/just and checks them
# against the SHA256SUMS of each release. Everything it writes goes to a new
# directory under ${TMPDIR:-/tmp}, which it prints and leaves in place.
#
# Usage: sh scripts/just-compare.sh <old> <new>     such as 1.59.0 1.60.0
# Needs: curl, tar, jq, go, and sha256sum or shasum. Linux and macOS only:
# CI covers Windows.
# Exit codes: 0 the unit tests pass on the newer release, 1 they fail, 2 it could
# not run.
set -eu

[ $# -eq 2 ] || { echo "usage: sh scripts/just-compare.sh <old> <new>" >&2; exit 2; }
old=$1
new=$2
for v in "$old" "$new"; do
    case $v in
        *[!0-9.]* | '') echo "error: '$v' is not a version such as 1.60.0" >&2; exit 2 ;;
    esac
done
[ "$old" != "$new" ] || { echo "error: the two versions are the same" >&2; exit 2; }

for tool in curl tar jq go git; do
    command -v "$tool" > /dev/null || { echo "error: $tool not found" >&2; exit 2; }
done
if command -v sha256sum > /dev/null; then
    sha256() { sha256sum "$1" | cut -d' ' -f1; }
elif command -v shasum > /dev/null; then
    sha256() { shasum -a 256 "$1" | cut -d' ' -f1; }
else
    echo "error: sha256sum or shasum not found" >&2
    exit 2
fi

case "$(uname -s)-$(uname -m)" in
    Linux-x86_64) target=x86_64-unknown-linux-musl ;;
    Linux-aarch64 | Linux-arm64) target=aarch64-unknown-linux-musl ;;
    Darwin-x86_64) target=x86_64-apple-darwin ;;
    Darwin-arm64) target=aarch64-apple-darwin ;;
    *) echo "error: no just archive is known for $(uname -s) $(uname -m)" >&2; exit 2 ;;
esac

root=$(cd "$(dirname "$0")/.." && pwd)
cd "$root"
work=$(mktemp -d "${TMPDIR:-/tmp}/just-compare.XXXXXX")
mkdir "$work/out" "$work/marks" "$work/probe"

# fetch VERSION downloads one release, checks it and unpacks its binary into
# $work/VERSION/just.
fetch() {
    archive="just-$1-$target.tar.gz"
    base="https://github.com/casey/just/releases/download/$1"
    mkdir "$work/$1"
    curl -fsSL -o "$work/$1/$archive" "$base/$archive"
    curl -fsSL -o "$work/$1/SHA256SUMS" "$base/SHA256SUMS"
    want=$(awk -v f="$archive" '{ name = $2; sub(/^\*/, "", name) } name == f { print $1 }' "$work/$1/SHA256SUMS")
    [ -n "$want" ] || { echo "error: $archive is not in the SHA256SUMS of just $1" >&2; exit 2; }
    [ "$(sha256 "$work/$1/$archive")" = "$want" ] || { echo "error: $archive does not match its checksum" >&2; exit 2; }
    tar -xzf "$work/$1/$archive" -C "$work/$1" just
}
fetch "$old"
fetch "$new"
go build -o "$work/justz" ./cmd/justz

n=0
diffs=0

# report LABEL compares the two outputs of comparison $n.
report() {
    if cmp -s "$work/out/$n.$old" "$work/out/$n.$new"; then
        echo "same  $1"
    else
        diffs=$((diffs + 1))
        echo "DIFF  $1"
        diff "$work/out/$n.$old" "$work/out/$n.$new" | head -n 24 | sed 's/^/      /'
    fi
}

# both LABEL ARGS... runs each just with ARGS in the current directory and
# compares the output and the exit code.
both() {
    label=$1
    shift
    n=$((n + 1))
    for v in "$old" "$new"; do
        code=0
        "$work/$v/just" "$@" > "$work/out/$n.$v" 2>&1 < /dev/null || code=$?
        echo "exit $code" >> "$work/out/$n.$v"
    done
    report "$label"
}

# both_json LABEL ARGS... is both for a JSON dump, compared with sorted keys so
# that a new field is one line of the difference.
both_json() {
    label=$1
    shift
    n=$((n + 1))
    for v in "$old" "$new"; do
        "$work/$v/just" "$@" 2> "$work/out/$n.$v.err" < /dev/null | jq -S . > "$work/out/$n.$v" 2>&1 || true
        cat "$work/out/$n.$v.err" >> "$work/out/$n.$v"
    done
    report "$label"
}

# with_justz LABEL DIR ARGS... runs justz with ARGS in DIR, once with each
# just first on PATH.
with_justz() {
    label=$1
    dir=$2
    shift 2
    n=$((n + 1))
    for v in "$old" "$new"; do
        code=0
        (cd "$dir" && PATH="$work/$v:$PATH" "$work/justz" "$@") > "$work/out/$n.$v" 2>&1 < /dev/null || code=$?
        echo "exit $code" >> "$work/out/$n.$v"
    done
    report "$label"
}

echo "== just $old and just $new ($target), outputs in $work"

echo "== the command line of just"
both "just --help" --help
for shell in bash zsh fish powershell elvish nushell; do
    both "just --completions $shell" --completions "$shell"
done

echo "== every justfile and module file in this repository"
git ls-files | grep -E '(^|/)\.?[Jj]ustfile$|\.just$' > "$work/justfiles"
while IFS= read -r f; do
    both_json "$f: --dump --dump-format json" --justfile "$f" --dump --dump-format json
    both "$f: --dump" --justfile "$f" --dump
    both "$f: --list" --justfile "$f" --list
    both "$f: --summary" --justfile "$f" --summary
done < "$work/justfiles"

echo "== justz on every project in this repository"
grep -E '(^|/)\.?[Jj]ustfile$' "$work/justfiles" > "$work/projects"
while IFS= read -r f; do
    dir=$(dirname "$f")
    with_justz "$dir: justz check --json" "$dir" check --json
    with_justz "$dir: justz lint --json" "$dir" lint --json
    with_justz "$dir: justz help" "$dir" help
    with_justz "$dir: justz help --expanded" "$dir" help --expanded
done < "$work/projects"

echo "== probes: what the justfile-authoring skill states about just"
cd "$work/probe"
mkdir m sub
cat > justfile << 'EOF'
set quiet
set fallback

mod m
mod _int
[private]
mod pm
mod? maybe

# First line of a comment block.
# Last line of a comment block.
two: # a trailing comment
    echo two

[doc('''
line one
line two
''')]
multi:
    echo multi

[private]
p:
    echo P

_q:
    echo Q

pass *args:
    echo "PASS:{{ args }}"

pos x:
    echo "POS:{{ x }}"

need +files:
    echo "NEED:{{ files }}"

c name="w" *rest:
    echo "name={{ name }} rest={{ rest }}"

[arg('tag', long='tag')]
opt tag='x' *rest:
    echo "OPT:{{ tag }} {{ rest }}"

[arg('help', long='help', value='yes')]
own help='no':
    echo "OWN:{{ help }}"

[no-cd]
where:
    basename "$(pwd)"

e := env('JUST_COMPARE_UNSET', 'fallback-value')

ev:
    echo {{ e }}

g:
    echo parent-g
EOF
cat > m/mod.just << 'EOF'
FOO := "a"

[arg('tag', long='tag')]
opt tag='x':
    echo "MOPT:{{ tag }} {{ FOO }}"

up:
    echo up

wd:
    basename "$(pwd)"

dirs:
    echo "$(basename {{ justfile_directory() }})" "$(basename {{ source_directory() }})"
EOF
printf 'x:\n    echo x\n' > _int.just
printf 'y:\n    echo y\n' > pm.just
printf 'set fallback\n\nlocal:\n    echo local\n' > sub/justfile

both "listing: --list" --list
both "listing: --list --list-submodules" --list --list-submodules
both "listing: --list m" --list m
both "listing: --unsorted --list m" --unsorted --list m
both "listing: --list --unsorted m (an error)" --list --unsorted m
both "listing: --summary" --summary
both "listing: --groups" --groups
both "listing: --show two" --show two
both "listing: --dump keeps or drops comments" --dump
both "listing: --usage opt" --usage opt
both "private: a private recipe runs" p
both "private: an underscore recipe runs" _q
both "private: a recipe of a private module runs" pm y
both "arguments: name and variadic" c n x y
both "arguments: a long option" opt --tag v
both "arguments: an unknown option (an error)" opt --nope
both "arguments: a required variadic with nothing (an error)" need
both "arguments: -- is forwarded" pass -- --group 3
both "arguments: an unknown recipe (an error)" nope
both "arguments: an override of a module variable (an error)" FOO=bar m opt
both "help: --help to a variadic" pass --help
both "help: --help to a positional" pos --help
both "help: --help to a recipe with an option" opt --help
both "help: -h to a recipe with an option" opt -h
both "help: --help after --" opt -- --help
both "help: --help to a recipe with its own --help" own --help
both "help: --help to a module" m --help
both "help: --help to a module recipe with an option" m opt --help
both "modules: settings do not carry (set quiet)" m up
both "modules: the working directory" m wd
both "modules: justfile_directory and source_directory" m dirs
both "modules: env() with a default" ev
cd sub
both "modules: [no-cd] from a subdirectory" where
both "modules: set fallback finds the parent recipe" g
cd ..

# Each line is one .env file. The recipe prints what just loaded from it.
printf 'set dotenv-load\n\nshow:\n    @env | grep "^V_" | sort\n' > dotenv.just
while IFS= read -r line; do
    printf '%s\n' "$line" > .env
    both ".env: $line" --justfile dotenv.just show
done << 'EOF'
V_A=plain
V_A=a#b
V_A=two words
V_A="two words" # a comment
V_A='single $V_B'
export V_A=exported
V_A=
V_A = spaced
V_A=it's
V_A=C:\Users\me
V_A=pa$$word
V_A=$(whoami)
V_A=$JUST_COMPARE_UNSET
V_A=${JUST_COMPARE_UNSET}
V_A=${JUST_COMPARE_UNSET:-fallback}
V_A=scheme://Some/path/field?attribute=x
EOF
# shellcheck disable=SC2016 # the file holds the references, unexpanded
printf 'V_A=one\nV_B=$V_A/x\nV_C=${V_A}/x\n' > .env
both ".env: a reference to a name with an underscore" --justfile dotenv.just show
printf 'V_A=one\r\nV_B="two"\r\n' > .env
both ".env: CRLF line endings" --justfile dotenv.just show
printf '\357\273\277V_A=one\n' > .env
both ".env: a byte order mark" --justfile dotenv.just show

# Which commands run a top-level backtick. Each run gets marker files of its
# own, so nothing has to be deleted between two runs.
cat > backtick.just << 'EOF'
x := `touch "$MARK.plain"; echo hi`
export y := `touch "$MARK.exported"; echo hi`

foo a='1':
    echo foo
EOF
{
    printf 'set lazy\n\n'
    cat backtick.just
} > backtick-lazy.just
for f in backtick.just backtick-lazy.just; do
    while IFS= read -r args; do
        n=$((n + 1))
        for v in "$old" "$new"; do
            MARK="$work/marks/$n.$v"
            export MARK
            # shellcheck disable=SC2086 # one line of the list is several arguments
            "$work/$v/just" --justfile "$f" $args > /dev/null 2>&1 < /dev/null || true
            plain=no
            exported=no
            [ ! -e "$MARK.plain" ] || plain=ran
            [ ! -e "$MARK.exported" ] || exported=ran
            echo "plain backtick: $plain, exported backtick: $exported" > "$work/out/$n.$v"
        done
        report "backtick, $f: just $args ($(cat "$work/out/$n.$new"))"
    done << 'EOF'
--list
--summary
--groups
--variables
--show foo
--usage foo
--dump
--dump --dump-format json
--dry-run foo
--evaluate
-c true
foo
EOF
done
cd "$root"

echo "== the unit tests, with just $new first on PATH"
tests=0
PATH="$work/$new:$PATH" go test -count=1 ./... > "$work/out/go-test" 2>&1 || tests=1
if [ "$tests" -eq 0 ]; then
    echo "pass  go test -count=1 ./..."
else
    echo "FAIL  go test -count=1 ./... (see $work/out/go-test)"
    grep -v '^ok' "$work/out/go-test" | head -n 40 | sed 's/^/      /'
fi

echo "== $n comparisons, $diffs differences; outputs in $work"
exit "$tests"
