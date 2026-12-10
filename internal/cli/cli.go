package cli

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"nbl/internal/config"
	"nbl/internal/tui"
	"nbl/internal/updates"
)

const version = "0.0.1"

const fetchWorkers = 8

func Run(args []string) int {
	if len(args) == 0 {
		return runReport(true)
	}

	switch args[0] {
	case "--fast", "-f":
		return runReport(false)
	case "version":
		fmt.Println("nbl", version)
		return 0
	case "config":
		fmt.Println("nbl config: needs implementation")
		return 0
	case "show":
		if len(args) < 2 {
			return runInteractive()
		}
		return runShow(args[1])
	default:
		fmt.Fprintf(os.Stderr, "unknown argument: %s\n", args[0])
		return 1
	}
}

func loadConfig() (*config.Config, bool) {
	cfg, err := config.Load()
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			fmt.Fprintln(os.Stderr, "nbl: no configuration found (will be created by 'nbl config' in the future)")
		} else {
			fmt.Fprintln(os.Stderr, "nbl:", err)
		}
		return nil, false
	}
	return cfg, true
}

func isTerminal(f *os.File) bool {
	fi, err := f.Stat()
	return err == nil && fi.Mode()&os.ModeCharDevice != 0
}

func shorten(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}

func runReport(withChanges bool) int {
	cfg, ok := loadConfig()
	if !ok {
		return 1
	}

	groups, warnings := updates.Collect(cfg)

	var results []updates.Result
	if withChanges {
		flat := updates.Flatten(groups)
		if len(flat) > 0 {
			var progress func(done, total int)
			if isTerminal(os.Stderr) {
				progress = func(done, total int) {
					fmt.Fprintf(os.Stderr, "\rDownloading changelogs… %d/%d", done, total)
				}
			}
			results = updates.FetchChangelogs(flat, fetchWorkers, progress)
			if progress != nil {
				fmt.Fprint(os.Stderr, "\r\x1b[K")
			}
		}
	}

	n := 0
	for _, g := range groups {
		fmt.Printf("%s (%d updates)\n", g.Manager, len(g.Items))
		for _, it := range g.Items {
			line := fmt.Sprintf("  %-28s %s → %s",
				it.Update.Name, it.Update.OldVersion, it.Update.NewVersion)
			if results != nil {
				if s := results[n].Changelog.Summary(); s != "" {
					line += "   " + shorten(s, 60)
				}
			}
			fmt.Println(line)
			n++
		}
	}

	for _, w := range warnings {
		fmt.Fprintln(os.Stderr, "⚠", w)
	}
	return 0
}

func findUpdate(cfg *config.Config, name string) (updates.Item, error) {
	groups, warnings := updates.Collect(cfg)

	for _, it := range updates.Flatten(groups) {
		if it.Update.Name == name {
			return it, nil
		}
	}

	msg := fmt.Sprintf("no updates pending for %q", name)
	if len(warnings) > 0 {
		msg += " (problems: " + strings.Join(warnings, "; ") + ")"
	}
	return updates.Item{}, errors.New(msg)
}

func runShow(name string) int {
	cfg, ok := loadConfig()
	if !ok {
		return 1
	}

	it, err := findUpdate(cfg, name)
	if err != nil {
		fmt.Fprintln(os.Stderr, "nbl:", err)
		return 1
	}

	cl, err := it.Backend.Changes(it.Update)
	if err != nil {
		fmt.Fprintln(os.Stderr, "nbl:", err)
		return 1
	}

	u := it.Update
	fmt.Printf("%s [%s]: %s → %s\n\n", u.Name, it.Manager, u.OldVersion, u.NewVersion)

	if len(cl.Entries) == 0 {
		fmt.Println("(Changelog was not found)")
		return 0
	}
	for _, e := range cl.Entries {
		fmt.Printf("── %s ──\n%s\n\n", e.Version, e.Text)
	}
	if !cl.Complete {
		fmt.Fprintln(os.Stderr, "⚠ Installed version was not found in changelog")
	}
	return 0
}

func runInteractive() int {
	if !isTerminal(os.Stdin) || !isTerminal(os.Stdout) {
		fmt.Fprintln(os.Stderr, "nbl: interactive mode requires a terminal; use 'nbl show <package>'")
		return 1
	}

	cfg, ok := loadConfig()
	if !ok {
		return 1
	}

	groups, warnings := updates.Collect(cfg)
	items := updates.Flatten(groups)

	if len(items) > 0 {
		if err := tui.Run(items); err != nil {
			fmt.Fprintln(os.Stderr, "nbl:", err)
			return 1
		}
	} else {
		fmt.Println("No updates in progress.")
	}

	for _, w := range warnings {
		fmt.Fprintln(os.Stderr, "⚠", w)
	}
	return 0
}
