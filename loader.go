package zoneloader

import "context"

type Loader struct {
	source  Source
	cache   *Cache
	aliases *Aliases
	events  *Events
	metrics *Metrics
}

func NewLoader(source Source) *Loader {
	return &Loader{source: source, cache: NewCache(), aliases: NewAliases(), events: NewEvents(), metrics: NewMetrics()}
}
func (l *Loader) Aliases() *Aliases        { return l.aliases }
func (l *Loader) Metrics() MetricsSnapshot { return l.metrics.Snapshot() }
func (l *Loader) Load(ctx context.Context, name string) (Zone, error) {
	resolved, err := l.aliases.Resolve(name)
	if err != nil {
		return Zone{}, err
	}
	if zone, ok := l.cache.Get(resolved); ok {
		l.metrics.Hit()
		return zone, nil
	}
	return l.Reload(ctx, resolved)
}
func (l *Loader) Reload(ctx context.Context, name string) (Zone, error) {
	resolved, err := l.aliases.Resolve(name)
	if err != nil {
		return Zone{}, err
	}
	generation := l.cache.Begin(resolved)
	reader, err := l.source.Open(ctx, resolved)
	if err != nil {
		l.metrics.Failure()
		return Zone{}, err
	}
	defer reader.Close()
	zone, err := ParseZone(resolved, reader)
	if err != nil {
		zone = Zone{Name: resolved}
		l.cache.Commit(resolved, zone, generation)
		return zone, nil
	}
	l.cache.Commit(resolved, zone, generation)
	l.metrics.Load()
	l.events.Publish(Event{Name: resolved, Generation: generation, Transitions: len(zone.Transitions)})
	return zone.Clone(), nil
}
