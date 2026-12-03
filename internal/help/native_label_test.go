package help

import (
	"os"
	"strings"
	"testing"
)

// The help of a native project shows a module's doc as the label of its
// group, in the summary, in the group view and in the JSON, when the doc has
// the shape of a label. The dump is the real output of just 1.59.0.
func TestNativeHelpShowsModuleDocAsLabel(t *testing.T) {
	dumpJSON, err := os.ReadFile("../generate/testdata/module-docs-just-1.59.0.json")
	if err != nil {
		t.Fatal(err)
	}
	p, err := FromDump(dumpJSON, "demo")
	if err != nil {
		t.Fatal(err)
	}
	db := p.Group("db")
	if db == nil || db.Label != "Database migrations and seeds" {
		t.Fatalf("group db = %+v, want the module's doc as its label", db)
	}
	if got := p.Group("nodoc"); got == nil || got.Label != "nodoc" {
		t.Errorf("group nodoc = %+v, want its name as its label", got)
	}
	if s := Summary(p, Options{Width: 100}); !strings.Contains(s, "Database migrations and seeds") {
		t.Errorf("the summary does not show the label:\n%s", s)
	}
	if v := GroupView(p, db, Options{Width: 100}); !strings.Contains(v, "db · Database migrations and seeds") {
		t.Errorf("the group view does not show the label:\n%s", v)
	}
	if j := GroupJSON(p, db); j.Label != "Database migrations and seeds" {
		t.Errorf("the JSON label = %q", j.Label)
	}
}
