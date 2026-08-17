package zoneloader

import "sync"

type cacheEntry struct {
	zone       Zone
	generation uint64
}
type Cache struct {
	mu      sync.RWMutex
	entries map[string]cacheEntry
	next    map[string]uint64
}

func NewCache() *Cache {
	return &Cache{entries: make(map[string]cacheEntry), next: make(map[string]uint64)}
}
func (c *Cache) Begin(name string) uint64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.next[name]++
	return c.next[name]
}
func (c *Cache) Commit(name string, zone Zone, generation uint64) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	current, ok := c.entries[name]
	if ok && generation < current.generation {
		return false
	}
	c.entries[name] = cacheEntry{zone: zone.Clone(), generation: generation}
	return true
}
func (c *Cache) Get(name string) (Zone, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	entry, ok := c.entries[name]
	return entry.zone.Clone(), ok
}
