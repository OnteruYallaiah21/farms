package reports

import (
	"testing"
	"time"
)

func TestMonthKeysBetween(t *testing.T) {
	start := time.Date(2026, 7, 15, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC)
	keys := monthKeysBetween(start, end)
	want := []string{"2026-07", "2026-08", "2026-09", "2026-10", "2026-11", "2026-12"}
	if len(keys) != len(want) {
		t.Fatalf("len = %d want %d", len(keys), len(want))
	}
	for i := range want {
		if keys[i] != want[i] {
			t.Fatalf("keys[%d] = %q want %q", i, keys[i], want[i])
		}
	}
}

func TestMonthEffectiveBounds_ClipsToRange(t *testing.T) {
	rangeStart := time.Date(2026, 7, 10, 0, 0, 0, 0, time.UTC)
	rangeEnd := time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC)
	start, end, err := monthEffectiveBounds("2026-07", rangeStart, rangeEnd)
	if err != nil {
		t.Fatal(err)
	}
	if start != "2026-07-10" || end != "2026-07-31" {
		t.Fatalf("july = %s..%s", start, end)
	}
	start, end, err = monthEffectiveBounds("2026-12", rangeStart, rangeEnd)
	if err != nil {
		t.Fatal(err)
	}
	if start != "2026-12-01" || end != "2026-12-28" {
		t.Fatalf("december = %s..%s", start, end)
	}
}
