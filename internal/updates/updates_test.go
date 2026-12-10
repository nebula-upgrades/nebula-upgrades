package updates

import (
	"fmt"
	"testing"
	"time"

	"nbl/internal/backend"
)

type fakeBackend struct{}

func (fakeBackend) ListUpdates() ([]backend.Update, error) { return nil, nil }

func (fakeBackend) Changes(u backend.Update) (backend.Changelog, error) {
	time.Sleep(50 * time.Millisecond) // finta attesa di rete
	return backend.Changelog{
		Entries:  []backend.ChangeEntry{{Version: u.NewVersion, Text: u.Name}},
		Complete: true,
	}, nil
}

func TestFetchChangelogs(t *testing.T) {
	var items []Item
	for i := 0; i < 20; i++ {
		items = append(items, Item{
			Manager: "fake",
			Backend: fakeBackend{},
			Update:  backend.Update{Name: fmt.Sprintf("pkg%d", i), NewVersion: "2"},
		})
	}

	calls := 0
	start := time.Now()
	results := FetchChangelogs(items, 5, func(done, total int) { calls++ })
	elapsed := time.Since(start)

	if len(results) != 20 || calls != 20 {
		t.Fatalf("attesi 20 risultati e 20 chiamate, trovati %d e %d", len(results), calls)
	}
	// L'ordine dei risultati deve corrispondere a quello degli elementi.
	for i, r := range results {
		if r.Changelog.Entries[0].Text != items[i].Update.Name {
			t.Errorf("risultato %d fuori posto: %+v", i, r)
		}
	}
	// In sequenza servirebbe circa 1 secondo; con 5 worker circa 200 ms.
	if elapsed > 600*time.Millisecond {
		t.Errorf("troppo lento (%v): il download non è parallelo?", elapsed)
	}
}
