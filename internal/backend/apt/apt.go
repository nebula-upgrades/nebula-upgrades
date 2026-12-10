package apt

import (
	"fmt"
	"nbl/internal/backend"
	"os"
	"os/exec"
	"regexp"
	"strings"
)

type Apt struct{}

var _ backend.Backend = Apt{}
var aptLine = regexp.MustCompile(
	`^([^/\s]+)/\S+\s+(\S+)\s+\S+\s+\[upgradable from: ([^\]]+)\]`)

func (Apt) ListUpdates() ([]backend.Update, error) {
	cmd := exec.Command("apt", "list", "--upgradable")
	cmd.Env = append(os.Environ(), "LC_ALL=C")

	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("executing apt: %w", err)
	}
	return parseAptList(string(out)), nil
}

func parseAptList(output string) []backend.Update {
	var updates []backend.Update
	for _, line := range strings.Split(output, "\n") {
		m := aptLine.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		updates = append(updates, backend.Update{
			Name:       m[1],
			NewVersion: m[2],
			OldVersion: m[3],
		})
	}
	return updates
}

var debHeader = regexp.MustCompile(`^\S+ \(([^)]+)\) \S+; urgency=`)

func (Apt) Changes(u backend.Update) (backend.Changelog, error) {
	cmd := exec.Command("apt", "changelog", u.Name)
	cmd.Env = append(os.Environ(), "LC_ALL=C", "PAGER=cat")

	out, err := cmd.Output()
	if err != nil {
		return backend.Changelog{}, fmt.Errorf("apt changelog %s: %w", u.Name, err)
	}
	return parseDebianChangelog(string(out), u.OldVersion), nil
}

func parseDebianChangelog(text, oldVersion string) backend.Changelog {
	var entries []backend.ChangeEntry
	var current *backend.ChangeEntry
	var body []string

	flush := func() {
		if current != nil {
			current.Text = strings.TrimSpace(strings.Join(body, "\n"))
			entries = append(entries, *current)
		}
		current = nil
		body = nil
	}

	for _, line := range strings.Split(text, "\n") {
		if m := debHeader.FindStringSubmatch(line); m != nil {
			flush()
			if m[1] == oldVersion {
				return backend.Changelog{Entries: entries, Complete: true}
			}
			current = &backend.ChangeEntry{Version: m[1]}
			continue
		}
		if current != nil {
			body = append(body, line)
		}
	}
	flush()

	if len(entries) > 1 {
		entries = entries[:1]
	}
	return backend.Changelog{Entries: entries, Complete: false}
}
