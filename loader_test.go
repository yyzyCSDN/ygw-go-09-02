package zoneloader

import (
	"context"
	"errors"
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

func TestMalformedZoneIsNotCachedAsUTC(t *testing.T) {
	source := NewMemorySource(map[string]string{"Europe/Broken": "base=not-an-offset\n"})
	loader := NewLoader(source)
	zone, err := loader.Load(context.Background(), "Europe/Broken")
	if err == nil || !errors.Is(err, ErrInvalidZone) || zone.Name != "" {
		t.Fatalf("malformed zone resolved as %#v with err=%v", zone, err)
	}
	if _, err := loader.Load(context.Background(), "Europe/Broken"); err == nil {
		t.Fatal("second malformed load unexpectedly succeeded")
	}
}
