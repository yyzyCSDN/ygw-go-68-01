package reroute

import (
	"testing"
	"time"

	"baggagesort/internal/model"
)

type stubTracker struct {
	baggage map[string]*model.Baggage
}

func (s *stubTracker) Lookup(baggageID string) (*model.Baggage, error) {
	baggage, ok := s.baggage[baggageID]
	if !ok {
		return nil, model.ErrBaggageNotFound
	}
	return baggage, nil
}

func (s *stubTracker) MarkTimeout(baggageID string, timedOut bool) error {
	baggage, ok := s.baggage[baggageID]
	if !ok {
		return model.ErrBaggageNotFound
	}
	if timedOut {
		baggage.Status = model.StatusManual
	} else {
		baggage.Status = model.StatusEnRoute
	}
	return nil
}

func (s *stubTracker) WritebackState(baggageID string, status model.Status) error {
	baggage, ok := s.baggage[baggageID]
	if !ok {
		return model.ErrBaggageNotFound
	}
	baggage.Status = status
	return nil
}

func TestLoopCompleteReroute(t *testing.T) {
	tracker := &stubTracker{baggage: map[string]*model.Baggage{
		"B1": {ID: "B1", Status: model.StatusRerouted},
	}}
	loop := NewLoop(tracker, time.Hour)
	loop.Enqueue("B1")
	if err := loop.CompleteReroute("B1"); err != nil {
		t.Fatal(err)
	}
	if tracker.baggage["B1"].Status != model.StatusSorting {
		t.Fatalf("status = %s, want sorting", tracker.baggage["B1"].Status)
	}
	if len(loop.Pending()) != 0 {
		t.Fatalf("pending = %v", loop.Pending())
	}
}

func TestLoopJudgeNoTimeout(t *testing.T) {
	tracker := &stubTracker{baggage: map[string]*model.Baggage{
		"B1": {ID: "B1", Status: model.StatusEnRoute, ScannedAt: time.Now().UTC()},
	}}
	loop := NewLoop(tracker, time.Hour)
	loop.Enqueue("B1")
	if err := loop.JudgeTimeouts(); err != nil {
		t.Fatal(err)
	}
	if loop.ManualCount() != 0 {
		t.Fatalf("manual = %d, want 0", loop.ManualCount())
	}
}
