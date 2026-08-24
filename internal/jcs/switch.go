package jcs

import "baggagesort/internal/model"

func (m *Machine) ReadySegment() (model.SegmentState, bool) {
	state, err := m.SegmentState(m.current)
	if err != nil {
		return model.SegmentState{}, false
	}
	return state, state.Ready()
}
