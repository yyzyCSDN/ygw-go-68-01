package handoff

import "baggagesort/internal/model"

type HandoffStore interface {
	NextHandoffVersion() int
	SaveHandoff(record model.HandoffRecord) error
	LoadHandoff() (model.HandoffRecord, error)
	HandoffHistory() []model.HandoffRecord
}

type BaggageReader interface {
	Lookup(baggageID string) (*model.Baggage, error)
}

type Tracker interface {
	RecordHandoff(baggageIDs []string, version int) error
}

type Committer struct {
	store   HandoffStore
	reader  BaggageReader
	tracker Tracker
}

func NewCommitter(store HandoffStore, reader BaggageReader, tracker Tracker) *Committer {
	return &Committer{store: store, reader: reader, tracker: tracker}
}

func (c *Committer) Writeback(chute string, baggageIDs []string) (model.HandoffRecord, error) {
	version := c.store.NextHandoffVersion()
	entries := make([]model.HandoffEntry, 0, len(baggageIDs))
	current, _ := c.store.LoadHandoff()
	seen := make(map[string]bool)
	if current.Version > 0 {
		for _, entry := range current.Entries {
			seen[entry.BaggageID] = true
		}
	}
	for _, baggageID := range baggageIDs {
		if seen[baggageID] {
			continue
		}
		seen[baggageID] = true
		baggage, err := c.reader.Lookup(baggageID)
		if err != nil {
			continue
		}
		entries = append(entries, model.HandoffEntry{
			BaggageID: baggageID,
			Chute:     chute,
			Flight:    baggage.Flight,
			Loaded:    true,
		})
	}
	record := model.HandoffRecord{Version: version, Entries: entries}
	if err := c.apply(record); err != nil {
		return model.HandoffRecord{}, err
	}
	return record, nil
}

func (c *Committer) WritebackRecord(record model.HandoffRecord) error {
	return c.apply(record)
}

func (c *Committer) apply(record model.HandoffRecord) error {
	current, err := c.store.LoadHandoff()
	if err == nil && current.Version > 0 && current.Version != record.Version {
		merged := current.Merge(record)
		merged.Version = record.Version
		record = merged
	}
	if len(record.Entries) == 0 {
		return model.ErrHandoffVersion
	}
	SortEntries(record.Entries)
	if err := c.store.SaveHandoff(record); err != nil {
		return err
	}
	return c.tracker.RecordHandoff(EntryIDs(record.Entries), record.Version)
}

func (c *Committer) Latest() (model.HandoffRecord, error) {
	return c.store.LoadHandoff()
}

func (c *Committer) History() []model.HandoffRecord {
	return c.store.HandoffHistory()
}

func (c *Committer) Chutes() []string {
	record, err := c.store.LoadHandoff()
	if err != nil {
		return nil
	}
	seen := make(map[string]bool)
	chutes := make([]string, 0)
	for _, entry := range record.Entries {
		if seen[entry.Chute] {
			continue
		}
		seen[entry.Chute] = true
		chutes = append(chutes, entry.Chute)
	}
	return chutes
}

func (c *Committer) BaggageOnChute(chute string) []string {
	record, err := c.store.LoadHandoff()
	if err != nil {
		return nil
	}
	ids := make([]string, 0)
	for _, entry := range record.Entries {
		if entry.Chute == chute {
			ids = append(ids, entry.BaggageID)
		}
	}
	return ids
}

func (c *Committer) Reconcile(expected []string) (missing []string, extra []string) {
	record, err := c.store.LoadHandoff()
	if err != nil {
		return append([]string(nil), expected...), nil
	}
	seen := make(map[string]bool)
	for _, entry := range record.Entries {
		seen[entry.BaggageID] = true
	}
	for _, baggageID := range expected {
		if !seen[baggageID] {
			missing = append(missing, baggageID)
		}
	}
	for _, entry := range record.Entries {
		if !seen[entry.BaggageID] {
			continue
		}
		found := false
		for _, baggageID := range expected {
			if baggageID == entry.BaggageID {
				found = true
				break
			}
		}
		if !found {
			extra = append(extra, entry.BaggageID)
		}
	}
	return missing, extra
}
