package model

import "encoding/json"

type SegmentPhase int

const (
	SegmentLoading SegmentPhase = iota
	SegmentSorting
	SegmentSwitching
	SegmentIdle
)

func (p SegmentPhase) String() string {
	switch p {
	case SegmentLoading:
		return "loading"
	case SegmentSorting:
		return "sorting"
	case SegmentSwitching:
		return "switching"
	case SegmentIdle:
		return "idle"
	default:
		return "unknown"
	}
}

func (p SegmentPhase) MarshalJSON() ([]byte, error) {
	return json.Marshal(p.String())
}

type SegmentState struct {
	ID    int
	Phase SegmentPhase
	Line  string
}

func (s SegmentState) Ready() bool {
	return s.Phase == SegmentSorting
}
