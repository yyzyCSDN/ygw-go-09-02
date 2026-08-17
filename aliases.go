package zoneloader

import "sync"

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
	current := name
	visited := make(map[string]struct{})
	for {
		if _, exists := visited[current]; exists {
			return "", ErrAliasCycle
		}
		visited[current] = struct{}{}
		next, ok := a.values[current]
		if !ok {
			return current, nil
		}
		current = next
	}
}
