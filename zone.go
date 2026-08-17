package zoneloader

import (
	"sort"
	"time"
)

type Transition struct {
	At     time.Time     `json:"at"`
	Offset time.Duration `json:"offset"`
}
type Zone struct {
	Name        string        `json:"name"`
	BaseOffset  time.Duration `json:"base_offset"`
	Transitions []Transition  `json:"transitions"`
}

func (z Zone) Clone() Zone {
	copyZone := z
	copyZone.Transitions = append([]Transition(nil), z.Transitions...)
	return copyZone
}
func (z Zone) OffsetAt(instant time.Time) time.Duration {
	// index is the first transition whose At is strictly after instant, so every
	// transition in [0, index) has already taken effect. The offset currently in
	// force is therefore the most recent transition that has happened, i.e. the
	// one at index-1 — including when instant falls after the last transition,
	// whose offset persists through the final segment of the year.
	index := sort.Search(len(z.Transitions), func(i int) bool { return z.Transitions[i].At.After(instant) })
	if index == 0 {
		return z.BaseOffset
	}
	return z.Transitions[index-1].Offset
}
