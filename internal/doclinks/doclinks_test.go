// Package doclinks has one test: every relative link in the documentation and
// the skills points at a file that exists.
package doclinks

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// link matches the target of a Markdown link, up to an anchor or the closing
// parenthesis.
var link = regexp.MustCompile(`\]\(([^)#\s]+)|(?:src|srcset)="([^":#]+)"`)

func TestRelativeLinksResolve(t *testing.T) {
	root := filepath.Join("..", "..")
	files := []string{"README.md", "AGENTS.md", "CHANGELOG.md", "SECURITY.md", "CONTRIBUTING.md"}
	for _, dir := range []string{"docs", "skills"} {
		err := filepath.WalkDir(filepath.Join(root, dir), func(p string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if !d.IsDir() && strings.HasSuffix(p, ".md") {
				rel, err := filepath.Rel(root, p)
				if err != nil {
					return err
				}
				files = append(files, rel)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}

	for _, f := range files {
		data, err := os.ReadFile(filepath.Join(root, f))
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range link.FindAllStringSubmatch(string(data), -1) {
			target := m[1] + m[2]
			if strings.Contains(target, "://") || strings.HasPrefix(target, "mailto:") {
				continue
			}
			if _, err := os.Stat(filepath.Join(root, filepath.Dir(f), filepath.FromSlash(target))); err != nil {
				t.Errorf("%s: link to %s does not resolve", f, target)
			}
		}
	}
}

// repoLink matches a link from the website into this repository's files on main.
var repoLink = regexp.MustCompile(`https://github\.com/igorlino/justz/blob/main/([^"#\s]+)`)

// localRef matches a relative href or src in the website.
var localRef = regexp.MustCompile(`(?:href|src)="([^":#]+)"`)

// The website links to files of this repository, and loads its own assets.
func TestSiteLinksResolve(t *testing.T) {
	page := read(t, "site/index.html")
	for _, m := range repoLink.FindAllStringSubmatch(page, -1) {
		if _, err := os.Stat(filepath.Join("..", "..", filepath.FromSlash(m[1]))); err != nil {
			t.Errorf("site/index.html: link to %s does not resolve", m[1])
		}
	}
	for _, m := range localRef.FindAllStringSubmatch(page, -1) {
		if _, err := os.Stat(filepath.Join("..", "..", "site", filepath.FromSlash(m[1]))); err != nil {
			t.Errorf("site/index.html: %s does not exist in site/", m[1])
		}
	}
}

// siteTab matches the label of a tab under the website terminal, and demoCmd
// the command of a demo in the generated site/demo.js.
var (
	siteTab = regexp.MustCompile(`role="tab"[^>]*>([^<]+)</button>`)
	demoCmd = regexp.MustCompile(`"cmd": "([^"]+)"`)
)

// The website has one tab per demo, in the same order, and each tab is named
// after the command it plays. The last demo is the JSON sample of the agents
// section and has no tab.
func TestSiteTabsMatchTheDemos(t *testing.T) {
	tabs := siteTab.FindAllStringSubmatch(read(t, "site/index.html"), -1)
	demos := demoCmd.FindAllStringSubmatch(read(t, "site/demo.js"), -1)
	if len(tabs) == 0 || len(tabs) != len(demos)-1 {
		t.Fatalf("site/index.html has %d tabs and site/demo.js has %d demos: want one tab per demo except the last", len(tabs), len(demos))
	}
	for i, tab := range tabs {
		if cmd := demos[i][1]; !strings.HasSuffix(cmd, tab[1]) {
			t.Errorf("tab %d is %q but plays %q", i+1, tab[1], cmd)
		}
	}
	if last := demos[len(demos)-1][1]; !strings.HasSuffix(last, " -j") {
		t.Errorf("the last demo is %q: want the JSON sample of the agents section", last)
	}
}
