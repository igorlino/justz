"""Writes docs/assets/banner.svg, the banner at the top of the README, and
banner-narrow.svg next to it, the form the README shows on a phone.

Every letter is a vector path taken from DejaVu Sans Mono, so the banner looks
the same in every browser, whatever fonts the reader has. The terminal shows
docs/assets/banner.txt, real output of justz on testdata/banner, abridged;
`just banner-check` fails when the two drift apart.

The finished frame is the default. Motion runs only when the reader allows it
(prefers-reduced-motion: no-preference), and all of it stops within MOTION_END
seconds, so nothing moves on the page for long.

Run it after changing the art or banner.txt, and commit the files:

    uv run --with fonttools python scripts/banner.py docs/assets/banner.svg

It needs DejaVu Sans Mono; set DEJAVU to the folder of its .ttf files when it
is not in /usr/share/fonts/truetype/dejavu.
"""
import hashlib
import os
import sys
from fontTools.ttLib import TTFont
from fontTools.pens.svgPathPen import SVGPathPen
from fontTools.pens.transformPen import TransformPen

FONTS = os.environ.get("DEJAVU", "/usr/share/fonts/truetype/dejavu")
REG = os.path.join(FONTS, "DejaVuSansMono.ttf")
BOLD = os.path.join(FONTS, "DejaVuSansMono-Bold.ttf")

W, H = 1280, 400

# The website's palette (site/style.css).
BG, PANEL, LINE = "#07090d", "#0d1117", "#1b2330"
FG, DIM, ACC, ACC2, GRAD3 = "#e6edf3", "#7d8896", "#38f5b0", "#5b8cff", "#c084fc"


class Font:
    def __init__(self, path):
        self.f = TTFont(path)
        self.gs = self.f.getGlyphSet()
        self.cmap = self.f.getBestCmap()
        self.upm = self.f["head"].unitsPerEm
        self.adv = self.f["hmtx"]["M"][0]  # monospace: one advance for all

    def path(self, text, x, y, size):
        """The outline of text with its baseline at (x, y), size in px."""
        missing = sorted({c for c in text if c != " " and ord(c) not in self.cmap})
        if missing:
            sys.exit(f"banner: no glyph for {''.join(missing)!r} in {text!r}")
        s = size / self.upm
        pen = SVGPathPen(self.gs, ntos=lambda v: f"{v:.1f}".rstrip("0").rstrip("."))
        cx = x
        for ch in text:
            if ch != " ":
                self.gs[self.cmap[ord(ch)]].draw(TransformPen(pen, (s, 0, 0, -s, cx, y)))
            cx += self.adv * s
        return pen.getCommands()

    def width(self, text, size):
        return len(text) * self.adv * size / self.upm


reg, bold = Font(REG), Font(BOLD)

# WCAG 2.2.2: motion that starts on its own stops within 5 seconds.
MOTION_END = 4.95


def kind_of(line):
    """How a line of banner.txt is drawn."""
    if line.startswith("$ "):
        return "cmd"
    if line.strip() and not line.strip().strip("─"):
        return "rule"
    if line.startswith("  Tags:"):
        return "tags"
    if line.startswith("    $ "):
        return "example"
    if line.startswith("    <"):
        return "option"
    if line.startswith("ok:"):
        return "ok"
    if line.startswith("    "):
        return DIM
    return FG


# The terminal: banner.txt, next to the SVG. A blank line is a short gap.
TXT = os.path.join(os.path.dirname(os.path.abspath(sys.argv[1])), "banner.txt")
TXT_BYTES = open(TXT, "rb").read()
TERM = [(l, kind_of(l)) if l.strip() else None for l in TXT_BYTES.decode("utf-8").rstrip("\n").split("\n")]

