package track

import (
	"testing"
	"time"

	"baggagesort/internal/model"
	"baggagesort/internal/sort"
	"baggagesort/internal/store"
)

func TestTrackWriteErrorNotSwallowed(t *testing.T) {
	st := store.New()
	router := sort.NewRouter()
	tracker := NewTracker(st, router)
	_ = st.SaveBaggage(model.Baggage{ID: "B1", Flight: "CA101", Status: model.StatusChecked})
	st.SetFailWrites(true)
	batch := tracker.BeginScanBatch()
	err := tracker.CommitScanBatch(batch, []model.ScanResult{
		{BaggageID: "B1", Reader: "R1", Position: "P1", At: time.Now().UTC()},
	})
	if err == nil {
		t.Fatal("track write error must not be swallowed")
	}
}
