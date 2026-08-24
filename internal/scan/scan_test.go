package scan

import (
	"testing"
	"time"

	"baggagesort/internal/dedup"
	"baggagesort/internal/model"
)

type stubTracker struct {
	results []model.ScanResult
	baggage map[string]model.Baggage
}

func (s *stubTracker) BeginScanBatch() *model.ScanBatch {
	return &model.ScanBatch{ID: 1, Snapshot: make(map[string]model.Baggage)}
}

func (s *stubTracker) CommitScanBatch(batch *model.ScanBatch, results []model.ScanResult) error {
	s.results = append(s.results, results...)
	return nil
}

func (s *stubTracker) Lookup(baggageID string) (*model.Baggage, error) {
	baggage, ok := s.baggage[baggageID]
	if !ok {
		return nil, model.ErrBaggageNotFound
	}
	return &baggage, nil
}

func TestSessionManager(t *testing.T) {
	manager := NewSessionManager()
	first := manager.Open("R1")
	second := manager.Open("R1")
	if manager.OpenCount() != 2 {
		t.Fatalf("open count = %d, want 2", manager.OpenCount())
	}
	manager.CloseSession(first)
	if manager.OpenCount() != 1 {
		t.Fatalf("open count after close = %d, want 1", manager.OpenCount())
	}
	if first.Open() {
		t.Fatal("closed session should report closed")
	}
	_ = second
}

func TestScannerPollOnce(t *testing.T) {
	manager := NewSessionManager()
	tracker := &stubTracker{baggage: map[string]model.Baggage{
		"B1": {ID: "B1", Flight: "CA101"},
	}}
	readers := NewReaderRegistry()
	readers.Register(Reader{ID: "R1", Line: "L1", Position: "P1"})
	scanner := NewScanner(manager, tracker, dedup.NewFilter(0), readers, "R1")
	scanner.Enqueue("B1")
	if err := scanner.PollOnce(); err != nil {
		t.Fatal(err)
	}
	if len(tracker.results) != 1 {
		t.Fatalf("results = %d, want 1", len(tracker.results))
	}
	if scanner.PendingCount() != 0 {
		t.Fatalf("pending = %d, want 0", scanner.PendingCount())
	}
}

func TestDedupFilter(t *testing.T) {
	filter := dedup.NewFilter(time.Hour)
	if !filter.ShouldProcess("R1", "B1", "P1") {
		t.Fatal("first scan should process")
	}
	if filter.ShouldProcess("R1", "B1", "P1") {
		t.Fatal("duplicate scan should be filtered")
	}
	if !filter.ShouldProcess("R1", "B1", "P2") {
		t.Fatal("different position should process")
	}
}

func TestDedupClearBaggage(t *testing.T) {
	filter := dedup.NewFilter(time.Hour)
	_ = filter.ShouldProcess("R1", "B1", "P1")
	filter.ClearBaggage("B1")
	if !filter.ShouldProcess("R1", "B1", "P1") {
		t.Fatal("cleared baggage should process again")
	}
}
