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

// TestTrackerMarkTimeoutTimeoutWritesManual 超时标记成功时必须落库为 manual。
func TestTrackerMarkTimeoutTimeoutWritesManual(t *testing.T) {
	st, _, tracker := newFixture(t)
	_ = st.SaveBaggage(model.Baggage{ID: "B1", Flight: "CA101", Status: model.StatusEnRoute})
	if err := tracker.MarkTimeout("B1", true); err != nil {
		t.Fatal(err)
	}
	baggage, err := tracker.Lookup("B1")
	if err != nil {
		t.Fatal(err)
	}
	if baggage.Status != model.StatusManual || baggage.RerouteCount != 1 {
		t.Fatalf("baggage after timeout mark: %+v", baggage)
	}
}

// TestTrackerMarkTimeoutStoreFailureReported 标记写回失败必须真实上报，
// 不能被吞掉后让超时行李仍以在途状态留在系统里。
func TestTrackerMarkTimeoutStoreFailureReported(t *testing.T) {
	st, _, tracker := newFixture(t)
	_ = st.SaveBaggage(model.Baggage{ID: "B1", Flight: "CA101", Status: model.StatusEnRoute})
	st.SetFailWrites(true)
	if err := tracker.MarkTimeout("B1", true); err == nil {
		t.Fatal("store write failure should be reported, got nil")
	}
}
