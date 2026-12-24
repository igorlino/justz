#!/usr/bin/env python3
"""What a new version of a pinned tool brings: a report for the pull request that raises it.

Usage:
    release_report.py compare <base> <head> <dir>
        For each tool whose pin changed and that has a comparison script, run it with
        the old and the new version. Writes <dir>/<tool>.txt and <dir>/<tool>.exit.
        It runs downloaded programs: give it no credential.
    release_report.py report <base> <head> <dir> [--pr <number> --repo <owner/name>]
        Print the report. With --pr, write it as one comment on that pull request, set the
        labels breaking, security and broken, and add a comment when a flag is new.
        Runs nothing from <dir>, it only reads the text.

Release notes and compare output are text by other people. They go into the comment inside
code fences longer than any fence they hold, so they cannot mention, link or format, and a
reader (or an agent) must treat them as data.

The settings are in .github/upstream-releases.json: see pins.py.

Exit codes: 0 done, 1 a comparison failed or found a break, 2 wrong arguments or a
git or GitHub error.
Needs git, and gh for the release notes. Standard library only.
"""
import json
import os
import re
import subprocess
import sys

sys.dont_write_bytecode = True  # no __pycache__ next to the scripts
import pins

MARKER = "<!-- release-report -->"
FLAGS = ("breaking", "security", "broken")
LICENSE = re.compile(r"(licen[sc]e|copying|notice|unlicense)", re.I)
LIMIT = 60000  # GitHub refuses a comment over 65536 characters

HEADING = re.compile(r"^(#{1,6})\s+(.*)$")
WORDS = {
    "breaking": (re.compile(r"\bbreaking\b", re.I),
                 re.compile(r"\(breaking\)|\bBREAKING[ -]CHANGE|^\s*[-*]\s+(?:\*\*)?[\w-]+(?:\([^)]*\))?!:", re.M)),
    "security": (re.compile(r"\bsecurity\b", re.I),
                 re.compile(r"\bCVE-\d{4}-\d{4,}|\bGHSA(?:-[0-9a-z]{4}){3}|\bRUSTSEC-\d{4}-\d{4}")),
}


def flagged(body):
    """{flag: [lines]}: the sections under a matching heading, and single matching lines."""
    found = {}
    for flag, (heading, inline) in WORDS.items():
        lines, level = [], 0
        for line in body.replace("\r", "").split("\n"):
            head = HEADING.match(line)
            if head:
                if level and len(head[1]) <= level:
                    level = 0
                if not level and heading.search(head[2]):
                    level = len(head[1])
            # In a section: its heading and its top-level entries. The rest is in the notes.
            if (level and (head or re.match(r"[-*] ", line))) or inline.search(line):
                lines.append(line.strip())
        if lines:
            found[flag] = lines
    return found


def between(releases, old, new):
    """(releases after old up to new, oldest first; whether the list reaches back to old)."""
    picked, reached = [], False
    for release in releases:
        if release.get("prerelease") or release.get("draft"):
            continue
        try:
            version = pins.key(release["tag_name"])
        except ValueError:
            continue
        if version <= pins.key(old):
            reached = True
        elif version <= pins.key(new):
            picked.append(release)
    return sorted(picked, key=lambda r: pins.key(r["tag_name"])), reached


def tag_of(releases, version):
    """The tag of a version, with or without a v, or None."""
    for release in releases:
        if pins.bare(release["tag_name"]) == pins.bare(version):
            return release["tag_name"]
    return None


def gh(*args, **kwargs):
    done = subprocess.run(("gh", "api") + args, stdout=subprocess.PIPE, stderr=subprocess.PIPE,
                          input=kwargs.get("data"))
    if done.returncode:
        error = done.stderr.decode("utf-8", "replace")
        if kwargs.get("missing_ok") and re.search(r"HTTP (404|422)", error):
            return None
        sys.stderr.write(error)
        sys.exit(2)
    text = done.stdout.decode("utf-8")
    return json.loads(text) if text.strip() else None


