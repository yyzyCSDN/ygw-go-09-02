package zoneloader

import "context"

func (l *Loader) Preload(ctx context.Context, names []string) (map[string]Zone, error) {
	result := make(map[string]Zone, len(names))
	if err := ctx.Err(); err != nil {
		return result, err
	}
	for _, name := range names {
		if err := ctx.Err(); err != nil {
			return result, err
		}
		zone, err := l.Load(ctx, name)
		if err != nil {
			return result, err
		}
		result[name] = zone.Clone()
	}
	return result, nil
}
