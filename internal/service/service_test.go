package service

import (
	"testing"
	"time"

	"baggagesort/internal/dedup"
	"baggagesort/internal/handoff"
	"baggagesort/internal/jcs"
	"baggagesort/internal/model"
	"baggagesort/internal/reroute"
	"baggagesort/internal/scan"
	"baggagesort/internal/sort"
	"baggagesort/internal/store"
	"baggagesort/internal/track"
)

func buildService() *Service {
	st := store.New()
	router := sort.NewRouter()
	machine := jcs.NewMachine(st, 1)
	tracker := track.NewTracker(st, router)
	filter := dedup.NewFilter(2 * time.Second)
	manager := scan.NewSessionManager()
	readers := scan.NewReaderRegistry()
	readers.Register(scan.Reader{ID: "DCS-1", Line: "line-A", Position: "belt-1"})
	scanner := scan.NewScanner(manager, tracker, filter, readers, "DCS-1")
	loop := reroute.NewLoop(tracker, 30*time.Minute)
	committer := handoff.NewCommitter(st, tracker, tracker)
	svc := New(Options{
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
	return svc
}

func TestCheckinScanHandoffFlow(t *testing.T) {
	svc := buildService()
	_ = svc.RegisterFlight(model.Flight{Number: "CA101", Carousel: "T1", Segment: 1})
	baggage, err := svc.CheckIn("CA101", "B1")
	if err != nil {
		t.Fatal(err)
	}
	if baggage.Carousel != "T1" || baggage.Status != model.StatusChecked {
		t.Fatalf("checkin baggage: %+v", baggage)
	}
	processed, err := svc.Scan()
	if err != nil {
		t.Fatal(err)
	}
	if processed != 1 {
		t.Fatalf("processed = %d, want 1", processed)
	}
	record, err := svc.Handoff("C2", []string{"B1"})
	if err != nil {
		t.Fatal(err)
	}
	if record.Count() != 1 {
		t.Fatalf("handoff count = %d, want 1", record.Count())
	}
	rows := svc.BaggageList()
	if len(rows) != 1 {
		t.Fatalf("baggage rows = %d, want 1", len(rows))
	}
}

func TestConsoleSnapshot(t *testing.T) {
	svc := buildService()
	_ = svc.RegisterFlight(model.Flight{Number: "CA101", Carousel: "T1"})
	_, _ = svc.CheckIn("CA101", "B1")
	snap := svc.Console()
	if len(snap.Flights) != 1 || len(snap.Baggage) != 1 {
		t.Fatalf("console flights=%d bags=%d", len(snap.Flights), len(snap.Baggage))
	}
	if len(snap.Pending) != 1 {
		t.Fatalf("pending = %v", snap.Pending)
	}
}

func TestLocateBaggage(t *testing.T) {
	svc := buildService()
	_ = svc.RegisterFlight(model.Flight{Number: "CA101", Carousel: "T1"})
	_, _ = svc.CheckIn("CA101", "B1")
	result, err := svc.Locate("B1")
	if err != nil {
		t.Fatal(err)
	}
	if result.BaggageID != "B1" {
		t.Fatalf("result = %+v", result)
	}
}

func TestSegmentList(t *testing.T) {
	svc := buildService()
	_ = svc.RegisterSegment(model.SegmentState{ID: 1, Phase: model.SegmentSorting, Line: "L1"})
	segments := svc.SegmentList()
	if len(segments) != 1 || segments[0].ID != 1 {
		t.Fatalf("segments = %+v", segments)
	}
}

func TestCheckinScheduleWindow(t *testing.T) {
	svc := buildService()
	_ = svc.RegisterFlight(model.Flight{Number: "CA101", Carousel: "T1"})
	open := time.Now().UTC().Add(-time.Hour)
	close := time.Now().UTC().Add(time.Hour)
	if err := svc.SetSchedule("CA101", sort.Window{Open: open, Close: close}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CheckIn("CA101", "B1"); err != nil {
		t.Fatal(err)
	}
	past := sort.Window{Open: time.Now().UTC().Add(-2 * time.Hour), Close: time.Now().UTC().Add(-time.Hour)}
	if err := svc.SetSchedule("CA101", past); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CheckIn("CA101", "B2"); err == nil {
		t.Fatal("checkin after close should fail")
	}
}

func TestVerifyLoadReconcile(t *testing.T) {
	svc := buildService()
	_ = svc.RegisterFlight(model.Flight{Number: "CA101", Carousel: "T1"})
	_, _ = svc.CheckIn("CA101", "B1")
	_, _ = svc.Scan()
	_, err := svc.Handoff("C2", []string{"B1"})
	if err != nil {
		t.Fatal(err)
	}
	record, missing, extra, err := svc.VerifyLoad([]string{"B1"})
	if err != nil {
		t.Fatal(err)
	}
	if record.Count() != 1 || len(missing) != 0 || len(extra) != 0 {
		t.Fatalf("verify record=%d missing=%v extra=%v", record.Count(), missing, extra)
	}
	_, missing, _, err = svc.VerifyLoad([]string{"B1", "B9"})
	if err != nil {
		t.Fatal(err)
	}
	if len(missing) != 1 || missing[0] != "B9" {
		t.Fatalf("missing = %v", missing)
	}
}

func TestBaggageQueryFilter(t *testing.T) {
	svc := buildService()
	_ = svc.RegisterFlight(model.Flight{Number: "CA101", Carousel: "T1"})
	_, _ = svc.CheckIn("CA101", "B1")
	rows := svc.BaggageQuery(true, model.StatusChecked, "")
	if len(rows) != 1 {
		t.Fatalf("checked rows = %d", len(rows))
	}
	rows = svc.BaggageQuery(false, model.StatusChecked, "T1")
	if len(rows) != 1 {
		t.Fatalf("carousel rows = %d", len(rows))
	}
	rows = svc.BaggageQuery(false, model.StatusChecked, "T9")
	if len(rows) != 0 {
		t.Fatalf("wrong carousel rows = %d", len(rows))
	}
}

func TestChangeCarouselRoutesNewBaggage(t *testing.T) {
	svc := buildService()
	_ = svc.RegisterFlight(model.Flight{Number: "CA101", Carousel: "T1"})

	early, err := svc.CheckIn("CA101", "B1")
	if err != nil {
		t.Fatal(err)
	}
	if early.Carousel != "T1" {
		t.Fatalf("early baggage carousel = %q, want T1", early.Carousel)
	}

	// Change the carousel mid-flight; baggage checked in afterwards must be
	// routed to the new carousel, not the stale one.
	if err := svc.ChangeCarousel("CA101", "T2"); err != nil {
		t.Fatal(err)
	}

	late, err := svc.CheckIn("CA101", "B2")
	if err != nil {
		t.Fatal(err)
	}
	if late.Carousel != "T2" {
		t.Fatalf("late baggage carousel = %q, want T2 after carousel change", late.Carousel)
	}
}

func TestHistoryAndStats(t *testing.T) {
	svc := buildService()
	_ = svc.RegisterFlight(model.Flight{Number: "CA101", Carousel: "T1"})
	_ = svc.RegisterSegment(model.SegmentState{ID: 1, Phase: model.SegmentLoading, Line: "L1"})
	_, _ = svc.CheckIn("CA101", "B1")
	_, err := svc.Scan()
	if err != nil {
		t.Fatal(err)
	}
	if stats := svc.DedupStats(); stats["misses"] < 1 {
		t.Fatalf("dedup stats = %v", stats)
	}
	if phase, err := svc.CurrentPhase(); err != nil || phase != model.SegmentLoading {
		t.Fatalf("phase = %s, %v", phase, err)
	}
}