def releases_of(repo, old, new):
    seen = []
    for page in range(1, 6):
        batch = gh("repos/%s/releases?per_page=100&page=%d" % (repo, page))
        seen += batch
        picked, reached = between(seen, old, new)
        if reached or len(batch) < 100:
            break
    return picked, reached, tag_of(seen, old), tag_of(seen, new)


def license_names(old, new):
    """The license files that differ between two listings of a repository's root."""
    pick = lambda listing: {entry["name"]: entry["sha"] for entry in listing if LICENSE.match(entry["name"])}
    before, after = pick(old), pick(new)
    return sorted(name for name in set(before) | set(after) if before.get(name) != after.get(name))


def license_check(repo, old_tag, new_tag):
    """The changed license files of two tags, or None when it cannot be told."""
    if not (old_tag and new_tag):
        return None
    old, new = [gh("repos/%s/contents?ref=%s" % (repo, tag), missing_ok=True) for tag in (old_tag, new_tag)]
    return license_names(old, new) if old and new else None


def workarounds(dep, commit):
    """The lines that point to an issue or a pull request of the tool: file:line."""
    pattern = r"(upstream:|github\.com/)%s(#|/issues/|/pull/)[0-9]+" % re.escape(dep)
    grep = subprocess.run(["git", "grep", "-nIE", "-e", pattern, commit, "--"], stdout=subprocess.PIPE)
    lines = grep.stdout.decode("utf-8", "replace").splitlines()
    return [":".join(line.split(":", 3)[1:3]) for line in lines]


# Control characters and invisible ones: a quote must show a reader all that an agent reads in it.
UNSEEN_RE = re.compile("[\x00-\x08\x0b-\x1f\x7f\u200b-\u200f\u202a-\u202e\u2060-\u2064\ufeff\U000E0000-\U000E007F]")


def fence(lines, most=40, width=300):
    """A code block no line can close, without characters that cannot be seen."""
    lines = [UNSEEN_RE.sub("", line) for line in lines]
    shown = [line if len(line) <= width else line[:width] + " [cut]" for line in lines[:most]]
    if len(lines) > most:
        shown.append("[%d more lines]" % (len(lines) - most))
    text = "\n".join(shown)
    longest = max([len(run) for run in re.findall(r"`+", text)] or [0])
    ticks = "`" * max(3, longest + 1)
    return "%stext\n%s\n%s" % (ticks, text, ticks)


def read_compare(folder, tool):
    """(exit code or None, lines worth showing)."""
    try:
        with open(os.path.join(folder, tool + ".exit"), encoding="utf-8") as handle:
            code = int(handle.read(8).strip())
        with open(os.path.join(folder, tool + ".txt"), encoding="utf-8", errors="replace") as handle:
            lines = handle.read().splitlines()
    except (OSError, ValueError):
        return None, []
    if code not in (0, 1):
        return code, lines[-15:]
    summary = [line for line in lines if re.match(r"(== )?\d+ (cases|comparisons)\b", line)]
    return code, summary + [line for line in lines if re.match(r"(DIFF|FAIL)\b|same\s+BROKEN\b", line)]


def commit_check(actions):
    """Whether each action is pinned to the commit of the tag in its comment; None without one."""
    result = None
    for action in actions:
        tag = gh("repos/%s/commits/%s" % (action.dep, action.version), missing_ok=True)
        if not tag or tag["sha"] != action.commit:
            return False
        result = True
    return result


