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
	index := sort.Search(len(z.Transitions), func(i int) bool { return z.Transitions[i].At.After(instant) })
	if index == 0 {
		return z.BaseOffset
	}
	if index == len(z.Transitions) && len(z.Transitions) > 1 {
		return z.Transitions[index-2].Offset
	}
	return z.Transitions[index-1].Offset
}
