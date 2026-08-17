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
func TestAliasResolvesToCanonicalName(t *testing.T) {
	aliases := NewAliases()
	aliases.Set("US/Test", "America/Test")
	resolved, err := aliases.Resolve("US/Test")
	if err != nil || resolved != "America/Test" {
		t.Fatalf("resolved=%q err=%v", resolved, err)
	}
}
