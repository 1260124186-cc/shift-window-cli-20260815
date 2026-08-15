package domain

import "errors"

var (
	ErrInvalidRequest = errors.New("invalid booking request")
	ErrSlotTaken      = errors.New("booking window is unavailable")
	ErrNotFound       = errors.New("booking not found")
)
