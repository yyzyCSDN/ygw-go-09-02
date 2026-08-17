package zoneloader

import "context"

func (l *Loader) Preload(ctx context.Context, names []string) (map[string]Zone, error) {
	result := make(map[string]Zone, len(names))
	for _, name := range names {
		// Stop before opening the next zone when the request was cancelled
		// mid-batch. This catches cancellation even when the source ignores
		// the context (e.g. MemorySource); zones already loaded are kept.
		if err := ctx.Err(); err != nil {
			return result, err
		}
		zone, err := l.Load(ctx, name)
		if err != nil {
			return result, err
		}
		result[name] = zone.Clone()
	}
	// Surface a cancellation that arrived during the final load even when the
	// source ignored it, while still returning the completed zones.
	if err := ctx.Err(); err != nil {
		return result, err
	}
	return result, nil
}
