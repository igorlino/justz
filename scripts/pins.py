#!/usr/bin/env python3
"""The tool versions this repository pins, read from their `# renovate:` comments.

A pin is a line under a comment such as
    # renovate: datasource=github-releases depName=astral-sh/uv
and also a `uses: owner/repo@<commit> # v1.2.3` line whose owner/repo has such a
comment elsewhere: the action of a pinned tool.

Usage:
    pins.py list                      every pin of the working tree
    pins.py check                     exit 1 when a comment has no readable version
                                              under it, or two pins of one tool disagree
    pins.py changed <base> <head>     the tools whose pin differs between the merge
                                              base of two commits and the second: name, old, new

Settings, all optional, in .github/upstream-releases.json:
    files     the files that may hold a pin, as patterns where * also matches a slash
    notes     {name: "owner/repo"}: where the release notes of an npm or PyPI tool are
    compare   the comparison script of a tool, with {tool} for its name
    log       the release log of a tool, with {tool} for its name

Exit codes: 0 done, 1 a check fails, 2 wrong arguments, bad settings or a git error.
Needs git. Standard library only.
"""
import collections
import fnmatch
import json
import re
import subprocess
import sys

# The same in every repository that has a copy: change the settings, not this file. A copy with
# a lower number than the one in the upstream-release-assistant skill is old: copy it again.
VERSION = "0.1.0"
SETTINGS = ".github/upstream-releases.json"
DEFAULTS = {
    "files": [".github/workflows/*.yml", ".github/workflows/*.yaml", "scripts/*.sh"],
    "notes": {},
    "compare": "scripts/{tool}-compare.sh",
    "log": "docs/{tool}-releases.md",
}
MARK = re.compile(r"^\s*# renovate: datasource=")
FIELDS = re.compile(r"^\s*# renovate: datasource=([a-z-]+) depName=(\S+)(?: extractVersion=\S+)?$")
VALUE = re.compile(r"[:=]\s*[\"']?(v?\d+(?:\.\d+)+)(?=[\"'\s]|$)")
ACTION = re.compile(r"^\s*(?:- )?uses:\s*([\w.-]+/[\w.-]+)@([0-9a-f]{40})\s+#\s*(v?\d+(?:\.\d+)+)\s*$")

Pin = collections.namedtuple("Pin", "tool source dep version file line kind commit")


def settings():
    """The defaults, with what .github/upstream-releases.json sets."""
    merged = dict(DEFAULTS)
    try:
        with open(SETTINGS, encoding="utf-8") as handle:
            own = json.load(handle)
    except FileNotFoundError:
        return merged
    except ValueError as error:
        sys.stderr.write("error: %s is not valid JSON: %s\n" % (SETTINGS, error))
        sys.exit(2)
    wrong = [name for name, value in own.items()
             if name not in DEFAULTS or not isinstance(value, type(DEFAULTS[name]))] if isinstance(own, dict) else ["the file"]
    if wrong:
        sys.stderr.write("error: %s: unknown setting or wrong type: %s\n" % (SETTINGS, ", ".join(sorted(wrong))))
        sys.exit(2)
    merged.update(own)
    return merged


def git(*args):
    done = subprocess.run(("git",) + args, stdout=subprocess.PIPE, stderr=subprocess.PIPE)
    if done.returncode:
        sys.stderr.write(done.stderr.decode("utf-8", "replace"))
        sys.exit(2)
    return done.stdout.decode("utf-8", "replace")


def short(dep):
    """casey/just -> just: the name in scripts/<tool>-compare.sh and <tool>-releases.md."""
    return dep.rsplit("/", 1)[-1]


def bare(version):
    return version[1:] if version.startswith("v") else version


def key(version):
    """1.10.0 sorts after 1.9.0."""
    return tuple(int(part) for part in bare(version).split("."))


def parse(files):
    """(pins, errors) of {path: text}."""
    pins, errors, actions = [], [], []
    for path in sorted(files):
        lines = files[path].splitlines()
        for n, line in enumerate(lines, 1):
            if MARK.match(line):
                fields = FIELDS.match(line)
                below = lines[n] if n < len(lines) else ""
                value = VALUE.search(below)
                if not fields:
                    errors.append("%s:%d: this '# renovate:' comment is not in the form renovate.json reads" % (path, n))
                elif not value:
                    errors.append("%s:%d: no version on the line below the '# renovate:' comment" % (path, n))
                else:
                    pins.append(Pin(short(fields[2]), fields[1], fields[2], value[1], path, n + 1, "version", None))
            action = ACTION.match(line)
            if action:
                actions.append(Pin(short(action[1]), "github-releases", action[1], action[3], path, n, "action", action[2]))
    marked = {pin.dep for pin in pins}
    pins += [pin for pin in actions if pin.dep in marked]
    seen = {}
    for pin in pins:
        first = seen.setdefault(pin.dep, pin)
        if bare(first.version) != bare(pin.version):
            errors.append("%s:%d: %s is %s here and %s in %s:%d" % (
                pin.file, pin.line, pin.dep, pin.version, first.version, first.file, first.line))
    return pins, errors


def wanted(listing):
    """The names of a NUL-separated list that a "files" pattern matches."""
    patterns = settings()["files"]
    return [name for name in listing.split("\0") if name and any(fnmatch.fnmatchcase(name, p) for p in patterns)]


def tree(commit=None):
    """{path: text} of the files that may hold a pin, in the working tree or in a commit."""
    if commit is None:
        files = {}
        for name in wanted(git("ls-files", "-z")):
            with open(name, encoding="utf-8") as handle:
                files[name] = handle.read()
        return files
    return {name: git("show", "%s:%s" % (commit, name)) for name in wanted(git("ls-tree", "-r", "-z", "--name-only", commit))}


def changed(base, head):
    """[(pin at the head, old version)], one for each tool whose version differs."""
    start = git("merge-base", base, head).strip()
    before = {}
    for pin in parse(tree(start))[0]:
        before.setdefault(pin.dep, pin.version)
    out, done = [], set()
    for pin in parse(tree(head))[0]:
        old = before.get(pin.dep)
        if old and pin.dep not in done and bare(old) != bare(pin.version):
            done.add(pin.dep)
            out.append((pin, old))
    return out


def main(argv):
    if argv == ["list"] or argv == ["check"]:
        pins, errors = parse(tree())
        if argv == ["list"]:
            for pin in pins:
                print("%s\t%s\t%s\t%s:%d" % (pin.tool, pin.version, pin.dep, pin.file, pin.line))
        for error in errors:
            print("error: " + error, file=sys.stderr)
        if errors:
            return 1
        if argv == ["check"]:
            print("pins: %d pinned versions of %d tools read, and they agree" % (len(pins), len({p.dep for p in pins})))
        return 0
    if len(argv) == 3 and argv[0] == "changed":
        for pin, old in changed(argv[1], argv[2]):
            print("%s\t%s\t%s" % (pin.tool, bare(old), bare(pin.version)))
        return 0
    sys.stderr.write(__doc__)
    return 2


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
