package main

import (
	"log"
	"os"
	"time"

	"baggagesort/internal/dedup"
	"baggagesort/internal/handoff"
	"baggagesort/internal/jcs"
	"baggagesort/internal/reroute"
	"baggagesort/internal/scan"
	"baggagesort/internal/service"
	"baggagesort/internal/sort"
	"baggagesort/internal/store"
	"baggagesort/internal/track"
)

func main() {
	cfg, err := LoadConfig(os.Args[1:])
	if err != nil {
		log.Fatal(err)
	}
	st := store.New()
	router := sort.NewRouter()
	machine := jcs.NewMachine(st, 1)
	tracker := track.NewTracker(st, router)
	filter := dedup.NewFilter(2 * time.Second)
	manager := scan.NewSessionManager()
	readers := scan.NewReaderRegistry()
	readers.Register(scan.Reader{ID: "DCS-1", Line: "line-A", Position: "belt-1"})
	readers.Register(scan.Reader{ID: "DCS-2", Line: "line-B", Position: "belt-2"})
	scanner := scan.NewScanner(manager, tracker, filter, readers, "DCS-1")
	loop := reroute.NewLoop(tracker, 30*time.Minute)
	committer := handoff.NewCommitter(st, tracker, tracker)
	svc := service.New(service.Options{
		Store:   st,
		Router:  router,
		Machine: machine,
		Handoff: committer,
		Dedup:   filter,
		Tracker: tracker,
		Scanner: scanner,
		Reroute: loop,
		Readers: readers,
	})
	machine.AddListener(router)
	server := NewServer(svc, cfg)
	log.Fatal(server.ListenAndServe())
}
