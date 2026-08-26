package service

import (
	"sort"
	"time"

	"baggagesort/internal/model"
	routesort "baggagesort/internal/sort"
)

type ConsoleSnapshot struct {
	Flights         []model.Flight
	Baggage         []model.Baggage
	Pending         []string
	ReroutePending  []string
	Manual          int
	Segment         int
	SegmentReady    bool
	Handoff         model.HandoffRecord
	Events          []model.ScanEvent
	Routes          map[string]routesort.RouteEntry
	Windows         map[string]routesort.Window
	ByStatus        map[string]int
	ByCarousel      map[string]int
	ByFlight        map[string]int
	PositionCounts  map[string]int
	RerouteStats    map[string]int
	DedupStats      map[string]int
	ScannerStats    map[string]int
	SegmentPhases   map[int]string
	HandoffChutes   []string
	Total           int
	Delivered       int
	EnRoute         int
	RecoveryCount   int
	CurrentPhase    string
	HandoffVersions int
	UpdatedAt       time.Time
}

func (s *Service) Console() ConsoleSnapshot {
	flights := s.store.AllFlights()
	bags := s.store.AllBaggage()
	events := s.store.Events()
	sort.Slice(events, func(i, j int) bool {
		return events[i].At.Before(events[j].At)
	})
	handoff, err := s.handoff.Latest()
	if err != nil {
		handoff = model.HandoffRecord{}
	}
	segment, ready := s.machine.ReadySegment()
	phase, err := s.machine.CurrentPhase()
	if err != nil {
		phase = model.SegmentLoading
	}
	return ConsoleSnapshot{
		Flights:         flights,
		Baggage:         bags,
		Pending:         s.tracker.PendingIDs(),
		ReroutePending:  s.reroute.Pending(),
		Manual:          s.reroute.ManualCount(),
		Segment:         segment.ID,
		SegmentReady:    ready,
		Handoff:         handoff,
		Events:          events,
		Routes:          s.router.AllRoutes(),
		Windows:         s.router.AllWindows(),
		ByStatus:        model.StatusCounts(bags),
		ByCarousel:      model.CarouselCounts(bags),
		ByFlight:        model.FlightCounts(bags),
		PositionCounts:  s.store.PositionCounts(),
		RerouteStats:    s.reroute.Stats(),
		DedupStats:      s.dedup.Stats(),
		ScannerStats:    s.scanner.Stats(),
		SegmentPhases:   s.SegmentPhases(),
		HandoffChutes:   s.handoff.Chutes(),
		Total:           s.store.Count(),
		Delivered:       s.tracker.DeliveredCount(),
		EnRoute:         s.tracker.EnRouteCount(),
		RecoveryCount:   s.tracker.RecoveryCount(),
		CurrentPhase:    phase.String(),
		HandoffVersions: len(s.handoff.History()),
		UpdatedAt:       s.now().UTC(),
	}
}
