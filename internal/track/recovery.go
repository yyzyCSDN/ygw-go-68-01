package track

import (
	"sort"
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
	snapshot := t.bootstrap
	pending := make([]string, 0, len(snapshot.Bags))
	for id, baggage := range snapshot.Bags {
		if baggage.Status.Pending() {
			pending = append(pending, id)
		}
	}
	sort.Strings(pending)
	return pending, nil
}
