package reroute

import (
	"testing"
	"time"

	"baggagesort/internal/model"
)

type stubTracker struct {
	baggage   map[string]*model.Baggage
	lookupErr error
	markErr   error
}

func (s *stubTracker) Lookup(baggageID string) (*model.Baggage, error) {
	if s.lookupErr != nil {
		return nil, s.lookupErr
	}
	baggage, ok := s.baggage[baggageID]
	if !ok {
		return nil, model.ErrBaggageNotFound
	}
	return baggage, nil
}

func (s *stubTracker) MarkTimeout(baggageID string, timedOut bool) error {
	if s.markErr != nil {
		return s.markErr
	}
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

// TestLoopJudgeTimeoutMarksManual 超时行李必须被明确标记为人工（manual），
// 并从待判队列中移除，否则它会被当成在途行李误转人工。
func TestLoopJudgeTimeoutMarksManual(t *testing.T) {
	past := time.Now().UTC().Add(-2 * time.Hour)
	tracker := &stubTracker{baggage: map[string]*model.Baggage{
		"B1": {ID: "B1", Status: model.StatusEnRoute, ScannedAt: past},
	}}
	loop := NewLoop(tracker, time.Hour)
	loop.Enqueue("B1")
	if err := loop.JudgeTimeouts(); err != nil {
		t.Fatal(err)
	}
	if tracker.baggage["B1"].Status != model.StatusManual {
		t.Fatalf("status = %s, want manual", tracker.baggage["B1"].Status)
	}
	if loop.ManualCount() != 1 {
		t.Fatalf("manual = %d, want 1", loop.ManualCount())
	}
	if len(loop.Pending()) != 0 {
		t.Fatalf("pending = %v, want empty", loop.Pending())
	}
}

// TestLoopJudgeTimeoutLookupFailureReported 查询失败必须真实上报，
// 而不是被吞掉后仍把超时行李当成在途。
func TestLoopJudgeTimeoutLookupFailureReported(t *testing.T) {
	tracker := &stubTracker{
		baggage:   map[string]*model.Baggage{},
		lookupErr: model.ErrBaggageNotFound,
	}
	loop := NewLoop(tracker, time.Hour)
	loop.Enqueue("B1")
	if err := loop.JudgeTimeouts(); err == nil {
		t.Fatal("lookup failure should be reported, got nil")
	}
	if loop.ManualCount() != 0 {
		t.Fatalf("manual = %d, want 0 on lookup failure", loop.ManualCount())
	}
}

// TestLoopJudgeTimeoutMarkFailureReported 标记失败必须真实上报，
// 且不得算作已转人工、不得从队列移除，避免超时行李被误当成在途。
func TestLoopJudgeTimeoutMarkFailureReported(t *testing.T) {
	past := time.Now().UTC().Add(-2 * time.Hour)
	tracker := &stubTracker{
		baggage: map[string]*model.Baggage{
			"B1": {ID: "B1", Status: model.StatusEnRoute, ScannedAt: past},
		},
		markErr: model.ErrStoreWrite,
	}
	loop := NewLoop(tracker, time.Hour)
	loop.Enqueue("B1")
	if err := loop.JudgeTimeouts(); err == nil {
		t.Fatal("mark failure should be reported, got nil")
	}
	// 失败不应被当成已转人工。
	if loop.ManualCount() != 0 {
		t.Fatalf("manual = %d, want 0 when mark fails", loop.ManualCount())
	}
	// 失败不应从待判队列移除，便于后续重试。
	if len(loop.Pending()) != 1 || loop.Pending()[0] != "B1" {
		t.Fatalf("pending = %v, want [B1] retained on mark failure", loop.Pending())
	}
	// 状态未被改写，仍为在途之外可重判的状态；这里断言未被误标为 manual。
	if tracker.baggage["B1"].Status == model.StatusManual {
		t.Fatal("status should not be manual when mark failed")
	}
}
