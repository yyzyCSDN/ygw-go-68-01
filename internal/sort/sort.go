package sort

import (
	"time"

	"baggagesort/internal/model"
)

type Router struct {
	dir      *FlightDirectory
	table    *routeTable
	schedule *Schedule
}

func NewRouter() *Router {
	return &Router{dir: NewFlightDirectory(), table: newRouteTable(), schedule: NewSchedule()}
}

func (r *Router) RegisterFlight(flight model.Flight) error {
	if flight.Number == "" {
		return model.ErrFlightNotFound
	}
	r.dir.Register(flight)
	r.table.set(flight.Number, flight.Carousel)
	return nil
}

func (r *Router) SetCarousel(flight, carousel string) error {
	current, ok := r.dir.Get(flight)
	if !ok {
		return model.ErrFlightNotFound
	}
	current.Carousel = carousel
	r.dir.Register(current)
	// Keep the route table in sync so RouteFor reflects the new carousel.
	// Without this, CheckIn keeps routing baggage to the old carousel.
	r.table.set(flight, carousel)
	return nil
}

func (r *Router) RouteEntryFor(flight string) (RouteEntry, error) {
	entry, ok := r.table.get(flight)
	if !ok {
		return RouteEntry{}, model.ErrRouteMissing
	}
	return entry, nil
}

func (r *Router) RouteFor(flight string) (string, error) {
	entry, err := r.RouteEntryFor(flight)
	if err != nil {
		return "", err
	}
	return entry.Carousel, nil
}

func (r *Router) AllFlights() []model.Flight {
	return r.dir.All()
}

func (r *Router) AllRoutes() map[string]RouteEntry {
	return r.table.snapshot()
}

func (r *Router) SetSchedule(flight string, window Window) error {
	if _, ok := r.dir.Get(flight); !ok {
		return model.ErrFlightNotFound
	}
	r.schedule.Set(flight, window)
	return nil
}

func (r *Router) CanRoute(flight string, at time.Time) bool {
	return r.schedule.Open(flight, at)
}

func (r *Router) AllWindows() map[string]Window {
	return r.schedule.All()
}

func (r *Router) FlightsByCarousel(carousel string) []model.Flight {
	rows := make([]model.Flight, 0)
	for _, flight := range r.dir.All() {
		if flight.Carousel == carousel {
			rows = append(rows, flight)
		}
	}
	return rows
}

func (r *Router) OnSegmentSwitch(from, to int) error {
	for _, flight := range r.dir.All() {
		if flight.Segment != to {
			continue
		}
		entry := r.table.set(flight.Number, flight.Carousel)
		flight.Version = entry.Version
		r.dir.Register(flight)
	}
	return nil
}
