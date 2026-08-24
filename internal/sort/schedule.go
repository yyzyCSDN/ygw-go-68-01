package sort

import "time"

type Window struct {
	Open  time.Time
	Close time.Time
}

type Schedule struct {
	byFlight map[string]Window
}

func NewSchedule() *Schedule {
	return &Schedule{byFlight: make(map[string]Window)}
}

func (s *Schedule) Set(flight string, window Window) {
	s.byFlight[flight] = window
}

func (s *Schedule) Get(flight string) (Window, bool) {
	window, ok := s.byFlight[flight]
	return window, ok
}

func (s *Schedule) Open(flight string, at time.Time) bool {
	window, ok := s.byFlight[flight]
	if !ok {
		return true
	}
	if at.Before(window.Open) {
		return false
	}
	return !at.After(window.Close)
}

func (s *Schedule) All() map[string]Window {
	out := make(map[string]Window, len(s.byFlight))
	for flight, window := range s.byFlight {
		out[flight] = window
	}
	return out
}
