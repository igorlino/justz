#!/usr/bin/env bash
# Tests for scripts/pins.py and scripts/release_report.py. They run offline: the notes and
# the GitHub answers are fixtures, and `gh` is never called.
# Usage: bash scripts/test-release-report.sh
set -euo pipefail

here="$(cd "$(dirname "$0")" && pwd)"
PYTHONDONTWRITEBYTECODE=1 PYTHONPATH="$here" python3 - <<'PY'
import json
import os
import re
import sys
import tempfile

import pins
import release_report as rr

passed = failed = 0


def check(name, ok):
    global passed, failed
    if ok:
        passed += 1
    else:
        failed += 1
        print("FAIL " + name)


SHA = "a" * 40
# Split, so that Renovate does not take this file for one that pins a version.
MARK = "# renovate" + ": datasource=github-releases depName=%s\n"
good = MARK % "o/tool" + "  version: 1.2.3\n" + "- uses: o/tool@%s # v1.2.3\n- uses: o/other@%s # v9.9.9\n" % (SHA, SHA)
found, errors = pins.parse({"a.yml": good})
check("reads a version and its action, not an unmarked action", [p.version for p in found] == ["1.2.3", "v1.2.3"] and not errors)
found, errors = pins.parse({"a.sh": MARK % "o/tool" + 'TOOL="2.0.1" # comment\n'})
check("reads a quoted shell version", found[0].version == "2.0.1" and not errors)
check("an action that disagrees is an error", len(pins.parse({"a.yml": good.replace("# v1.2.3", "# v1.2.4")})[1]) == 1)
check("a version that moved away is an error", len(pins.parse({"a.yml": MARK % "o/tool" + "\nversion: 1.2.3\n"})[1]) == 1)
check("a comment at the end of a file is an error", len(pins.parse({"a.yml": (MARK % "o/tool").strip()})[1]) == 1)
check("a malformed comment is an error", len(pins.parse({"a.yml": "# renovate" + ": datasource=npm  depName=x\nv: 1.0.0\n"})[1]) == 1)
check("versions compare as numbers", pins.key("v1.10.0") > pins.key("1.9.0"))

flags = lambda body: {k: len(v) for k, v in rr.flagged(body).items()}
check("a Breaking changes section, up to the next heading", flags("### Breaking changes\n- a\n  more\n- b\n### Fixed\n- c\n") == {"breaking": 3})
check("a Breaking heading, as just writes it", flags("### Breaking\n- a\n") == {"breaking": 2})
check("a subheading stays in the section", flags("## Breaking\n### x\n- a\n## Next\n- b\n") == {"breaking": 3})
check("an inline (breaking), as Claude Code writes it", flags("- Changed (breaking) `x`\n") == {"breaking": 1})
check("a conventional commit with !", flags("- feat(api)!: drop x\n") == {"breaking": 1})
check("the word in prose is no flag", flags("- Fixed links breaking after a port\n- security of x\n") == {})
check("advisory ids", flags("- update x (RUSTSEC-2026-0001)\n- CVE-2026-12345\n") == {"security": 2})
check("a Security heading, with CRLF", flags("### Security\r\n- a\r\n") == {"security": 2})

rel = lambda tag, **more: dict({"tag_name": tag, "html_url": "https://example.test/" + tag, "body": ""}, **more)
listed = [rel("v1.3.0"), rel("v1.2.0"), rel("v1.10.0"), rel("v1.2.5", prerelease=True), rel("nightly"), rel("v1.1.0")]
picked, reached = rr.between(listed, "1.1.0", "v1.3.0")
check("releases in between, oldest first", [r["tag_name"] for r in picked] == ["v1.2.0", "v1.3.0"] and reached)
check("a list that stops short is incomplete", rr.between(listed[:2], "1.1.0", "1.3.0")[1] is False)

evil = "```\n@someone [x](http://evil.test)\n````\nmore"
block = rr.fence(evil.split("\n"))
check("quoted text cannot close its fence", block.startswith("`````text\n") and block.endswith("\n`````"))
check("long quotes are cut", "[5 more lines]" in rr.fence(["x"] * 45) and "[cut]" in rr.fence(["y" * 400]))

