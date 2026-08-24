package sort

import (
	"testing"

	"baggagesort/internal/model"
)

func TestSortRoutesToNewCarousel(t *testing.T) {
	router := NewRouter()
	if err := router.RegisterFlight(model.Flight{Number: "CA101", Carousel: "T1", Segment: 1}); err != nil {
		t.Fatalf("register: %v", err)
	}
	carousel, err := router.RouteFor("CA101")
	if err != nil {
		t.Fatalf("route: %v", err)
	}
	if carousel != "T1" {
		t.Fatalf("initial carousel = %q, want T1", carousel)
	}
	if err := router.SetCarousel("CA101", "T3"); err != nil {
		t.Fatalf("set carousel: %v", err)
	}
	carousel, err = router.RouteFor("CA101")
	if err != nil {
		t.Fatalf("route after change: %v", err)
	}
	if carousel != "T3" {
		t.Fatalf("carousel after change = %q, want T3", carousel)
	}
}
