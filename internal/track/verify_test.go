package track

import (
	"testing"
	"time"

	"baggagesort/internal/model"
	"baggagesort/internal/sort"
	"baggagesort/internal/store"
)

func TestTrackRecoveryUsesLatestSnapshot(t *testing.T) {
	st := store.New()
	router := sort.NewRouter()
	_ = st.SaveBaggage(model.Baggage{ID: "B1", Flight: "CA101", Status: model.StatusChecked})
	tracker := NewTracker(st, router)
	batch := tracker.BeginScanBatch()
	if err := tracker.CommitScanBatch(batch, []model.ScanResult{
		{BaggageID: "B1", Reader: "R1", Position: "P1", At: time.Now().UTC()},
	}); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if err := tracker.RecordHandoff([]string{"B1"}, 1); err != nil {
		t.Fatalf("handoff: %v", err)
	}
	pending, err := tracker.Recover()
	if err != nil {
		t.Fatalf("recover: %v", err)
	}
	for _, id := range pending {
		if id == "B1" {
			t.Fatal("delivered baggage must not be re-queued by recovery")
		}
	}
	baggage, err := tracker.Lookup("B1")
	if err != nil {
		t.Fatalf("lookup: %v", err)
	}
	if baggage.Status != model.StatusDelivered {
		t.Fatalf("status = %s, want delivered", baggage.Status)
	}
}
