package jcs

import (
	"testing"

	"baggagesort/internal/model"
)

type jcsStore struct {
	segments map[int]model.SegmentState
}

func (s *jcsStore) LoadSegment(id int) (model.SegmentState, error) {
	state, ok := s.segments[id]
	if !ok {
		return model.SegmentState{}, model.ErrSegmentNotFound
	}
	return state, nil
}

func (s *jcsStore) SaveSegment(state model.SegmentState) error {
	s.segments[state.ID] = state
	return nil
}

func (s *jcsStore) AllSegments() []model.SegmentState {
	rows := make([]model.SegmentState, 0, len(s.segments))
	for _, state := range s.segments {
		rows = append(rows, state)
	}
	return rows
}

func TestJcsStateUsesLatestSegment(t *testing.T) {
	store := &jcsStore{segments: map[int]model.SegmentState{
		1: {ID: 1, Phase: model.SegmentSorting, Line: "L1"},
		2: {ID: 2, Phase: model.SegmentLoading, Line: "L2"},
	}}
	machine := NewMachine(store, 1)
	if err := machine.SwitchSegment(2); err != nil {
		t.Fatalf("switch: %v", err)
	}
	state, err := machine.SegmentState(2)
	if err != nil {
		t.Fatalf("segment 2: %v", err)
	}
	if state.Phase != model.SegmentSorting {
		t.Fatalf("segment 2 phase = %s, want sorting", state.Phase)
	}
	previous, err := machine.SegmentState(1)
	if err != nil {
		t.Fatalf("segment 1: %v", err)
	}
	if previous.Phase != model.SegmentIdle {
		t.Fatalf("segment 1 phase = %s, want idle", previous.Phase)
	}
}
