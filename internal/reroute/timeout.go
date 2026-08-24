package reroute

func (l *Loop) JudgeTimeouts() error {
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
		_ = l.tracker.MarkTimeout(baggageID, true)
		l.transferred++
		l.manual[baggageID] = true
		l.remove(baggageID)
	}
	return nil
}
