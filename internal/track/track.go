package track

import (
	"fmt"
	"time"

	"baggagesort/internal/model"
	"baggagesort/internal/sort"
	"baggagesort/internal/store"
)

type Tracker struct {
	store      *store.Store
	router     *sort.Router
	seq        int
	recoveries int
	now        func() time.Time
}

func NewTracker(st *store.Store, router *sort.Router) *Tracker {
	return &Tracker{
		store:      st,
		router:     router,
		recoveries: 0,
		now:        time.Now,
	}
}

func cloneBags(source map[string]model.Baggage) map[string]model.Baggage {
	out := make(map[string]model.Baggage, len(source))
	for key, value := range source {
		out[key] = value
	}
	return out
}

func (t *Tracker) BeginScanBatch() *model.ScanBatch {
	t.seq++
	return &model.ScanBatch{
		ID:       t.seq,
		Snapshot: cloneBags(t.store.Snapshot().Bags),
	}
}

func (t *Tracker) CommitScanBatch(batch *model.ScanBatch, results []model.ScanResult) error {
	if batch == nil {
		return model.ErrStaleBatch
	}
	// Capture the pre-commit state so a failed write can be rolled back. This
	// keeps the commit atomic: either every result in the batch lands (baggage
	// record, event log, and position trail) or none of them do, so a caller
	// retrying the same batch never produces duplicate trail entries.
	originalBags := make(map[string]model.Baggage, len(results))
	for _, result := range results {
		baggage, err := t.store.LoadBaggage(result.BaggageID)
		if err != nil {
			// The bag physically passed the reader; we must surface this rather
			// than silently dropping the position update.
			return fmt.Errorf("%w: baggage %s", err, result.BaggageID)
		}
		originalBags[result.BaggageID] = baggage
	}
	eventCount := t.store.EventCount()
	positionCounts := make(map[string]int, len(results))
	for _, result := range results {
		positionCounts[result.BaggageID] = t.store.PositionCount(result.BaggageID)
	}

	rollback := func() {
		for id, baggage := range originalBags {
			_ = t.store.SaveBaggage(baggage)
			t.store.TruncatePositions(id, positionCounts[id])
		}
		t.store.TruncateEvents(eventCount)
	}

	for _, result := range results {
		baggage := originalBags[result.BaggageID]
		baggage.Scanned = true
		baggage.Reader = result.Reader
		baggage.Position = result.Position
		baggage.ScannedAt = result.At
		baggage.UpdatedAt = result.At
		if baggage.Status == model.StatusChecked || baggage.Status == model.StatusRerouted {
			baggage.Status = model.StatusEnRoute
		}
		if err := t.store.SaveBaggage(baggage); err != nil {
			rollback()
			return fmt.Errorf("%w: persist baggage %s", err, result.BaggageID)
		}
		event := model.ScanEvent{
			Reader:  result.Reader,
			Baggage: result.BaggageID,
			At:      result.At,
		}
		if err := t.store.AppendEvent(event); err != nil {
			rollback()
			return fmt.Errorf("%w: append event %s", err, result.BaggageID)
		}
		if err := t.store.AppendPosition(result.BaggageID, event); err != nil {
			// Position history is what passengers query for a tracking trail.
			// If this write fails the trail would have a gap even though the bag
			// physically moved; roll back and surface the error so the caller
			// retries from a clean state instead of reporting success.
			rollback()
			return fmt.Errorf("%w: append position %s", err, result.BaggageID)
		}
	}
	return nil
}

func (t *Tracker) MarkTimeout(baggageID string, timedOut bool) error {
	baggage, err := t.store.LoadBaggage(baggageID)
	if err != nil {
		return err
	}
	if timedOut {
		baggage.RerouteCount++
		baggage.Status = model.StatusManual
	} else {
		baggage.Status = model.StatusEnRoute
	}
	baggage.UpdatedAt = t.now().UTC()
	if err := t.store.SaveBaggage(baggage); err != nil {
		return err
	}
	return nil
}

func (t *Tracker) WritebackState(baggageID string, status model.Status) error {
	if !status.Valid() {
		return model.ErrInvalidStatus
	}
	baggage, err := t.store.LoadBaggage(baggageID)
	if err != nil {
		return err
	}
	if status == model.StatusSorting && baggage.Status != model.StatusRerouted {
		return model.ErrInvalidStatus
	}
	if status == model.StatusEnRoute && baggage.Status != model.StatusChecked {
		return model.ErrInvalidStatus
	}
	baggage.Status = status
	baggage.UpdatedAt = t.now().UTC()
	if err := t.store.SaveBaggage(baggage); err != nil {
		return err
	}
	return nil
}

func (t *Tracker) RecordHandoff(baggageIDs []string, version int) error {
	for _, baggageID := range baggageIDs {
		baggage, err := t.store.LoadBaggage(baggageID)
		if err != nil {
			continue
		}
		if baggage.Handoff >= version {
			continue
		}
		baggage.Handoff = version
		if baggage.Status == model.StatusEnRoute || baggage.Status == model.StatusSorting {
			baggage.Status = model.StatusDelivered
		}
		baggage.UpdatedAt = t.now().UTC()
		if err := t.store.SaveBaggage(baggage); err != nil {
			return err
		}
		if err := t.store.AppendPosition(baggageID, model.ScanEvent{
			Reader:  "chute",
			Baggage: baggageID,
			At:      t.now().UTC(),
		}); err != nil {
			return err
		}
	}
	return nil
}

func (t *Tracker) ApplyCarouselChange(flight string) error {
	entry, err := t.router.RouteEntryFor(flight)
	if err != nil {
		return err
	}
	current, err := t.store.LoadFlight(flight)
	if err != nil {
		return err
	}
	current.Carousel = entry.Carousel
	current.Version = entry.Version
	if err := t.store.SaveFlight(current); err != nil {
		return err
	}
	for _, baggage := range t.store.AllBaggage() {
		if baggage.Flight != flight {
			continue
		}
		if baggage.RouteVersion == entry.Version {
			continue
		}
		if _, err := t.restampCarousel(baggage, entry); err != nil {
			return err
		}
	}
	return nil
}

func (t *Tracker) restampCarousel(baggage model.Baggage, entry sort.RouteEntry) (model.Baggage, error) {
	baggage.Carousel = entry.Carousel
	baggage.RouteVersion = entry.Version
	baggage.UpdatedAt = t.now().UTC()
	if err := t.store.SaveBaggage(baggage); err != nil {
		return model.Baggage{}, err
	}
	return baggage, nil
}

func (t *Tracker) History(baggageID string) []model.ScanEvent {
	return t.store.Positions(baggageID)
}

func (t *Tracker) LastPosition(baggageID string) (model.ScanEvent, bool) {
	rows := t.store.Positions(baggageID)
	if len(rows) == 0 {
		return model.ScanEvent{}, false
	}
	return rows[len(rows)-1], true
}

func (t *Tracker) DeliveredCount() int {
	count := 0
	for _, baggage := range t.store.AllBaggage() {
		if baggage.Status == model.StatusDelivered {
			count++
		}
	}
	return count
}

func (t *Tracker) EnRouteCount() int {
	count := 0
	for _, baggage := range t.store.AllBaggage() {
		if baggage.Status == model.StatusEnRoute {
			count++
		}
	}
	return count
}

func (t *Tracker) RecoveryCount() int {
	return t.recoveries
}
