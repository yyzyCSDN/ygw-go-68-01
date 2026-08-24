package scan

import (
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
	now          func() time.Time
}

func NewScanner(mgr *SessionManager, tracker ScannerTracker, filter *dedup.Filter, readers *ReaderRegistry, readerID string) *Scanner {
	return &Scanner{
		mgr:       mgr,
		tracker:   tracker,
		filter:    filter,
		readers:   readers,
		readerID:  readerID,
		polls:     0,
		processed: 0,
		failed:    0,
		now:       time.Now,
	}
}

func (s *Scanner) Enqueue(baggageID string) {
	s.pending = append(s.pending, baggageID)
}

func (s *Scanner) RebuildFrom(pending []string) {
	s.pending = append([]string(nil), pending...)
	s.batch = nil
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
	if err := s.Commit(batch, results); err != nil {
		s.retries++
		retryBatch := s.BeginBatch()
		if err := s.Commit(retryBatch, results); err != nil {
			s.failed++
			return err
		}
	}
	s.processed += len(results)
	return nil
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
