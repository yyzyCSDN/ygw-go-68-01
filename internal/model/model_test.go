package model

import "testing"

func TestStatusString(t *testing.T) {
	cases := []struct {
		status Status
		want   string
	}{
		{StatusChecked, "checked"},
		{StatusSorting, "sorting"},
		{StatusEnRoute, "en-route"},
		{StatusDelivered, "delivered"},
		{StatusRerouted, "rerouted"},
		{StatusManual, "manual"},
	}
	for _, tc := range cases {
		if got := tc.status.String(); got != tc.want {
			t.Fatalf("Status(%d).String() = %q, want %q", tc.status, got, tc.want)
		}
	}
}

func TestStatusValid(t *testing.T) {
	if !StatusDelivered.Valid() {
		t.Fatal("delivered should be valid")
	}
	if Status(99).Valid() {
		t.Fatal("status 99 should be invalid")
	}
}

func TestStatusPending(t *testing.T) {
	for _, status := range []Status{StatusChecked, StatusSorting, StatusEnRoute, StatusRerouted} {
		if !status.Pending() {
			t.Fatalf("%s should be pending", status)
		}
	}
	for _, status := range []Status{StatusDelivered, StatusManual} {
		if status.Pending() {
			t.Fatalf("%s should not be pending", status)
		}
	}
}

func TestHandoffRecordMerge(t *testing.T) {
	first := HandoffRecord{Version: 2, Entries: []HandoffEntry{
		{BaggageID: "A", Chute: "C1", Loaded: true},
		{BaggageID: "B", Chute: "C1", Loaded: true},
	}}
	second := HandoffRecord{Version: 1, Entries: []HandoffEntry{
		{BaggageID: "B", Chute: "C1", Loaded: true},
		{BaggageID: "C", Chute: "C1", Loaded: true},
	}}
	merged := first.Merge(second)
	if merged.Count() != 3 {
		t.Fatalf("merged count = %d, want 3", merged.Count())
	}
	if !merged.Has("C") {
		t.Fatal("merged should contain C")
	}
}

func TestSegmentPhaseString(t *testing.T) {
	if SegmentLoading.String() != "loading" {
		t.Fatal("loading mismatch")
	}
	if SegmentSorting.String() != "sorting" {
		t.Fatal("sorting mismatch")
	}
	if SegmentSwitching.String() != "switching" {
		t.Fatal("switching mismatch")
	}
	if SegmentIdle.String() != "idle" {
		t.Fatal("idle mismatch")
	}
}

func TestParseStatus(t *testing.T) {
	if status, ok := ParseStatus("en-route"); !ok || status != StatusEnRoute {
		t.Fatalf("en-route parse = %d, %v", status, ok)
	}
	if _, ok := ParseStatus("unknown"); ok {
		t.Fatal("unknown status should not parse")
	}
}

func TestSummaryCounts(t *testing.T) {
	rows := []Baggage{
		{ID: "A", Flight: "CA101", Carousel: "T1", Status: StatusChecked},
		{ID: "B", Flight: "CA101", Carousel: "T1", Status: StatusEnRoute},
		{ID: "C", Flight: "CA102", Carousel: "T2", Status: StatusChecked},
	}
	byStatus := StatusCounts(rows)
	if byStatus["checked"] != 2 || byStatus["en-route"] != 1 {
		t.Fatalf("status counts = %v", byStatus)
	}
	byCarousel := CarouselCounts(rows)
	if byCarousel["T1"] != 2 || byCarousel["T2"] != 1 {
		t.Fatalf("carousel counts = %v", byCarousel)
	}
	byFlight := FlightCounts(rows)
	if byFlight["CA101"] != 2 {
		t.Fatalf("flight counts = %v", byFlight)
	}
}
