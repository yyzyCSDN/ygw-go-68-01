package sort

type RouteEntry struct {
	Carousel string
	Version  int
}

type routeTable struct {
	entries map[string]RouteEntry
	version int
}

func newRouteTable() *routeTable {
	return &routeTable{entries: make(map[string]RouteEntry)}
}

func (t *routeTable) get(flight string) (RouteEntry, bool) {
	entry, ok := t.entries[flight]
	return entry, ok
}

func (t *routeTable) set(flight, carousel string) RouteEntry {
	t.version++
	entry := RouteEntry{Carousel: carousel, Version: t.version}
	t.entries[flight] = entry
	return entry
}

func (t *routeTable) snapshot() map[string]RouteEntry {
	out := make(map[string]RouteEntry, len(t.entries))
	for flight, entry := range t.entries {
		out[flight] = entry
	}
	return out
}
