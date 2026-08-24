package handoff

import (
	"sort"

	"baggagesort/internal/model"
)

func SortEntries(entries []model.HandoffEntry) {
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].BaggageID < entries[j].BaggageID
	})
}

func EntryIDs(entries []model.HandoffEntry) []string {
	ids := make([]string, 0, len(entries))
	for _, entry := range entries {
		ids = append(ids, entry.BaggageID)
	}
	return ids
}
