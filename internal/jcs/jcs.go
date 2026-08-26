package jcs

import "baggagesort/internal/model"

type SegmentStore interface {
	LoadSegment(id int) (model.SegmentState, error)
	SaveSegment(segment model.SegmentState) error
	AllSegments() []model.SegmentState
}

type SegmentSwitchListener interface {
	OnSegmentSwitch(from, to int) error
}

type Machine struct {
	store     SegmentStore
	states    map[int]model.SegmentState
	current   int
	listeners []SegmentSwitchListener
}

func NewMachine(store SegmentStore, current int) *Machine {
	return &Machine{
		store:   store,
		states:  make(map[int]model.SegmentState),
		current: current,
	}
}

func (m *Machine) AddListener(listener SegmentSwitchListener) {
	m.listeners = append(m.listeners, listener)
}

func (m *Machine) Current() int {
	return m.current
}

func (m *Machine) CurrentPhase() (model.SegmentPhase, error) {
	state, err := m.SegmentState(m.current)
	if err != nil {
		return model.SegmentLoading, err
	}
	return state.Phase, nil
}

func (m *Machine) PhaseLabel(id int) (string, error) {
	state, err := m.SegmentState(id)
	if err != nil {
		return "", err
	}
	return state.Phase.String(), nil
}

func (m *Machine) SegmentState(id int) (model.SegmentState, error) {
	if state, ok := m.states[id]; ok {
		return state, nil
	}
	state, err := m.store.LoadSegment(id)
	if err != nil {
		return model.SegmentState{}, err
	}
	m.states[id] = state
	return state, nil
}

func (m *Machine) SwitchSegment(id int) error {
	state, err := m.store.LoadSegment(id)
	if err != nil {
		return err
	}
	if state.Phase == model.SegmentSwitching {
		return nil
	}
	old := m.current
	state.Phase = model.SegmentSorting
	if err := m.store.SaveSegment(state); err != nil {
		return err
	}
	if old > 0 && old != id {
		previous, err := m.store.LoadSegment(old)
		if err == nil {
			previous.Phase = model.SegmentIdle
			if err := m.store.SaveSegment(previous); err != nil {
				return err
			}
			m.states[old] = previous
		}
	}
	m.states[id] = state
	m.current = id
	for _, listener := range m.listeners {
		if err := listener.OnSegmentSwitch(old, id); err != nil {
			return err
		}
	}
	return nil
}

func (m *Machine) AllSegments() []model.SegmentState {
	rows := m.store.AllSegments()
	for _, state := range rows {
		m.states[state.ID] = state
	}
	return rows
}
