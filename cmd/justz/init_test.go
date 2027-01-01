package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/igorlino/justz/internal/registry"
)

func TestInitWritesNativeProject(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "demo")
	e, out, errOut := testEnv(false)
	if code := run([]string{"init", "--variant", "native", "--module", "build", "--module=ops", dir}, e); code != 0 {
		t.Fatalf("code %d: %s", code, errOut)
	}
	for _, p := range []string{"justfile", "just/preamble.just", "just/build.just", "just/ops.just"} {
		if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(p))); err != nil {
			t.Errorf("missing %s", p)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "config")); err == nil {
		t.Error("native must not write config/")
	}
	if !strings.Contains(readFile(t, filepath.Join(dir, "justfile")), "$'\\n  demo\\n\\n'") {
		t.Error("name should default to the directory name")
	}
	if !strings.Contains(out.String(), "wrote just/build.just") || !strings.Contains(out.String(), "then run: just\n") {
		t.Errorf("stdout: %s", out)
	}
	if !strings.Contains(out.String(), "then: run justz check before commits and in CI") || !strings.Contains(out.String(), "docs/hooks-and-ci.md") {
		t.Errorf("init should point at the hook and CI snippets: %s", out)
	}
}

func TestInitRichWritesRegistry(t *testing.T) {
	dir := t.TempDir()
	e, _, errOut := testEnv(false)
	if code := run([]string{"init", "--variant", "rich", "--name", "My App", dir}, e); code != 0 {
		t.Fatalf("code %d: %s", code, errOut)
	}
	if !strings.Contains(readFile(t, filepath.Join(dir, "config", "commands.json")), `"name": "My App"`) {
		t.Error("registry misses the name")
	}
}

func TestInitDefaultsToRich(t *testing.T) {
	dir := t.TempDir()
	e, out, errOut := testEnv(false)
	if code := run([]string{"init", dir}, e); code != 0 {
		t.Fatalf("code %d: %s", code, errOut)
	}
	if _, err := os.Stat(filepath.Join(dir, "config", "commands.json")); err != nil {
		t.Errorf("init with no --variant should write the registry: %s", out)
	}
	if !strings.Contains(out.String(), "next: add recipes with [doc] and [group], list them in config/commands.json") {
		t.Errorf("the next step should name the registry: %s", out)
	}
}

func TestInitRefusesToOverwriteAndWritesNothing(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "just", "build.just"), "mine\n")
	e, _, errOut := testEnv(false)
	if code := run([]string{"init", "--module", "build", dir}, e); code != 1 {
		t.Fatalf("code %d, want 1", code)
	}
	if !strings.Contains(errOut.String(), "just/build.just") {
		t.Errorf("stderr: %s", errOut)
	}
	if _, err := os.Stat(filepath.Join(dir, "justfile")); err == nil {
		t.Error("a refusal must write nothing")
	}
	if readFile(t, filepath.Join(dir, "just", "build.just")) != "mine\n" {
		t.Error("existing file was changed")
	}
}

func TestInitRefusesExistingJustfileInAnyCase(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, ".justfile"), "x:\n")
	e, _, errOut := testEnv(false)
	if code := run([]string{"init", dir}, e); code != 1 || !strings.Contains(errOut.String(), ".justfile") {
		t.Fatalf("code %d: %s", code, errOut)
	}
}

func TestInitRefusesJustfileInOtherCase(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "JUSTFILE"), "x:\n")
	e, _, errOut := testEnv(false)
	if code := run([]string{"init", dir}, e); code != 1 || !strings.Contains(errOut.String(), "JUSTFILE") {
		t.Fatalf("code %d: %s", code, errOut)
	}
}

func TestInitRefusesFileWhereDirectoryIsNeeded(t *testing.T) {
	for _, tc := range []struct{ blocker, variant string }{{"just", "native"}, {"config", "rich"}} {
		dir := t.TempDir()
		writeFile(t, filepath.Join(dir, tc.blocker), "a file\n")
		e, _, errOut := testEnv(false)
		if code := run([]string{"init", "--variant", tc.variant, dir}, e); code != 1 || !strings.Contains(errOut.String(), "not a directory") {
			t.Fatalf("%s: code %d: %s", tc.blocker, code, errOut)
		}
		if _, err := os.Stat(filepath.Join(dir, "justfile")); err == nil {
			t.Errorf("%s: a refusal must write nothing", tc.blocker)
		}
	}
}

