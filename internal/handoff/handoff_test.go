package handoff

import (
	"testing"

	"baggagesort/internal/model"
)

type stubStore struct {
	version int
	record  model.HandoffRecord
}

func (s *stubStore) NextHandoffVersion() int {
	s.version++
	return s.version
}

func (s *stubStore) SaveHandoff(record model.HandoffRecord) error {
	s.record = record
	return nil
}

func (s *stubStore) LoadHandoff() (model.HandoffRecord, error) {
	return s.record, nil
}

func (s *stubStore) HandoffHistory() []model.HandoffRecord {
	return []model.HandoffRecord{s.record}
}

type stubReader struct {
	bags map[string]model.Baggage
}

func (s *stubReader) Lookup(baggageID string) (*model.Baggage, error) {
	baggage, ok := s.bags[baggageID]
	if !ok {
		return nil, model.ErrBaggageNotFound
	}
	return &baggage, nil
}

type stubTracker struct {
	recorded []string
	version  int
}

func (s *stubTracker) RecordHandoff(baggageIDs []string, version int) error {
	s.recorded = baggageIDs
	s.version = version
	return nil
}

func TestWritebackBuildsRecord(t *testing.T) {
	store := &stubStore{}
	reader := &stubReader{bags: map[string]model.Baggage{
		"A": {ID: "A", Flight: "CA101"},
		"B": {ID: "B", Flight: "CA101"},
	}}
	tracker := &stubTracker{}
	committer := NewCommitter(store, reader, tracker)
	record, err := committer.Writeback("C1", []string{"A", "B"})
	if err != nil {
		t.Fatal(err)
	}
	if record.Count() != 2 {
		t.Fatalf("record count = %d, want 2", record.Count())
	}
	if tracker.version != 1 || len(tracker.recorded) != 2 {
		t.Fatalf("tracker version=%d recorded=%v", tracker.version, tracker.recorded)
	}
}

func TestWritebackSkipsUnknown(t *testing.T) {
	store := &stubStore{}
	reader := &stubReader{bags: map[string]model.Baggage{
		"A": {ID: "A", Flight: "CA101"},
	}}
	tracker := &stubTracker{}
	committer := NewCommitter(store, reader, tracker)
	record, err := committer.Writeback("C1", []string{"A", "MISSING"})
	if err != nil {
		t.Fatal(err)
	}
	if record.Count() != 1 {
		t.Fatalf("record count = %d, want 1", record.Count())
	}
}
