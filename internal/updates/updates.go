package updates

import (
	"fmt"
	"sync"

	"nbl/internal/backend"
	"nbl/internal/config"
	"nbl/internal/registry"
)

// Item è un aggiornamento in sospeso, con il gestore e il backend che l'hanno trovato.
type Item struct {
	Manager string
	Backend backend.Backend
	Update  backend.Update
}

// Group raccoglie gli aggiornamenti di un gestore.
type Group struct {
	Manager string
	Items   []Item
}

// Result è l'esito del download di un changelog.
type Result struct {
	Changelog backend.Changelog
	Err       error
}

// Collect interroga in parallelo tutti i gestori attivi.
// I gruppi escono nello stesso ordine della configurazione; i gestori
// che hanno dato errore finiscono tra gli avvisi e non nei gruppi.
func Collect(cfg *config.Config) ([]Group, []string) {
	var managers []config.Manager
	for _, m := range cfg.Managers {
		if m.IsEnabled() {
			managers = append(managers, m)
		}
	}

	groups := make([]Group, len(managers))
	warns := make([]string, len(managers))

	var wg sync.WaitGroup
	for i, m := range managers {
		wg.Add(1)
		go func() {
			defer wg.Done()

			groups[i].Manager = m.Name

			b, ok := registry.Get(m.Backend)
			if !ok {
				warns[i] = fmt.Sprintf("%s: backend sconosciuto %q, saltato", m.Name, m.Backend)
				return
			}
			ups, err := b.ListUpdates()
			if err != nil {
				warns[i] = fmt.Sprintf("%s: %v", m.Name, err)
				return
			}
			for _, u := range ups {
				groups[i].Items = append(groups[i].Items,
					Item{Manager: m.Name, Backend: b, Update: u})
			}
		}()
	}
	wg.Wait()

	var outGroups []Group
	var outWarns []string
	for i := range managers {
		if warns[i] != "" {
			outWarns = append(outWarns, warns[i])
			continue
		}
		outGroups = append(outGroups, groups[i])
	}
	return outGroups, outWarns
}

// Flatten mette in fila gli elementi di tutti i gruppi, nello stesso ordine.
func Flatten(groups []Group) []Item {
	var out []Item
	for _, g := range groups {
		out = append(out, g.Items...)
	}
	return out
}

// FetchChangelogs scarica i changelog con un numero fisso di worker.
// results[i] corrisponde a items[i]. progress, se non è nil, viene chiamata
// dopo ogni download, sempre dalla goroutine che ha chiamato FetchChangelogs.
func FetchChangelogs(items []Item, workers int, progress func(done, total int)) []Result {
	workers = max(1, workers)
	results := make([]Result, len(items))
	jobs := make(chan int)
	finished := make(chan struct{})

	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				cl, err := items[i].Backend.Changes(items[i].Update)
				results[i] = Result{Changelog: cl, Err: err}
				finished <- struct{}{}
			}
		}()
	}

	// Il feeder gira a parte, altrimenti bloccherebbe il ciclo qui sotto.
	go func() {
		for i := range items {
			jobs <- i
		}
		close(jobs) // i worker escono dal loro "for range"
	}()

	// Quando tutti i worker hanno finito, chiudiamo finished.
	go func() {
		wg.Wait()
		close(finished)
	}()

	done := 0
	for range finished {
		done++
		if progress != nil {
			progress(done, len(items))
		}
	}
	return results
}
