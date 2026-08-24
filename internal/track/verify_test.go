package track

import (
	"testing"

	"baggagesort/internal/sort"
	"baggagesort/internal/store"
)

func TestEmptyTrackNoNilPanic(t *testing.T) {
	st := store.New()
	router := sort.NewRouter()
	tracker := NewTracker(st, router)
	baggage, err := tracker.Lookup("NOPE")
	if err == nil {
		if baggage == nil {
			t.Fatal("missing baggage must not return nil without error")
		}
		_ = baggage.ID
	}
}
