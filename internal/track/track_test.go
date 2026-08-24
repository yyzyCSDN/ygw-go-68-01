package track

import (
	"errors"
	"testing"
	"time"

	"baggagesort/internal/model"
	"baggagesort/internal/sort"
	"baggagesort/internal/store"
)

func newFixture(t *testing.T) (*store.Store, *sort.Router, *Tracker) {
	t.Helper()
	st := store.New()
	router := sort.NewRouter()
	if err := router.RegisterFlight(model.Flight{Number: "CA101", Carousel: "T1", Segment: 1}); err != nil {
		t.Fatal(err)
	}
	tracker := NewTracker(st, router)
	return st, router, tracker
}

func TestTrackerScanLifecycle(t *testing.T) {
	st, _, tracker := newFixture(t)
	now := time.Now().UTC()
	_ = st.SaveBaggage(model.Baggage{ID: "B1", Flight: "CA101", Status: model.StatusChecked})
	batch := tracker.BeginScanBatch()
	results := []model.ScanResult{{BaggageID: "B1", Reader: "R1", Position: "P1", At: now}}
	if err := tracker.CommitScanBatch(batch, results); err != nil {
		t.Fatal(err)
	}
	baggage, err := tracker.Lookup("B1")
	if err != nil {
		t.Fatal(err)
	}
	if !baggage.Scanned || baggage.Status != model.StatusEnRoute {
		t.Fatalf("baggage after scan: %+v", baggage)
	}
	if baggage.Position != "P1" {
		t.Fatalf("position = %q, want P1", baggage.Position)
	}
}

func TestTrackerWritebackState(t *testing.T) {
	st, _, tracker := newFixture(t)
	_ = st.SaveBaggage(model.Baggage{ID: "B1", Flight: "CA101", Status: model.StatusEnRoute})
	if err := tracker.WritebackState("B1", model.StatusRerouted); err != nil {
		t.Fatal(err)
	}
	baggage, err := tracker.Lookup("B1")
	if err != nil {
		t.Fatal(err)
	}
	if baggage.Status != model.StatusRerouted {
		t.Fatalf("status = %s, want rerouted", baggage.Status)
	}
}

func TestTrackerPendingIDs(t *testing.T) {
	st, _, tracker := newFixture(t)
	_ = st.SaveBaggage(model.Baggage{ID: "B1", Flight: "CA101", Status: model.StatusChecked})
	_ = st.SaveBaggage(model.Baggage{ID: "B2", Flight: "CA101", Status: model.StatusDelivered})
	pending := tracker.PendingIDs()
	if len(pending) != 1 || pending[0] != "B1" {
		t.Fatalf("pending = %v", pending)
	}
}

func TestTrackerRecordHandoff(t *testing.T) {
	st, _, tracker := newFixture(t)
	_ = st.SaveBaggage(model.Baggage{ID: "B1", Flight: "CA101", Status: model.StatusEnRoute})
	if err := tracker.RecordHandoff([]string{"B1"}, 3); err != nil {
		t.Fatal(err)
	}
	baggage, err := tracker.Lookup("B1")
	if err != nil {
		t.Fatal(err)
	}
	if baggage.Handoff != 3 || baggage.Status != model.StatusDelivered {
		t.Fatalf("baggage after handoff: %+v", baggage)
	}
}

func TestTrackerLookupUnknownBaggage(t *testing.T) {
	_, _, tracker := newFixture(t)
	baggage, err := tracker.Lookup("NOPE")
	if err == nil {
		t.Fatalf("expected not-found error for unknown baggage, got %+v", baggage)
	}
	if baggage != nil {
		t.Fatalf("expected nil pointer with error, got %+v", baggage)
	}
	if !errors.Is(err, model.ErrBaggageNotFound) {
		t.Fatalf("err = %v, want ErrBaggageNotFound", err)
	}
}
