package reroute

import "fmt"

func (l *Loop) JudgeTimeouts() error {
	var failures []string
	now := l.now().UTC()
	for _, baggageID := range append([]string(nil), l.queue...) {
		baggage, err := l.tracker.Lookup(baggageID)
		if err != nil {
			continue
		}
		l.judged++
		if now.Sub(baggage.ScannedAt) < l.timeout {
			l.retried++
			continue
		}
		if err := l.tracker.MarkTimeout(baggageID, true); err != nil {
			failures = append(failures, baggageID)
			continue
		}
		l.transferred++
		l.manual[baggageID] = true
		l.remove(baggageID)
	}
	if len(failures) > 0 {
		return fmt.Errorf("timeout judge failed for %d baggage: %v", len(failures), failures)
	}
	return nil
}

func (l *Loop) ExpiredIDs() []string {
	now := l.now().UTC()
	expired := make([]string, 0)
	for _, baggageID := range l.queue {
		baggage, err := l.tracker.Lookup(baggageID)
		if err != nil {
			continue
		}
		if now.Sub(baggage.ScannedAt) >= l.timeout {
			expired = append(expired, baggageID)
		}
	}
	return expired
}
