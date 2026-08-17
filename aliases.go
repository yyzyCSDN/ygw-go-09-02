package zoneloader

import (
	"fmt"
	"sync"
)

type Aliases struct {
	mu     sync.RWMutex
	values map[string]string
}

func NewAliases() *Aliases { return &Aliases{values: make(map[string]string)} }
func (a *Aliases) Set(alias, target string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.values[alias] = target
}
func (a *Aliases) Resolve(name string) (string, error) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	seen := make(map[string]struct{})
	current := name
	for {
		if _, exists := seen[current]; exists {
			return "", fmt.Errorf("%w: %s", ErrAliasCycle, current)
		}
		seen[current] = struct{}{}
		next, ok := a.values[current]
		if !ok {
			return current, nil
		}
		current = next
	}
}
