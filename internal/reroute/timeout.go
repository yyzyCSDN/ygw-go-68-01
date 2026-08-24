package reroute

// JudgeTimeouts 判定重分拣队列中的超时行李。
// 任何一件行李的判定（查询或标记）失败都会真实上报，不会被吞掉；
// 标记失败的行李不会被算作已转人工，也不从队列中移除，避免超时行李被误当成在途。
func (l *Loop) JudgeTimeouts() error {
	now := l.now().UTC()
	for _, baggageID := range append([]string(nil), l.queue...) {
		baggage, err := l.tracker.Lookup(baggageID)
		if err != nil {
			return err
		}
		l.judged++
		if now.Sub(baggage.ScannedAt) < l.timeout {
			l.retried++
			continue
		}
		if err := l.tracker.MarkTimeout(baggageID, true); err != nil {
			return err
		}
		l.transferred++
		l.manual[baggageID] = true
		l.remove(baggageID)
	}
	return nil
}