func TestInitRefusesSymlinkedDirectory(t *testing.T) {
	root := t.TempDir()
	dir, outside := filepath.Join(root, "p"), filepath.Join(root, "outside")
	for _, d := range []string{dir, outside} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(outside, filepath.Join(dir, "just")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	e, _, errOut := testEnv(false)
	if code := run([]string{"init", dir}, e); code != 1 || !strings.Contains(errOut.String(), "symbolic link") {
		t.Fatalf("code %d: %s", code, errOut)
	}
	if entries, _ := os.ReadDir(outside); len(entries) != 0 {
		t.Error("init wrote through the symbolic link")
	}
}

func TestInitHintsAtNameWhenDirectoryNameIsUnusable(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "my+proj")
	e, _, errOut := testEnv(false)
	if code := run([]string{"init", dir}, e); code != 2 || !strings.Contains(errOut.String(), "--name") {
		t.Fatalf("code %d: %s", code, errOut)
	}
}

func TestInitDryRunWritesNothing(t *testing.T) {
	dir := t.TempDir()
	e, out, _ := testEnv(false)
	if code := run([]string{"init", "--dry-run", dir}, e); code != 0 {
		t.Fatalf("code %d", code)
	}
	if !strings.Contains(out.String(), "would write justfile") || !strings.Contains(out.String(), "would write config/commands.json") {
		t.Errorf("stdout: %s", out)
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Errorf("dry run wrote %d entries", len(entries))
	}
}

func TestInitUsageErrors(t *testing.T) {
	for _, args := range [][]string{
		{"init", "--nope"},
		{"init", "--variant"},
		{"init", "--module"},
		{"init", "a", "b"},
		{"init", "--variant", "fancy", "x"},
		{"init", "--name", "", "x"},
		{"init", "--name", "it's", "x"},
		{"init", "--module", "Bad", "x"},
	} {
		e, _, _ := testEnv(false)
		if code := run(args, e); code != 2 {
			t.Errorf("%v: code %d, want 2", args, code)
		}
	}
}

// The scaffold promises a project that passes check and fmt --check on the first
// run. Only a real just can show that its files parse, so this runs it.
// A scaffold has no errors and is formatted. It is also free of warnings,
// with one exception: in a rich scaffold each module's label is its key with a
// capital letter, a placeholder that registry-label reports until someone
// writes what the group holds. So check --strict passes for every scaffold
// except a rich one with modules, where it fails on exactly those warnings.
func TestInitScaffoldHasNoErrorsWithRealJust(t *testing.T) {
	if _, err := exec.LookPath("just"); err != nil {
		t.Skip("just is not installed")
	}
	for _, tc := range []struct {
		variant string
		modules []string
	}{
		{"native", nil},
		{"native", []string{"build", "ops"}},
		{"rich", nil},
		{"rich", []string{"build", "ops"}},
	} {
		t.Run(tc.variant+"-"+strings.Join(tc.modules, "+"), func(t *testing.T) {
			dir := t.TempDir()
			if err := os.Mkdir(filepath.Join(dir, ".git"), 0o755); err != nil {
				t.Fatal(err)
			}
			real := osEnv()
			var out, errOut bytes.Buffer
			real.stdout, real.stderr = &out, &errOut

			args := []string{"init", "--variant", tc.variant, "--name", "demo", dir}
			for _, m := range tc.modules {
				args = append(args, "--module", m)
			}
			if code := run(args, real); code != 0 {
				t.Fatalf("init: code %d: %s", code, errOut.String())
			}
			t.Chdir(dir)

			labelWarnings := 0
			if tc.variant == "rich" {
				labelWarnings = len(tc.modules)
			}
			steps := [][]string{{"check"}}
			if labelWarnings == 0 {
				steps = append(steps, []string{"check", "--strict"})
			}
			if tc.variant == "rich" {
				steps = append(steps, []string{"fmt", "--check"})
			}
			for _, step := range steps {
				out.Reset()
				errOut.Reset()
				if code := run(step, real); code != 0 {
					t.Errorf("justz %s: code %d\nstdout: %s\nstderr: %s", strings.Join(step, " "), code, out.String(), errOut.String())
				}
			}
			out.Reset()
			errOut.Reset()
			code := run([]string{"check", "--strict", "--json"}, real)
			var rep struct {
				Errors, Warnings int
				Findings         []struct{ Rule, Subject string }
			}
			if err := json.Unmarshal(out.Bytes(), &rep); err != nil {
				t.Fatalf("check --json: %v\n%s", err, out.String())
			}
			if rep.Errors != 0 || rep.Warnings != labelWarnings || len(rep.Findings) != labelWarnings {
				t.Errorf("report = %+v, want no errors and %d warnings", rep, labelWarnings)
			}
			for _, f := range rep.Findings {
				if f.Rule != "registry-label" {
					t.Errorf("unexpected finding %+v", f)
				}
			}
			if want := map[bool]int{false: 0, true: 1}[labelWarnings > 0]; code != want {
				t.Errorf("check --strict: code %d, want %d", code, want)
			}
			// The justfile and every module must load, not only be documented.
			if _, err := real.runCmd("just", "--list", "--list-submodules"); err != nil {
				t.Errorf("just --list: %v", err)
			}
		})
	}
}

