package reroute

import (
	"testing"
	"time"

	"baggagesort/internal/model"
)

type writebackFailingTracker struct {
	baggage map[string]*model.Baggage
}

func (t *writebackFailingTracker) Lookup(baggageID string) (*model.Baggage, error) {
	baggage, ok := t.baggage[baggageID]
	if !ok {
		return nil, model.ErrBaggageNotFound
	}
	return baggage, nil
}

func (t *writebackFailingTracker) MarkTimeout(baggageID string, timedOut bool) error {
	return nil
}

func (t *writebackFailingTracker) WritebackState(baggageID string, status model.Status) error {
	return model.ErrStoreWrite
}

func TestRerouteStateWritebackErrorNotSwallowed(t *testing.T) {
	tracker := &writebackFailingTracker{baggage: map[string]*model.Baggage{
		"B1": {ID: "B1", Status: model.StatusRerouted},
	}}
	loop := NewLoop(tracker, time.Hour)
	loop.Enqueue("B1")
	if err := loop.CompleteReroute("B1"); err == nil {
		t.Fatal("state writeback error must not be swallowed")
	}
}
