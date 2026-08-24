package model

import "errors"

var (
	ErrBaggageNotFound  = errors.New("baggage not found")
	ErrFlightNotFound   = errors.New("flight not found")
	ErrRouteMissing     = errors.New("route missing")
	ErrStaleBatch       = errors.New("stale scan batch")
	ErrSegmentNotFound  = errors.New("segment not found")
	ErrSessionClosed    = errors.New("scan session closed")
	ErrStoreWrite       = errors.New("store write failed")
	ErrMethodNotAllowed = errors.New("method not allowed")
	ErrInvalidStatus    = errors.New("invalid status")
	ErrUnknownAction    = errors.New("unknown action")
	ErrCheckinClosed    = errors.New("checkin closed")
	ErrReaderNotFound   = errors.New("reader not found")
	ErrHandoffVersion   = errors.New("handoff version rejected")
)
