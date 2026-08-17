package zoneloader

import "errors"

var (
	ErrZoneNotFound = errors.New("timezone not found")
	ErrInvalidZone  = errors.New("invalid timezone data")
	ErrAliasCycle   = errors.New("timezone alias cycle")
)
