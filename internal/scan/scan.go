package scan

import (
	"fmt"
	"time"

	"baggagesort/internal/dedup"
	"baggagesort/internal/model"
)

type ScannerTracker interface {
	BeginScanBatch() *model.ScanBatch
	CommitScanBatch(batch *model.ScanBatch, results []model.ScanResult) error
	Lookup(baggageID string) (*model.Baggage, error)
}

type Scanner struct {
	mgr          *SessionManager
	tracker      ScannerTracker
	filter       *dedup.Filter
	readers      *ReaderRegistry
	readerID     string
	pending      []string
	batch        *model.ScanBatch
	polls        int
	processed    int
	failed       int
	retries      int
	locates      int
	locateMisses int
	free         []*Session
	maxRetries   int
	retryDelay   time.Duration
	sleep        func(time.Duration)
	now          func() time.Time
}

func NewScanner(mgr *SessionManager, tracker ScannerTracker, filter *dedup.Filter, readers *ReaderRegistry, readerID string) *Scanner {
	return &Scanner{
		mgr:        mgr,
		tracker:    tracker,
		filter:     filter,
		readers:    readers,
		readerID:   readerID,
		polls:      0,
		processed:  0,
		failed:     0,
		maxRetries: 3,
		retryDelay: 10 * time.Millisecond,
		sleep:      time.Sleep,
		now:        time.Now,
	}
}

// SetRetryPolicy configures how many times a failed scan commit is retried
// before the batch is re-queued, and the backoff between attempts. The sleep
// hook is overridable so tests can drive retries deterministically.
func (s *Scanner) SetRetryPolicy(maxRetries int, delay time.Duration, sleep func(time.Duration)) {
	s.maxRetries = maxRetries
	s.retryDelay = delay
	if sleep != nil {
		s.sleep = sleep
	}
}

func (s *Scanner) Enqueue(baggageID string) {
	s.pending = append(s.pending, baggageID)
}

func (s *Scanner) RebuildFrom(pending []string) {
	s.pending = append([]string(nil), pending...)
	s.batch = nil
}

// requeueResults returns baggage that failed to persist back to the pending
// queue and clears its dedup keys, so the next poll actually re-reads them
// instead of filtering them as duplicates (which would silently re-drop the
// position update the retry is meant to land).
func (s *Scanner) requeueResults(results []model.ScanResult) {
	for _, result := range results {
		s.pending = append(s.pending, result.BaggageID)
		s.filter.ClearBaggage(result.BaggageID)
	}
}

func (s *Scanner) PendingCount() int {
	return len(s.pending)
}

func (s *Scanner) CollectOnce() ([]model.ScanResult, error) {
	reader, err := s.readers.Get(s.readerID)
	if err != nil {
		return nil, err
	}
	session := s.acquireSession(reader.ID)
	defer s.releaseSession(session)
	results := make([]model.ScanResult, 0, len(s.pending))
	for _, baggageID := range s.pending {
		if _, err := s.tracker.Lookup(baggageID); err != nil {
			continue
		}
		if !s.filter.ShouldProcess(reader.ID, baggageID, reader.Position) {
			continue
		}
		results = append(results, model.ScanResult{
			BaggageID: baggageID,
			Reader:    reader.ID,
			Position:  reader.Position,
			At:        s.now().UTC(),
		})
	}
	s.pending = nil
	return results, nil
}

func (s *Scanner) Locate(baggageID string) (model.ScanResult, error) {
	reader, err := s.readers.Get(s.readerID)
	if err != nil {
		return model.ScanResult{}, err
	}
	baggage, err := s.tracker.Lookup(baggageID)
	if err != nil {
		return model.ScanResult{}, err
	}
	if baggage == nil {
		s.locateMisses++
		return model.ScanResult{}, model.ErrBaggageNotFound
	}
	if baggage.Status == model.StatusDelivered || baggage.Status == model.StatusManual {
		s.locateMisses++
		return model.ScanResult{}, model.ErrBaggageNotFound
	}
	s.locates++
	return model.ScanResult{
		BaggageID: baggage.ID,
		Reader:    reader.ID,
		Position:  reader.Position,
		At:        s.now().UTC(),
	}, nil
}

func (s *Scanner) PollOnce() error {
	s.polls++
	results, err := s.CollectOnce()
	if err != nil {
		s.failed++
		return err
	}
	if len(results) == 0 {
		return nil
	}
	batch := s.BeginBatch()
	// A failed commit means the bag physically passed the reader but its
	// position never landed. Retry before reporting success so we never claim
	// progress we didn't persist; if we exhaust retries, re-queue the bags so
	// the next poll can try again instead of dropping the positions.
	for attempt := 0; ; attempt++ {
		err := s.Commit(batch, results)
		if err == nil {
			s.processed += len(results)
			return nil
		}
		s.retries++
		if attempt >= s.maxRetries {
			s.requeueResults(results)
			return fmt.Errorf("commit scan batch failed after %d retries: %w", attempt, err)
		}
		if s.retryDelay > 0 {
			s.sleep(s.retryDelay)
		}
	}
}

func (s *Scanner) acquireSession(readerID string) *Session {
	for index, session := range s.free {
		if session.reader != readerID {
			continue
		}
		s.free = append(s.free[:index], s.free[index+1:]...)
		return session
	}
	return s.mgr.Open(readerID)
}

func (s *Scanner) releaseSession(session *Session) {
	if len(s.free) >= 2 {
		s.mgr.CloseSession(session)
		return
	}
	s.free = append(s.free, session)
}

func (s *Scanner) ReapIdle() int {
	reaped := 0
	for _, session := range s.free {
		s.mgr.CloseSession(session)
		reaped++
	}
	s.free = nil
	return reaped
}

func (s *Scanner) Stats() map[string]int {
	return map[string]int{
		"polls":         s.polls,
		"processed":     s.processed,
		"failed":        s.failed,
		"retries":       s.retries,
		"locates":       s.locates,
		"locate_misses": s.locateMisses,
		"pending":       len(s.pending),
	}
}
