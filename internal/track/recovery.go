package track

import (
	"sort"

	"baggagesort/internal/model"
)

func (t *Tracker) PendingIDs() []string {
	pending := make([]string, 0)
	for _, baggage := range t.store.AllBaggage() {
		if baggage.Status.Pending() {
			pending = append(pending, baggage.ID)
		}
	}
	sort.Strings(pending)
	return pending
}

func (t *Tracker) Recover() ([]string, error) {
	snapshot := t.store.Snapshot()
	seen := make(map[string]bool, len(snapshot.Bags))
	pending := make([]string, 0, len(snapshot.Bags))
	for id, baggage := range snapshot.Bags {
		if !baggage.Status.Pending() {
			continue
		}
		if seen[id] {
			continue
		}
		seen[id] = true
		pending = append(pending, id)
	}
	sort.Strings(pending)
	t.recoveries++
	if err := t.store.AppendEvent(model.ScanEvent{
		Reader:  "recovery",
		Baggage: "system",
		At:      t.now().UTC(),
	}); err != nil {
		return nil, err
	}
	return pending, nil
}
