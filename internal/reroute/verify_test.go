package reroute

import (
	"testing"
	"time"

	"baggagesort/internal/model"
)

type timeoutFailingTracker struct {
	baggage map[string]*model.Baggage
}

func (t *timeoutFailingTracker) Lookup(baggageID string) (*model.Baggage, error) {
	baggage, ok := t.baggage[baggageID]
	if !ok {
		return nil, model.ErrBaggageNotFound
	}
	return baggage, nil
}

func (t *timeoutFailingTracker) MarkTimeout(baggageID string, timedOut bool) error {
	return model.ErrStoreWrite
}

func (t *timeoutFailingTracker) WritebackState(baggageID string, status model.Status) error {
	return nil
}

func TestRerouteTimeoutNotSwallowed(t *testing.T) {
	tracker := &timeoutFailingTracker{baggage: map[string]*model.Baggage{
		"B1": {ID: "B1", Status: model.StatusEnRoute, ScannedAt: time.Now().UTC().Add(-2 * time.Hour)},
	}}
	loop := NewLoop(tracker, time.Hour)
	loop.Enqueue("B1")
	if err := loop.JudgeTimeouts(); err == nil {
		t.Fatal("timeout judge error must not be swallowed")
	}
	if loop.ManualCount() != 0 {
		t.Fatalf("manual = %d, want 0", loop.ManualCount())
	}
}