// The hint about --name is for a name that came from the directory. A wrong
// --variant is not about the name.
func TestInitNameHintOnlyForAName(t *testing.T) {
	e, _, errOut := testEnv(false)
	if code := run([]string{"init", "--variant", "fancy", t.TempDir()}, e); code != 2 || strings.Contains(errOut.String(), "--name") {
		t.Errorf("variant: exit %d, stderr %q", code, errOut.String())
	}
	bad := filepath.Join(t.TempDir(), "it's")
	e, _, errOut = testEnv(false)
	if code := run([]string{"init", bad}, e); code != 2 || !strings.Contains(errOut.String(), "pass --name") {
		t.Errorf("name: exit %d, stderr %q", code, errOut.String())
	}
}

// A bare just in a rich scaffold lists the recipes when justz is not
// installed, at the root and in a module, instead of failing.
func TestInitRichListsWithoutJustzWithRealJust(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("builds a Unix PATH with symlinks, and bash on a Windows runner can be the WSL launcher with no distribution")
	}
	justBin, err := exec.LookPath("just")
	if err != nil {
		t.Skip("just is not installed")
	}
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("bash is not installed")
	}
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	real := osEnv()
	var out, errOut bytes.Buffer
	real.stdout, real.stderr = &out, &errOut
	if code := run([]string{"init", "--variant", "rich", "--name", "demo", "--module", "db", dir}, real); code != 0 {
		t.Fatalf("init: code %d: %s", code, errOut.String())
	}
	mod := filepath.Join(dir, "just", "db.just")
	body, err := os.ReadFile(mod)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, mod, string(body)+"\n[doc('Migrate')]\nmigrate:\n    @echo m\n")

	// A PATH with just, bash and the basic tools, and no justz.
	bin := t.TempDir()
	for name, target := range map[string]string{"just": justBin, "bash": bash} {
		if err := os.Symlink(target, filepath.Join(bin, name)); err != nil {
			t.Fatal(err)
		}
	}
	for _, args := range [][]string{nil, {"db"}} {
		cmd := exec.Command(justBin, args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "PATH="+bin+":/usr/bin:/bin")
		got, err := cmd.CombinedOutput()
		if err != nil {
			t.Errorf("just %v: %v\n%s", args, err, got)
			continue
		}
		want := "help *ARGS"
		if args != nil {
			want = "migrate"
		}
		if !strings.Contains(string(got), "Available recipes") || !strings.Contains(string(got), want) {
			t.Errorf("just %v did not list the recipes:\n%s", args, got)
		}
	}
}

// A registry written with --registry is one that justz then finds and checks.
func TestInitRegistryFlagWritesADiscoverableRegistry(t *testing.T) {
	for _, tc := range []struct{ arg, want string }{
		{"just/commands.json", "just/commands.json"},
		{"./just/commands.json", "just/commands.json"},
		{".project/config/commands.json", ".project/config/commands.json"},
	} {
		dir := t.TempDir()
		// config/ belongs to something else, as the crate of jdx/usage does.
		writeFile(t, filepath.Join(dir, "config", "Cargo.toml"), "[package]\n")
		e, out, errOut := testEnv(false)
		if code := run([]string{"init", "--registry=" + tc.arg, dir}, e); code != 0 {
			t.Fatalf("%s: code %d: %s", tc.arg, code, errOut)
		}
		if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(tc.want))); err != nil {
			t.Errorf("%s: missing %s", tc.arg, tc.want)
		}
		if _, err := os.Stat(filepath.Join(dir, "config", "commands.json")); err == nil {
			t.Errorf("%s: config/commands.json was written too", tc.arg)
		}
		if !strings.Contains(out.String(), "wrote "+tc.want) || !strings.Contains(out.String(), "list them in "+tc.want+",") {
			t.Errorf("%s: stdout: %s", tc.arg, out)
		}
		if strings.Contains(errOut.String(), "note:") {
			t.Errorf("%s: no note is due when --registry is given: %s", tc.arg, errOut)
		}
		found, err := registry.Discover(dir)
		if err != nil || filepath.ToSlash(strings.TrimPrefix(found, dir+string(filepath.Separator))) != tc.want {
			t.Errorf("%s: Discover = %q, %v", tc.arg, found, err)
		}
	}
}

