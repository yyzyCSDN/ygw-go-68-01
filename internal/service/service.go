package service

import (
	"time"

	"baggagesort/internal/dedup"
	"baggagesort/internal/handoff"
	"baggagesort/internal/jcs"
	"baggagesort/internal/reroute"
	"baggagesort/internal/scan"
	"baggagesort/internal/sort"
	"baggagesort/internal/store"
	"baggagesort/internal/track"
)

type Options struct {
	Store   *store.Store
	Router  *sort.Router
	Machine *jcs.Machine
	Handoff *handoff.Committer
	Dedup   *dedup.Filter
	Tracker *track.Tracker
	Scanner *scan.Scanner
	Reroute *reroute.Loop
	Readers *scan.ReaderRegistry
}

type Service struct {
	store   *store.Store
	router  *sort.Router
	machine *jcs.Machine
	handoff *handoff.Committer
	dedup   *dedup.Filter
	tracker *track.Tracker
	scanner *scan.Scanner
	reroute *reroute.Loop
	readers *scan.ReaderRegistry
	now     func() time.Time
}

func New(opts Options) *Service {
	return &Service{
		store:   opts.Store,
		router:  opts.Router,
		machine: opts.Machine,
		handoff: opts.Handoff,
		dedup:   opts.Dedup,
		tracker: opts.Tracker,
		scanner: opts.Scanner,
		reroute: opts.Reroute,
		readers: opts.Readers,
		now:     time.Now,
	}
}
