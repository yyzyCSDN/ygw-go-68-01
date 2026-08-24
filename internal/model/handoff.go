package model

type HandoffEntry struct {
	BaggageID string
	Chute     string
	Flight    string
	Loaded    bool
}

type HandoffRecord struct {
	Version int
	Entries []HandoffEntry
}

func (r HandoffRecord) Has(baggageID string) bool {
	for _, entry := range r.Entries {
		if entry.BaggageID == baggageID {
			return true
		}
	}
	return false
}

func (r HandoffRecord) Count() int {
	return len(r.Entries)
}

func (r HandoffRecord) Merge(other HandoffRecord) HandoffRecord {
	seen := make(map[string]bool, len(r.Entries)+len(other.Entries))
	merged := HandoffRecord{Version: r.Version}
	for _, entry := range r.Entries {
		seen[entry.BaggageID] = true
		merged.Entries = append(merged.Entries, entry)
	}
	for _, entry := range other.Entries {
		if seen[entry.BaggageID] {
			continue
		}
		seen[entry.BaggageID] = true
		merged.Entries = append(merged.Entries, entry)
	}
	return merged
}
