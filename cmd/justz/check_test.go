package main

import (
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"testing"
)

const checkDump = `{
  "recipes": {
    "build": {"private": false, "doc": "Build", "body": [["echo"]], "parameters": [], "attributes": [{"group": "core"}]},
    "nodoc": {"private": false, "doc": null,    "body": [["echo"]], "parameters": [], "attributes": [{"group": "core"}]}
  },
  "modules": {}
}`

func checkEnv(dump string) *runtimeEnv {
	r := newRuntimeEnv()
	r.runCmd = func(name string, args ...string) (string, error) {
		if name == "just" {
			return dump, nil
		}
		return "", errors.New("unexpected command")
	}
	return r
}

func TestCheckFailsOnErrors(t *testing.T) {
	t.Chdir(gitProject(t)) // a native project
	r := checkEnv(checkDump)
	if code := run([]string{"check"}, r.env); code != 1 {
		t.Errorf("exit %d, want 1 (stdout %q)", code, r.out.String())
	}
	out := r.out.String()
	for _, want := range []string{"justz check: 1 error, 0 warnings", "error   just nodoc: no [doc]  [doc-missing]", "fix: add [doc("} {
		if !strings.Contains(out, want) {
			t.Errorf("output should contain %q:\n%s", want, out)
		}
	}
}

func TestCheckPassesOnACleanProject(t *testing.T) {
	t.Chdir(gitProject(t))
	clean := `{"recipes":{"build":{"private":false,"doc":"Build","body":[],"parameters":[],"attributes":[{"group":"core"}]}},"modules":{}}`
	r := checkEnv(clean)
	if code := run([]string{"check"}, r.env); code != 0 || !strings.HasPrefix(r.out.String(), "ok: 1 public recipes checked (native), no problems") {
		t.Errorf("code %d, out %q", code, r.out.String())
	}
}

func TestCheckWarningsOnlyFailWithStrict(t *testing.T) {
	dir := gitProject(t)
	long := strings.Repeat("word ", 40)
	writeFile(t, filepath.Join(dir, "config", "commands.json"), `{"groups":{"core":{"commands":{"build":{"desc":"`+long+`"}}}}}`)
	t.Chdir(dir)
	dump := `{"recipes":{"build":{"private":false,"doc":"` + long + `","body":[],"parameters":[],"attributes":[]}},"modules":{}}`

	r := checkEnv(dump)
	if code := run([]string{"check"}, r.env); code != 0 || !strings.Contains(r.out.String(), "1 warning") {
		t.Errorf("a warning alone must pass: code %d, out %q", code, r.out.String())
	}
	r = checkEnv(dump)
	if code := run([]string{"check", "--strict"}, r.env); code != 1 {
		t.Errorf("--strict must fail on a warning: code %d", code)
	}
}

func TestCheckJSON(t *testing.T) {
	t.Chdir(gitProject(t))
	r := checkEnv(checkDump)
	if code := run([]string{"check", "--json"}, r.env); code != 1 {
		t.Fatalf("exit %d", code)
	}
	var got struct {
		OK       bool
		Variant  string
		Checked  int
		Errors   int
		Findings []struct{ Rule, Severity, Subject, Message, Fix string }
	}
	if err := json.Unmarshal(r.out.Bytes(), &got); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, r.out.String())
	}
	if got.OK || got.Variant != "native" || got.Checked != 2 || got.Errors != 1 || len(got.Findings) != 1 || got.Findings[0].Rule != "doc-missing" || got.Findings[0].Fix == "" {
		t.Errorf("report = %+v", got)
	}
}

func TestCheckRegistryProject(t *testing.T) {
	dir := gitProject(t)
	writeFile(t, filepath.Join(dir, "config", "commands.json"), `{"groups":{"core":{"commands":{"b":{"desc":"B"},"a":{"desc":"A"}}}}}`)
	t.Chdir(dir)
	dump := `{"recipes":{"a":{"private":false,"doc":"A","body":[],"parameters":[],"attributes":[]},"b":{"private":false,"doc":"B","body":[],"parameters":[],"attributes":[]}},"modules":{}}`
	r := checkEnv(dump)
	if code := run([]string{"check"}, r.env); code != 1 || !strings.Contains(r.out.String(), "registry-unsorted") || !strings.Contains(r.out.String(), "fix: run: justz fmt") {
		t.Errorf("an unsorted registry should fail with a hint: code %d, out %q", code, r.out.String())
	}
}

func TestCheckErrors(t *testing.T) {
	t.Chdir(gitProject(t))
	r := checkEnv(checkDump)
	r.runCmd = func(string, ...string) (string, error) { return "", errors.New("just is missing") }
	if code := run([]string{"check"}, r.env); code != 1 || !strings.Contains(r.errOut.String(), "could not read the justfile") {
		t.Errorf("just failing: code %d, stderr %q", code, r.errOut.String())
	}
	r = checkEnv(checkDump)
	if code := run([]string{"check", "--wat"}, r.env); code != 2 {
		t.Errorf("bad flag: code %d", code)
	}
	r = checkEnv(checkDump)
	if code := run([]string{"check", "--help"}, r.env); code != 0 || !strings.Contains(r.out.String(), "Usage: justz check") {
		t.Errorf("--help: code %d", code)
	}
}

