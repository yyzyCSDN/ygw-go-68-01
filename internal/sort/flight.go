package sort

import (
	"sort"

	"baggagesort/internal/model"
)

type FlightDirectory struct {
	byNumber map[string]model.Flight
}

func NewFlightDirectory() *FlightDirectory {
	return &FlightDirectory{byNumber: make(map[string]model.Flight)}
}

func (d *FlightDirectory) Register(flight model.Flight) {
	d.byNumber[flight.Number] = flight
}

func (d *FlightDirectory) Get(number string) (model.Flight, bool) {
	flight, ok := d.byNumber[number]
	return flight, ok
}

func (d *FlightDirectory) UpdateCarousel(number, carousel string) (model.Flight, error) {
	flight, ok := d.byNumber[number]
	if !ok {
		return model.Flight{}, model.ErrFlightNotFound
	}
	flight.Carousel = carousel
	d.byNumber[number] = flight
	return flight, nil
}

func (d *FlightDirectory) All() []model.Flight {
	rows := make([]model.Flight, 0, len(d.byNumber))
	for _, flight := range d.byNumber {
		rows = append(rows, flight)
	}
	sort.Slice(rows, func(i, j int) bool {
		return rows[i].Number < rows[j].Number
	})
	return rows
}
