package backend

import "testing"

func TestSummary(t *testing.T) {
	cl := Changelog{Entries: []ChangeEntry{{
		Version: "1",
		Text:    "  [ Jane ]\n  * Fix CVE-2024-0002.\n    altra riga\n\n -- Maint <m@x>  Tue",
	}}}

	if got := cl.Summary(); got != "Fix CVE-2024-0002." {
		t.Errorf("riassunto sbagliato: %q", got)
	}
	if got := (Changelog{}).Summary(); got != "" {
		t.Errorf("atteso riassunto vuoto, trovato %q", got)
	}
}