func TestInitRegistryFlagUsageErrors(t *testing.T) {
	for _, args := range [][]string{
		{"init", "--registry"},
		{"init", "--registry", "", "x"},
		{"init", "--registry", "docs/commands.json", "x"},
		{"init", "--registry", "../config/commands.json", "x"},
		{"init", "--registry", ".git/config/commands.json", "x"},
		{"init", "--variant", "native", "--registry", "just/commands.json", "x"},
	} {
		e, _, errOut := testEnv(false)
		if code := run(args, e); code != 2 {
			t.Errorf("%v: code %d, want 2: %s", args, code, errOut)
		}
	}
	if _, err := os.Stat("x"); err == nil {
		t.Error("a usage error wrote the directory x")
	}
}

// With config/ in use, init says so and names the flag, on stderr, also in a
// dry run. It reads the directory; it does not guess what the files are for.
func TestInitNotesAConfigDirectoryInUse(t *testing.T) {
	for _, dry := range []bool{true, false} {
		dir := t.TempDir()
		writeFile(t, filepath.Join(dir, "config", "Cargo.toml"), "[package]\n")
		args := []string{"init", dir}
		if dry {
			args = []string{"init", "--dry-run", dir}
		}
		e, out, errOut := testEnv(false)
		if code := run(args, e); code != 0 {
			t.Fatalf("dry %v: code %d: %s", dry, code, errOut)
		}
		if !strings.Contains(errOut.String(), "note: config/ exists and holds other files") || !strings.Contains(errOut.String(), "--registry just/commands.json") {
			t.Errorf("dry %v: stderr: %s", dry, errOut)
		}
		if strings.Contains(out.String(), "note:") {
			t.Errorf("dry %v: the note belongs on stderr: %s", dry, out)
		}
	}
	// No note for an empty config/, for none at all, or for the native variant.
	for _, args := range [][]string{{"init", "--dry-run"}, {"init", "--dry-run", "--variant", "native"}} {
		dir := t.TempDir()
		if err := os.Mkdir(filepath.Join(dir, "config"), 0o755); err != nil {
			t.Fatal(err)
		}
		e, _, errOut := testEnv(false)
		if code := run(append(args, dir), e); code != 0 || strings.Contains(errOut.String(), "note:") {
			t.Errorf("%v: code %d, stderr: %s", args, code, errOut)
		}
	}
}

// A registry that justz would read before the new one makes the new one dead,
// so init refuses.
func TestInitRefusesARegistryThatAnotherShadows(t *testing.T) {
	for _, tc := range []struct{ existing, registry string }{
		{"config/commands.json", "just/commands.json"},
		{".tool/config/commands.json", "just/commands.json"},
		{".tool/config/commands.json", ""},
	} {
		dir := t.TempDir()
		writeFile(t, filepath.Join(dir, filepath.FromSlash(tc.existing)), "{}\n")
		args := []string{"init"}
		if tc.registry != "" {
			args = append(args, "--registry", tc.registry)
		}
		e, _, errOut := testEnv(false)
		if code := run(append(args, dir), e); code != 1 || !strings.Contains(errOut.String(), tc.existing+" exists, and justz would read it in place of") {
			t.Errorf("%+v: code %d: %s", tc, code, errOut)
		}
		if _, err := os.Stat(filepath.Join(dir, "justfile")); err == nil {
			t.Errorf("%+v: init wrote a justfile", tc)
		}
	}
	// One that comes later in the order does not stop it.
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "just", "commands.json"), "{}\n")
	e, _, errOut := testEnv(false)
	if code := run([]string{"init", dir}, e); code != 0 {
		t.Errorf("a later registry stopped init: code %d: %s", code, errOut)
	}
}