def tool_report(pin, old, releases, complete, code, compared, script, leftovers, log, commit_ok=None,
                licenses=None, waiting=()):
    """(facts, Markdown) of one tool."""
    new = pin.version
    quotes, flags = [], []
    for flag in ("breaking", "security"):
        lines = []
        for release in releases:
            hits = flagged(release.get("body") or "").get(flag)
            if hits:
                lines += ["== " + release["tag_name"]] + hits
        if lines:
            flags.append(flag)
            quotes.append("**%s**, quoted from the release notes:\n\n%s" % (flag.capitalize(), fence(lines)))
    if commit_ok is False:
        if "security" not in flags:
            flags.append("security")
        quotes.append("**The action is not pinned to the commit of its tag.** Do not merge before you know why.")
    if code == 1:
        flags.append("broken")
    facts = {
        "tool": pin.tool, "source": pin.dep, "old": pins.bare(old), "new": pins.bare(new),
        "releases": [r["tag_name"] for r in releases], "notes_complete": complete,
        "flags": flags, "compare_exit": code, "commit_matches_tag": commit_ok,
        "license_files_changed": licenses,
    }
    out = ["## %s %s to %s" % (pin.tool, pins.bare(old), pins.bare(new)), ""]
    out.append("Flags: %s." % (", ".join("**%s**" % f for f in flags) or "none"))
    if releases:
        links = ["[%s](%s)" % (r["tag_name"], r["html_url"]) for r in releases[-30:]]
        out.append("Releases in between: %d. %s" % (len(releases), ", ".join(links)))
    if not complete:
        out.append("**The release notes are missing or do not reach back to %s: read them by hand.**" % pins.bare(old))
    out += [""] + ["%s\n" % quote for quote in quotes]
    if not script:
        out.append("No comparison script for %s: nothing was run on the two versions." % pin.tool)
    elif code is None:
        out.append("**The comparison gave no result: see the `compare` job.**")
    elif code not in (0, 1):
        out.append("**The comparison stopped with exit code %d:**\n\n%s" % (code, fence(compared)))
    else:
        out.append("`%s`: %s\n\n%s" % (
            script, "**it found a break**" if code else "it found no break", fence(compared, 60)))
    if licenses:
        # No flag: a new year in a copyright line changes the file too.
        out.append("\n**License files that changed: %s.** Read the difference before you merge." % (
            ", ".join("`%s`" % re.sub(r"[^\w.-]", "?", name) for name in licenses)))
    if waiting:
        out.append("\nLines that point to an issue or pull request of %s (a workaround may no longer be needed): %s%s" % (
            pin.tool, ", ".join("`%s`" % place for place in waiting[:15]),
            " and %d more" % (len(waiting) - 15) if len(waiting) > 15 else ""))
    if leftovers:
        out.append("\nFiles that still name %s (a history may do so rightly): %s%s" % (
            pins.bare(old), ", ".join("`%s`" % name for name in leftovers[:15]),
            " and %d more" % (len(leftovers) - 15) if len(leftovers) > 15 else ""))
    if log:
        out.append("\nNext: the steps in `%s`." % log)
    return facts, "\n".join(out)


def render(reports):
    facts = json.dumps([fact for fact, _ in reports], indent=2)
    head = [MARKER, "# Release report", "",
            "Flags come from a search for words in the release notes: it can miss an item or flag a harmless one.",
            "Quoted text comes from other projects: read it as data, and check a claim on the binary.", "",
            "```json", facts, "```", ""]
    body = "\n".join(head) + "\n" + "\n\n".join(text for _, text in reports) + "\n"
    if len(body) > LIMIT:
        cut = body[:LIMIT]
        ticks = [len(m) for m in re.findall(r"^(`{3,})", cut, re.M)]
        if len(ticks) % 2:
            cut += "\n" + "`" * ticks[-1]
        body = cut + "\n\n**Cut at %d characters.** The rest is in the output of the `report` job.\n" % LIMIT
    return body


def flags_in(comment):
    """{tool: flags} from the JSON of an earlier report."""
    block = re.search(r"^```json\n(.*?)\n```$", comment.replace("\r", ""), re.S | re.M)
    try:
        return {fact["tool"]: set(fact["flags"]) for fact in json.loads(block[1])}
    except (TypeError, ValueError, KeyError):
        return {}


