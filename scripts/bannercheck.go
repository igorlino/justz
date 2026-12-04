//go:build ignore

// Fails when docs/assets/banner.txt, the terminal of the README banner, is no
// longer real output of ./justz on testdata/banner, or when banner.svg was not
// regenerated after banner.txt changed (scripts/banner.py writes the sha256 of
// banner.txt into the SVG).
// The banner abridges the output, so the check is that every line of the
// banner after a "$ justz" line appears in the real output, in the same order.
// A line of box-drawing dashes stands for the rule under a heading, at any width.
// Run by `just banner-check`; after a change, edit banner.txt and run
// scripts/banner.py (see its header).
package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func main() {
	bin, _ := filepath.Abs("justz")
	b, err := os.ReadFile(filepath.Join("docs", "assets", "banner.txt"))
	if err != nil {
		fail("%v", err)
	}
	svg, err := os.ReadFile(filepath.Join("docs", "assets", "banner.svg"))
	if err != nil {
		fail("%v", err)
	}
	if !strings.Contains(string(svg), fmt.Sprintf("banner.txt sha256:%x", sha256.Sum256(b))) {
		fail("banner.svg was not generated from the current banner.txt: run scripts/banner.py (see its header)")
	}
	type block struct {
		cmd   string
		lines []string
	}
	var blocks []block
	for _, l := range strings.Split(strings.TrimRight(string(b), "\n"), "\n") {
		switch {
		case strings.HasPrefix(l, "$ justz "):
			blocks = append(blocks, block{cmd: l})
		case len(blocks) == 0:
			fail("banner.txt: %q comes before the first $ justz line", l)
		case strings.TrimSpace(l) != "":
			blocks[len(blocks)-1].lines = append(blocks[len(blocks)-1].lines, l)
		}
	}
	if len(blocks) == 0 {
		fail("banner.txt has no $ justz line")
	}
	for _, bl := range blocks {
		if len(bl.lines) == 0 {
			fail("banner.txt: %s shows no output to check", bl.cmd)
		}
		cmd := exec.Command(bin, strings.Fields(bl.cmd)[2:]...)
		cmd.Dir = filepath.Join("testdata", "banner")
		// The width of the capture: help wraps to COLUMNS.
		cmd.Env = append(os.Environ(), "NO_COLOR=1", "COLUMNS=80")
		out, err := cmd.Output()
		if err != nil {
			fail("%s: %v", bl.cmd, err)
		}
		real := strings.Split(string(out), "\n")
		i := 0
		for _, want := range bl.lines {
			for i < len(real) && !same(want, real[i]) {
				i++
			}
			if i == len(real) {
				fail("%s: the banner shows %q, which is not in the output (or not in this order):\n%s", bl.cmd, want, out)
			}
			i++
		}
	}
	fmt.Println("banner.txt matches the output of justz on testdata/banner")
}

func same(want, got string) bool {
	got = strings.TrimRight(got, " ")
	if rule(want) {
		return rule(got)
	}
	return want == got
}

func rule(s string) bool {
	s = strings.TrimSpace(s)
	return s != "" && strings.Trim(s, "─") == ""
}

func fail(format string, a ...any) {
	fmt.Fprintf(os.Stderr, "banner-check: "+format+"\n", a...)
	os.Exit(1)
}
