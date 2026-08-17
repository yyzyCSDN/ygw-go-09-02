package zoneloader

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"
	"testing"
	"time"
)

// spySource serves in-memory zone files while counting Open calls. Like
// MemorySource it deliberately ignores the request context, so a mid-batch
// cancellation must be observed by the loader itself rather than by the
// source. The optional onCancel hook is fired once, after the first open, to
// reproduce a data source that cancels its request after opening the first
// time zone.
type spySource struct {
	mu       sync.Mutex
	files    map[string]string
	opens    int
	onCancel func()
}

func newSpySource(files map[string]string, onCancel func()) *spySource {
	copyFiles := make(map[string]string, len(files))
	for key, value := range files {
		copyFiles[key] = value
	}
	return &spySource{files: copyFiles, onCancel: onCancel}
}

func (s *spySource) Open(_ context.Context, name string) (io.ReadCloser, error) {
	s.mu.Lock()
	s.opens++
	first := s.opens == 1
	s.mu.Unlock()
	if first && s.onCancel != nil {
		s.onCancel()
	}
	value, ok := s.files[name]
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrZoneNotFound, name)
	}
	return io.NopCloser(strings.NewReader(value)), nil
}

func (s *spySource) Opens() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.opens
}

func TestPreloadLoadsAllZonesWhenNotCancelled(t *testing.T) {
	source := newSpySource(map[string]string{
		"Zone/A": "base=+08:00\n",
		"Zone/B": "base=+09:00\n",
		"Zone/C": "base=+10:00\n",
	}, nil)
	loader := NewLoader(source)

	result, err := loader.Preload(context.Background(), []string{"Zone/A", "Zone/B", "Zone/C"})

	if err != nil {
		t.Fatalf("err=%v want nil", err)
	}
	if got := len(result); got != 3 {
		t.Fatalf("len(result)=%d want 3", got)
	}
	for _, name := range []string{"Zone/A", "Zone/B", "Zone/C"} {
		if _, ok := result[name]; !ok {
			t.Errorf("missing %q in preload result", name)
		}
	}
	if got, want := result["Zone/A"].OffsetAt(time.Unix(0, 0)), 8*time.Hour; got != want {
		t.Errorf("Zone/A offset=%v want %v", got, want)
	}
	if opens := source.Opens(); opens != 3 {
		t.Fatalf("source.Open called %d times, want 3", opens)
	}
}

func TestPreloadStopsOnMidBatchCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	// The source cancels the request after opening the first zone and, like
	// MemorySource, keeps ignoring the context when serving files.
	source := newSpySource(map[string]string{
		"Zone/A": "base=+08:00\n",
		"Zone/B": "base=+09:00\n",
		"Zone/C": "base=+10:00\n",
	}, cancel)
	loader := NewLoader(source)

	result, err := loader.Preload(ctx, []string{"Zone/A", "Zone/B", "Zone/C"})

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err=%v want context.Canceled", err)
	}
	if got := len(result); got != 1 {
		t.Fatalf("len(result)=%d want 1 (only Zone/A retained)", got)
	}
	if _, ok := result["Zone/A"]; !ok {
		t.Fatal("Zone/A should be retained after mid-batch cancellation")
	}
	if _, ok := result["Zone/B"]; ok {
		t.Fatal("Zone/B must not be present after cancellation")
	}
	if _, ok := result["Zone/C"]; ok {
		t.Fatal("Zone/C must not be present after cancellation")
	}
	if opens := source.Opens(); opens != 1 {
		t.Fatalf("source.Open called %d times, want 1 (no new zones after cancellation)", opens)
	}
}

func TestPreloadReturnsCancellationBeforeFirstZone(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	source := newSpySource(map[string]string{
		"Zone/A": "base=+08:00\n",
		"Zone/B": "base=+09:00\n",
	}, nil)
	loader := NewLoader(source)

	result, err := loader.Preload(ctx, []string{"Zone/A", "Zone/B"})

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err=%v want context.Canceled", err)
	}
	if len(result) != 0 {
		t.Fatalf("len(result)=%d want 0", len(result))
	}
	if opens := source.Opens(); opens != 0 {
		t.Fatalf("source.Open called %d times, want 0 (no zones opened)", opens)
	}
}

func TestPreloadSurfacesCancellationAfterFinalZone(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	// A single-zone batch whose source cancels the request while opening the
	// only zone. The zone still completes, but the cancellation reason must be
	// returned to the caller alongside the completed result.
	source := newSpySource(map[string]string{"Zone/A": "base=+08:00\n"}, cancel)
	loader := NewLoader(source)

	result, err := loader.Preload(ctx, []string{"Zone/A"})

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err=%v want context.Canceled", err)
	}
	if len(result) != 1 {
		t.Fatalf("len(result)=%d want 1 (Zone/A completed and retained)", len(result))
	}
	if _, ok := result["Zone/A"]; !ok {
		t.Fatal("Zone/A should be retained")
	}
	if opens := source.Opens(); opens != 1 {
		t.Fatalf("source.Open called %d times, want 1", opens)
	}
}
