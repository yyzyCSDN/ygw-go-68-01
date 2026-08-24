package model

import "time"

type ScanResult struct {
	BaggageID string
	Reader    string
	Position  string
	At        time.Time
}

type ScanEvent struct {
	Reader  string
	Baggage string
	At      time.Time
}

type ScanBatch struct {
	ID       int
	Snapshot map[string]Baggage
}
