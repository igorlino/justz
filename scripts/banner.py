"""Writes docs/assets/banner.svg, the banner at the top of the README.

Every letter is a vector path taken from DejaVu Sans Mono, so the banner looks
the same in every browser, whatever fonts the reader has. The terminal shows
real output of justz, abridged: testdata/site-demo with the example taken off
`test` and `deploy` documented in full (values, examples, tags, [confirm]).
The animation only hides each line until its turn, so a viewer that does not
animate shows the finished terminal.

Run it after changing the art, and commit both files:

    uv run --with fonttools python scripts/banner.py docs/assets/banner.svg

It needs DejaVu Sans Mono; set DEJAVU to the folder of its .ttf files when it
is not in /usr/share/fonts/truetype/dejavu.
"""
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
        s = size / self.upm
        pen = SVGPathPen(self.gs, ntos=lambda v: f"{v:.1f}".rstrip("0").rstrip("."))
        cx = x
        for ch in text:
            g = self.cmap.get(ord(ch))
            if g and ch != " ":
                self.gs[g].draw(TransformPen(pen, (s, 0, 0, -s, cx, y)))
            cx += self.adv * s
        return pen.getCommands()

    def width(self, text, size):
        return len(text) * self.adv * size / self.upm


reg, bold = Font(REG), Font(BOLD)

# The terminal, abridged from real output of justz on the banner project (the
# site demo with deploy documented in full): `justz help deploy`, then
# `justz check`. Each line is (text, kind); None is a short blank line.
TERM = [
    ("$ justz help deploy", "cmd"),
    None,
    ("  just deploy", "head"),
    ("", "rule"),
    ("  Deploy to an environment", FG),
    ("  Tags: asks-first, production", "tags"),
    ("  Examples", "head"),
    ("    Release to production", DIM),
    ("    $ just deploy prod", "example"),
    ("  Options", "head"),
    ("    <env>  Target environment (staging|prod)", "option"),
    None,
    ("$ justz check", "cmd"),
    ("ok: 4 public recipes checked (rich), no problems", "ok"),
]

out = []
add = out.append
add(f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {W} {H}" width="{W}" height="{H}" role="img" aria-label="justz: help, checks and completion for just">')
add("""<style>
.t{animation:wait .01s linear backwards}
.cur{animation:blink 1s steps(1) infinite}
.sheen{animation:sheen 7s ease-in-out infinite}
.glow{animation:pulse 6s ease-in-out infinite}
.node{animation:twinkle 4s ease-in-out infinite}
@keyframes wait{from,to{opacity:0}}
@keyframes blink{50%{opacity:0}}
@keyframes sheen{0%,100%{transform:translateX(-520px)}50%{transform:translateX(520px)}}
@keyframes pulse{0%,100%{opacity:.55}50%{opacity:.9}}
@keyframes twinkle{0%,100%{opacity:.25}50%{opacity:.8}}
@media (prefers-reduced-motion:reduce){.t{animation:none}.cur,.sheen,.glow,.node{animation:none}}
</style>""")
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
add(f'<rect class="glow" width="{W}" height="{H}" fill="url(#g2)" style="animation-delay:-3s"/>')

# A few connected nodes, the site's constellation motif.
nodes = [(70, 330), (150, 362), (238, 318), (300, 372), (560, 40), (640, 74), (600, 128)]
edges = [(0, 1), (1, 2), (2, 3), (4, 5), (5, 6)]
for a, b in edges:
    (x1, y1), (x2, y2) = nodes[a], nodes[b]
    add(f'<line x1="{x1}" y1="{y1}" x2="{x2}" y2="{y2}" stroke="{ACC}" stroke-opacity=".18"/>')
for i, (x, y) in enumerate(nodes):
    add(f'<circle class="node" cx="{x}" cy="{y}" r="2.4" fill="{ACC}" style="animation-delay:{-i * 0.6:.1f}s"/>')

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
t = 0.6  # seconds: when the next thing appears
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
        t += 0.25
        for ch in text[2:]:
            add(f'<path class="t" d="{reg.path(ch, cx, y, size)}" fill="{FG}" style="animation-delay:{t:.2f}s"/>')
            cx += reg.width(ch, size)
            t += 0.09
        t += 0.35
    elif kind == "help":
        name, _, desc = text.partition("#")
        add(f'<path class="t" d="{reg.path(name, x0, y, size)}" fill="{FG}" style="animation-delay:{t:.2f}s"/>')
        add(f'<path class="t" d="{reg.path("#" + desc, x0 + reg.width(name, size), y, size)}" fill="{DIM}" style="animation-delay:{t:.2f}s"/>')
        t += 0.12
    elif kind == "head":
        add(f'<path class="t" d="{reg.path(text, x0, y, size)}" fill="{FG}" style="animation-delay:{t:.2f}s"/>')
        t += 0.12
    elif kind == "rule":
        add(f'<path class="t" d="M{x0 + reg.width("  ", size):.1f} {y - size * 0.35:.1f}H{tx + tw - 20}" stroke="{LINE}" stroke-width="1.5" style="animation-delay:{t:.2f}s"/>')
        t += 0.12
        y += lh * 0.6
        continue
    elif kind == "tags":
        pre, _, rest = text.partition(":")
        add(f'<path class="t" d="{reg.path(pre + ":", x0, y, size)}" fill="{DIM}" style="animation-delay:{t:.2f}s"/>')
        add(f'<path class="t" d="{reg.path(rest, x0 + reg.width(pre + ":", size), y, size)}" fill="{GRAD3}" style="animation-delay:{t:.2f}s"/>')
        t += 0.12
    elif kind == "example":
        pre = "    $ "
        add(f'<path class="t" d="{reg.path(pre, x0, y, size)}" fill="{DIM}" style="animation-delay:{t:.2f}s"/>')
        add(f'<path class="t" d="{reg.path(text[len(pre):], x0 + reg.width(pre, size), y, size)}" fill="{FG}" style="animation-delay:{t:.2f}s"/>')
        t += 0.12
    elif kind == "option":
        name = "    <env>  "
        add(f'<path class="t" d="{reg.path(name, x0, y, size)}" fill="{ACC2}" style="animation-delay:{t:.2f}s"/>')
        add(f'<path class="t" d="{reg.path(text[len(name):], x0 + reg.width(name, size), y, size)}" fill="{DIM}" style="animation-delay:{t:.2f}s"/>')
        t += 0.12
    elif kind == "ok":
        add(f'<path class="t" d="{reg.path(text, x0, y, size)}" fill="{ACC}" style="animation-delay:{t:.2f}s"/>')
        t += 0.3
    else:
        add(f'<path class="t" d="{reg.path(text, x0, y, size)}" fill="{kind}" style="animation-delay:{t:.2f}s"/>')
        t += 0.12
    y += lh

# The prompt and blinking cursor after the last line.
add(f'<path class="t" d="{reg.path("$ ", x0, y, size)}" fill="{ACC}" style="animation-delay:{t:.2f}s"/>')
add(f'<g class="t" style="animation-delay:{t:.2f}s"><rect class="cur" x="{x0 + reg.width("$ ", size)}" y="{y - size + 2}" width="8" height="{size + 2}" fill="{ACC}"/></g>')

add("</g>")
add(f'<rect x=".5" y=".5" width="{W - 1}" height="{H - 1}" rx="22" fill="none" stroke="{LINE}"/>')
add("</svg>")

open(sys.argv[1], "w").write("\n".join(out) + "\n")
print(f"{sys.argv[1]}: {sum(len(s) for s in out) // 1024} KiB, animation ends at {t:.1f}s")
