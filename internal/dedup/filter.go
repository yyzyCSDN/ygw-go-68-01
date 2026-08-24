package dedup

import "time"

type Filter struct {
	keys      map[uint64]time.Time
	byBaggage map[string][]uint64
	window    time.Duration
	hits      int
	misses    int
	now       func() time.Time
}

func NewFilter(window time.Duration) *Filter {
	return &Filter{
		keys:      make(map[uint64]time.Time),
		byBaggage: make(map[string][]uint64),
		window:    window,
		now:       time.Now,
	}
}

func (f *Filter) ShouldProcess(reader, baggageID, position string) bool {
	key := Key(reader, baggageID, position)
	last, ok := f.keys[key]
	now := f.now().UTC()
	if ok && now.Sub(last) < f.window {
		f.hits++
		return false
	}
	f.misses++
	f.keys[key] = now
	f.byBaggage[baggageID] = append(f.byBaggage[baggageID], key)
	return true
}

func (f *Filter) ClearBaggage(baggageID string) {
	for _, key := range f.byBaggage[baggageID] {
		delete(f.keys, key)
	}
	delete(f.byBaggage, baggageID)
}

func (f *Filter) Seen(parts ...string) bool {
	_, ok := f.keys[Key(parts...)]
	return ok
}

func (f *Filter) Stats() map[string]int {
	return map[string]int{"hits": f.hits, "misses": f.misses}
}
