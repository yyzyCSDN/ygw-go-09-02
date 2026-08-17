package zoneloader

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"
	"time"
)

func TestLoaderCachesAndConvertsAppointment(t *testing.T) {
	source := NewMemorySource(map[string]string{"Asia/Test": "base=+08:00\n"})
	loader := NewLoader(source)
	zone, err := loader.Load(context.Background(), "Asia/Test")
	if err != nil {
		t.Fatal(err)
	}
	appointment := Appointment{ID: "review", StartsUTC: time.Unix(0, 0), Zone: "Asia/Test"}
	local := Convert(zone, appointment)
	if local.Offset != 8*time.Hour {
		t.Fatalf("offset=%v", local.Offset)
	}
	if _, err := loader.Load(context.Background(), "Asia/Test"); err != nil {
		t.Fatal(err)
	}
	if loader.Metrics().CacheHits != 1 {
		t.Fatal("cache hit not recorded")
	}
}

func TestPreloadStopsBeforeNextZoneAfterCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	source := &cancelAfterFirstSource{cancel: cancel, files: map[string]string{
		"Zone/A": "base=+00:00\n",
		"Zone/B": "base=+01:00\n",
	}}
	loader := NewLoader(source)
	result, err := loader.Preload(ctx, []string{"Zone/A", "Zone/B"})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation, got %v", err)
	}
	if len(result) != 1 || source.calls != 1 {
		t.Fatalf("preload result=%d source calls=%d", len(result), source.calls)
	}
}

type cancelAfterFirstSource struct {
	cancel context.CancelFunc
	files  map[string]string
	calls  int
}

func (s *cancelAfterFirstSource) Open(_ context.Context, name string) (io.ReadCloser, error) {
	s.calls++
	if s.calls == 1 {
		s.cancel()
	}
	value, ok := s.files[name]
	if !ok {
		return nil, ErrZoneNotFound
	}
	return io.NopCloser(strings.NewReader(value)), nil
}
