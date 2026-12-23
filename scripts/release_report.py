#!/usr/bin/env python3
"""What a new version of a pinned tool brings: a report for the pull request that raises it.

Usage:
    scripts/release_report.py compare <base> <head> <dir>
        For each tool whose pin changed and that has scripts/<tool>-compare.sh, run it with
        the old and the new version. Writes <dir>/<tool>.txt and <dir>/<tool>.exit.
        It runs downloaded programs: give it no credential.
    scripts/release_report.py report <base> <head> <dir> [--pr <number> --repo <owner/name>]
        Print the report. With --pr, write it as one comment on that pull request, set the
        labels breaking, security and broken, and add a comment when a flag is new.
        Runs nothing from <dir>, it only reads the text.

Release notes and compare output are text by other people. They go into the comment inside
code fences longer than any fence they hold, so they cannot mention, link or format, and a
reader (or an agent) must treat them as data.

Exit codes: 0 done, 1 a comparison failed or found a break, 2 wrong arguments or a
git or GitHub error.
Needs git, and gh for the release notes. Standard library only.
"""
import json
import os
import re
import subprocess
import sys

import pins

MARKER = "<!-- release-report -->"
FLAGS = ("breaking", "security", "broken")
LIMIT = 60000  # GitHub refuses a comment over 65536 characters
# Where the notes are, for a tool that is not a GitHub release.
NOTES = {"@anthropic-ai/claude-code": "anthropics/claude-code", "renovate": "renovatebot/renovate"}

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


def gh(*args, **kwargs):
    done = subprocess.run(("gh", "api") + args, stdout=subprocess.PIPE, stderr=subprocess.PIPE,
                          input=kwargs.get("data"))
    if done.returncode:
        sys.stderr.write(done.stderr.decode("utf-8", "replace"))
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
    return picked, reached


def fence(lines, most=40, width=300):
    """A code block no line can close."""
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


def tool_report(pin, old, releases, complete, code, compared, has_script, leftovers, log):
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
    if code == 1:
        flags.append("broken")
    facts = {
        "tool": pin.tool, "source": pin.dep, "old": pins.bare(old), "new": pins.bare(new),
        "releases": [r["tag_name"] for r in releases], "notes_complete": complete,
        "flags": flags, "compare_exit": code,
    }
    out = ["## %s %s to %s" % (pin.tool, pins.bare(old), pins.bare(new)), ""]
    out.append("Flags: %s." % (", ".join("**%s**" % f for f in flags) or "none"))
    if releases:
        links = ["[%s](%s)" % (r["tag_name"], r["html_url"]) for r in releases[-30:]]
        out.append("Releases in between: %d. %s" % (len(releases), ", ".join(links)))
    if not complete:
        out.append("**The release notes are missing or do not reach back to %s: read them by hand.**" % pins.bare(old))
    out += [""] + ["%s\n" % quote for quote in quotes]
    if not has_script:
        out.append("No `scripts/%s-compare.sh`: nothing was run on the two versions." % pin.tool)
    elif code is None:
        out.append("**The comparison gave no result: see the `compare` job.**")
    elif code not in (0, 1):
        out.append("**The comparison stopped with exit code %d:**\n\n%s" % (code, fence(compared)))
    else:
        out.append("`scripts/%s-compare.sh`: %s\n\n%s" % (
            pin.tool, "**it found a break**" if code else "it found no break", fence(compared, 60)))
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
        script = "scripts/%s-compare.sh" % pin.tool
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
    reports = []
    for pin, old in pins.changed(base, head):
        source = pin.dep if pin.source == "github-releases" else NOTES.get(pin.dep)
        releases, complete = releases_of(source, old, pin.version) if source else ([], False)
        code, compared = read_compare(folder, pin.tool)
        names = pins.git("ls-tree", "-r", "--name-only", head).splitlines()
        script = "scripts/%s-compare.sh" % pin.tool
        logs = [name for name in ("docs/%s-releases.md" % pin.tool, "docs/design/%s-releases.md" % pin.tool) if name in names]
        grep = subprocess.run(["git", "grep", "-lwF", "-e", pins.bare(old), head, "--"], stdout=subprocess.PIPE)
        leftovers = [line.split(":", 1)[1] for line in grep.stdout.decode("utf-8", "replace").splitlines()]
        reports.append(tool_report(pin, old, releases, complete, code, compared,
                                   script in names, leftovers, logs[0] if logs else None))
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
