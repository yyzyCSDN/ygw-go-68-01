package store

import "baggagesort/internal/model"

type SystemSnapshot struct {
	Bags       map[string]model.Baggage
	Flights    map[string]model.Flight
	Segments   map[int]model.SegmentState
	Handoff    model.HandoffRecord
	HandoffSeq int
	Events     []model.ScanEvent
	Positions  map[string][]model.ScanEvent
}

func cloneBags(source map[string]model.Baggage) map[string]model.Baggage {
	out := make(map[string]model.Baggage, len(source))
	for key, value := range source {
		out[key] = value
	}
	return out
}

func cloneFlights(source map[string]model.Flight) map[string]model.Flight {
	out := make(map[string]model.Flight, len(source))
	for key, value := range source {
		out[key] = value
	}
	return out
}

func cloneSegments(source map[int]model.SegmentState) map[int]model.SegmentState {
	out := make(map[int]model.SegmentState, len(source))
	for key, value := range source {
		out[key] = value
	}
	return out
}

func clonePositions(source map[string][]model.ScanEvent) map[string][]model.ScanEvent {
	out := make(map[string][]model.ScanEvent, len(source))
	for key, rows := range source {
		out[key] = append([]model.ScanEvent(nil), rows...)
	}
	return out
}

func (s *Store) Snapshot() SystemSnapshot {
	return SystemSnapshot{
		Bags:       cloneBags(s.bags),
		Flights:    cloneFlights(s.flights),
		Segments:   cloneSegments(s.segments),
		Handoff:    s.handoff,
		HandoffSeq: s.handoffSeq,
		Events:     append([]model.ScanEvent(nil), s.events...),
		Positions:  clonePositions(s.positions),
	}
}
