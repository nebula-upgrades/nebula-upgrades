package backend

import (
	"strings"
)

type Update struct {
	Name       string
	OldVersion string
	NewVersion string
}

type ChangeEntry struct {
	Version string
	Text    string
}

type Changelog struct {
	Entries  []ChangeEntry
	Complete bool
}

type Backend interface {
	ListUpdates() ([]Update, error)
	Changes(u Update) (Changelog, error)
}

// Summary restituisce una riga che riassume l'ultima voce del changelog.
func (c Changelog) Summary() string {
	if len(c.Entries) == 0 {
		return ""
	}
	for _, line := range strings.Split(c.Entries[0].Text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "--") || strings.HasPrefix(line, "[") {
			continue // righe vuote, firma del maintainer, intestazioni "[ Nome ]"
		}
		return strings.TrimLeft(line, "*-+ ")
	}
	return ""
}
