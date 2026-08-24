package scan

import (
	"testing"
	"time"

	"baggagesort/internal/dedup"
	"baggagesort/internal/model"
)

type stubTracker struct {
	results   []model.ScanResult
	baggage   map[string]model.Baggage
	commitErr error
	commitNth int // fail on the Nth commit attempt (1-based); 0 disables
	commitCnt int
	committed []model.ScanResult
}

func (s *stubTracker) BeginScanBatch() *model.ScanBatch {
	return &model.ScanBatch{ID: 1, Snapshot: make(map[string]model.Baggage)}
}

func (s *stubTracker) CommitScanBatch(batch *model.ScanBatch, results []model.ScanResult) error {
	s.commitCnt++
	if s.commitNth < 0 {
		return s.commitErr // fail every attempt while negative
	}
	if s.commitNth != 0 && s.commitCnt == s.commitNth {
		return s.commitErr
	}
	s.results = append(s.results, results...)
	s.committed = append(s.committed, results...)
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

// When the store rejects a scan commit, PollOnce must retry transparently and
// land the position once the store recovers — instead of swallowing the error
// and reporting success with a broken trail.
func TestScannerPollOnceRetriesCommitFailure(t *testing.T) {
	manager := NewSessionManager()
	tracker := &stubTracker{
		baggage:   map[string]model.Baggage{"B1": {ID: "B1", Flight: "CA101"}},
		commitErr: model.ErrStoreWrite,
		commitNth: 1, // first attempt fails, subsequent attempts succeed
	}
	readers := NewReaderRegistry()
	readers.Register(Reader{ID: "R1", Line: "L1", Position: "P1"})
	scanner := NewScanner(manager, tracker, dedup.NewFilter(0), readers, "R1")
	scanner.SetRetryPolicy(3, 0, func(time.Duration) {})

	scanner.Enqueue("B1")
	if err := scanner.PollOnce(); err != nil {
		t.Fatalf("retry should recover: %v", err)
	}
	if len(tracker.committed) != 1 {
		t.Fatalf("committed results = %d, want 1 after retry", len(tracker.committed))
	}
	if stats := scanner.Stats(); stats["retries"] < 1 {
		t.Fatalf("retries = %d, want >= 1", stats["retries"])
	}
	if stats := scanner.Stats(); stats["processed"] != 1 {
		t.Fatalf("processed = %d, want 1", stats["processed"])
	}
	if scanner.PendingCount() != 0 {
		t.Fatalf("pending = %d, want 0 after successful retry", scanner.PendingCount())
	}
}

// When retries are exhausted, PollOnce must return the error and re-queue the
// bags so the next poll retries them — never silently reporting success and
// never losing the position update.
func TestScannerPollOnceRequeuesAfterExhaustedRetries(t *testing.T) {
	manager := NewSessionManager()
	tracker := &stubTracker{
		baggage:   map[string]model.Baggage{"B1": {ID: "B1", Flight: "CA101"}},
		commitErr: model.ErrStoreWrite,
		commitNth: -1, // every attempt fails
	}
	readers := NewReaderRegistry()
	readers.Register(Reader{ID: "R1", Line: "L1", Position: "P1"})
	scanner := NewScanner(manager, tracker, dedup.NewFilter(time.Hour), readers, "R1")
	scanner.SetRetryPolicy(2, 0, func(time.Duration) {})

	scanner.Enqueue("B1")
	err := scanner.PollOnce()
	if err == nil {
		t.Fatal("PollOnce should return error after retries exhausted")
	}

	// Bag must be re-queued (not lost) so a later poll can retry it.
	if scanner.PendingCount() != 1 {
		t.Fatalf("pending after requeue = %d, want 1", scanner.PendingCount())
	}

	// Recover the store: the re-queued bag must process on the next poll.
	tracker.commitNth = 0
	if err := scanner.PollOnce(); err != nil {
		t.Fatalf("retry on next poll should succeed: %v", err)
	}
	if len(tracker.committed) != 1 {
		t.Fatalf("committed after recovery = %d, want 1", len(tracker.committed))
	}
	if scanner.PendingCount() != 0 {
		t.Fatalf("pending after recovery = %d, want 0", scanner.PendingCount())
	}
}
