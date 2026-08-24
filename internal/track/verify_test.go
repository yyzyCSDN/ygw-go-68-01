package track

import (
	"testing"
	"time"

	"baggagesort/internal/model"
	"baggagesort/internal/sort"
	"baggagesort/internal/store"
)

func TestScanResultNotOverwrittenByStaleBatch(t *testing.T) {
	st := store.New()
	router := sort.NewRouter()
	tracker := NewTracker(st, router)
	_ = st.SaveBaggage(model.Baggage{ID: "B1", Flight: "CA101", Status: model.StatusChecked})
	first := time.Now().UTC()
	second := first.Add(time.Second)
	batch1 := tracker.BeginScanBatch()
	if err := tracker.CommitScanBatch(batch1, []model.ScanResult{
		{BaggageID: "B1", Reader: "R1", Position: "P1", At: first},
	}); err != nil {
		t.Fatalf("commit 1: %v", err)
	}
	batch2 := tracker.BeginScanBatch()
	if err := tracker.CommitScanBatch(batch2, []model.ScanResult{
		{BaggageID: "B1", Reader: "R2", Position: "P2", At: second},
	}); err != nil {
		t.Fatalf("commit 2: %v", err)
	}
	if err := tracker.CommitScanBatch(batch1, nil); err != nil {
		t.Fatalf("stale commit: %v", err)
	}
	baggage, err := tracker.Lookup("B1")
	if err != nil {
		t.Fatalf("lookup: %v", err)
	}
	if !baggage.Scanned || baggage.Position != "P2" {
		t.Fatalf("baggage overwritten by stale batch: %+v", baggage)
	}
}
