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

func TestTrackerCommitScanBatchWriteFailureReturnsError(t *testing.T) {
	st, _, tracker := newFixture(t)
	now := time.Now().UTC()
	if err := st.SaveBaggage(model.Baggage{ID: "B1", Flight: "CA101", Status: model.StatusChecked}); err != nil {
		t.Fatal(err)
	}
	batch := tracker.BeginScanBatch()
	results := []model.ScanResult{{BaggageID: "B1", Reader: "R1", Position: "P1", At: now}}

	st.SetFailWrites(true)
	err := tracker.CommitScanBatch(batch, results)
	if err == nil {
		t.Fatal("commit should fail when store writes fail")
	}
	st.SetFailWrites(false)

	// Failure must not report success: the position trail stays empty until a
	// retry actually persists it.
	if got := st.PositionCount("B1"); got != 0 {
		t.Fatalf("position count after failed commit = %d, want 0 (no trail gap allowed)", got)
	}
	if got := st.EventCount(); got != 0 {
		t.Fatalf("event count after failed commit = %d, want 0", got)
	}

	// After the store recovers, retrying the same batch must land the position
	// exactly once (no duplicate trail entries from the failed attempt).
	retry := tracker.BeginScanBatch()
	if err := tracker.CommitScanBatch(retry, results); err != nil {
		t.Fatal(err)
	}
	if got := st.PositionCount("B1"); got != 1 {
		t.Fatalf("position count after retry = %d, want 1", got)
	}
	baggage, err := tracker.Lookup("B1")
	if err != nil {
		t.Fatal(err)
	}
	if baggage.Position != "P1" || baggage.Status != model.StatusEnRoute {
		t.Fatalf("baggage after retry: %+v", baggage)
	}
}

func TestTrackerCommitScanBatchAtomicRollback(t *testing.T) {
	st, _, tracker := newFixture(t)
	now := time.Now().UTC()
	_ = st.SaveBaggage(model.Baggage{ID: "B1", Flight: "CA101", Status: model.StatusChecked})
	_ = st.SaveBaggage(model.Baggage{ID: "B2", Flight: "CA101", Status: model.StatusChecked})

	batch := tracker.BeginScanBatch()
	results := []model.ScanResult{
		{BaggageID: "B1", Reader: "R1", Position: "P1", At: now},
		{BaggageID: "B2", Reader: "R1", Position: "P1", At: now},
	}

	// B1 writes succeed, then fail partway through B2. The commit must roll
	// back B1's partial writes so a retry does not leave a half-applied batch.
	st.SetFailWrites(true)
	_ = tracker.CommitScanBatch(batch, results)
	st.SetFailWrites(false)

	if got := st.PositionCount("B1"); got != 0 {
		t.Fatalf("B1 position count after rolled-back commit = %d, want 0", got)
	}
	b1, _ := tracker.Lookup("B1")
	if b1.Position != "" || b1.Scanned {
		t.Fatalf("B1 not rolled back: %+v", b1)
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
