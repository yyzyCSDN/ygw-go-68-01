package sort

import (
	"testing"

	"baggagesort/internal/model"
)

func TestRegisterFlightRoutes(t *testing.T) {
	router := NewRouter()
	flight := model.Flight{Number: "CA101", Carousel: "T1", Segment: 1}
	if err := router.RegisterFlight(flight); err != nil {
		t.Fatal(err)
	}
	carousel, err := router.RouteFor("CA101")
	if err != nil {
		t.Fatal(err)
	}
	if carousel != "T1" {
		t.Fatalf("carousel = %q, want T1", carousel)
	}
}

func TestRouteEntryVersionIncrements(t *testing.T) {
	router := NewRouter()
	_ = router.RegisterFlight(model.Flight{Number: "CA101", Carousel: "T1"})
	first, err := router.RouteEntryFor("CA101")
	if err != nil {
		t.Fatal(err)
	}
	_ = router.RegisterFlight(model.Flight{Number: "CA102", Carousel: "T2"})
	second, err := router.RouteEntryFor("CA102")
	if err != nil {
		t.Fatal(err)
	}
	if second.Version <= first.Version {
		t.Fatalf("version must increase: %d then %d", first.Version, second.Version)
	}
}

func TestMissingFlightRoute(t *testing.T) {
	router := NewRouter()
	if _, err := router.RouteFor("NOPE"); err == nil {
		t.Fatal("missing flight should not route")
	}
}

func TestChangeCarouselUpdatesRoute(t *testing.T) {
	router := NewRouter()
	_ = router.RegisterFlight(model.Flight{Number: "CA101", Carousel: "T1"})

	before, err := router.RouteEntryFor("CA101")
	if err != nil {
		t.Fatal(err)
	}

	if err := router.SetCarousel("CA101", "T2"); err != nil {
		t.Fatal(err)
	}

	// The route table must now resolve to the new carousel so that CheckIn
	// routes baggage to the correct destination after a carousel change.
	carousel, err := router.RouteFor("CA101")
	if err != nil {
		t.Fatal(err)
	}
	if carousel != "T2" {
		t.Fatalf("carousel = %q, want T2 after change", carousel)
	}

	after, err := router.RouteEntryFor("CA101")
	if err != nil {
		t.Fatal(err)
	}
	if after.Version <= before.Version {
		t.Fatalf("route version must increase on carousel change: %d then %d", before.Version, after.Version)
	}

	routes := router.AllRoutes()
	if entry, ok := routes["CA101"]; !ok || entry.Carousel != "T2" {
		t.Fatalf("AllRoutes = %+v, want CA101 -> T2", routes)
	}
}

func TestChangeCarouselMissingFlight(t *testing.T) {
	router := NewRouter()
	if err := router.SetCarousel("NOPE", "T2"); err == nil {
		t.Fatal("changing carousel of unknown flight should fail")
	}
}

func TestAllRoutes(t *testing.T) {
	router := NewRouter()
	_ = router.RegisterFlight(model.Flight{Number: "CA101", Carousel: "T1"})
	routes := router.AllRoutes()
	if entry, ok := routes["CA101"]; !ok || entry.Carousel != "T1" {
		t.Fatalf("routes = %+v", routes)
	}
}
