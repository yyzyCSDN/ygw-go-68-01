package model

import "time"

type Baggage struct {
	ID           string
	Flight       string
	Carousel     string
	Segment      int
	Status       Status
	Position     string
	Reader       string
	Scanned      bool
	RerouteCount int
	Handoff      int
	RouteVersion int
	ScannedAt    time.Time
	UpdatedAt    time.Time
}
