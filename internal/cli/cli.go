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

// fetchWorkers è il numero di changelog scaricati in contemporanea.
const fetchWorkers = 8

// Run esegue il comando indicato dagli argomenti e restituisce
// il codice di uscita del processo.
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
		fmt.Println("nbl config: da implementare")
		return 0
	case "show":
		if len(args) < 2 {
			return runInteractive()
		}
		return runShow(args[1])
	default:
		fmt.Fprintf(os.Stderr, "comando sconosciuto: %s\n", args[0])
		return 1
	}
}

// loadConfig carica la config; in caso di errore lo stampa e restituisce false.
func loadConfig() (*config.Config, bool) {
	cfg, err := config.Load()
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			fmt.Fprintln(os.Stderr, "nbl: nessuna configurazione trovata (verrà creata da 'nbl config', per ora scrivila a mano)")
		} else {
			fmt.Fprintln(os.Stderr, "nbl:", err)
		}
		return nil, false
	}
	return cfg, true
}

// isTerminal dice se f è collegato a un terminale (e non a una pipe o a un file).
func isTerminal(f *os.File) bool {
	fi, err := f.Stat()
	return err == nil && fi.Mode()&os.ModeCharDevice != 0
}

// shorten accorcia il testo alla lunghezza data, aggiungendo "…".
func shorten(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}

// runReport stampa il riepilogo; con withChanges aggiunge una riga di
// changelog per pacchetto (scaricando i changelog in parallelo).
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
					fmt.Fprintf(os.Stderr, "\rScarico i changelog… %d/%d", done, total)
				}
			}
			results = updates.FetchChangelogs(flat, fetchWorkers, progress)
			if progress != nil {
				fmt.Fprint(os.Stderr, "\r\x1b[K") // cancella la riga di avanzamento
			}
		}
	}

	n := 0 // posizione nella lista "piatta", la stessa di results
	for _, g := range groups {
		fmt.Printf("%s (%d aggiornamenti)\n", g.Manager, len(g.Items))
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

// findUpdate cerca il pacchetto tra gli aggiornamenti di tutti i gestori attivi.
func findUpdate(cfg *config.Config, name string) (updates.Item, error) {
	groups, warnings := updates.Collect(cfg)

	for _, it := range updates.Flatten(groups) {
		if it.Update.Name == name {
			return it, nil
		}
	}

	msg := fmt.Sprintf("nessun aggiornamento in sospeso per %q", name)
	if len(warnings) > 0 {
		msg += " (problemi: " + strings.Join(warnings, "; ") + ")"
	}
	return updates.Item{}, errors.New(msg)
}

// runShow stampa il changelog di un pacchetto aggiornabile.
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
		fmt.Println("(nessuna voce di changelog disponibile)")
		return 0
	}
	for _, e := range cl.Entries {
		fmt.Printf("── %s ──\n%s\n\n", e.Version, e.Text)
	}
	if !cl.Complete {
		fmt.Fprintln(os.Stderr, "⚠ versione installata non trovata nel changelog: mostro solo l'ultima voce")
	}
	return 0
}

// runInteractive apre la lista navigabile degli aggiornamenti.
func runInteractive() int {
	if !isTerminal(os.Stdin) || !isTerminal(os.Stdout) {
		fmt.Fprintln(os.Stderr, "nbl: la modalità interattiva richiede un terminale; usa 'nbl show <pacchetto>'")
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
		fmt.Println("Nessun aggiornamento in sospeso.")
	}

	// Gli avvisi si stampano dopo la TUI, perché durante non si vedrebbero.
	for _, w := range warnings {
		fmt.Fprintln(os.Stderr, "⚠", w)
	}
	return 0
}
