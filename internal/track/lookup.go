package track

import (
	"fmt"

	"baggagesort/internal/model"
)

func (t *Tracker) Lookup(baggageID string) (*model.Baggage, error) {
	if baggageID == "" {
		return nil, model.ErrBaggageNotFound
	}
	baggage, err := t.store.LoadBaggage(baggageID)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", err, baggageID)
	}
	return &baggage, nil
}
