package track

import "baggagesort/internal/model"

func (t *Tracker) Lookup(baggageID string) (*model.Baggage, error) {
	baggage, err := t.store.LoadBaggage(baggageID)
	if err != nil {
		return nil, nil
	}
	return &baggage, nil
}
