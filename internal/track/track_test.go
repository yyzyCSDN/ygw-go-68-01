package track

import (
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

func TestTrackerScanBatchRefreshesAcrossRounds(t *testing.T) {
	st, _, tracker := newFixture(t)
	t0 := time.Now().UTC()
	_ = st.SaveBaggage(model.Baggage{ID: "B1", Flight: "CA101", Status: model.StatusChecked})
	_ = st.SaveBaggage(model.Baggage{ID: "B2", Flight: "CA101", Status: model.StatusChecked})
	batch := tracker.BeginScanBatch()

	if err := tracker.CommitScanBatch(batch, []model.ScanResult{
		{BaggageID: "B1", Reader: "R1", Position: "P1", At: t0},
	}); err != nil {
		t.Fatal(err)
	}
	if err := tracker.CommitScanBatch(batch, []model.ScanResult{
		{BaggageID: "B2", Reader: "R1", Position: "P2", At: t0.Add(time.Second)},
	}); err != nil {
		t.Fatal(err)
	}

	b1, err := tracker.Lookup("B1")
	if err != nil {
		t.Fatal(err)
	}
	if !b1.Scanned || b1.Status != model.StatusEnRoute || b1.Position != "P1" {
		t.Fatalf("B1 overwritten by stale snapshot: %+v", b1)
	}
	b2, err := tracker.Lookup("B2")
	if err != nil {
		t.Fatal(err)
	}
	if !b2.Scanned || b2.Status != model.StatusEnRoute || b2.Position != "P2" {
		t.Fatalf("B2 not written back from current snapshot: %+v", b2)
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