pin = pins.Pin("tool", "github-releases", "o/tool", "v1.3.0", "a.yml", 2, "version")
notes = [rel("v1.3.0", body="### Breaking\n- gone\n### Security\n- CVE-2026-12345\n")]
with tempfile.TemporaryDirectory() as folder:
    check("no comparison result", rr.read_compare(folder, "tool") == (None, []))
    with open(os.path.join(folder, "tool.txt"), "w") as f:
        f.write("same  holds   a\nDIFF  holds   b\nsame  BROKEN  c\n        ---\n3 cases: 1 differ\n")
    with open(os.path.join(folder, "tool.exit"), "w") as f:
        f.write("1\n")
    code, lines = rr.read_compare(folder, "tool")
check("the summary, then DIFF and BROKEN lines", code == 1 and lines == ["3 cases: 1 differ", "DIFF  holds   b", "same  BROKEN  c"])
with tempfile.TemporaryDirectory() as folder:
    with open(os.path.join(folder, "tool.txt"), "w") as f:
        f.write("same  a\nDIFF  b\n      > x\nFAIL  go test\n== 2 comparisons, 1 differences; outputs in /tmp/x\n")
    with open(os.path.join(folder, "tool.exit"), "w") as f:
        f.write("1\n")
    check("the output of just-compare.sh", rr.read_compare(folder, "tool") == (
        1, ["== 2 comparisons, 1 differences; outputs in /tmp/x", "DIFF  b", "FAIL  go test"]))
one = rr.tool_report(pin, "1.1.0", notes, True, code, lines, True, ["old.md"], "docs/tool-releases.md")
check("all three flags", one[0]["flags"] == ["breaking", "security", "broken"])
body = rr.render([one])
check("the report starts with its marker and names the leftover file", body.startswith(rr.MARKER) and "`old.md`" in body)
check("the flags can be read back", rr.flags_in(body) == {"tool": {"breaking", "security", "broken"}})
check("a comment without facts has no flags", rr.flags_in("hello") == {})
huge = rr.render([(one[0], "```text\n" + "z\n" * 60000 + "```")])
check("a huge report is cut below GitHub's limit, with its fence closed",
      len(huge) < 65536 and len(re.findall(r"^`{3,}", huge, re.M)) % 2 == 0 and "Cut at" in huge)

# publish(): record the calls instead of making them.
calls = []


def fake(existing, labels):
    def gh(*args, **kw):
        data = json.loads(kw["data"].decode()) if kw.get("data") else None
        calls.append((args, data))
        if "/comments?" in args[0]:
            return existing
        if "/labels?" in args[0]:
            return [{"name": n} for n in labels]
        return None
    return gh


ours = lambda text, who="github-actions[bot]": {"id": 7, "html_url": "u", "user": {"login": who}, "body": text}
posts = lambda end: [d for a, d in calls if a[0].endswith(end) and d]
quiet = rr.render([rr.tool_report(pin, "1.1.0", [], True, 0, [], True, [], None)])

rr.gh = fake([ours(body, "someone")], [])
rr.publish("o/r", "1", [one], body)
check("a first report is a new comment, whoever else wrote the marker", posts("/comments") == [{"body": body}])
check("a first report sets the labels", posts("/labels") == [{"labels": ["breaking", "broken", "security"]}])
calls.clear()
rr.gh = fake([ours(quiet)], [])
rr.publish("o/r", "1", [one], body)
check("a later report edits, and a new flag gets its own comment",
      calls[1][0][:3] == ("-X", "PATCH", "repos/o/r/issues/comments/7") and "New since" in posts("/comments")[0]["body"])
calls.clear()
rr.gh = fake([ours(body)], ["breaking", "keep"])
rr.publish("o/r", "1", [one], body)
check("the same flags add no comment", posts("/comments") == [])
calls.clear()
rr.publish("o/r", "1", [({"tool": "tool", "flags": []}, "")], quiet)
check("a flag that is gone loses its label, and only that one",
      [a for a, _ in calls if "DELETE" in a] == [("-X", "DELETE", "repos/o/r/issues/1/labels/breaking")])

print("%d passed, %d failed" % (passed, failed))
sys.exit(1 if failed else 0)
PY
