package herdreports

import "testing"

func TestParseTemperatureC(t *testing.T) {
	got, err := ParseTemperatureC("39.2")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "39.200" {
		t.Fatalf("got %q", got)
	}
	if _, err := ParseTemperatureC(""); err == nil {
		t.Fatal("expected error for empty")
	}
	if _, err := ParseTemperatureC("50"); err == nil {
		t.Fatal("expected error for out of range")
	}
}
