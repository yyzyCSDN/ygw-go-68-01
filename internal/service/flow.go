package service

import (
	"time"

	"baggagesort/internal/model"
	"baggagesort/internal/scan"
	"baggagesort/internal/sort"
)

func (s *Service) RegisterFlight(flight model.Flight) error {
	if err := s.router.RegisterFlight(flight); err != nil {
		return err
	}
	return s.store.SaveFlight(flight)
}

func (s *Service) RegisterSegment(segment model.SegmentState) error {
	return s.store.SaveSegment(segment)
}

func (s *Service) CheckIn(flight, tag string) (model.Baggage, error) {
	f, err := s.store.LoadFlight(flight)
	if err != nil {
		return model.Baggage{}, err
	}
	if !s.router.CanRoute(flight, s.now().UTC()) {
		return model.Baggage{}, model.ErrCheckinClosed
	}
	carousel, err := s.router.RouteFor(flight)
	if err != nil {
		return model.Baggage{}, err
	}
	baggage := model.Baggage{
		ID:        tag,
		Flight:    flight,
		Carousel:  carousel,
		Segment:   f.Segment,
		Status:    model.StatusChecked,
		UpdatedAt: s.now().UTC(),
	}
	if err := s.store.SaveBaggage(baggage); err != nil {
		return model.Baggage{}, err
	}
	s.scanner.Enqueue(tag)
	return baggage, nil
}

func (s *Service) Scan() (int, error) {
	before := s.scanner.PendingCount()
	if err := s.scanner.PollOnce(); err != nil {
		return 0, err
	}
	return before - s.scanner.PendingCount(), nil
}

func (s *Service) Locate(baggageID string) (model.ScanResult, error) {
	result, err := s.scanner.Locate(baggageID)
	if err != nil {
		return model.ScanResult{}, err
	}
	if !s.dedup.ShouldProcess(result.Reader, result.BaggageID, result.Position) {
		return result, nil
	}
	batch := s.tracker.BeginScanBatch()
	if err := s.tracker.CommitScanBatch(batch, []model.ScanResult{result}); err != nil {
		return model.ScanResult{}, err
	}
	return result, nil
}

func (s *Service) ChangeCarousel(flight, carousel string) error {
	f, err := s.store.LoadFlight(flight)
	if err != nil {
		return err
	}
	f.Carousel = carousel
	if err := s.store.SaveFlight(f); err != nil {
		return err
	}
	if err := s.router.SetCarousel(flight, carousel); err != nil {
		return err
	}
	return s.tracker.ApplyCarouselChange(flight)
}

func (s *Service) SwitchSegment(segmentID int) error {
	return s.machine.SwitchSegment(segmentID)
}

func (s *Service) JudgeReroute() (int, error) {
	err := s.reroute.JudgeTimeouts()
	return s.reroute.ManualCount(), err
}

func (s *Service) RouteToReroute(baggageID string) error {
	if err := s.tracker.WritebackState(baggageID, model.StatusRerouted); err != nil {
		return err
	}
	s.reroute.Enqueue(baggageID)
	return nil
}

func (s *Service) CompleteReroute(baggageID string) error {
	if err := s.reroute.CompleteReroute(baggageID); err != nil {
		return err
	}
	s.dedup.ClearBaggage(baggageID)
	return nil
}

func (s *Service) Handoff(chute string, baggageIDs []string) (model.HandoffRecord, error) {
	return s.handoff.Writeback(chute, baggageIDs)
}

func (s *Service) Recover() ([]string, error) {
	pending, err := s.tracker.Recover()
	if err != nil {
		return nil, err
	}
	s.scanner.RebuildFrom(pending)
	s.scanner.ReapIdle()
	return pending, nil
}

func (s *Service) FlightList() []model.Flight {
	return s.router.AllFlights()
}

func (s *Service) BaggageList() []model.Baggage {
	return s.store.AllBaggage()
}

func (s *Service) SegmentList() []model.SegmentState {
	return s.machine.AllSegments()
}

func (s *Service) SetSchedule(flight string, window sort.Window) error {
	return s.router.SetSchedule(flight, window)
}

func (s *Service) ScheduleWindows() map[string]sort.Window {
	return s.router.AllWindows()
}

func (s *Service) RegisterReader(reader scan.Reader) {
	s.readers.Register(reader)
}

func (s *Service) ReaderList() []scan.Reader {
	return s.readers.All()
}

func (s *Service) BaggageQuery(applyStatus bool, status model.Status, carousel string) []model.Baggage {
	rows := s.store.AllBaggage()
	if applyStatus {
		rows = s.store.BagsByStatus(status)
	}
	if carousel != "" {
		rows = s.store.BagsByCarousel(carousel)
	}
	return rows
}

func (s *Service) FlightBaggage(flight string) []model.Baggage {
	return s.store.BagsByFlight(flight)
}

func (s *Service) Reconcile(expected []string) (missing []string, extra []string) {
	return s.handoff.Reconcile(expected)
}

func (s *Service) VerifyLoad(expected []string) (model.HandoffRecord, []string, []string, error) {
	record, err := s.handoff.Latest()
	if err != nil {
		return model.HandoffRecord{}, nil, nil, err
	}
	missing, extra := s.handoff.Reconcile(expected)
	return record, missing, extra, nil
}

func (s *Service) History(baggageID string) []model.ScanEvent {
	return s.tracker.History(baggageID)
}

func (s *Service) CurrentPhase() (model.SegmentPhase, error) {
	return s.machine.CurrentPhase()
}

func (s *Service) HandoffHistory() []model.HandoffRecord {
	return s.handoff.History()
}

func (s *Service) PositionCounts() map[string]int {
	return s.store.PositionCounts()
}

func (s *Service) RerouteStats() map[string]int {
	return s.reroute.Stats()
}

func (s *Service) DedupStats() map[string]int {
	return s.dedup.Stats()
}

func (s *Service) ScannerStats() map[string]int {
	return s.scanner.Stats()
}

func (s *Service) HandoffChutes() []string {
	return s.handoff.Chutes()
}

func (s *Service) BaggageOnChute(chute string) []string {
	return s.handoff.BaggageOnChute(chute)
}

func (s *Service) LastPosition(baggageID string) (model.ScanEvent, bool) {
	return s.tracker.LastPosition(baggageID)
}

func (s *Service) SegmentPhases() map[int]string {
	phases := make(map[int]string)
	for _, segment := range s.machine.AllSegments() {
		label, err := s.machine.PhaseLabel(segment.ID)
		if err == nil {
			phases[segment.ID] = label
		}
	}
	return phases
}

func (s *Service) SystemStats() map[string]int {
	stats := map[string]int{
		"total":     s.store.Count(),
		"delivered": s.tracker.DeliveredCount(),
		"enroute":   s.tracker.EnRouteCount(),
	}
	for key, value := range s.reroute.Stats() {
		stats["reroute_"+key] = value
	}
	for key, value := range s.dedup.Stats() {
		stats["dedup_"+key] = value
	}
	for key, value := range s.scanner.Stats() {
		stats["scan_"+key] = value
	}
	return stats
}

func (s *Service) SetClock(now func() time.Time) {
	s.now = now
}