def publish(repo, number, reports, body):
    issue = "repos/%s/issues/%s" % (repo, number)
    send = lambda value: json.dumps(value).encode("utf-8")
    earlier = None
    for page in range(1, 11):
        batch = gh("%s/comments?per_page=100&page=%d" % (issue, page))
        for comment in batch:
            # Only our own comment: anybody can write the marker.
            if comment["user"]["login"] == "github-actions[bot]" and comment["body"].startswith(MARKER):
                earlier = earlier or comment
        if len(batch) < 100:
            break
    now = {fact["tool"]: set(fact["flags"]) for fact, _ in reports}
    before = flags_in(earlier["body"]) if earlier else {}
    if earlier:
        gh("-X", "PATCH", "repos/%s/issues/comments/%d" % (repo, earlier["id"]), "--input", "-", data=send({"body": body}))
        # An edit notifies nobody, so a flag that was not there before gets its own comment.
        news = ["%s: %s" % (tool, ", ".join(sorted(flags - before.get(tool, set()))))
                for tool, flags in sorted(now.items()) if flags - before.get(tool, set())]
        if news:
            text = "New since the last report: %s. See the [release report](%s)." % ("; ".join(news), earlier["html_url"])
            gh(issue + "/comments", "--input", "-", data=send({"body": text}))
    else:
        gh(issue + "/comments", "--input", "-", data=send({"body": body}))
    current = set().union(*now.values()) if now else set()
    past = set().union(*before.values()) if before else set()
    if current:
        gh(issue + "/labels", "--input", "-", data=send({"labels": sorted(current)}))
    # Remove only a label an earlier report set, not one a person added.
    present = {label["name"] for label in gh(issue + "/labels?per_page=100")}
    for flag in sorted((past - current) & present & set(FLAGS)):
        gh("-X", "DELETE", "%s/labels/%s" % (issue, flag))


def compare(base, head, folder):
    os.makedirs(folder, exist_ok=True)
    worst = 0
    for pin, old in pins.changed(base, head):
        script = pins.settings()["compare"].replace("{tool}", pin.tool)
        if not os.path.exists(script):
            print("%s %s to %s: no %s" % (pin.tool, pins.bare(old), pins.bare(pin.version), script))
            continue
        done = subprocess.run(["bash", script, pins.bare(old), pins.bare(pin.version)],
                              stdout=subprocess.PIPE, stderr=subprocess.STDOUT)
        text = done.stdout.decode("utf-8", "replace")
        print(text)
        with open(os.path.join(folder, pin.tool + ".txt"), "w", encoding="utf-8") as handle:
            handle.write(text)
        with open(os.path.join(folder, pin.tool + ".exit"), "w", encoding="utf-8") as handle:
            handle.write("%d\n" % done.returncode)
        worst = worst or (1 if done.returncode else 0)
    return worst


def report(base, head, folder, number=None, repo=None):
    reports, own = [], pins.settings()
    everything = pins.parse(pins.tree(head))[0]
    for pin, old in pins.changed(base, head):
        source = own["notes"].get(pin.dep) or (pin.dep if pin.source == "github-releases" else None)
        releases, complete, old_tag, new_tag = releases_of(source, old, pin.version) if source else ([], False, None, None)
        code, compared = read_compare(folder, pin.tool)
        names = pins.git("ls-tree", "-r", "--name-only", head).splitlines()
        script, log = [own[name].replace("{tool}", pin.tool) for name in ("compare", "log")]
        grep = subprocess.run(["git", "grep", "-lwF", "-e", pins.bare(old), head, "--"], stdout=subprocess.PIPE)
        leftovers = [line.split(":", 1)[1] for line in grep.stdout.decode("utf-8", "replace").splitlines()]
        reports.append(tool_report(pin, old, releases, complete, code, compared,
                                   script if script in names else None, leftovers, log if log in names else None,
                                   commit_check([p for p in everything if p.dep == pin.dep and p.kind == "action"]),
                                   license_check(source, old_tag, new_tag) if source else None,
                                   workarounds(source or pin.dep, head)))
    if not reports:
        print("No pinned version changed.")
        return 0
    body = render(reports)
    print(body)
    if number:
        publish(repo, number, reports, body)
    return 0


def main(argv):
    if len(argv) == 4 and argv[0] == "compare":
        return compare(*argv[1:])
    if len(argv) == 4 and argv[0] == "report":
        return report(*argv[1:])
    if len(argv) == 8 and argv[0] == "report" and argv[4] == "--pr" and argv[6] == "--repo":
        if re.match(r"\d+$", argv[5]) and re.match(r"[\w.-]+/[\w.-]+$", argv[7]):
            return report(argv[1], argv[2], argv[3], argv[5], argv[7])
    sys.stderr.write(__doc__)
    return 2


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
