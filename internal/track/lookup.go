package track

import "baggagesort/internal/model"

func (t *Tracker) Lookup(baggageID string) (*model.Baggage, error) {
	baggage, err := t.store.LoadBaggage(baggageID)
	if err != nil {
		// Surface a not-found result as an explicit error rather than a nil
		// pointer with a nil error. Callers already guard with `if err != nil`;
		// swallowing the error here left them dereferencing nil and panicking,
		// taking the duty console down with the rest of the query surface.
		return nil, err
	}
	return &baggage, nil
}
