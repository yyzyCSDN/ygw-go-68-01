package scan

import (
	"testing"

	"baggagesort/internal/dedup"
	"baggagesort/internal/model"
)

type scanStubTracker struct {
	baggage map[string]model.Baggage
}

func (s *scanStubTracker) BeginScanBatch() *model.ScanBatch {
	return &model.ScanBatch{ID: 1, Snapshot: make(map[string]model.Baggage)}
}

func (s *scanStubTracker) CommitScanBatch(batch *model.ScanBatch, results []model.ScanResult) error {
	return nil
}

func (s *scanStubTracker) Lookup(baggageID string) (*model.Baggage, error) {
	baggage, ok := s.baggage[baggageID]
	if !ok {
		return nil, model.ErrBaggageNotFound
	}
	return &baggage, nil
}

func TestScanHandleClosed(t *testing.T) {
	manager := NewSessionManager()
	tracker := &scanStubTracker{baggage: map[string]model.Baggage{
		"B1": {ID: "B1", Flight: "CA101"},
	}}
	readers := NewReaderRegistry()
	readers.Register(Reader{ID: "R1", Line: "L1", Position: "P1"})
	scanner := NewScanner(manager, tracker, dedup.NewFilter(0), readers, "R1")
	scanner.Enqueue("B1")
	if err := scanner.PollOnce(); err != nil {
		t.Fatalf("poll: %v", err)
	}
	before := manager.OpenCount()
	if err := scanner.PollOnce(); err != nil {
		t.Fatalf("poll 2: %v", err)
	}
	after := manager.OpenCount()
	if after > before {
		t.Fatalf("scan handle count grew from %d to %d", before, after)
	}
}
