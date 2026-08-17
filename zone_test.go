package zoneloader

import (
	"strings"
	"testing"
	"time"
)

func TestOffsetChangesAtTransition(t *testing.T) {
	zone, err := ParseZone("Europe/Test", strings.NewReader("base=+01:00\n2026-03-29T01:00:00Z,+02:00\n"))
	if err != nil {
		t.Fatal(err)
	}
	at := time.Date(2026, 3, 29, 1, 0, 0, 0, time.UTC)
	if zone.OffsetAt(at) != 2*time.Hour {
		t.Fatalf("transition offset=%v", zone.OffsetAt(at))
	}
	if zone.OffsetAt(at.Add(-time.Second)) != time.Hour {
		t.Fatal("base offset lost")
	}
}
func TestOffsetAtMultipleTransitions(t *testing.T) {
	// A European-style zone: standard time +01:00, spring forward to +02:00
	// (DST) at the end of March, then fall back to +01:00 at the end of October.
	zone, err := ParseZone("Europe/Test", strings.NewReader(strings.Join([]string{
		"base=+01:00",
		"2026-03-29T01:00:00Z,+02:00",
		"2026-10-25T01:00:00Z,+01:00",
	}, "\n")))
	if err != nil {
		t.Fatal(err)
	}
	spring := time.Date(2026, 3, 29, 1, 0, 0, 0, time.UTC)
	fall := time.Date(2026, 10, 25, 1, 0, 0, 0, time.UTC)
	cases := []struct {
		name    string
		instant time.Time
		offset  time.Duration
	}{
		// Before the spring transition the base offset applies.
		{"before spring", time.Date(2026, 2, 15, 12, 0, 0, 0, time.UTC), time.Hour},
		{"second before spring", spring.Add(-time.Second), time.Hour},
		// At the spring transition instant the DST offset takes effect.
		{"at spring", spring, 2 * time.Hour},
		{"mid summer", time.Date(2026, 7, 15, 12, 0, 0, 0, time.UTC), 2 * time.Hour},
		// Just before the fall transition DST is still in force.
		{"second before fall", fall.Add(-time.Second), 2 * time.Hour},
		// At the fall transition instant standard time resumes.
		{"at fall", fall, time.Hour},
		// After the fall transition — the last segment of the year — standard
		// time must remain in effect (this is the regression: it used to read
		// the spring/DST offset instead).
		{"november after fall", time.Date(2026, 11, 15, 12, 0, 0, 0, time.UTC), time.Hour},
		{"december year end", time.Date(2026, 12, 31, 23, 0, 0, 0, time.UTC), time.Hour},
	}
	for _, c := range cases {
		if got := zone.OffsetAt(c.instant); got != c.offset {
			t.Errorf("%s: OffsetAt(%v)=%v want %v", c.name, c.instant, got, c.offset)
		}
	}
}
func TestConvertUsesCorrectOffsetAfterLastTransition(t *testing.T) {
	zone, err := ParseZone("Europe/Test", strings.NewReader(strings.Join([]string{
		"base=+01:00",
		"2026-03-29T01:00:00Z,+02:00",
		"2026-10-25T01:00:00Z,+01:00",
	}, "\n")))
	if err != nil {
		t.Fatal(err)
	}
	// A November appointment must be reported in standard time (+01:00), not the
	// carried-over DST offset (+02:00) that the pre-fix OffsetAt returned.
	local := Convert(zone, Appointment{ID: "november-review", StartsUTC: time.Date(2026, 11, 15, 12, 0, 0, 0, time.UTC), Zone: zone.Name})
	if local.Offset != time.Hour {
		t.Fatalf("offset=%v want %v", local.Offset, time.Hour)
	}
	if local.LocalStart != time.Date(2026, 11, 15, 13, 0, 0, 0, time.UTC) {
		t.Fatalf("local start=%v want 2026-11-15T13:00:00Z", local.LocalStart)
	}
}
func TestAliasResolvesToCanonicalName(t *testing.T) {
	aliases := NewAliases()
	aliases.Set("US/Test", "America/Test")
	resolved, err := aliases.Resolve("US/Test")
	if err != nil || resolved != "America/Test" {
		t.Fatalf("resolved=%q err=%v", resolved, err)
	}
}
