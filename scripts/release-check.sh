#!/bin/sh
# Check that a release raises the version of every skill whose files changed
# since the previous release. Any file under skills/<name>/ ships to users, so
# a change to a reference counts, not only SKILL.md.
#
# Skill versions are raised when a release is prepared, not in each pull
# request. So the check runs only while a release is pending: when the latest
# release heading in CHANGELOG.md is newer than the latest release tag. Then it
# compares the working tree with that tag, so an uncommitted or untracked file
# counts too. On the tag itself it compares with the tag before.
#
# Usage: sh scripts/release-check.sh
# Needs the release tags: in CI, check out with fetch-depth 0.
set -eu

cd "$(dirname "$0")/.."

fail=0
err() {
    echo "error: $1" >&2
    fail=1
}

# version prints metadata.version from the SKILL.md on stdin.
version() {
    awk 'NR == 1 && $0 != "---" { exit }
         NR > 1 && $0 == "---" { exit }
         /^  version:/ { sub(/^  version:[ ]*/, ""); gsub(/["'\'' ]/, ""); print; exit }'
}

# newer OLD NEW succeeds when NEW is a higher major.minor.patch than OLD.
# A pre-release suffix is ignored: 1.1.0-rc.1 counts as 1.1.0.
newer() {
    awk -v o="${1%%-*}" -v n="${2%%-*}" 'BEGIN {
        split(o, a, "."); split(n, b, ".")
        for (i = 1; i <= 3; i++) {
            if (b[i] + 0 > a[i] + 0) exit 0
            if (b[i] + 0 < a[i] + 0) exit 1
        }
        exit 1
    }'
}

release="$(sed -n 's/^## \([0-9][0-9]*\.[0-9][0-9]*\.[0-9][0-9]*\) - [0-9-]*$/\1/p' CHANGELOG.md | head -n 1)"
[ -n "$release" ] || { echo "error: CHANGELOG.md has no release heading such as ## 1.2.3 - 2026-01-31" >&2; exit 1; }

# The latest release tag before HEAD: on a tag push, HEAD is the new tag.
head="$(git rev-parse HEAD)"
base=""
for tag in $(git tag --merged HEAD --sort=-v:refname 'v[0-9]*'); do
    if [ "$(git rev-list -n 1 "$tag")" != "$head" ]; then
        base="$tag"
        break
    fi
done
if [ -z "$base" ]; then
    if [ -n "${CI:-}" ]; then
        echo "error: no release tag in this clone: check out with fetch-depth 0" >&2
        exit 1
    fi
    echo "release-check: no release tag in this clone (a shallow clone?); skipped"
    exit 0
fi

if [ "v$release" = "$base" ]; then
    echo "release-check: no release pending (CHANGELOG.md is at $base); skipped"
    exit 0
fi
newer "${base#v}" "$release" || err "the latest release in CHANGELOG.md is $release, not higher than the tag $base"

checked=0
for skill_md in skills/*/SKILL.md; do
    dir="${skill_md%/SKILL.md}"
    name="${dir#skills/}"
    ver="$(version <"$skill_md")"
    # A skill that is new since the base has nothing to raise.
    old="$(git show "$base:$skill_md" 2>/dev/null | version)" || old=""
    [ -n "$old" ] || continue
    checked=$((checked + 1))
    if git diff --quiet "$base" -- "$dir" && [ -z "$(git ls-files --others --exclude-standard -- "$dir")" ]; then
        continue
    fi
    if [ "$old" = "$ver" ]; then
        err "$name: files changed since $base but metadata.version is still $ver: raise it"
    elif ! newer "$old" "$ver"; then
        err "$name: metadata.version went from $old to $ver: a changed skill needs a higher version"
    fi
done

if [ "$fail" -eq 0 ]; then
    echo "release-check: $checked skills checked against $base for release $release"
fi
exit "$fail"
