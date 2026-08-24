package model

import "encoding/json"

type Status int

const (
	StatusChecked Status = iota
	StatusSorting
	StatusEnRoute
	StatusDelivered
	StatusRerouted
	StatusManual
)

func (s Status) String() string {
	switch s {
	case StatusChecked:
		return "checked"
	case StatusSorting:
		return "sorting"
	case StatusEnRoute:
		return "en-route"
	case StatusDelivered:
		return "delivered"
	case StatusRerouted:
		return "rerouted"
	case StatusManual:
		return "manual"
	default:
		return "unknown"
	}
}

func (s Status) Valid() bool {
	return s >= StatusChecked && s <= StatusManual
}

func (s Status) Pending() bool {
	switch s {
	case StatusChecked, StatusSorting, StatusEnRoute, StatusRerouted:
		return true
	default:
		return false
	}
}

func ParseStatus(text string) (Status, bool) {
	switch text {
	case "checked":
		return StatusChecked, true
	case "sorting":
		return StatusSorting, true
	case "en-route":
		return StatusEnRoute, true
	case "delivered":
		return StatusDelivered, true
	case "rerouted":
		return StatusRerouted, true
	case "manual":
		return StatusManual, true
	default:
		return StatusChecked, false
	}
}

func (s Status) MarshalJSON() ([]byte, error) {
	return json.Marshal(s.String())
}

func (s *Status) UnmarshalJSON(data []byte) error {
	var text string
	if err := json.Unmarshal(data, &text); err != nil {
		return err
	}
	parsed, ok := ParseStatus(text)
	if !ok {
		return ErrInvalidStatus
	}
	*s = parsed
	return nil
}
