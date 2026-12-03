package registry

import "testing"

// A module named core has a key of its own, since "core" is the group of the
// top-level commands. Every other module is documented under its name.
func TestGroupKeyAndName(t *testing.T) {
	for _, tc := range []struct{ module, key string }{
		{"core", "mod:core"},
		{"tool", "tool"},
		{"core_engine", "core_engine"},
	} {
		if got := GroupKey(tc.module); got != tc.key {
			t.Errorf("GroupKey(%q) = %q, want %q", tc.module, got, tc.key)
		}
		if got := GroupName(tc.key); got != tc.module {
			t.Errorf("GroupName(%q) = %q, want %q", tc.key, got, tc.module)
		}
	}
	// "core" as a key is the top-level group, and names itself.
	if got := GroupName("core"); got != "core" {
		t.Errorf("GroupName(core) = %q", got)
	}
}
