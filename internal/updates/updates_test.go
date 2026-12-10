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
	time.Sleep(50 * time.Millisecond)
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
		t.Fatalf("expected 20 results and 20 calls, found %d e %d", len(results), calls)
	}
	for i, r := range results {
		if r.Changelog.Entries[0].Text != items[i].Update.Name {
			t.Errorf("result %d shifted: %+v", i, r)
		}
	}
	if elapsed > 600*time.Millisecond {
		t.Errorf("too slow (%v): download is not parallelized?", elapsed)
	}
}
