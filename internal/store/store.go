package store

import (
	"sort"

	"baggagesort/internal/model"
)

type Store struct {
	bags       map[string]model.Baggage
	flights    map[string]model.Flight
	segments   map[int]model.SegmentState
	handoff    model.HandoffRecord
	handoffSeq int
	handoffs   []model.HandoffRecord
	events     []model.ScanEvent
	positions  map[string][]model.ScanEvent
	failWrites bool
}

func New() *Store {
	return &Store{
		bags:      make(map[string]model.Baggage),
		flights:   make(map[string]model.Flight),
		segments:  make(map[int]model.SegmentState),
		positions: make(map[string][]model.ScanEvent),
	}
}

func (s *Store) SaveBaggage(baggage model.Baggage) error {
	if s.failWrites {
		return model.ErrStoreWrite
	}
	s.bags[baggage.ID] = baggage
	return nil
}

func (s *Store) LoadBaggage(id string) (model.Baggage, error) {
	baggage, ok := s.bags[id]
	if !ok {
		return model.Baggage{}, model.ErrBaggageNotFound
	}
	return baggage, nil
}

func (s *Store) AllBaggage() []model.Baggage {
	rows := make([]model.Baggage, 0, len(s.bags))
	for _, baggage := range s.bags {
		rows = append(rows, baggage)
	}
	sort.Slice(rows, func(i, j int) bool {
		return rows[i].ID < rows[j].ID
	})
	return rows
}

func (s *Store) Count() int {
	return len(s.bags)
}

func (s *Store) BagsByFlight(flight string) []model.Baggage {
	rows := make([]model.Baggage, 0)
	for _, baggage := range s.bags {
		if baggage.Flight == flight {
			rows = append(rows, baggage)
		}
	}
	return rows
}

func (s *Store) BagsByCarousel(carousel string) []model.Baggage {
	rows := make([]model.Baggage, 0)
	for _, baggage := range s.bags {
		if baggage.Carousel == carousel {
			rows = append(rows, baggage)
		}
	}
	return rows
}

func (s *Store) BagsByStatus(status model.Status) []model.Baggage {
	rows := make([]model.Baggage, 0)
	for _, baggage := range s.bags {
		if baggage.Status == status {
			rows = append(rows, baggage)
		}
	}
	return rows
}

func (s *Store) SaveFlight(flight model.Flight) error {
	if s.failWrites {
		return model.ErrStoreWrite
	}
	s.flights[flight.Number] = flight
	return nil
}

func (s *Store) LoadFlight(number string) (model.Flight, error) {
	flight, ok := s.flights[number]
	if !ok {
		return model.Flight{}, model.ErrFlightNotFound
	}
	return flight, nil
}

func (s *Store) AllFlights() []model.Flight {
	rows := make([]model.Flight, 0, len(s.flights))
	for _, flight := range s.flights {
		rows = append(rows, flight)
	}
	sort.Slice(rows, func(i, j int) bool {
		return rows[i].Number < rows[j].Number
	})
	return rows
}

func (s *Store) SaveSegment(segment model.SegmentState) error {
	if s.failWrites {
		return model.ErrStoreWrite
	}
	s.segments[segment.ID] = segment
	return nil
}

func (s *Store) LoadSegment(id int) (model.SegmentState, error) {
	segment, ok := s.segments[id]
	if !ok {
		return model.SegmentState{}, model.ErrSegmentNotFound
	}
	return segment, nil
}

func (s *Store) AllSegments() []model.SegmentState {
	rows := make([]model.SegmentState, 0, len(s.segments))
	for _, segment := range s.segments {
		rows = append(rows, segment)
	}
	sort.Slice(rows, func(i, j int) bool {
		return rows[i].ID < rows[j].ID
	})
	return rows
}

func (s *Store) NextHandoffVersion() int {
	s.handoffSeq++
	return s.handoffSeq
}

func (s *Store) SaveHandoff(record model.HandoffRecord) error {
	if s.failWrites {
		return model.ErrStoreWrite
	}
	s.handoff = record
	s.handoffs = append(s.handoffs, record)
	return nil
}

func (s *Store) LoadHandoff() (model.HandoffRecord, error) {
	return s.handoff, nil
}

func (s *Store) HandoffHistory() []model.HandoffRecord {
	return append([]model.HandoffRecord(nil), s.handoffs...)
}

func (s *Store) AppendEvent(event model.ScanEvent) error {
	if s.failWrites {
		return model.ErrStoreWrite
	}
	s.events = append(s.events, event)
	return nil
}

func (s *Store) Events() []model.ScanEvent {
	return append([]model.ScanEvent(nil), s.events...)
}

// TruncateEvents drops any events beyond keep, used to roll back a partially
// applied scan commit so a retry does not leave duplicate event entries.
func (s *Store) TruncateEvents(keep int) {
	if keep >= len(s.events) {
		return
	}
	if keep <= 0 {
		s.events = s.events[:0]
		return
	}
	s.events = s.events[:keep]
}

// EventCount returns the number of recorded scan events.
func (s *Store) EventCount() int {
	return len(s.events)
}

func (s *Store) AppendPosition(baggageID string, event model.ScanEvent) error {
	if s.failWrites {
		return model.ErrStoreWrite
	}
	s.positions[baggageID] = append(s.positions[baggageID], event)
	return nil
}

// TruncatePositions drops any position entries beyond keep, restoring the
// position history for a bag to an earlier length. It is used to roll back a
// partially-applied scan commit so a retry starts from a clean state and does
// not leave duplicate trail entries.
func (s *Store) TruncatePositions(baggageID string, keep int) {
	rows := s.positions[baggageID]
	if keep >= len(rows) {
		return
	}
	if keep <= 0 {
		s.positions[baggageID] = s.positions[baggageID][:0]
		return
	}
	s.positions[baggageID] = rows[:keep]
}

// PositionCount returns the number of recorded position entries for a bag.
func (s *Store) PositionCount(baggageID string) int {
	return len(s.positions[baggageID])
}

func (s *Store) Positions(baggageID string) []model.ScanEvent {
	return append([]model.ScanEvent(nil), s.positions[baggageID]...)
}

func (s *Store) PositionCounts() map[string]int {
	counts := make(map[string]int, len(s.positions))
	for baggageID, rows := range s.positions {
		counts[baggageID] = len(rows)
	}
	return counts
}

func (s *Store) SetFailWrites(fail bool) {
	s.failWrites = fail
}

func (s *Store) FailWrites() bool {
	return s.failWrites
}
