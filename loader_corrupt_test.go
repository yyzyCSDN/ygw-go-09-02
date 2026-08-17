package zoneloader

import (
	"context"
	"errors"
	"testing"
	"time"
)

// isZeroZone reports whether z is the zero-value Zone returned on failure.
// Zone contains a slice, so it cannot be compared with == directly.
func isZeroZone(z Zone) bool {
	return z.Name == "" && z.BaseOffset == 0 && len(z.Transitions) == 0
}

// TestCorruptZoneDataReturnsErrorWithoutCaching covers the regression where a
// timezone file with an unparseable base offset (e.g. "base=not-an-offset")
// was silently turned into a zero-offset zone, cached, and returned with a nil
// error on every subsequent request.
func TestCorruptZoneDataReturnsErrorWithoutCaching(t *testing.T) {
	source := NewMemorySource(map[string]string{"Bad/Zone": "base=not-an-offset\n"})
	loader := NewLoader(source)

	// First load must surface a recognizable parse error rather than a
	// silently-constructed zero-offset zone.
	zone, err := loader.Load(context.Background(), "Bad/Zone")
	if err == nil {
		t.Fatalf("expected error for corrupt zone data, got zone=%+v err=nil", zone)
	}
	if !errors.Is(err, ErrInvalidZone) {
		t.Fatalf("expected ErrInvalidZone, got %v", err)
	}
	if !isZeroZone(zone) {
		t.Fatalf("expected zero-value Zone on failure, got %+v", zone)
	}

	// The failure must not have been cached: requesting the same name again
	// must re-attempt and fail again rather than handing back a cached zone.
	zone2, err2 := loader.Load(context.Background(), "Bad/Zone")
	if err2 == nil {
		t.Fatalf("expected error on second load of corrupt zone, got zone=%+v err=nil", zone2)
	}
	if !errors.Is(err2, ErrInvalidZone) {
		t.Fatalf("expected ErrInvalidZone on second load, got %v", err2)
	}
	if !isZeroZone(zone2) {
		t.Fatalf("expected zero-value Zone on second failure, got %+v", zone2)
	}

	// Neither load should have registered as a cache hit, since nothing was
	// cached.
	if got := loader.Metrics().CacheHits; got != 0 {
		t.Fatalf("expected 0 cache hits for corrupt zone, got %d", got)
	}
	// Both loads should have been recorded as failures.
	if got := loader.Metrics().Failures; got != 2 {
		t.Fatalf("expected 2 failures for corrupt zone, got %d", got)
	}
}

// TestCorruptZoneDoesNotPoisonCache ensures that after a corrupt zone fails to
// load, the cache is still usable for a valid zone of a different name and the
// valid zone is cached and served from cache on the second request.
func TestCorruptZoneDoesNotPoisonCache(t *testing.T) {
	source := NewMemorySource(map[string]string{
		"Bad/Zone":   "base=not-an-offset\n",
		"Asia/Valid": "base=+08:00\n",
	})
	loader := NewLoader(source)

	if _, err := loader.Load(context.Background(), "Bad/Zone"); !errors.Is(err, ErrInvalidZone) {
		t.Fatalf("expected ErrInvalidZone for corrupt zone, got %v", err)
	}

	zone, err := loader.Load(context.Background(), "Asia/Valid")
	if err != nil {
		t.Fatalf("valid zone failed to load: %v", err)
	}
	if zone.BaseOffset != 8*time.Hour {
		t.Fatalf("valid zone offset=%v, want 8h", zone.BaseOffset)
	}

	// Second request for the valid zone should be served from cache.
	if _, err := loader.Load(context.Background(), "Asia/Valid"); err != nil {
		t.Fatalf("second load of valid zone failed: %v", err)
	}
	if got := loader.Metrics().CacheHits; got != 1 {
		t.Fatalf("expected 1 cache hit for valid zone, got %d", got)
	}
}

// TestMissingZoneReturnsErrorWithoutCaching pins the existing semantics for a
// non-existent zone: the loader returns ErrZoneNotFound, does not cache the
// failure, and a second request fails the same way.
func TestMissingZoneReturnsErrorWithoutCaching(t *testing.T) {
	source := NewMemorySource(map[string]string{"Asia/Valid": "base=+08:00\n"})
	loader := NewLoader(source)

	zone, err := loader.Load(context.Background(), "Missing/Zone")
	if err == nil {
		t.Fatalf("expected error for missing zone, got zone=%+v err=nil", zone)
	}
	if !errors.Is(err, ErrZoneNotFound) {
		t.Fatalf("expected ErrZoneNotFound, got %v", err)
	}
	if !isZeroZone(zone) {
		t.Fatalf("expected zero-value Zone for missing zone, got %+v", zone)
	}

	zone2, err2 := loader.Load(context.Background(), "Missing/Zone")
	if err2 == nil {
		t.Fatalf("expected error on second load of missing zone, got zone=%+v err=nil", zone2)
	}
	if !errors.Is(err2, ErrZoneNotFound) {
		t.Fatalf("expected ErrZoneNotFound on second load, got %v", err2)
	}

	if got := loader.Metrics().CacheHits; got != 0 {
		t.Fatalf("expected 0 cache hits for missing zone, got %d", got)
	}
}

// TestReloadCorruptZoneReturnsError exercises Reload directly (bypassing the
// Load fast path) to confirm the parse error propagates with a recognizable
// cause and is not committed to the cache.
func TestReloadCorruptZoneReturnsError(t *testing.T) {
	source := NewMemorySource(map[string]string{"Bad/Zone": "base=not-an-offset\n"})
	loader := NewLoader(source)

	zone, err := loader.Reload(context.Background(), "Bad/Zone")
	if err == nil {
		t.Fatalf("expected error from Reload on corrupt zone, got zone=%+v err=nil", zone)
	}
	if !errors.Is(err, ErrInvalidZone) {
		t.Fatalf("expected ErrInvalidZone from Reload, got %v", err)
	}
	if !isZeroZone(zone) {
		t.Fatalf("expected zero-value Zone from Reload, got %+v", zone)
	}

	// Nothing should have been cached, so a subsequent Load re-attempts.
	if _, ok := loader.cache.Get("Bad/Zone"); ok {
		t.Fatal("corrupt zone must not be cached")
	}
}