// The full comment block comes from the text of just --dump, not from the JSON.
func TestCheckFindsMultilineComments(t *testing.T) {
	t.Chdir(gitProject(t))
	dump := `{"recipes":{"multi":{"private":false,"doc":"third line","body":[],"parameters":[],"attributes":[{"group":"core"}]}},"modules":{}}`
	text := "# First line\n# second line\n# third line\n[group('core')]\nmulti:\n    @echo multi\n"
	r := newRuntimeEnv()
	r.runCmd = func(name string, args ...string) (string, error) {
		for _, a := range args {
			if a == "--dump-format" {
				return dump, nil
			}
		}
		return text, nil
	}
	if code := run([]string{"check"}, r.env); code != 0 {
		t.Fatalf("a warning alone must pass: exit %d, out %q", code, r.out.String())
	}
	if !strings.Contains(r.out.String(), "doc-multiline-comment") || !strings.Contains(r.out.String(), "comment block of 3 lines") {
		t.Errorf("output:\n%s", r.out.String())
	}
}

// registry-label through the command: a warning that passes a plain run, fails
// --strict, is carried by --json and can be picked with --rule. An overlay
// with the same label is not reported.
func TestCheckReportsALabelThatRepeatsItsKey(t *testing.T) {
	const reg = `{"groups":{"core":{"commands":{"build":{"desc":"B"}}},"tool":{"label":"Tool","commands":{"run":{"desc":"R"}}}}}`
	const dump = `{"recipes":{"build":{"private":false,"doc":"B","body":[],"parameters":[],"attributes":[]}},
	  "modules":{"tool":{"recipes":{"run":{"private":false,"doc":"R","body":[],"parameters":[],"attributes":[]}},"modules":{},"first":"_default"}}}`
	project := func(path string) {
		dir := gitProject(t)
		writeFile(t, filepath.Join(dir, path), reg)
		t.Chdir(dir)
	}

	project(filepath.Join("config", "commands.json"))
	r := checkEnv(dump)
	if code := run([]string{"check"}, r.env); code != 0 || !strings.Contains(r.out.String(), `the label of group "tool" only repeats its key  [registry-label]`) {
		t.Errorf("a plain run must pass and show the warning: code %d\n%s", code, r.out.String())
	}
	r = checkEnv(dump)
	if code := run([]string{"check", "--strict"}, r.env); code != 1 {
		t.Errorf("--strict must fail on it: code %d\n%s", code, r.out.String())
	}
	r = checkEnv(dump)
	if code := run([]string{"check", "--strict", "--rule", "registry-label"}, r.env); code != 1 {
		t.Errorf("--rule registry-label --strict: code %d\n%s", code, r.out.String())
	}
	r = checkEnv(dump)
	run([]string{"check", "--json"}, r.env)
	var rep struct {
		OK       bool
		Warnings int
		Findings []struct{ Rule, Severity, Subject, Fix string }
	}
	if err := json.Unmarshal(r.out.Bytes(), &rep); err != nil {
		t.Fatalf("%v\n%s", err, r.out.String())
	}
	if !rep.OK || rep.Warnings != 1 || len(rep.Findings) != 1 || rep.Findings[0].Rule != "registry-label" || rep.Findings[0].Severity != "warning" || rep.Findings[0].Subject != "tool" || rep.Findings[0].Fix == "" {
		t.Errorf("report = %+v", rep)
	}

	project(".just-local-rich.json")
	r = checkEnv(dump)
	if code := run([]string{"check", "--strict"}, r.env); code != 0 || strings.Contains(r.out.String(), "registry-label") {
		t.Errorf("an overlay must not be reported: code %d\n%s", code, r.out.String())
	}
}

// From a module's directory, which has a justfile of its own, check reads the
// justfile the registry documents: the root one, with every module.
func TestCheckFromAModuleDirectoryReadsTheDocumentedJustfile(t *testing.T) {
	dir := gitProject(t)
	writeFile(t, filepath.Join(dir, "justfile"), "mod api 'backend/justfile'\n")
	writeFile(t, filepath.Join(dir, "backend", "justfile"), "build:\n")
	writeFile(t, filepath.Join(dir, "config", "commands.json"), `{"groups":{"core":{"commands":{}}}}`)
	t.Chdir(filepath.Join(dir, "backend"))
	var dumped string
	r := checkEnv(`{"recipes":{},"modules":{}}`)
	r.runCmd = func(name string, args ...string) (string, error) {
		for i, a := range args {
			if a == "--justfile" && i+1 < len(args) {
				dumped = args[i+1]
			}
		}
		return `{"recipes":{},"modules":{}}`, nil
	}
	run([]string{"check"}, r.env)
	if want := filepath.Join(dir, "justfile"); dumped != want {
		t.Errorf("check dumped %s, want %s", dumped, want)
	}
}
