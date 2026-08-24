package model

func StatusCounts(rows []Baggage) map[string]int {
	counts := make(map[string]int)
	for _, baggage := range rows {
		counts[baggage.Status.String()]++
	}
	return counts
}

func CarouselCounts(rows []Baggage) map[string]int {
	counts := make(map[string]int)
	for _, baggage := range rows {
		if baggage.Carousel == "" {
			counts["unassigned"]++
			continue
		}
		counts[baggage.Carousel]++
	}
	return counts
}

func FlightCounts(rows []Baggage) map[string]int {
	counts := make(map[string]int)
	for _, baggage := range rows {
		counts[baggage.Flight]++
	}
	return counts
}
