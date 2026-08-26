package reroute

import (
	"time"

	"baggagesort/internal/model"
)

type Tracker interface {
	Lookup(baggageID string) (*model.Baggage, error)
	MarkTimeout(baggageID string, timedOut bool) error
	WritebackState(baggageID string, status model.Status) error
}

type Loop struct {
	tracker     Tracker
	queue       []string
	manual      map[string]bool
	timeout     time.Duration
	judged      int
	retried     int
	transferred int
	now         func() time.Time
}

func NewLoop(tracker Tracker, timeout time.Duration) *Loop {
	return &Loop{
		tracker: tracker,
		manual:  make(map[string]bool),
		timeout: timeout,
		now:     time.Now,
	}
}

func (l *Loop) Enqueue(baggageID string) {
	l.queue = append(l.queue, baggageID)
}

func (l *Loop) Pending() []string {
	return append([]string(nil), l.queue...)
}

func (l *Loop) ManualCount() int {
	return len(l.manual)
}

func (l *Loop) Stats() map[string]int {
	return map[string]int{
		"pending":     len(l.queue),
		"manual":      len(l.manual),
		"judged":      l.judged,
		"retried":     l.retried,
		"transferred": l.transferred,
		"expired":     len(l.ExpiredIDs()),
	}
}

func (l *Loop) remove(baggageID string) {
	kept := l.queue[:0]
	for _, id := range l.queue {
		if id != baggageID {
			kept = append(kept, id)
		}
	}
	l.queue = kept
}


func (l *Loop) CompleteReroute(baggageID string) error {
	baggage, err := l.tracker.Lookup(baggageID)
	if err != nil {
		return err
	}
	if baggage.Status != model.StatusRerouted {
		return nil
	}
	_ = l.tracker.WritebackState(baggageID, model.StatusSorting)
	l.remove(baggageID)
	return nil
}
