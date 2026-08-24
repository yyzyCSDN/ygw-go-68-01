package store

import (
	"testing"
	"time"

	"baggagesort/internal/model"
)

func TestStoreBaggageRoundTrip(t *testing.T) {
	st := New()
	bag := model.Baggage{ID: "B1", Flight: "CA101", Status: model.StatusChecked}
	if err := st.SaveBaggage(bag); err != nil {
		t.Fatal(err)
	}
	got, err := st.LoadBaggage("B1")
	if err != nil {
		t.Fatal(err)
	}
	if got.Flight != "CA101" || got.Status != model.StatusChecked {
		t.Fatalf("unexpected baggage: %+v", got)
	}
}

func TestStoreMissingBaggage(t *testing.T) {
	st := New()
	if _, err := st.LoadBaggage("NOPE"); err == nil {
		t.Fatal("missing baggage should error")
	}
}

func TestStoreSnapshotIndependent(t *testing.T) {
	st := New()
	_ = st.SaveBaggage(model.Baggage{ID: "B1", Flight: "CA101"})
	snap := st.Snapshot()
	if _, ok := snap.Bags["B1"]; !ok {
		t.Fatal("snapshot missing B1")
	}
	_ = st.SaveBaggage(model.Baggage{ID: "B2", Flight: "CA102"})
	if _, ok := snap.Bags["B2"]; ok {
		t.Fatal("snapshot should be independent")
	}
}

func TestStoreFaultInjection(t *testing.T) {
	st := New()
	st.SetFailWrites(true)
	if err := st.SaveBaggage(model.Baggage{ID: "B1"}); err == nil {
		t.Fatal("fault write should fail")
	}
	st.SetFailWrites(false)
	if err := st.SaveBaggage(model.Baggage{ID: "B1"}); err != nil {
		t.Fatal(err)
	}
}

func TestStoreHandoffVersion(t *testing.T) {
	st := New()
	if v := st.NextHandoffVersion(); v != 1 {
		t.Fatalf("first version = %d, want 1", v)
	}
	if v := st.NextHandoffVersion(); v != 2 {
		t.Fatalf("second version = %d, want 2", v)
	}
	rec := model.HandoffRecord{Version: 2, Entries: []model.HandoffEntry{{BaggageID: "A"}}}
	if err := st.SaveHandoff(rec); err != nil {
		t.Fatal(err)
	}
	got, err := st.LoadHandoff()
	if err != nil || got.Version != 2 {
		t.Fatalf("handoff = %+v, %v", got, err)
	}
}

func TestStoreEvents(t *testing.T) {
	st := New()
	now := time.Now().UTC()
	if err := st.AppendEvent(model.ScanEvent{Reader: "R1", Baggage: "B1", At: now}); err != nil {
		t.Fatal(err)
	}
	if got := len(st.Events()); got != 1 {
		t.Fatalf("events = %d, want 1", got)
	}
}

func TestStoreSegments(t *testing.T) {
	st := New()
	_ = st.SaveSegment(model.SegmentState{ID: 1, Phase: model.SegmentSorting, Line: "L1"})
	got, err := st.LoadSegment(1)
	if err != nil {
		t.Fatal(err)
	}
	if got.Phase != model.SegmentSorting {
		t.Fatalf("phase = %s", got.Phase)
	}
	if rows := st.AllSegments(); len(rows) != 1 {
		t.Fatalf("segments = %d, want 1", len(rows))
	}
}
