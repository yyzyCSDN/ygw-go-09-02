package zoneloader

import "sync"

type MetricsSnapshot struct{ Loads, CacheHits, Failures uint64 }
type Metrics struct {
	mu                    sync.Mutex
	loads, hits, failures uint64
}

func NewMetrics() *Metrics  { return &Metrics{} }
func (m *Metrics) Load()    { m.mu.Lock(); m.loads++; m.mu.Unlock() }
func (m *Metrics) Hit()     { m.mu.Lock(); m.hits++; m.mu.Unlock() }
func (m *Metrics) Failure() { m.mu.Lock(); m.failures++; m.mu.Unlock() }
func (m *Metrics) Snapshot() MetricsSnapshot {
	m.mu.Lock()
	defer m.mu.Unlock()
	return MetricsSnapshot{m.loads, m.hits, m.failures}
}
