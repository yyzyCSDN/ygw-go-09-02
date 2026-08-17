package zoneloader

import (
	"context"
	"io"
	"strings"
	"sync"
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

func TestOlderReloadCannotOverwriteNewerGeneration(t *testing.T) {
	source := &orderedSourceForTest{firstStarted: make(chan struct{}), releaseFirst: make(chan struct{})}
	loader := NewLoader(source)
	firstDone := make(chan error, 1)
	go func() {
		_, err := loader.Reload(context.Background(), "Test/Zone")
		firstDone <- err
	}()
	<-source.firstStarted
	if _, err := loader.Reload(context.Background(), "Test/Zone"); err != nil {
		t.Fatal(err)
	}
	close(source.releaseFirst)
	if err := <-firstDone; err != nil {
		t.Fatal(err)
	}
	zone, err := loader.Load(context.Background(), "Test/Zone")
	if err != nil {
		t.Fatal(err)
	}
	if got := zone.BaseOffset.String(); got != "2h0m0s" {
		t.Fatalf("older reload overwrote newer zone: %s", got)
	}
}

type orderedSourceForTest struct {
	mu           sync.Mutex
	calls        int
	firstStarted chan struct{}
	releaseFirst chan struct{}
}

func (s *orderedSourceForTest) Open(_ context.Context, _ string) (io.ReadCloser, error) {
	s.mu.Lock()
	s.calls++
	call := s.calls
	s.mu.Unlock()
	if call == 1 {
		close(s.firstStarted)
		<-s.releaseFirst
		return io.NopCloser(strings.NewReader("base=+01:00\n")), nil
	}
	return io.NopCloser(strings.NewReader("base=+02:00\n")), nil
}
