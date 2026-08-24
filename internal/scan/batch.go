package scan

import "baggagesort/internal/model"

func (s *Scanner) BeginBatch() *model.ScanBatch {
	return s.tracker.BeginScanBatch()
}

func (s *Scanner) Commit(batch *model.ScanBatch, results []model.ScanResult) error {
	return s.tracker.CommitScanBatch(batch, results)
}