out = []
add = out.append
# just banner-check compares this hash with banner.txt, so CI fails when the
# transcript changed and the SVG was not regenerated.
add(f'<!-- banner.txt sha256:{hashlib.sha256(TXT_BYTES).hexdigest()} -->')
add(f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {W} {H}" width="{W}" height="{H}" role="img" aria-label="justz banner. A terminal runs justz help deploy, which shows the deploy command&#39;s description, its tags asks-first and production, an example and its env option. Then justz check reports no problems.">')
STYLE = len(out)  # the style goes here once the timing is known
add(f"""<defs>
<linearGradient id="word" x1="0" x2="1" y1="0" y2="0">
  <stop offset="0" stop-color="{ACC}"/><stop offset=".5" stop-color="{ACC2}"/><stop offset="1" stop-color="{GRAD3}"/>
</linearGradient>
<linearGradient id="shine" x1="0" x2="1">
  <stop offset="0" stop-color="#fff" stop-opacity="0"/><stop offset=".5" stop-color="#fff" stop-opacity=".55"/><stop offset="1" stop-color="#fff" stop-opacity="0"/>
</linearGradient>
<radialGradient id="g1" cx=".12" cy=".1" r=".6"><stop offset="0" stop-color="{ACC}" stop-opacity=".22"/><stop offset="1" stop-color="{ACC}" stop-opacity="0"/></radialGradient>
<radialGradient id="g2" cx=".95" cy="1" r=".7"><stop offset="0" stop-color="{GRAD3}" stop-opacity=".22"/><stop offset="1" stop-color="{GRAD3}" stop-opacity="0"/></radialGradient>
<pattern id="grid" width="32" height="32" patternUnits="userSpaceOnUse"><path d="M32 0H0V32" fill="none" stroke="{LINE}" stroke-width="1" opacity=".55"/></pattern>
<clipPath id="card"><rect width="{W}" height="{H}" rx="22"/></clipPath>
<filter id="soft" x="-20%" y="-20%" width="140%" height="140%"><feGaussianBlur stdDeviation="18"/></filter>
</defs>""")

# Card, grid and light.
add(f'<g clip-path="url(#card)">')
add(f'<rect width="{W}" height="{H}" fill="{BG}"/>')
add(f'<rect width="{W}" height="{H}" fill="url(#grid)"/>')
add(f'<rect class="glow" width="{W}" height="{H}" fill="url(#g1)"/>')
add(f'<rect class="glow" width="{W}" height="{H}" fill="url(#g2)" style="animation-delay:.8s"/>')

# A few connected nodes, the site's constellation motif.
nodes = [(70, 330), (150, 362), (238, 318), (300, 372), (560, 40), (640, 74), (600, 128)]
edges = [(0, 1), (1, 2), (2, 3), (4, 5), (5, 6)]
for a, b in edges:
    (x1, y1), (x2, y2) = nodes[a], nodes[b]
    add(f'<line x1="{x1}" y1="{y1}" x2="{x2}" y2="{y2}" stroke="{ACC}" stroke-opacity=".18"/>')
for i, (x, y) in enumerate(nodes):
    add(f'<circle class="node" cx="{x}" cy="{y}" r="2.4" fill="{ACC}" style="animation-delay:{i * 0.15:.2f}s"/>')

# Wordmark.
wx, wy, ws = 64, 190, 92
dollar = bold.path("$", wx, wy, ws)
word = bold.path("justz", wx + bold.width("$ ", ws), wy, ws)
add(f'<path d="{dollar}" fill="{ACC}"/>')
add(f'<path d="{word}" fill="url(#word)"/>')
add(f'<g clip-path="url(#wordclip)"><rect class="sheen" x="{wx}" y="{wy - ws}" width="160" height="{ws * 1.3:.0f}" fill="url(#shine)" opacity=".5"/></g>')
add(f'<defs><clipPath id="wordclip"><path d="{word}"/></clipPath></defs>')

# Tagline and a quiet underline.
tag = "help · checks · completion · for just"
add(f'<path d="{reg.path(tag, wx + 4, wy + 52, 22)}" fill="{DIM}"/>')
add(f'<rect x="{wx + 4}" y="{wy + 76}" width="64" height="3" rx="1.5" fill="url(#word)"/>')

# Terminal window.
tx, ty, tw, th = 640, 34, 590, 332
add(f'<rect x="{tx - 6}" y="{ty - 2}" width="{tw + 12}" height="{th + 12}" rx="18" fill="{ACC}" opacity=".07" filter="url(#soft)"/>')
add(f'<rect x="{tx}" y="{ty}" width="{tw}" height="{th}" rx="12" fill="{PANEL}" stroke="{LINE}"/>')
add(f'<path d="M{tx} {ty + 32}h{tw}" stroke="{LINE}"/>')
for i, c in enumerate(["#ff5f57", "#febc2e", "#28c840"]):
    add(f'<circle cx="{tx + 18 + i * 18}" cy="{ty + 16}" r="5.5" fill="{c}"/>')
add(f'<path d="{reg.path("justz", tx + tw / 2 - reg.width("justz", 12) / 2, ty + 20, 12)}" fill="{DIM}"/>')

size, lh = 13.5, 19.5
x0, y = tx + 20, ty + 56
t = 0.4  # seconds: when the next thing appears
cursor_at = None
for item in TERM:
    if item is None:
        y += lh * 0.55
        continue
    text, kind = item
    if kind in ("cmd",):
        # Type the command one character at a time.
        pfx = "$ "
        add(f'<path class="t" d="{reg.path(pfx, x0, y, size)}" fill="{ACC}" style="animation-delay:{t:.2f}s"/>')
        cx = x0 + reg.width(pfx, size)
        t += 0.15
        for ch in text[2:]:
            add(f'<path class="t" d="{reg.path(ch, cx, y, size)}" fill="{FG}" style="animation-delay:{t:.2f}s"/>')
            cx += reg.width(ch, size)
            t += 0.06
        t += 0.25
    elif kind == "rule":
        add(f'<path class="t" d="M{x0 + reg.width("  ", size):.1f} {y - size * 0.35:.1f}H{tx + tw - 20}" stroke="{LINE}" stroke-width="1.5" style="animation-delay:{t:.2f}s"/>')
        t += 0.08
        y += lh * 0.6
        continue
    elif kind == "tags":
        pre, _, rest = text.partition(":")
        add(f'<path class="t" d="{reg.path(pre + ":", x0, y, size)}" fill="{DIM}" style="animation-delay:{t:.2f}s"/>')
        add(f'<path class="t" d="{reg.path(rest, x0 + reg.width(pre + ":", size), y, size)}" fill="{GRAD3}" style="animation-delay:{t:.2f}s"/>')
        t += 0.08
    elif kind == "example":
        pre = "    $ "
        add(f'<path class="t" d="{reg.path(pre, x0, y, size)}" fill="{DIM}" style="animation-delay:{t:.2f}s"/>')
        add(f'<path class="t" d="{reg.path(text[len(pre):], x0 + reg.width(pre, size), y, size)}" fill="{FG}" style="animation-delay:{t:.2f}s"/>')
        t += 0.08
    elif kind == "option":
        name = text[:text.index(">") + 3]
        add(f'<path class="t" d="{reg.path(name, x0, y, size)}" fill="{ACC2}" style="animation-delay:{t:.2f}s"/>')
        add(f'<path class="t" d="{reg.path(text[len(name):], x0 + reg.width(name, size), y, size)}" fill="{DIM}" style="animation-delay:{t:.2f}s"/>')
        t += 0.08
    elif kind == "ok":
        add(f'<path class="t" d="{reg.path(text, x0, y, size)}" fill="{ACC}" style="animation-delay:{t:.2f}s"/>')
        t += 0.3
    else:
        add(f'<path class="t" d="{reg.path(text, x0, y, size)}" fill="{kind}" style="animation-delay:{t:.2f}s"/>')
        t += 0.08
    y += lh

if y > ty + th - 8:
    sys.exit("banner: banner.txt is taller than the terminal: abridge it")

# The prompt and blinking cursor after the last line.
add(f'<path class="t" d="{reg.path("$ ", x0, y, size)}" fill="{ACC}" style="animation-delay:{t:.2f}s"/>')
blinks = int(MOTION_END - t)  # whole 1 s blinks that end visible in time
assert t < MOTION_END - 1, f"the terminal ends at {t:.1f}s: shorten banner.txt or the timing"
add(f'<g class="t" style="animation-delay:{t:.2f}s"><rect class="cur" style="animation-delay:{t:.2f}s" x="{x0 + reg.width("$ ", size)}" y="{y - size + 2}" width="8" height="{size + 2}" fill="{ACC}"/></g>')

add("</g>")
# The finished frame is what shows without motion; the keyframes only lead up
# to it. Every animation runs a fixed number of times and ends by MOTION_END.
out.insert(STYLE, f"""<style>
.sheen{{transform:translateX(-520px)}}
.glow{{opacity:.55}}
.node{{opacity:.4}}
@media (prefers-reduced-motion:no-preference){{
.t{{animation:wait .01s linear backwards}}
.cur{{animation:blink 1s steps(1) {blinks}}}
.sheen{{animation:sheen 2.2s ease-in-out .3s 1 backwards}}
.glow{{animation:pulse 3.6s ease-in-out}}
.node{{animation:twinkle 3s ease-in-out}}
}}
@keyframes wait{{from,to{{opacity:0}}}}
@keyframes blink{{50%{{opacity:0}}}}
@keyframes sheen{{from{{transform:translateX(-520px)}}to{{transform:translateX(520px)}}}}
@keyframes pulse{{50%{{opacity:.9}}}}
@keyframes twinkle{{50%{{opacity:.9}}}}
</style>""")
add(f'<rect x=".5" y=".5" width="{W - 1}" height="{H - 1}" rx="22" fill="none" stroke="{LINE}"/>')
add("</svg>")

open(sys.argv[1], "w").write("\n".join(out) + "\n")
ends = max(t + blinks, 0.3 + 2.2, 0.8 + 3.6, 6 * 0.15 + 3)
assert ends <= MOTION_END, f"motion ends at {ends:.2f}s, after {MOTION_END}s"
print(f"{sys.argv[1]}: {sum(len(s) for s in out) // 1024} KiB, terminal done at {t:.1f}s, all motion stops at {ends:.1f}s")


# The narrow banner: GitHub shows the README banner about 320 px wide on a
# phone, too small for the terminal. The README swaps this one in below
# 700 px: the wordmark and the tagline, without motion.
NW, NH = 640, 240
nout = []
nadd = nout.append
nadd(f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {NW} {NH}" width="{NW}" height="{NH}" role="img" aria-label="justz: help, checks and completion for just">')
nadd(f"""<defs>
<linearGradient id="word" x1="0" x2="1" y1="0" y2="0">
  <stop offset="0" stop-color="{ACC}"/><stop offset=".5" stop-color="{ACC2}"/><stop offset="1" stop-color="{GRAD3}"/>
</linearGradient>
<radialGradient id="g1" cx=".12" cy=".1" r=".7"><stop offset="0" stop-color="{ACC}" stop-opacity=".2"/><stop offset="1" stop-color="{ACC}" stop-opacity="0"/></radialGradient>
<radialGradient id="g2" cx=".95" cy="1" r=".8"><stop offset="0" stop-color="{GRAD3}" stop-opacity=".2"/><stop offset="1" stop-color="{GRAD3}" stop-opacity="0"/></radialGradient>
<pattern id="grid" width="32" height="32" patternUnits="userSpaceOnUse"><path d="M32 0H0V32" fill="none" stroke="{LINE}" stroke-width="1" opacity=".55"/></pattern>
<clipPath id="card"><rect width="{NW}" height="{NH}" rx="22"/></clipPath>
</defs>""")
nadd('<g clip-path="url(#card)">')
nadd(f'<rect width="{NW}" height="{NH}" fill="{BG}"/>')
nadd(f'<rect width="{NW}" height="{NH}" fill="url(#grid)"/>')
nadd(f'<rect width="{NW}" height="{NH}" fill="url(#g1)" opacity=".55"/>')
nadd(f'<rect width="{NW}" height="{NH}" fill="url(#g2)" opacity=".55"/>')
nodes = [(540, 50), (590, 78), (560, 120), (600, 170), (548, 200)]
for a, b in [(0, 1), (1, 2), (2, 3), (3, 4)]:
    (x1, y1), (x2, y2) = nodes[a], nodes[b]
    nadd(f'<line x1="{x1}" y1="{y1}" x2="{x2}" y2="{y2}" stroke="{ACC}" stroke-opacity=".18"/>')
for x, y in nodes:
    nadd(f'<circle cx="{x}" cy="{y}" r="2.4" fill="{ACC}" opacity=".5"/>')
nx, ny, ns = 40, 120, 92
nadd(f'<path d="{bold.path("$", nx, ny, ns)}" fill="{ACC}"/>')
nadd(f'<path d="{bold.path("justz", nx + bold.width("$ ", ns), ny, ns)}" fill="url(#word)"/>')
nadd(f'<path d="{reg.path(tag, nx + 4, ny + 54, 22)}" fill="{DIM}"/>')
nadd(f'<rect x="{nx + 4}" y="{ny + 78}" width="64" height="3" rx="1.5" fill="url(#word)"/>')
nadd("</g>")
nadd(f'<rect x=".5" y=".5" width="{NW - 1}" height="{NH - 1}" rx="22" fill="none" stroke="{LINE}"/>')
nadd("</svg>")
narrow = os.path.join(os.path.dirname(os.path.abspath(sys.argv[1])), "banner-narrow.svg")
open(narrow, "w").write("\n".join(nout) + "\n")
print(f"{narrow}: {sum(len(s) for s in nout) // 1024} KiB")
