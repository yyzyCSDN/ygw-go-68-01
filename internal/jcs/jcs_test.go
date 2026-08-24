package jcs

import (
	"testing"

	"baggagesort/internal/model"
)

type stubSegmentStore struct {
	segments map[int]model.SegmentState
}

func (s *stubSegmentStore) LoadSegment(id int) (model.SegmentState, error) {
	state, ok := s.segments[id]
	if !ok {
		return model.SegmentState{}, model.ErrSegmentNotFound
	}
	return state, nil
}

func (s *stubSegmentStore) SaveSegment(state model.SegmentState) error {
	s.segments[state.ID] = state
	return nil
}

func (s *stubSegmentStore) AllSegments() []model.SegmentState {
	rows := make([]model.SegmentState, 0, len(s.segments))
	for _, state := range s.segments {
		rows = append(rows, state)
	}
	return rows
}

func TestMachineSegmentStateLoads(t *testing.T) {
	store := &stubSegmentStore{segments: map[int]model.SegmentState{
		1: {ID: 1, Phase: model.SegmentSorting, Line: "L1"},
	}}
	machine := NewMachine(store, 1)
	state, err := machine.SegmentState(1)
	if err != nil {
		t.Fatal(err)
	}
	if state.Phase != model.SegmentSorting {
		t.Fatalf("phase = %s", state.Phase)
	}
	if !state.Ready() {
		t.Fatal("sorting segment should be ready")
	}
	if machine.Current() != 1 {
		t.Fatalf("current = %d", machine.Current())
	}
}

func TestMachineAllSegments(t *testing.T) {
	store := &stubSegmentStore{segments: map[int]model.SegmentState{
		1: {ID: 1, Phase: model.SegmentSorting, Line: "L1"},
		2: {ID: 2, Phase: model.SegmentLoading, Line: "L2"},
	}}
	machine := NewMachine(store, 1)
	if got := len(machine.AllSegments()); got != 2 {
		t.Fatalf("segments = %d, want 2", got)
	}
}
